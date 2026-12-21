// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/guid"
)

// TaskState describes the lifecycle state of a Task or TaskAny.
type TaskState int32

const (
	// TaskCreated means the task has been created but not started.
	TaskCreated TaskState = iota
	// TaskRunning means the task delegate has been dispatched.
	TaskRunning
	// TaskSucceeded means the task delegate exited without error.
	TaskSucceeded
	// TaskCanceled means cancellation was requested and the delegate exited
	// without a business error.
	TaskCanceled
	// TaskFaulted means the delegate returned an error or panicked.
	TaskFaulted
)

const taskStateFinishing TaskState = -1

func normalizeTaskState(state TaskState) TaskState {
	if state == taskStateFinishing {
		return TaskRunning
	}
	return state
}

func isTerminalTaskState(state TaskState) bool {
	return state == TaskSucceeded || state == TaskCanceled || state == TaskFaulted
}

// String returns the lowercase textual representation of the task state, or
// "unknown" for unrecognized values.
func (s TaskState) String() string {
	switch s {
	case TaskCreated:
		return "created"
	case TaskRunning, taskStateFinishing:
		return "running"
	case TaskSucceeded:
		return "succeeded"
	case TaskCanceled:
		return "canceled"
	case TaskFaulted:
		return "faulted"
	default:
		return "unknown"
	}
}

// TaskStateProvider is implemented by tasks that expose their lifecycle state.
// It is optional so custom Task implementations remain source compatible.
type TaskStateProvider interface {
	// TaskState returns the current lifecycle state of the task.
	TaskState() TaskState
}

// TaskStateOf returns the lifecycle state of a Task, TaskAny, or compatible
// custom task. Tasks that do not expose TaskState are mapped through the legacy
// IsCompleted/IsCanceled methods.
func TaskStateOf(value any) TaskState {
	if value == nil {
		return TaskCreated
	}
	if provider, ok := value.(TaskStateProvider); ok {
		return provider.TaskState()
	}
	if result, ok := value.(IAsyncResult); ok {
		if canceled, ok := value.(interface{ IsCanceled() bool }); ok && canceled.IsCanceled() {
			return TaskCanceled
		}
		if result.IsCompleted() {
			return TaskSucceeded
		}
		return TaskRunning
	}
	return TaskCreated
}

// TaskErrorOf returns the terminal error retained by a Task or TaskAny.
func TaskErrorOf(value any) error {
	if failed, ok := value.(interface{ Error() error }); ok {
		return failed.Error()
	}
	return nil
}

// Task is asynchronous task interface.
type Task interface {
	IAsyncResult
	// Id is task identifier, unsigned 64 bit integer hash code generated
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
	// Final registration is a final commission that is executed after task
	// completion, failure, or cancellation. The return task will wait for the
	// status, and errors of completion of the closing delegation, inheriting
	// the success, cancellationthe original task; When a panic occurs in the
	// final commission, it is converted to a task error without the original
	// task error.
	Finally(continued func(states ...any), states ...any) Task
	lifetime() *CancellationToken
}

// TaskWithError is implemented by tasks that retain the error that ended their
// execution. Callers can use it without changing the base Task contract.
type TaskWithError interface {
	Task
	// Error returns the error that caused the task to fail, or nil when no
	// failure was recorded.
	Error() error
}

var errTaskCanceled = errors.New("task was canceled")

type context struct {
	_catchMu sync.RWMutex
	catch    func(error)
}

func (c *context) setCatch(catcher func(error)) {
	c._catchMu.Lock()
	c.catch = catcher
	c._catchMu.Unlock()
}

func (c *context) getCatch() func(error) {
	c._catchMu.RLock()
	defer c._catchMu.RUnlock()
	return c.catch
}

func (c *context) clone() context {
	return context{catch: c.getCatch()}
}

type completionHooks struct {
	_mu     sync.Mutex
	_hooks  []func()
	_closed bool
}

func (c *completionHooks) add(hook func()) {
	if hook == nil {
		return
	}
	c._mu.Lock()
	if c._closed {
		c._mu.Unlock()
		invokeCompletionHook(hook)
		return
	}
	c._hooks = append(c._hooks, hook)
	c._mu.Unlock()
}

func (c *completionHooks) close() {
	c._mu.Lock()
	c._closed = true
	c._hooks = nil
	c._mu.Unlock()
}

func (c *completionHooks) notify() {
	c._mu.Lock()
	c._closed = true
	hooks := c._hooks
	c._hooks = nil
	c._mu.Unlock()
	for _, hook := range hooks {
		invokeCompletionHook(hook)
	}
}

func invokeCompletionHook(hook func()) {
	defer func() {
		if recovered := recover(); recovered != nil {
			logf("completion", fmt.Errorf("panic in completion hook: %v", recovered))
		}
	}()
	hook()
}

type completionHookProvider interface {
	addCompletionHook(func())
}

func addTaskCompletionHook(task Task, hook func()) {
	if provider, ok := task.(completionHookProvider); ok {
		provider.addCompletionHook(hook)
		return
	}
	go func() {
		task.Wait()
		invokeCompletionHook(hook)
	}()
}

// WhenCompleted registers a callback that runs exactly once after the task
// reaches a terminal state. For package tasks the callback runs on the
// completing goroutine without creating another Task or worker-pool job.
func WhenCompleted(task Task, callback func()) {
	if task == nil || callback == nil {
		return
	}
	addTaskCompletionHook(task, callback)
}

func addTaskAnyCompletionHook[TResult any](task TaskAny[TResult], hook func()) {
	if provider, ok := task.(completionHookProvider); ok {
		provider.addCompletionHook(hook)
		return
	}
	go func() {
		task.Wait()
		invokeCompletionHook(hook)
	}()
}

type task struct {
	_id         uint64
	_action     atomic.Value
	_context    *context
	_handle     *event
	_state      atomic.Int32
	_token      atomic.Pointer[CancellationToken]
	_errMu      sync.Mutex
	_err        error
	_completion completionHooks
}

func (T *task) Ctor(action func(...any), ctx *context) {
	T._id = guid.NewSnowFlake(1, 1).ToUint64()
	T._handle = &event{_mode: Manual}
	T.setAction(action)
	T._context = ctx
	T._state.Store(int32(TaskCreated))
	T._token.Store(nil)
	T.setError(nil)
}

func (T *task) Ctor_() {
	T._context = &context{}
	T._handle = &event{_mode: Manual}
	T._handle.Set()
	T._state.Store(int32(TaskSucceeded))
	T._token.Store(nil)
	T.setError(nil)
	T._completion.close()
}

func (T *task) setAction(action func(...any)) {
	T._action.Store((func(...any))(action))
}

func (T *task) loadAction() func(...any) {
	value := T._action.Load()
	if value == nil {
		return nil
	}
	return value.(func(...any))
}

func (T *task) token() *CancellationToken {
	return T._token.Load()
}

func (T *task) setTokenOnce(token *CancellationToken) {
	if token != nil {
		T._token.CompareAndSwap(nil, token)
	}
}

func (T *task) isRunning() bool {
	return T._state.Load() == int32(TaskRunning)
}

// claimFinish 通过 CAS 抢占唯一终态迁移权。
func (T *task) claimFinish() bool {
	return T._state.CompareAndSwap(int32(TaskCreated), int32(taskStateFinishing)) ||
		T._state.CompareAndSwap(int32(TaskRunning), int32(taskStateFinishing))
}

func (T *task) Id() uint64 {
	return T._id
}

func (T *task) AsyncWaitHandle() WaitHandle {
	return T._handle
}

func (T *task) IsCompleted() bool {
	return TaskState(T._state.Load()) == TaskSucceeded
}

func (T *task) IsCanceled() bool {
	state := TaskState(T._state.Load())
	return state == TaskCanceled || state == TaskFaulted
}

// TaskState returns the current lifecycle state of the task.
func (T *task) TaskState() TaskState {
	return normalizeTaskState(TaskState(T._state.Load()))
}

// Error returns the error that ended the task, or nil when the task completed
// successfully.
func (T *task) Error() error {
	T._errMu.Lock()
	defer T._errMu.Unlock()
	return T._err
}

func (T *task) setError(err error) {
	T._errMu.Lock()
	T._err = err
	T._errMu.Unlock()
}

func (T *task) Start(cancellationToken *CancellationToken, states ...any) {
	if !T._state.CompareAndSwap(int32(TaskCreated), int32(TaskRunning)) {
		return
	}
	run(T, cancellationToken, states...)
}

func (T *task) ContinueWith(continued func(...any), states ...any) Task {
	t := &task{}
	t.Ctor(func(states ...any) { continued(states...) }, &context{})
	source := CreateLinkedTokenSource(T.token())
	t.setTokenOnce(source.Token())
	addTaskCompletionHook(T, func() {
		defer source.Dispose()
		if T.IsCanceled() {
			t.cancelInline()
			return
		}
		t.Start(nil, states...) /* 前一个任务完成后，运行延续的任务 */
	})
	return t
}

// Finally Register a closing commission that is executed after
// task completion, failure, or cancellation.
func (T *task) Finally(continued func(states ...any), states ...any) Task {
	return newFinallyTask(T, continued, states...)
}

// newFinallyTask 创建一个收尾任务。
//
// 源任务终态时通过完成钩子直接调度收尾任务，不再为每个 Finally 创建等待
// goroutine；收尾委托仍在全局伪线程池中执行。
func newFinallyTask(source Task, continued func(states ...any), states ...any) Task {
	if source == nil {
		panic("finally source task cannot be nil")
	}
	if continued == nil {
		panic("finally delegate cannot be nil")
	}
	t := &task{}
	t.Ctor(nil, &context{})
	t._state.Store(int32(TaskRunning))
	sourceToken := &CancellationTokenSource{}
	sourceToken.Ctor()
	t.setTokenOnce(sourceToken.Token())
	addTaskCompletionHook(source, func() {
		t.runFinally(source, continued, states...)
	})
	return t
}

func (T *task) runFinally(source Task, continued func(states ...any), states ...any) {
	callback := NewTask(func(...any) {
		continued(states...)
	})
	callback.Catch(func(err error) {
		invokeCatcher(fmt.Sprintf("%d", T.Id()), T._context.getCatch(), err)
	})
	callback.Start(nil)
	addTaskCompletionHook(callback, func() {
		T.finishFinally(source, TaskErrorOf(callback))
	})
}

func (T *task) finishFinally(source Task, callbackErr error) {
	if source.IsCanceled() {
		sourceErr := taskError(source)
		if sourceErr != nil {
			T.failInline(sourceErr)
			return
		}
		if callbackErr != nil {
			T.failInline(callbackErr)
			return
		}
		T.cancelInline()
		return
	}
	if callbackErr != nil {
		T.failInline(callbackErr)
		return
	}
	T.completeInline()
}

func taskError(task Task) error {
	return TaskErrorOf(task)
}

func completedTaskError(task Task) error {
	err := taskError(task)
	if err != nil {
		return err
	}
	if task.IsCanceled() {
		return errTaskCanceled
	}
	return nil
}

func (T *task) completeInline() {
	if !T.claimFinish() {
		return
	}
	T.setAction(nil)
	T._state.Store(int32(TaskSucceeded))
	T._handle.Set()
	T._completion.notify()
}

func (T *task) failInline(err error) {
	if err == nil {
		err = errors.New("task failed")
	}
	if !T.claimFinish() {
		return
	}
	T.setAction(nil)
	T.setError(err)
	T._state.Store(int32(TaskFaulted))
	T._handle.fail()
	T._completion.notify()
}

func (T *task) cancelInline() {
	if !T.claimFinish() {
		return
	}
	T.setAction(nil)
	T._state.Store(int32(TaskCanceled))
	T._handle.fail()
	T._completion.notify()
}

func (T *task) Wait() Task {
	if isTerminalTaskState(TaskState(T._state.Load())) {
		return T
	}
	<-T._handle.WaitOne(-1)
	return T
}

func (T *task) Catch(catch func(error)) Task {
	T._context.setCatch(catch)
	return T
}

func (T *task) addCompletionHook(hook func()) {
	T._completion.add(hook)
}

func (T *task) lifetime() *CancellationToken {
	return T.token()
}

func run(t *task, ct *CancellationToken, states ...any) {
	t.setTokenOnce(ct)
	cancel := t.token()
	if cancel != nil && cancel.IsCancel() {
		t.cancelInline()
		return
	}
	if !t.isRunning() {
		return
	}

	executor := global.get()
	if executor == nil {
		t.failInline(errors.New("task executor is nil"))
		return
	}

	if !t.isRunning() {
		global.abandon(executor)
		return
	}

	if cancel != nil && cancel.IsCancel() {
		global.abandon(executor)
		t.cancelInline()
		return
	}

	if !executor.startWorkWithCompletion(t.dispatchWork(), t.capturePanic, func(completed bool) {
		t.completeDispatch(cancel, completed)
	}, states...) {
		global.abandon(executor)
		t.failInline(errors.New("task failed to execute"))
	}
}

func (T *task) completeDispatch(cancel *CancellationToken, completed bool) {
	if cancel != nil && cancel.IsCancel() {
		if err := T.Error(); err != nil {
			T.failInline(err)
		} else {
			T.cancelInline()
		}
		return
	}
	if completed {
		T.completeInline()
		return
	}
	if err := T.Error(); err != nil {
		T.failInline(err)
	} else {
		T.failInline(errors.New("task failed to execute"))
	}
}

func (T *task) dispatchWork() func(...any) {
	return func(states ...any) {
		if !T.isRunning() {
			return
		}
		if token := T.token(); token != nil && token.IsCancel() {
			return
		}
		action := T.loadAction()
		if action == nil || !T.isRunning() {
			return
		}
		action(states...)
	}
}

func (T *task) capturePanic(err error) {
	if T.Error() == nil {
		T.setError(err)
	}
	if catcher := T._context.getCatch(); catcher != nil {
		catcher(err)
	} else {
		logf(fmt.Sprintf("%d", T.Id()), err)
	}
}

// RunTask create and immediately run asynchronous task instance
// with any parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTask(action func(states ...any), cancellationToken *CancellationToken, states ...any) Task {
	t := &task{}
	t.Ctor(action, &context{})
	t.Start(cancellationToken, states...)
	return t
}

// RunTaskWithError creates and immediately runs a task that stores the error
// returned by action. The returned task is canceled on failure and implements
// TaskWithError.
func RunTaskWithError(action func(states ...any) error, cancellationToken *CancellationToken, states ...any) Task {
	t := NewTaskWithError(action)
	t.Start(cancellationToken, states...)
	return t
}

// RunTaskA1 create and immediately run asynchronous task instance
// with 1 parameter and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA1[T any](action func(T), cancellationToken *CancellationToken, p T) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T)) }, &context{})
	t.Start(cancellationToken, p)
	return t
}

// RunTaskA2 create and immediately run asynchronous task instance
// with 2 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA2[T1, T2 any](action func(T1, T2), cancellationToken *CancellationToken, p1 T1, p2 T2) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2)) }, &context{})
	t.Start(cancellationToken, p1, p2)
	return t
}

// RunTaskA3 create and immediately run asynchronous task instance
// with 3 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA3[T1, T2, T3 any](action func(T1, T2, T3), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3)) }, &context{})
	t.Start(cancellationToken, p1, p2, p3)
	return t
}

// RunTaskA4 create and immediately run asynchronous task instance
// with 4 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA4[T1, T2, T3, T4 any](action func(T1, T2, T3, T4), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4)) }, &context{})
	t.Start(cancellationToken, p1, p2, p3, p4)
	return t
}

// RunTaskA5 create and immediately run asynchronous task instance
// with 5 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA5[T1, T2, T3, T4, T5 any](action func(T1, T2, T3, T4, T5), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5)) }, &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5)
	return t
}

// RunTaskA6 create and immediately run asynchronous task instance
// with 6 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA6[T1, T2, T3, T4, T5, T6 any](action func(T1, T2, T3, T4, T5, T6), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6)) }, &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6)
	return t
}

// RunTaskA7 create and immediately run asynchronous task instance
// with 7 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA7[T1, T2, T3, T4, T5, T6, T7 any](action func(T1, T2, T3, T4, T5, T6, T7), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7)) }, &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7)
	return t
}

// RunTaskA8 create and immediately run asynchronous task instance
// with 8 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA8[T1, T2, T3, T4, T5, T6, T7, T8 any](action func(T1, T2, T3, T4, T5, T6, T7, T8), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7, p8 T8) Task {
	t := &task{}
	t.Ctor(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}, &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7, p8)
	return t
}

// RunTaskA9 create and immediately run asynchronous task instance
// with 9 parameters and no return value delegation.
//
// The parameter 'cancellationToken' can be nil.
func RunTaskA9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](action func(T1, T2, T3, T4, T5, T6, T7, T8, T9), cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7, p8 T8, p9 T9) Task {
	t := &task{}
	t.Ctor(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8), a[8].(T9))
	}, &context{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7, p8, p9)
	return t
}

// NewTask create an asynchronous task instance with any parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTask(action func(states ...any)) Task {
	t := &task{}
	t.Ctor(action, &context{})
	return t
}

// NewTaskWithError creates a task that records an error and transitions to
// canceled without writing an internal panic to stderr.
func NewTaskWithError(action func(states ...any) error) Task {
	t := &task{}
	t.Ctor(func(states ...any) {
		if err := action(states...); err != nil {
			t.setError(err)
			panic(err)
		}
	}, &context{catch: func(error) {}})
	return t
}

// NewTaskA1 create an asynchronous task instance with 1 parameter and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA1[T any](action func(p T)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T)) }, &context{})
	return t
}

// NewTaskA2 create an asynchronous task instance with 2 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA2[T1, T2 any](action func(T1, T2)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2)) }, &context{})
	return t
}

// NewTaskA3 create an asynchronous task instance with 3 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA3[T1, T2, T3 any](action func(T1, T2, T3)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3)) }, &context{})
	return t
}

// NewTaskA4 create an asynchronous task instance with 4 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA4[T1, T2, T3, T4 any](action func(T1, T2, T3, T4)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4)) }, &context{})
	return t
}

// NewTaskA5 create an asynchronous task instance with 5 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA5[T1, T2, T3, T4, T5 any](action func(T1, T2, T3, T4, T5)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5)) }, &context{})
	return t
}

// NewTaskA6 create an asynchronous task instance with 6 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA6[T1, T2, T3, T4, T5, T6 any](action func(T1, T2, T3, T4, T5, T6)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6)) }, &context{})
	return t
}

// NewTaskA7 create an asynchronous task instance with 7 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA7[T1, T2, T3, T4, T5, T6, T7 any](action func(T1, T2, T3, T4, T5, T6, T7)) Task {
	t := &task{}
	t.Ctor(func(a ...any) { action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7)) }, &context{})
	return t
}

// NewTaskA8 create an asynchronous task instance with 8 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA8[T1, T2, T3, T4, T5, T6, T7, T8 any](action func(T1, T2, T3, T4, T5, T6, T7, T8)) Task {
	t := &task{}
	t.Ctor(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}, &context{})
	return t
}

// NewTaskA9 create an asynchronous task instance with 9 parameters and no
// return value delegation that can wait, and start running after calling
// the Start method.
func NewTaskA9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](action func(T1, T2, T3, T4, T5, T6, T7, T8, T9)) Task {
	t := &task{}
	t.Ctor(func(a ...any) {
		action(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8), a[8].(T9))
	}, &context{})
	return t
}

// WaitAnyTask waiting for any task, that is, continuously blocking until any task
// in the task set is completed or cancelled; Method returns the execution
// successful/fail of the first completed asynchronous task.
func WaitAnyTask(tasks ...Task) bool {
	ws := make([]WaitHandle, len(tasks))
	for i, t := range tasks {
		if t == nil {
			panic("element cannot be nil!")
		}
		ws[i] = t.AsyncWaitHandle()
	}
	return WaitAny(ws, -1)
}

// WaitAllTask waiting for all tasks, keep blocking until all tasks in the
// task set are completed or cancelled.
func WaitAllTask(tasks ...Task) {
	ws := make([]WaitHandle, len(tasks))
	for i, t := range tasks { /* 遍历等待句柄集合 */
		if t == nil {
			panic("element cannot be nil!") /* 当等待句柄集合中有元素为空时，抛出异常 */
		}
		ws[i] = t.AsyncWaitHandle()
	}
	WaitAll(ws, -1)
}

// WhenAnyTask is WaitAnyTask asynchronous version.
func WhenAnyTask(tasks ...Task) TaskAny[Task] {
	for _, task := range tasks {
		if task == nil {
			panic("element cannot be nil!")
		}
	}

	result := &taskAny[Task]{}
	result.Ctor(nil, &contextResult[Task]{})
	result._state.Store(int32(TaskRunning))

	var once sync.Once
	for _, task := range tasks {
		candidate := task
		addTaskCompletionHook(candidate, func() {
			once.Do(func() {
				result.completeInline(candidate)
			})
		})
	}
	return result
}

// WhenAllTask is WaitAllTask asynchronous version.
func WhenAllTask(tasks ...Task) Task {
	return RunTask(func(...any) {
		for _, t := range tasks {
			t.Wait()
		}
	}, nil)
}

type completedWaitHandle struct{}

func (completedWaitHandle) WaitOne(int) <-chan bool {
	ready := make(chan bool, 1)
	ready <- true
	return ready
}

// completedTask is an immutable, allocation-free successful task value.
type completedTask struct{}

func (completedTask) Id() uint64                       { return 0 }
func (completedTask) IsCompleted() bool                { return true }
func (completedTask) IsCanceled() bool                 { return false }
func (completedTask) AsyncWaitHandle() WaitHandle      { return completedWaitHandle{} }
func (completedTask) Start(*CancellationToken, ...any) {}
func (completedTask) Wait() Task                       { return completedTask{} }
func (completedTask) Catch(func(error)) Task           { return completedTask{} }
func (completedTask) lifetime() *CancellationToken     { return nil }
func (completedTask) TaskState() TaskState             { return TaskSucceeded }
func (completedTask) Error() error                     { return nil }
func (completedTask) addCompletionHook(hook func())    { invokeCompletionHook(hook) }
func (completedTask) ContinueWith(continued func(...any), states ...any) Task {
	return runCompletedAction(continued, states...)
}
func (completedTask) Finally(continued func(...any), states ...any) Task {
	return runCompletedAction(continued, states...)
}

func runCompletedAction(action func(...any), states ...any) (result Task) {
	if action == nil {
		return completedTask{}
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			result = FromError(fmt.Errorf("task panic: %v", recovered))
		}
	}()
	action(states...)
	return completedTask{}
}

// CompletedTask gets an immutable task that is already in a successful state.
// It does not allocate or enqueue work.
func CompletedTask() Task {
	return completedTask{}
}

// ContinueWithTask runs continuation after source succeeds, fails, or is canceled,
// and waits for the task returned by continuation to complete.
//
// The continuation delegate is dispatched to the global pseudo-thread pool. The
// terminal states of source and the returned task are chained through completion
// hooks, so no waiting goroutine is created for each continuation.
func ContinueWithTask(source Task, continuation func(error) Task) Task {
	if source == nil {
		panic("continue source task cannot be nil")
	}
	if continuation == nil {
		panic("continue delegate cannot be nil")
	}
	result := &task{}
	result.Ctor(nil, &context{})
	result._state.Store(int32(TaskRunning))
	addTaskCompletionHook(source, func() {
		var next Task
		var invocationErr error
		invoke := RunTaskWithError(func(...any) error {
			next, invocationErr = invokeTaskContinuation(continuation, completedTaskError(source))
			return invocationErr
		}, nil)
		addTaskCompletionHook(invoke, func() {
			if err := taskError(invoke); err != nil {
				result.failInline(err)
				return
			}
			addTaskCompletionHook(next, func() {
				if next.IsCanceled() {
					if TaskStateOf(next) == TaskFaulted {
						result.failInline(completedTaskError(next))
					} else {
						result.cancelInline()
					}
					return
				}
				result.completeInline()
			})
		})
	})
	return result
}

// ContinueWithTaskResult runs continuation after source reaches a terminal state
// and adopts the state and value of the returned result task.
//
// The continuation delegate is dispatched to the global pseudo-thread pool. The
// terminal states of source and the returned result task are chained through
// completion hooks, so no waiting goroutine is created for each continuation.
func ContinueWithTaskResult[TResult any](source Task, continuation func(error) TaskAny[TResult]) TaskAny[TResult] {
	if source == nil {
		panic("continue source task cannot be nil")
	}
	if continuation == nil {
		panic("continue delegate cannot be nil")
	}
	result := &taskAny[TResult]{}
	result.Ctor(nil, &contextResult[TResult]{})
	result._state.Store(int32(TaskRunning))
	addTaskCompletionHook(source, func() {
		var next TaskAny[TResult]
		var invocationErr error
		invoke := RunTaskWithError(func(...any) error {
			next, invocationErr = invokeTaskResultContinuation(continuation, completedTaskError(source))
			return invocationErr
		}, nil)
		addTaskCompletionHook(invoke, func() {
			if err := taskError(invoke); err != nil {
				result.failInline(err)
				return
			}
			addTaskAnyCompletionHook(next, func() {
				if next.IsCanceled() {
					if TaskStateOf(next) == TaskFaulted {
						result.failInline(completedTaskError(next))
					} else {
						result.cancelInline()
					}
					return
				}
				result.completeInline(next.Result())
			})
		})
	})
	return result
}

func invokeTaskContinuation(continuation func(error) Task, sourceErr error) (next Task, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			next = nil
			err = fmt.Errorf("task continuation panicked: %v", recovered)
		}
	}()
	next = continuation(sourceErr)
	if next == nil {
		return nil, errors.New("task continuation returned a nil task")
	}
	return next, nil
}

func invokeTaskResultContinuation[TResult any](continuation func(error) TaskAny[TResult], sourceErr error) (next TaskAny[TResult], err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			next = nil
			err = fmt.Errorf("task result continuation panicked: %v", recovered)
		}
	}()
	next = continuation(sourceErr)
	if next == nil {
		return nil, errors.New("task result continuation returned a nil task")
	}
	return next, nil
}

//----------------------------------------------task with result--------------------------------------------------------

// TaskAny is asynchronous task with return value interface.
type TaskAny[TResult any] interface {
	IAsyncResult
	// Id is task identifier, unsigned 64 bit integer hash code generated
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
	// Finally registers a callback that runs after the task completes, fails,
	// or is canceled. The returned task waits for the callback and inherits the
	// source task's cancellation state and error.
	Finally(continued func(states ...any), states ...any) Task
	lifetime() *CancellationToken
}

// TaskAnyWithError is implemented by result tasks that retain the error that
// ended their execution. Callers can use it without changing the base
// TaskAny contract.
type TaskAnyWithError[TResult any] interface {
	TaskAny[TResult]
	// Error returns the error that caused the task to fail, or nil when no
	// failure was recorded.
	Error() error
}

type contextResult[TResult any] struct {
	context
}

type taskAny[TResult any] struct {
	_id         uint64
	_action     atomic.Value
	_context    *contextResult[TResult]
	_wait       *event
	_rch        chan TResult
	_result     TResult
	_state      atomic.Int32
	_token      atomic.Pointer[CancellationToken]
	_errMu      sync.Mutex
	_err        error
	_completion completionHooks
}

func (T *taskAny[TResult]) Ctor(action func(...any), ctx *contextResult[TResult]) {
	T._id = guid.NewSnowFlake(1, 1).ToUint64()
	T._wait = &event{_mode: Manual}
	T._rch = make(chan TResult, 1)
	T._context = ctx
	T.setAction(action)
	T._state.Store(int32(TaskCreated))
	T._token.Store(nil)
	T.setError(nil)
}
func (T *taskAny[TResult]) Ctor4Complete() {
	T._wait = &event{_mode: Manual}
	T._rch = make(chan TResult, 1)
	T._rch <- T._result
	T._context = &contextResult[TResult]{}
	T._state.Store(int32(TaskSucceeded))
	T._token.Store(nil)
	T._wait.Set()
	T.setError(nil)
	T._completion.close()
}

func (T *taskAny[TResult]) setAction(action func(...any)) {
	T._action.Store((func(...any))(action))
}

func (T *taskAny[TResult]) loadAction() func(...any) {
	value := T._action.Load()
	if value == nil {
		return nil
	}
	return value.(func(...any))
}

func (T *taskAny[TResult]) token() *CancellationToken {
	return T._token.Load()
}

func (T *taskAny[TResult]) setTokenOnce(token *CancellationToken) {
	if token != nil {
		T._token.CompareAndSwap(nil, token)
	}
}

func (T *taskAny[TResult]) isRunning() bool {
	return T._state.Load() == int32(TaskRunning)
}

// claimFinish 通过 CAS 抢占唯一终态迁移权。
func (T *taskAny[TResult]) claimFinish() bool {
	return T._state.CompareAndSwap(int32(TaskCreated), int32(taskStateFinishing)) ||
		T._state.CompareAndSwap(int32(TaskRunning), int32(taskStateFinishing))
}
func (T *taskAny[TResult]) Id() uint64 {
	return T._id
}

func (T *taskAny[TResult]) AsyncWaitHandle() WaitHandle {
	return T._wait
}

func (T *taskAny[TResult]) IsCanceled() bool {
	state := TaskState(T._state.Load())
	return state == TaskCanceled || state == TaskFaulted
}

func (T *taskAny[TResult]) IsCompleted() bool {
	return TaskState(T._state.Load()) == TaskSucceeded
}

// TaskState returns the current lifecycle state of the result task.
func (T *taskAny[TResult]) TaskState() TaskState {
	return normalizeTaskState(TaskState(T._state.Load()))
}

// Error returns the error that ended the task, or nil when the task completed
// successfully.
func (T *taskAny[TResult]) Error() error {
	T._errMu.Lock()
	defer T._errMu.Unlock()
	return T._err
}

func (T *taskAny[TResult]) setError(err error) {
	T._errMu.Lock()
	T._err = err
	T._errMu.Unlock()
}

func (T *taskAny[TResult]) completeInline(result TResult) {
	if !T.claimFinish() {
		return
	}
	T.setAction(nil)
	T._result = result
	T._state.Store(int32(TaskSucceeded))
	T._wait.Set()
	T._completion.notify()
}

func (T *taskAny[TResult]) failInline(err error) {
	if err == nil {
		err = errors.New("task was canceled or failed")
	}
	if !T.claimFinish() {
		return
	}
	T.setAction(nil)
	T.setError(err)
	T._state.Store(int32(TaskFaulted))
	T._wait.fail()
	T._completion.notify()
}

func (T *taskAny[TResult]) cancelInline() {
	if !T.claimFinish() {
		return
	}
	T.setAction(nil)
	T._state.Store(int32(TaskCanceled))
	T._wait.fail()
	T._completion.notify()
}

func (T *taskAny[TResult]) lifetime() *CancellationToken {
	return T.token()
}

func (T *taskAny[TResult]) Start(cancellationToken *CancellationToken, states ...any) {
	if !T._state.CompareAndSwap(int32(TaskCreated), int32(TaskRunning)) {
		return
	}
	runAny(T, cancellationToken, states...)
}

// ContinueWith 任务延续方法，实现接口Task
func (T *taskAny[TResult]) ContinueWith(continued func(...any), states ...any) Task {
	t := &taskAny[TResult]{} /* 创建任务实例 */
	t.Ctor(func(a ...any) {
		continued(a...)
		t._rch <- T._result
	}, T._context)
	source := CreateLinkedTokenSource(T.token())
	t.setTokenOnce(source.Token())
	addTaskAnyCompletionHook[TResult](T, func() {
		defer source.Dispose()
		if T.IsCanceled() {
			t.cancelInline()
			return
		}
		t.Start(nil, states...) /* 前一个任务完成后，运行延续的任务 */
	})
	return t
}

// Finally 注册在任务完成、失败或取消后都执行的收尾委托。
func (T *taskAny[TResult]) Finally(continued func(states ...any), states ...any) Task {
	return newFinallyTask(T, continued, states...)
}
func (T *taskAny[TResult]) ContinueWithA2(continued func(TResult, ...any), states ...any) Task {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		continued(T._result, a...)
		t._rch <- T._result
	}, T._context)
	source := CreateLinkedTokenSource(T.token())
	t.setTokenOnce(source.Token())
	addTaskAnyCompletionHook[TResult](T, func() {
		defer source.Dispose()
		if T.IsCanceled() {
			t.cancelInline()
			return
		}
		t.Start(nil, states...)
	})
	return t
}

func (T *taskAny[TResult]) ContinueWithF21(continued func(TResult, ...any) TResult, states ...any) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		t._rch <- continued(T._result, a...)
	}, T._context)
	source := CreateLinkedTokenSource(T.token())
	t.setTokenOnce(source.Token())
	addTaskAnyCompletionHook[TResult](T, func() {
		defer source.Dispose()
		if T.IsCanceled() {
			t.cancelInline()
			return
		}
		t.Start(nil, states...)
	})
	return t
}

func (T *taskAny[TResult]) ContinueWithAny(continued func(TResult, ...any) any, states ...any) TaskAny[any] {
	t := &taskAny[any]{}
	t.Ctor(func(a ...any) {
		t._rch <- continued(T._result, a...)
	}, &contextResult[any]{context: T._context.clone()})
	source := CreateLinkedTokenSource(T.token())
	t.setTokenOnce(source.Token())
	addTaskAnyCompletionHook[TResult](T, func() {
		defer source.Dispose()
		if T.IsCanceled() {
			t.cancelInline()
			return
		}
		t.Start(nil, states...)
	})
	return t
}

func (T *taskAny[TResult]) Result() TResult {
	return T.wait()._result
}

func (T *taskAny[TResult]) Wait() Task {
	return T.wait()
}
func (T *taskAny[TResult]) wait() *taskAny[TResult] {
	if isTerminalTaskState(TaskState(T._state.Load())) {
		return T
	}
	<-T._wait.WaitOne(-1)
	return T
}

func (T *taskAny[TResult]) Catch(catch func(error)) Task {
	T._context.setCatch(catch)
	return T
}

func (T *taskAny[TResult]) addCompletionHook(hook func()) {
	T._completion.add(hook)
}

func runAny[TResult any](t *taskAny[TResult], cancellationToken *CancellationToken, states ...any) {
	t.setTokenOnce(cancellationToken)
	cancel := t.token()
	if cancel != nil && cancel.IsCancel() {
		t.cancelInline()
		return
	}
	if !t.isRunning() {
		return
	}

	executor := global.get()
	if executor == nil {
		t.failInline(errors.New("task executor is nil"))
		return
	}

	if !t.isRunning() {
		global.abandon(executor)
		return
	}

	if cancel != nil && cancel.IsCancel() {
		global.abandon(executor)
		t.cancelInline()
		return
	}

	states = append(states, t)
	if !executor.startWorkWithCompletion(t.dispatchWork(), t.capturePanic, func(completed bool) {
		t.completeDispatch(cancel, completed)
	}, states...) {
		global.abandon(executor)
		t.failInline(errors.New("task failed to execute"))
	}
}

func (T *taskAny[TResult]) completeDispatch(cancel *CancellationToken, completed bool) {
	if completed {
		result := <-T._rch
		if cancel != nil && cancel.IsCancel() {
			T.cancelInline()
		} else {
			T.completeInline(result)
		}
		return
	}
	if err := T.Error(); err != nil {
		T.failInline(err)
	} else {
		T.failInline(errors.New("task failed to execute"))
	}
}

func (T *taskAny[TResult]) dispatchWork() func(...any) {
	return func(states ...any) {
		if !T.isRunning() {
			var zero TResult
			T._rch <- zero
			return
		}
		if token := T.token(); token != nil && token.IsCancel() {
			var zero TResult
			T._rch <- zero
			return
		}
		action := T.loadAction()
		if action == nil || !T.isRunning() {
			var zero TResult
			T._rch <- zero
			return
		}
		action(states...)
	}
}

func (T *taskAny[TResult]) capturePanic(err error) {
	if T.Error() == nil {
		T.setError(err)
	}
	if catcher := T._context.getCatch(); catcher != nil {
		catcher(err)
	} else {
		logf(fmt.Sprintf("%d", T.Id()), err)
	}
}

// RunTaskAny create and immediately run asynchronous task instance with
// any parameters and return value of TResult.
func RunTaskAny[TResult any](fn func(...any) TResult, cancellationToken *CancellationToken, states ...any) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		a[len(a)-1].(*taskAny[TResult])._rch <- fn(a[:len(a)-1]...)
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, states...)
	return t
}

// RunTaskF11 create and immediately run asynchronous task instance with
// 1 parameter and return value of TResult.
func RunTaskF11[TResult any, T1 any](fn core.F11[T1, TResult], cancellationToken *CancellationToken, p T1) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p)
	return t
}

// RunTaskF21 create and immediately run asynchronous task instance with
// 2 parameters and return value of TResult.
func RunTaskF21[TResult any, T1, T2 any](fn core.F21[T1, T2, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[2].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2)
	return t
}

// RunTaskF31 create and immediately run asynchronous task instance with
// 3 parameters and return value of TResult.
func RunTaskF31[TResult any, T1, T2, T3 any](fn core.F31[T1, T2, T3, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[3].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3)
	return t
}

// RunTaskF41 create and immediately run asynchronous task instance with
// 4 parameters and return value of TResult.
func RunTaskF41[TResult any, T1, T2, T3, T4 any](fn core.F41[T1, T2, T3, T4, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4)
	return t
}

// RunTaskF51 create and immediately run asynchronous task instance with
// 5 parameters and return value of TResult.
func RunTaskF51[TResult any, T1, T2, T3, T4, T5 any](fn core.F51[T1, T2, T3, T4, T5, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5)
	return t
}

// RunTaskF61 create and immediately run asynchronous task instance with
// 6 parameters and return value of TResult.
func RunTaskF61[TResult any, T1, T2, T3, T4, T5, T6 any](fn core.F61[T1, T2, T3, T4, T5, T6, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6)
	return t
}

// RunTaskF71 create and immediately run asynchronous task instance with
// 7 parameters and return value of TResult.
func RunTaskF71[TResult any, T1, T2, T3, T4, T5, T6, T7 any](fn core.F71[T1, T2, T3, T4, T5, T6, T7, TResult], cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7)
	return t
}

// RunTaskF81 create and immediately run asynchronous task instance with
// 8 parameters and return value of TResult.
func RunTaskF81[TResult any, T1, T2, T3, T4, T5, T6, T7, T8 any](fn func(T1, T2, T3, T4, T5, T6, T7, T8) TResult, cancellationToken *CancellationToken, p1 T1, p2 T2, p3 T3, p4 T4, p5 T5, p6 T6, p7 T7, p8 T8) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}, &contextResult[TResult]{})
	t.Start(cancellationToken, p1, p2, p3, p4, p5, p6, p7, p8)
	return t
}

// NewTaskAny create an asynchronous task instance with
// any parameters and return value of TResult.
func NewTaskAny[TResult any](fn func(states ...any) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[:len(a)-1]...)
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF11 create an asynchronous task instance with
// 1 parameter and return value of TResult.
func NewTaskF11[TResult any, T any](fn func(T) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF21 create an asynchronous task instance with
// 2 parameters and return value of TResult.
func NewTaskF21[TResult any, T1, T2 any](fn func(T1, T2) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF31 create an asynchronous task instance with
// 3 parameters and return value of TResult.
func NewTaskF31[TResult any, T1, T2, T3 any](fn func(T1, T2, T3) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF41 create an asynchronous task instance with
// 4 parameters and return value of TResult.
func NewTaskF41[TResult any, T1, T2, T3, T4 any](fn func(T1, T2, T3, T4) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF51 create an asynchronous task instance with
// 5 parameters and return value of TResult.
func NewTaskF51[TResult any, T1, T2, T3, T4, T5 any](fn func(T1, T2, T3, T4, T5) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF61 create an asynchronous task instance with
// 6 parameters and return value of TResult.
func NewTaskF61[TResult any, T1, T2, T3, T4, T5, T6 any](fn func(T1, T2, T3, T4, T5, T6) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF71 create an asynchronous task instance with
// any parameters and return value of TResult.
func NewTaskF71[TResult any, T1, T2, T3, T4, T5, T6, T7 any](fn func(T1, T2, T3, T4, T5, T6, T7) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7))
	}, &contextResult[TResult]{})
	return t
}

// NewTaskF81 create an asynchronous task instance with
// 8 parameters and return value of TResult.
func NewTaskF81[TResult any, T1, T2, T3, T4, T5, T6, T7, T8 any](fn func(T1, T2, T3, T4, T5, T6, T7, T8) TResult) TaskAny[TResult] {
	t := &taskAny[TResult]{}
	t.Ctor(func(a ...any) {
		(a[len(a)-1].(*taskAny[TResult]))._rch <- fn(a[0].(T1), a[1].(T2), a[2].(T3), a[3].(T4), a[4].(T5), a[5].(T6), a[6].(T7), a[7].(T8))
	}, &contextResult[TResult]{})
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

// FromError creates a task that has already completed in the faulted state.
//
// The task does not occupy a worker-pool worker, which allows callers on
// security paths to propagate an already observed error without depending on
// the bounded work pool to construct a failed task.
func FromError(err error) Task {
	if err == nil {
		return CompletedTask()
	}
	t := &task{}
	t.Ctor(nil, &context{})
	t.failInline(err)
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
	for _, task := range tasks {
		if task == nil {
			panic("element cannot be nil!")
		}
	}

	result := &taskAny[TaskAny[TResult]]{}
	result.Ctor(nil, &contextResult[TaskAny[TResult]]{})
	result._state.Store(int32(TaskRunning))

	var once sync.Once
	for _, task := range tasks {
		candidate := task
		addTaskAnyCompletionHook(candidate, func() {
			once.Do(func() {
				result.completeInline(candidate)
			})
		})
	}
	return result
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
