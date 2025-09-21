// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	"sync/atomic"
	"time"
)

import (
	"github.com/go-netcore/core/guid"
)

// IAsyncResult Asynchronous task basic interface, all asynchronous task
// classes Task and TaskAny have implemented this interface.
type IAsyncResult interface {
	// AsyncWaitHandle is read-only attribute, WaitHandle retrieve method.
	AsyncWaitHandle() WaitHandle
	// IsCompleted  is read-only attribute, asynchronous task completion flag.
	IsCompleted() bool
}

const (
	Running       int32 = 0
	Background    int32 = 1
	Created       int32 = 2
	Stopped       int32 = 3
	WaitSleepJoin int32 = 4
	Idle          int32 = 5
	Aborted       int32 = 6
)

type ThreadStart func()

type ParameterizedThreadStart func(...any)

// Thread is pseudo threading interface, provided by the static method NewThread
// as an instance.
type Thread interface {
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
	ThreadState() int32
}

const _log = "[THREAD #%v]: %v"

type thread struct {
	_id   string
	_task func(...any)
	_work chan struct {
		states  []any
		catcher func(err error)
	}
	_event     *event
	_abort     chan struct{}
	_dispose   func(*thread)
	_state     atomic.Int32
	_timestamp time.Time
}

func (t *thread) Ctor() {}

func (t *thread) Id() string {
	return t._id
}

func (t *thread) Start(catcher func(error)) {
	t.StartParameterized(catcher)
}

func (t *thread) StartParameterized(catcher func(error), states ...any) {
	t._work <- struct {
		states  []any
		catcher func(err error)
	}{states, catcher}
	if t._state.Swap(Running) == Idle {
		return
	}

	go func(p *thread) {
		for {
			select {
			case r := <-p._work:
				p.Working(p, r.states, r.catcher)
				p._state.Store(Stopped)
				p._event.Set()
			case <-p._abort:
				p._state.Store(Aborted)
				p._event.Reset()
				return
			}
			if p._dispose != nil {
				p._dispose(p)
			} else {
				return
			}
		}
	}(t)
}

func (t *thread) Working(p *thread, states []any, catcher func(error)) {
	defer func(o Thread, c func(error)) {
		if err := recover(); err != nil { /* 判断是否捕捉到异常 */
			o.Abort()     /* 线程终止*/
			if c != nil { /* 判断任务实例中是否配置了异常捕捉委托 */
				c(fmt.Errorf(_log, o.Id(), err)) /* 使用异常捕捉委托处理异常信息 */
			} else {
				logf(o.Id(), err)
			}
		}
	}(p, catcher)
	p._task(states...)
}

func (t *thread) Abort() {
	select {
	case t._abort <- struct{}{}:
	default:
	}
}

func (t *thread) Join(timeout int) {
	t._state.Store(WaitSleepJoin)
	t._event.WaitOne(timeout)
	t._state.Store(Stopped)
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(...any) { task() },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: task,
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T1), a[1].(T2)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_id:   guid.NewGuid().ToMicrosoftString(),
		_task: func(a ...any) { task(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7)) },
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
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
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event: &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort: make(chan struct{}),
	}
	t._state.Store(Created)
	return t
}
