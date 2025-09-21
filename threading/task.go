// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package threading

//***************************************************************************
//* Asynchronous task encapsulation without return value.
//*
//* Create by 18lii 2022-5-18
//*
//* 1. Asynchronous task encapsulated by pseudo-thread without return value.
//* 2. Asynchronous task encapsulation by pseudo-thread with return value.
//* 2. Has status.
//* 3. Cancelable.
//*
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"sync/atomic"
)

import (
	"github.com/go-netcore/core/guid"
)

// Task is asynchronous task interface.
type Task interface {
	IAsyncResult
	// Id is task identifier，unsigned 64 bit integer hash code generated
	// by factors such as task start time.
	Id() uint64
	// IsCanceled is read-only property, indicates whether the task has
	// canceled.
	IsCanceled() bool
	// Start task with any parameters.
	//
	// The parameter 'cancellationToken' can be nil.
	Start(cancellationToken *CancellationToken, states ...any)
	// ContinueWith will continue to execute the 'continued' delegation after
	// the current task is completed, 'continued' is a task delegation with
	// 1 input and no return;
	// 'states' is the arguments of the 'continued' delegate.
	ContinueWith(continued func(states ...any), states ...any) Task
	// Wait for task completion in a synchronized manner, the current thread
	// will be blocked until the task is completed.
	//
	// if not set Catch, during panic, the current thread crash.
	Wait() Task
	// Catch exception in task runtime, 'catcher' is exception handling delegation.
	// during panic, asynchronous processing using 'catcher' delegate.
	Catch(catcher func(error)) Task
	lifetime() *CancellationToken
}

type context struct {
	catch func(error)
}

type task struct {
	_id        uint64
	_thread    *thread
	_context   *context
	_handle    *event
	_started   atomic.Bool
	_continued chan bool
	_completed atomic.Bool
	_canceled  atomic.Bool
	_token     *CancellationToken
}

func (T *task) Ctor(thread *thread, ctx *context) {
	T._id = guid.NewSnowFlake(1, 1).ToUint64()
	T._handle = &event{_mode: Manual, _signal: make(chan bool, 1)}
	T._thread = thread
	T._context = ctx
	T._continued = make(chan bool, 1)
	T._started.Store(false)
	T._completed.Store(false)
	T._canceled.Store(false)
}

func (T *task) Ctor_() {
	T._context = &context{}
	T._handle = &event{_mode: Manual, _signal: make(chan bool, 1)}
	T._handle.Set()
	T._continued = make(chan bool, 1)
	T._continued <- true
	T._completed.Store(true)
	T._canceled.Store(false)
}

func (T *task) Id() uint64 {
	return T._id
}

func (T *task) AsyncWaitHandle() WaitHandle {
	return T._handle
}

func (T *task) IsCompleted() bool {
	return T._completed.Load()
}

func (T *task) IsCanceled() bool {
	return T._canceled.Load()
}

func (T *task) Start(cancellationToken *CancellationToken, states ...any) {
	if T._started.Swap(true) {
		return
	}
	run(T, cancellationToken, states...)
}

func (T *task) ContinueWith(continued func(...any), states ...any) Task {
	t := &task{}
	t.Ctor(global.get(func(states ...any) { continued(states...) }), &context{})
	go func(nt *task, ot *task, s []any, token *CancellationToken) {
		select {
		case c := <-ot._continued:
			if c {
				nt.Start(token, s...) /* 前一个任务完成后，运行延续的任务 */
			} else {
				nt.cancel()
			}
		case <-token._event._signal:
			nt.cancel()
		}
	}(t, T, states, CreateLinkedTokenSource(T._token)._token)
	return t
}

func (T *task) Wait() Task {
	if T._completed.Load() || T._canceled.Load() {
		return T
	}
	T._handle.WaitOne(-1)
	return T
}

func (T *task) Catch(catch func(error)) Task {
	T._context.catch = catch
	return T
}

func (T *task) lifetime() *CancellationToken {
	return T._token
}
func (T *task) cancel() {
	T._canceled.Store(true) /* 前一个任务执行失败，更新任务取消标识 */
	T._continued <- false   /* 前一个任务执行失败，更新任务连续标识 */
	T._handle.Reset()       /* 复位任务等待信号 */
	T._thread.Abort()       /* 线程取消 */
}

func run(t *task, ct *CancellationToken, states ...any) {
	if ct == nil {
		source := &CancellationTokenSource{}
		source.Ctor()
		t._token = source.Token()
	} else {
		t._token = ct
	}
	go func(p *task, s []any, cancel *CancellationToken) {
		p._thread.StartParameterized(p._context.catch, s...)
		select {
		case ok := <-p._thread._event._signal:
			if ok {
				p._completed.Store(true)
				p._continued <- true
				p._handle.Set()
			} else {
				p.cancel()
			}
		case <-cancel._event._signal:
			p.cancel()
		}
	}(t, states, t._token)
}

// RunTask create and immediately run asynchronous task instance
// with any parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTask(action func(states ...any), cancellationToken *CancellationToken, states ...any) Task {
	t := &task{}
	t.Ctor(global.get(action), &context{})
	t.Start(cancellationToken, states...)
	return t
}

// RunTaskA1 create and immediately run asynchronous task instance
// with 1 parameter and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA1[T any](action func(T), cancellationToken *CancellationToken, p T) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T)) }), &context{})
	t.Start(cancellationToken, p)
	return t
}

// RunTaskA2 create and immediately run asynchronous task instance
// with 2 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA2[T1, T2 any](action func(T1, T2), cancellationToken *CancellationToken, p1 T1, p2 T2) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2)) }), &context{})
	t.Start(cancellationToken, p1, p2)
	return t
}

// RunTaskA3 create and immediately run asynchronous task instance
// with 3 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA3[T1, T2, T3 any](action func(T1, T2, T3), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3)) }), &context{})
	t.Start(cancellationToken, p1, p2, p3)
	return t
}

// RunTaskA4 create and immediately run asynchronous task instance
// with 4 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA4[T1, T2, T3, T4 any](action func(T1, T2, T3, T4), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4)) }), &context{})
	t.Start(cancellationToken, p1, p2, p3, p4)
	return t
}

// RunTaskA5 create and immediately run asynchronous task instance
// with 5 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA5[T1, T2, T3, T4, T5 any](action func(T1, T2, T3, T4, T5), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5)) }), &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5)
	return t
}

// RunTaskA6 create and immediately run asynchronous task instance
// with 6 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA6[T1, T2, T3, T4, T5, T6 any](action func(T1, T2, T3, T4, T5, T6), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6)) }), &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6)
	return t
}

// RunTaskA7 create and immediately run asynchronous task instance
// with 7 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA7[T1, T2, T3, T4, T5, T6, T7 any](action func(T1, T2, T3, T4, T5, T6, T7), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7)) }), &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7)
	return t
}

// RunTaskA8 create and immediately run asynchronous task instance
// with 8 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA8[T1, T2, T3, T4, T5, T6, T7, T8 any](action func(T1, T2, T3, T4, T5, T6, T7, T8), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7, p8 T8) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}), &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7, p8)
	return t
}

// RunTaskA9 create and immediately run asynchronous task instance
// with 9 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](action func(T1, T2, T3, T4, T5, T6, T7, T8, T9), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7, p8 T8, p9 T9) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8), a[8].(T9))
	}), &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7, p8, p9)
	return t
}

// NewTask create an asynchronous task instance with any parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTask(action func(states ...any)) Task {
	t := &task{}
	t.Ctor(global.get(action), &context{})
	return t
}

// NewTaskA1 create an asynchronous task instance with 1 parameter and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA1[T any](action func(p T)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T)) }), &context{})
	return t
}

// NewTaskA2 create an asynchronous task instance with 2 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA2[T1, T2 any](action func(T1, T2)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2)) }), &context{})
	return t
}

// NewTaskA3 create an asynchronous task instance with 3 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA3[T1, T2, T3 any](action func(T1, T2, T3)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3)) }), &context{})
	return t
}

// NewTaskA4 create an asynchronous task instance with 4 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA4[T1, T2, T3, T4 any](action func(T1, T2, T3, T4)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4)) }), &context{})
	return t
}

// NewTaskA5 create an asynchronous task instance with 5 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA5[T1, T2, T3, T4, T5 any](action func(T1, T2, T3, T4, T5)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5)) }), &context{})
	return t
}

// NewTaskA6 create an asynchronous task instance with 6 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA6[T1, T2, T3, T4, T5, T6 any](action func(T1, T2, T3, T4, T5, T6)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6)) }), &context{})
	return t
}

// NewTaskA7 create an asynchronous task instance with 7 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA7[T1, T2, T3, T4, T5, T6, T7 any](action func(T1, T2, T3, T4, T5, T6, T7)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7)) }), &context{})
	return t
}

// NewTaskA8 create an asynchronous task instance with 8 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA8[T1, T2, T3, T4, T5, T6, T7, T8 any](action func(T1, T2, T3, T4, T5, T6, T7, T8)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}), &context{})
	return t
}

// NewTaskA9 create an asynchronous task instance with 9 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](action func(T1, T2, T3, T4, T5, T6, T7, T8, T9)) Task {
	t := &task{}
	t.Ctor(global.get(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8), a[8].(T9))
	}), &context{})
	return t
}

// WaitAnyTask waiting for any task, that is, continuously blocking until any task
// in the task set is completed or cancelled; Method returns the execution
// successful/fail of the first completed asynchronous task.
func WaitAnyTask(tasks ...Task) bool {
	ws := make([]WaitHandle, len(tasks))
	for _, t := range tasks {
		if t == nil {
			panic("element cannot be nil!")
		}
		ws = append(ws, t.AsyncWaitHandle())
	}
	return WaitAny(ws, -1)
}

// WaitAllTask waiting for all tasks, keep blocking until all tasks in the
// task set are completed or cancelled.
func WaitAllTask(tasks ...Task) {
	ws := make([]WaitHandle, len(tasks))
	for _, t := range tasks { /* 遍历等待句柄集合 */
		if t == nil {
			panic("element cannot be nil!") /* 当等待句柄集合中有元素为空时，抛出异常 */
		}
		ws = append(ws, t.AsyncWaitHandle())
	}
	WaitAll(ws, -1)
}

// WhenAnyTask is WaitAnyTask asynchronous version.
func WhenAnyTask(tasks ...Task) TaskAny[Task] {
	return RunTaskAny(func(...any) Task {
		ct := make(chan int, len(tasks))
		for index, t := range tasks {
			go func(i int, m Task, c chan int) {
				m.Wait()
				c <- i
			}(index, t, ct)
		}
		return tasks[<-ct]
	}, nil)
}

// WhenAllTask is WaitAllTask asynchronous version.
func WhenAllTask(tasks ...Task) Task {
	return RunTask(func(...any) {
		for _, t := range tasks {
			t.Wait()
		}
	}, nil)
}

// CompletedTask get a Task instance that is in a completed state.
func CompletedTask() Task {
	t := &task{}
	t.Ctor_()
	return t
}

//----------------------------------------------task with result--------------------------------------------------------

// TaskAny is asynchronous task with return value interface.
type TaskAny[TResult any] interface {
	IAsyncResult
	// Id is task identifier，unsigned 64 bit integer hash code generated
	// by factors such as task start time.
	Id() uint64
	// IsCanceled is read-only property, indicates whether the task has
	// canceled.
	IsCanceled() bool
	// Start task with any parameters.
	//
	// The parameter 'cancellationToken' can be nil.
	Start(cancellationToken *CancellationToken, states ...any)
	// ContinueWith will continue to execute the 'continued' delegation after
	// the current task is completed, 'continued' is a task delegation with
	// 1 input and no return;
	// 'states' is the actual parameter of the 'continued' delegate.
	ContinueWith(continued func(states ...any), states ...any) Task
	// ContinueWithA2 will continue to execute the 'continued' delegation after
	// the current task is completed, 'continued' is a task delegation with 2
	// input and no return; 'result' is the execution result of the previous task.
	// 'states' is the actual parameter of the 'continued' delegate.
	ContinueWithA2(continued func(result TResult, states ...any), states ...any) Task
	// ContinueWithF21 will continue to execute the 'continued' delegation after
	// the current task is completed, 'continued' is a task delegation with 2
	// input and 1 return; The parameter 'result' is the execution result of the
	// previous task; The parameter 'states' is the actual parameter of the
	// 'continued' delegate.
	ContinueWithF21(continued func(result TResult, states ...any) TResult, states ...any) TaskAny[TResult]
	// ContinueWithAny will continue to execute the 'continued' delegation after
	// the current task is completed, 'continued' is a task delegation with 2
	// input and 1 return; The parameter 'result' is the execution result of the
	// previous task; The parameter 'states' is the actual parameter of the
	// 'continued' delegate.
	ContinueWithAny(continued func(result TResult, states ...any) any, states ...any) TaskAny[any]
	// Result wait for the task to compete and return the result, the method will
	// be executed synchronously, the current thread will be blocked until the
	// task is completed.
	//
	// when 'panic', thread crash.
	Result() TResult
	// Wait for task completion in a synchronized manner, the current thread
	// will be blocked until the task is completed.
	//
	// if not set Catch, during panic, the current thread crash.
	Wait() Task
	// Catch exception in task runtime, 'catcher' is exception handling delegation.
	// during panic, asynchronous processing using 'catcher' delegate.
	Catch(catcher func(error)) Task
	lifetime() *CancellationToken
}

type contextResult[TResult any] struct {
	context
	defaultValue TResult
}

type taskAny[TResult any] struct {
	_id        uint64
	_thread    *thread
	_context   *contextResult[TResult]
	_wait      *event
	_rch       chan TResult
	_result    TResult
	_started   atomic.Bool
	_continued chan bool
	_completed atomic.Bool
	_canceled  atomic.Bool
	_token     *CancellationToken
}

func (T *taskAny[TResult]) Ctor(thread *thread, ctx *contextResult[TResult]) {
	T._id = guid.NewSnowFlake(1, 1).ToUint64()
	T._wait = &event{_mode: Manual, _signal: make(chan bool, 1)}
	T._rch = make(chan TResult, 1)
	T._continued = make(chan bool, 1)
	T._context = ctx
	T._thread = thread
	T._completed.Store(false)
	T._canceled.Store(false)
}
func (T *taskAny[TResult]) Ctor4Complete() {
	T._completed.Store(true)
	T._wait = &event{_mode: Manual, _signal: make(chan bool, 1)}
	T._rch = make(chan TResult, 1)
	T._rch <- T._result
	T._continued = make(chan bool, 1)
	T._continued <- true
	T._context = &contextResult[TResult]{}
	T._completed.Store(true)
	T._canceled.Store(false)
}
func (T *taskAny[TResult]) Id() uint64 {
	return T._id
}

func (T *taskAny[TResult]) AsyncWaitHandle() WaitHandle {
	return T._wait
}

func (T *taskAny[TResult]) IsCanceled() bool {
	return T._canceled.Load()
}

func (T *taskAny[TResult]) IsCompleted() bool {
	return T._completed.Load()
}

func (T *taskAny[TResult]) lifetime() *CancellationToken {
	return T._token
}

func (T *taskAny[TResult]) cancel() {
	T._canceled.Store(true) /* 前一个任务执行失败，更新任务取消标识 */
	T._continued <- false
	T._wait.Reset()
	T._thread.Abort()
}

func (T *taskAny[TResult]) Start(cancellationToken *CancellationToken, states ...any) {
	if T._started.Swap(true) {
		return
	}
	runAny(T, cancellationToken, states...)
}

// ContinueWith 任务延续方法，实现接口Task
func (T *taskAny[TResult]) ContinueWith(continued func(...any), states ...any) Task {
	t := &taskAny[TResult]{} /* 创建任务实例 */
	t.Ctor(global.get(func(a ...any) {
		continued(a...)
		t._rch <- T._result
	}), T._context)
	go func(nt *taskAny[TResult], ot *taskAny[TResult], s []any, token *CancellationToken) {
		select {
		case c := <-ot._continued: /* 等待前一个任务完成标识 */
			if c {
				runAny(nt, token, s...) /* 前一个任务完成后，运行延续的任务 */
			} else {
				nt.cancel()
			}
		case <-token._event._signal:
			nt.cancel()
		}
	}(t, T, states, CreateLinkedTokenSource(t._token)._token)
	return t
}
func (T *taskAny[TResult]) ContinueWithA2(continued func(TResult, ...any), states ...any) Task {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		continued(T._result, a...)
		t._rch <- T._result
	}), T._context)
	go func(nt *taskAny[TResult], ot *taskAny[TResult], s []any, token *CancellationToken) {
		select {
		case c := <-ot._continued:
			if c {
				runAny(nt, token, s...)
			} else {
				nt.cancel()
			}
			break
		case <-token._event._signal:
			nt.cancel()
		}
	}(t, T, states, CreateLinkedTokenSource(t._token)._token)
	return t
}

func (T *taskAny[TResult]) ContinueWithF21(continued func(TResult, ...any) TResult, states ...any) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		t._rch <- continued(T._result, a...)
	}), T._context)
	go func(nt *taskAny[TResult], ot *taskAny[TResult], s []any, token *CancellationToken) {
		select {
		case c := <-ot._continued:
			if c {
				runAny(nt, token, s...)
			} else {
				nt.cancel()
			}
		case <-token._event._signal:
			nt.cancel()
		}
	}(t, T, states, CreateLinkedTokenSource(t._token)._token)
	return t
}

func (T *taskAny[TResult]) ContinueWithAny(continued func(TResult, ...any) any, states ...any) TaskAny[any] {
	t := &taskAny[any]{}
	t.Ctor(global.get(func(a ...any) {
		t._rch <- continued(T._result, a...)
	}), &contextResult[any]{T._context.context, nil})
	go func(nt *taskAny[any], ot *taskAny[TResult], s []any, token *CancellationToken) {
		select {
		case c := <-ot._continued:
			if c {
				runAny(nt, token, s...)
			} else {
				nt.cancel()
			}
		case <-token._event._signal:
			nt.cancel()
		}
	}(t, T, states, CreateLinkedTokenSource(t._token)._token)
	return t
}

func (T *taskAny[TResult]) Result() TResult {
	return T.wait()._result
}

func (T *taskAny[TResult]) Wait() Task {
	return T.wait()
}
func (T *taskAny[TResult]) wait() *taskAny[TResult] {
	if T._completed.Load() || T._canceled.Load() {
		return T
	}
	T._wait.WaitOne(-1)
	return T
}

func (T *taskAny[TResult]) Catch(catch func(error)) Task {
	T._context.catch = catch
	var d TResult
	T._context.defaultValue = d
	return T
}

func runAny[TResult any](t *taskAny[TResult], cancellationToken *CancellationToken, states ...any) {
	if cancellationToken == nil {
		source := &CancellationTokenSource{}
		source.Ctor()
		t._token = source.Token()
	} else {
		t._token = cancellationToken
	}
	go func(p *taskAny[TResult], s []any, cancel *CancellationToken) {
		s = append(s, p)
		p._thread.StartParameterized(t._context.catch, s...)
		select {
		case ok := <-p._thread._event._signal:
			if ok {
				p._result = <-p._rch
				p._completed.Store(true)
				p._continued <- true
				p._wait.Set()
			} else {
				p.cancel()
			}
		case <-cancel._event._signal:
			p.cancel()
		}
	}(t, states, t._token)
}

// RunTaskAny create and immediately run asynchronous task instance with
// any parameters and return value of TResult.
func RunTaskAny[TResult any](fn func(...any) TResult, cancellationToken *CancellationToken, states ...any) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		a[len(a)-1].(*taskAny[TResult])._rch <- fn(a...)
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, states...)
	return t
}

// RunTaskF11 create and immediately run asynchronous task instance with
// 1 parameter and return value of TResult.
func RunTaskF11[TResult any, T1 any](fn core.F11[T1, TResult], cancellationToken *CancellationToken, p T1) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p)
	return t
}

// RunTaskF21 create and immediately run asynchronous task instance with
// 2 parameters and return value of TResult.
func RunTaskF21[TResult any, T1, T2 any](fn core.F21[T1, T2, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[2].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2)
	return t
}

// RunTaskF31 create and immediately run asynchronous task instance with
// 3 parameters and return value of TResult.
func RunTaskF31[TResult any, T1, T2, T3 any](fn core.F31[T1, T2, T3, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[3].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3)
	return t
}

// RunTaskF41 create and immediately run asynchronous task instance with
// 4 parameters and return value of TResult.
func RunTaskF41[TResult any, T1, T2, T3, T4 any](fn core.F41[T1, T2, T3, T4, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4)
	return t
}

// RunTaskF51 create and immediately run asynchronous task instance with
// 5 parameters and return value of TResult.
func RunTaskF51[TResult any, T1, T2, T3, T4, T5 any](fn core.F51[T1, T2, T3, T4, T5, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5)
	return t
}

// RunTaskF61 create and immediately run asynchronous task instance with
// 6 parameters and return value of TResult.
func RunTaskF61[TResult any, T1, T2, T3, T4, T5, T6 any](fn core.F61[T1, T2, T3, T4, T5, T6, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6)
	return t
}

// RunTaskF71 create and immediately run asynchronous task instance with
// 7 parameters and return value of TResult.
func RunTaskF71[TResult any, T1, T2, T3, T4, T5, T6, T7 any](fn core.F71[T1, T2, T3, T4, T5, T6, T7, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7)
	return t
}

// RunTaskF81 create and immediately run asynchronous task instance with
// 8 parameters and return value of TResult.
func RunTaskF81[TResult any, T1, T2, T3, T4, T5, T6, T7, T8 any](fn func(T1, T2, T3, T4, T5, T6, T7, T8) TResult, cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7, p8 T8) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}), &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7, p8)
	return t
}

// NewTaskAny create an asynchronous task instance with
// any parameters and return value of TResult.
func NewTaskAny[TResult any](fn func(states ...any) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a)
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF11 create an asynchronous task instance with
// 1 parameter and return value of TResult.
func NewTaskF11[TResult any, T any](fn func(T) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF21 create an asynchronous task instance with
// 2 parameters and return value of TResult.
func NewTaskF21[TResult any, T1, T2 any](fn func(T1, T2) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF31 create an asynchronous task instance with
// 3 parameters and return value of TResult.
func NewTaskF31[TResult any, T1, T2, T3 any](fn func(T1, T2, T3) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF41 create an asynchronous task instance with
// 4 parameters and return value of TResult.
func NewTaskF41[TResult any, T1, T2, T3, T4 any](fn func(T1, T2, T3, T4) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF51 create an asynchronous task instance with
// 5 parameters and return value of TResult.
func NewTaskF51[TResult any, T1, T2, T3, T4, T5 any](fn func(T1, T2, T3, T4, T5) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF61 create an asynchronous task instance with
// 6 parameters and return value of TResult.
func NewTaskF61[TResult any, T1, T2, T3, T4, T5, T6 any](fn func(T1, T2, T3, T4, T5, T6) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF71 create an asynchronous task instance with
// any parameters and return value of TResult.
func NewTaskF71[TResult any, T1, T2, T3, T4, T5, T6, T7 any](fn func(T1, T2, T3, T4, T5, T6, T7) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7))
	}), &contextResult[TResult]{})
	return t
}

// NewTaskF81 create an asynchronous task instance with
// 8 parameters and return value of TResult.
func NewTaskF81[TResult any, T1, T2, T3, T4, T5, T6, T7, T8 any](fn func(T1, T2, T3, T4, T5, T6, T7, T8) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(global.get(func(a ...any) {
		(a[8].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}), &contextResult[TResult]{})
	return t
}

// ContinueWith resolving the Issue of Generic Interface TaskAny[TResult]
// unable to change the return result type.
func ContinueWith[TIn any, TOut any](src TaskAny[TIn], continued func(result TIn, states ...any) TOut, states ...any) TaskAny[TOut] {
	return RunTaskAny(func(s ...any) TOut {
		return continued(src.Result(), s...)
	}, CreateLinkedTokenSource(src.lifetime()).Token(), states...)
}

// FromResult get a TaskAny[TResult] instance that is in a completed state.
func FromResult[TResult any](r TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{_result: r}
	t.Ctor4Complete()
	return t
}

// WhenAnyResult asynchronous listening complete or cancel any task in the task set.
//
// Example for synchronize and wait for any task to complete and obtain the results:
//
// result := WhenAnyResult[T](t1, t2, t3).Result().ContinueWith(func (TaskAny[T], any) T {
//
//	//Add asynchronous processing procedures after completing all tasks
//
// }).Result().Result()
//
// Example for asynchronous and wait for any task to complete and obtain the results:
//
// WhenAnyResult[T](t1, t2, t3).ContinueWith(func(TaskAny[T], any) TaskAny[T] {
//
//	//Add asynchronous processing procedures after completing all tasks
//
// })
func WhenAnyResult[TResult any](tasks ...TaskAny[TResult]) TaskAny[TaskAny[TResult]] {
	return RunTaskAny(func(...any) TaskAny[TResult] {
		ct := make(chan int, 1)
		for index, t := range tasks {
			go func(i int, m TaskAny[TResult]) {
				m.AsyncWaitHandle().WaitOne(-1)
				ct <- i
			}(index, t)
		}
		return tasks[<-ct]
	}, nil)
}

// WhenAllResult asynchronous listening complete or cancel all tasks in the task set.
//
// Example for synchronize and wait for any task to complete and obtain the results:
//
// result := WhenAllResult[T](t1, t2, t3).Result()
//
// Example for asynchronous and wait for any task to complete and obtain the results:
//
// WhenAllResult[T](t1, t2, t3).ContinueWithA2(func(result [] T, states ...any) TaskAny[T] {
//
//	//Add asynchronous processing procedures after completing all tasks and return results.
//
// })
func WhenAllResult[TResult any](tasks ...TaskAny[TResult]) TaskAny[[]TResult] {
	return RunTaskAny(func(...any) []TResult {
		ct := make([]TResult, len(tasks))
		for i, t := range tasks {
			ct[i] = t.Result()
		}
		return ct
	}, nil)
}
