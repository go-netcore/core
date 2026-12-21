// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

//***************************************************************************
//* Thread
//*
//* Create by 18lii 2022-5-18
//*
//* Pseudo-thread encapsulated by goroutine, asynchronous, stateful
//* and with no return value.
//***************************************************************************

import (
	"fmt"
	"github.com/go-netcore/core"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

import "github.com/go-netcore/core/guid"

// IAsyncResult Asynchronous task basic interface, all asynchronous task
// classes Task and TaskAny have implemented this interface.
type IAsyncResult interface {
	// AsyncWaitHandle is read-only attribute, WaitHandle retrieve method.
	AsyncWaitHandle() WaitHandle
	// IsCompleted  is read-only attribute, asynchronous task completion flag.
	IsCompleted() bool
}

const (
	// Running indicates that the pseudo-thread is executing a delegate.
	Running int32 = 0
	// Background is a compatibility thread-state constant; pseudo-threads do
	// not currently transition to this state.
	Background int32 = 1
	// Created indicates that the pseudo-thread has been created but has not
	// started executing.
	Created int32 = 2
	// Stopped indicates that the pseudo-thread finished its delegate
	// successfully and is no longer running.
	Stopped int32 = 3
	// WaitSleepJoin indicates that a caller is synchronously waiting for the
	// pseudo-thread to finish.
	WaitSleepJoin int32 = 4
	// Idle indicates that a pooled pseudo-thread is cached and waiting for the
	// next work item.
	Idle int32 = 5
	// Aborted indicates that the pseudo-thread was aborted or failed before
	// completing successfully.
	Aborted int32 = 6
)

// ThreadStart is the signature of a pseudo-thread delegate that takes no
// arguments.
type ThreadStart func()

// ParameterizedThreadStart is the signature of a pseudo-thread delegate that
// receives its arguments as a states slice.
type ParameterizedThreadStart func(...any)

// Thread is pseudo threading interface, provided by the static method NewThread
// as an instance.
type Thread interface {
	// Id returns the unique identifier assigned to the pseudo-thread.
	Id() string
	// Start pseudo thread, parameter 'catch' is exception handling delegation.
	Start(catch func(error))
	// StartParameterized start pseudo thread by states, the parameter 'catch' is
	// exception handling delegation; The 'states' used by the delegation running
	// on the pseudo thread.
	StartParameterized(catch func(error), states ...any)
	// Abort Terminate the running pseudo thread. This method can only cause the
	// pseudo thread during runtime to return a task execution failure, stop blocking,
	// and cannot truly stop the task delegate within the pseudo thread. If the
	// current main thread does not exit, the task delegate will definitely be
	// executed until the end.
	Abort()
	// Join block pseudo threads for synchronization
	Join(int)
	// ThreadState returns the current lifecycle state of the pseudo-thread.
	ThreadState() int32
}

const _log = "[THREAD #%v]: %v"

type dispatch struct {
	task       func(...any)
	states     []any
	catcher    func(error)
	done       chan bool
	onComplete func(bool)
}

type thread struct {
	_id             string
	_task           func(...any)
	_work           chan *dispatch
	_event          *event
	_abort          chan struct{}
	_abortRequested atomic.Bool
	_dispose        func(*thread)
	_state          atomic.Int32
	_timestamp      time.Time
	_startLocker    sync.Mutex
	_launched       bool
}

func (t *thread) Ctor() {}

func (t *thread) Id() string {
	return t._id
}

func (t *thread) Start(catcher func(error)) {
	t.StartParameterized(catcher)
}

func (t *thread) StartParameterized(catcher func(error), states ...any) {
	t.startParameterized(catcher, states...)
}

func (t *thread) startParameterized(catcher func(error), states ...any) <-chan bool {
	done, _ := t.startWork(t._task, catcher, states...)
	return done
}

// startWork dispatches one work item to this executor. Each dispatch owns its
// completion channel so a reused executor can never overwrite the completion
// signal of another dispatch.
func (t *thread) startWork(task func(...any), catcher func(error), states ...any) (<-chan bool, bool) {
	done := make(chan bool, 1)
	if !t.startDispatch(&dispatch{task: task, states: states, catcher: catcher, done: done}) {
		done <- false
		return done, false
	}
	return done, true
}

// startWorkWithCompletion dispatches work without allocating a per-dispatch
// completion channel. The worker invokes onComplete after the delegate exits and
// before the executor returns to the pool. Completion callbacks must be
// non-blocking because they run on the worker goroutine.
func (t *thread) startWorkWithCompletion(task func(...any), catcher func(error), onComplete func(bool), states ...any) bool {
	return t.startDispatch(&dispatch{
		task:       task,
		states:     states,
		catcher:    catcher,
		onComplete: onComplete,
	})
}

func (t *thread) startDispatch(d *dispatch) bool {
	if d == nil || d.task == nil {
		return false
	}

	t._startLocker.Lock()
	state := t._state.Load()
	if state != Created && state != Idle {
		t._startLocker.Unlock()
		return false
	}
	if t._abortRequested.Load() {
		t._state.Store(Aborted)
		t._event.fail()
		t._startLocker.Unlock()
		return false
	}
	t._state.Store(Running)
	if state == Created && !t._launched {
		t._launched = true
		go t.run()
	}
	t._startLocker.Unlock()

	t._work <- d
	return true
}

func (t *thread) run() {
	for {
		select {
		case d := <-t._work:
			completed := t.Working(d)
			aborted := t._abortRequested.Load()
			success := completed && !aborted
			if completed && !aborted {
				t._state.Store(Stopped)
				t._event.Set()
			} else {
				t._state.Store(Aborted)
				t._event.fail()
			}
			signalDispatchDone(d.done, success)
			invokeDispatchCompletion(t.Id(), d.onComplete, success)
			if aborted {
				return
			}
		case <-t._abort:
			t._state.Store(Aborted)
			t._event.fail()
			return
		}
		if t._dispose != nil {
			t._dispose(t)
		} else {
			return
		}
	}
}

func signalDispatchDone(done chan bool, completed bool) {
	if done != nil {
		select {
		case done <- completed:
		default:
		}
	}
}

func invokeDispatchCompletion(id string, completion func(bool), completed bool) {
	if completion == nil {
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			logf(id, fmt.Errorf("panic while completing dispatch: %v", recovered))
		}
	}()
	completion(completed)
}

func (t *thread) Working(d *dispatch) (completed bool) {
	defer func(o Thread, c func(error)) {
		if err := recover(); err != nil { /* 判断是否捕捉到异常 */
			invokeCatcher(o.Id(), c, fmt.Errorf(_log, o.Id(), err))
			completed = false
		}
	}(t, d.catcher)
	d.task(d.states...)
	return true
}

// invokeCatcher invokes a user supplied error handler without allowing a second
// panic in that handler to escape the worker goroutine.
func invokeCatcher(id string, catcher func(error), err error) {
	if catcher == nil {
		logf(id, err)
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			logf(id, fmt.Errorf("panic while handling task error: %v", recovered))
		}
	}()
	catcher(err)
}

func (t *thread) Abort() {
	t._startLocker.Lock()
	t._abortRequested.Store(true)
	state := t._state.Load()
	t._startLocker.Unlock()
	if state == Running || state == WaitSleepJoin {
		return
	}
	if state == Created || state == Idle {
		t.requestStop()
	}
}

// requestStop wakes an idle pooled executor so its goroutine can exit. It does
// not interrupt a delegate that is currently running.
func (t *thread) requestStop() {
	t._abortRequested.Store(true)
	select {
	case t._abort <- struct{}{}:
	default:
	}
}

func (t *thread) Join(timeout int) {
	state := t._state.Load()
	if state == Running || state == Created {
		t._state.CompareAndSwap(state, WaitSleepJoin)
	}
	if <-t._event.WaitOne(timeout) {
		t._state.CompareAndSwap(WaitSleepJoin, Stopped)
	} else {
		t._state.CompareAndSwap(WaitSleepJoin, Running)
	}
}

func (t *thread) ThreadState() int32 {
	return t._state.Load()
}

func (t *thread) AsyncWaitHandle() WaitHandle {
	return t._event
}

var _flag = []byte("[THREAD ")

func logf(id string, err any) {
	const size = 64 << 10
	buf := make([]byte, size)
	buf = buf[:runtime.Stack(buf, false)]
	b := fmt.Appendf(_flag, "#%s", id)
	b = append(b, ']')
	b = append(b, ':')
	b = append(b, ' ')
	b = fmt.Appendf(b, "%v", err)
	b = append(b, []byte("\n")...)
	b = append(b, buf...)
	_, _ = os.Stdout.Write(b)
}

// NewThread for creating a pseudo-thread instance without
// parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThread(task ThreadStart) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(...any) { task() },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterized for creating a pseudo-thread instances
// with parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterized(task ParameterizedThreadStart) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  task,
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA1 for creating a pseudo-thread instance
// with 1 parameter.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA1[T any](task core.A1[T]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA2 for creating a pseudo-thread instance
// with 2 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA2[T1, T2 any](task core.A2[T1, T2]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T1), a[1].(T2)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA3 for creating a pseudo-thread instance
// with 3 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA3[T1, T2, T3 any](task core.A3[T1, T2, T3]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA4 for creating a pseudo-thread instance
// with 4 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA4[T1, T2, T3, T4 any](task core.A4[T1, T2, T3, T4]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA5 for creating a pseudo-thread instance
// with 5 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA5[T1, T2, T3, T4, T5 any](task core.A5[T1, T2, T3, T4, T5]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA6 for creating a pseudo-thread instance
// with 6 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA6[T1, T2, T3, T4, T5, T6 any](task core.A6[T1, T2, T3, T4, T5, T6]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA7 for creating a pseudo-thread instance
// with 7 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA7[T1, T2, T3, T4, T5, T6, T7 any](task core.A7[T1, T2, T3, T4, T5, T6, T7]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id:    guid.NewGuid().ToMicrosoftString(),
		_task:  func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7)) },
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA8 for creating a pseudo-thread instance
// with 8 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA8[T1, T2, T3, T4, T5, T6, T7, T8 any](task core.A8[T1, T2, T3, T4, T5, T6, T7, T8]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id: guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) {
			task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
		},
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}

// NewThreadParameterizedA9 for creating a pseudo-thread instance
// with 9 parameters.
//
// The thread created by this method is not managed by the
// thread pool.
func NewThreadParameterizedA9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](task core.A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Thread {
	if task == nil {
		panic("delegate task can't be nil")
	}
	t := &thread{
		_id: guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) {
			task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8), a[8].(T9))
		},
		_work:  make(chan *dispatch, 1),
		_event: &event{_mode: Manual},
		_abort: make(chan struct{}, 1),
	}
	t._state.Store(Created)
	return t
}
