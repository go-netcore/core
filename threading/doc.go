// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package threading provides the thread-safe pseudo-multithreading implementation.
//
// Pseudo-thread is based on goroutine and semaphore encapsulated
// by channel, it carries a delegation as a task to be executed in
// the current thread. It's a stateful version of goroutine that
// allows for querying state, interrupting execution, delaying
// execution and synchronization.
//
// The asynchronous-task is a derivative of pseudo-thread, which
// implements stateful pseudo-asynchronous-task. In addition to
// possessing the characteristics of pseudo-thread, it also has
// the ability to continue and return results(TaskAny[T]).
//
// By using pooling management to make thread objects reusable,
// the overhead of goroutine creation/destruction is reduced,
// effectively minimizing performance loss.
//
// The semaphore and cancellation token are accessories implemented
// to support asynchronous mechanisms. The semaphore is used for
// thread synchronization, supports automatic/manual modes, and allows
// waiting timeouts; the cancellation token can carry callback events
// after task cancellation, enabling asynchronous tasks to match AOP
// patterns.
//
// In the following example, when the method name contains '<x>' or
// '<xy>'(Don't include the brackets!), where 'x' represents the
// number of input parameters and 'y' represents the number of output
// parameters.
//
// # Pseudo-thread
//
// Supported by the Thread interface and creates instances in the
// following way:
//
// Use NewThread or NewThreadParameterizedA<x> to create new instance,
// talking NewThreadParameterizedA1 for example:
//
//	t := NewThreadParameterizedA1(func(str string) {
//	    // do something...
//	    fmt.Println(str) // "Billy"
//	})
//
//	// start thread with arguments
//	t.StartParameterized(func(err error) {
//	    // handle error
//	    fmt.Println(err.Error())
//	}, "Billy")
//
//	// you can block current thread, until thread completed
//	t.Join(-1)
//
// # Pseudo-asynchronous-task
//
// Supported by the Task and TaskAny[T] interfaces for no result tasks,
// creates instances by following way:
//
// Use NewTask, NewTaskA<x>, RunTask, RunTaskA<x> to create a new
// instance of Task interface, taking NewTaskA1[T any] and
// RunTaskA1[T any] as an example.
//
//	t := NewTaskA1[string](func(p string) {
//	    // do something...
//	})
//	t.Start(nil, "ok")
//
//	RunTaskA1[string](func(p string) {
//	    // do something
//	}, nil, "ok")
//
// If you want cancellable task, for example:
//
//	source := NewCancellationTokenSource()
//	t := NewTaskA1[string](func(p string) {
//	    // do something...
//	})
//	t.Start(source.Token(), "ok")
//
//	RunTaskA1[string](func(p string) {
//	    // do something
//	}, source.Token(), "ok")
//	// cancel task
//	source.Cancel()
//
// Use NewTaskAny, NewTaskF<xy>[T], RunTaskAny and RunTaskF<xy>[T] create
// the a new instance, taking NewTaskF11[TResult, TIn] and
// RunTaskF11[TResult, TIn] as an example.
//
//	t := NewTaskF11[bool, string](func(p string) bool {
//	    // do something...
//	})
//	t.Start(nil, "ok")
//
//	RunTaskF11[bool, string](func(p string) bool {
//	    // do something
//	}, nil, "ok")
//
// If you want cancellable task, same to cancel part of the Task description.
//
// Both Task and TaskAny are continuable, use Task.ContinueWith,
// TaskAny.ContinueWith, TaskAny.ContinueWithA2, TaskAny.ContinueWithF21
// TaskAny.ContinueWithAny to continue the task, There can theoretically
// be an infinite number of tasks that can be continued.
//
//	// asynchronous execute
//	RunTaskA1[string](func(p string) {
//	    // do something...
//	}).ContinueWith(func(states ...any) {
//	    // do something...
//	})
//
//	// asynchronous execution and discarding return values in continuation tasks
//	RunTaskF11[bool, string](func(p string) bool {
//	    // do something...
//	    return true
//	}).ContinueWithA2(func(result bool, states ...any) {
//		if result {
//	        fmt.Println(states[0]) // "ok"
//	        return true
//		}
//	}, "ok")
//
//	// synchronization waiting, blocking the current thread and get the return value
//	// and get the return value
//	RunTaskF11[bool, string](func(p string) bool {
//	    // do something...
//	    return true
//	}).ContinueWithF21(func(result bool, states ...any) bool {
//		if result {
//	        fmt.Println(states[0]) // "ok"
//	        return true
//		}
//	}, "ok").Result()
//
//	if r {
//	    fmt.Println("task completed")
//	}
//
// Both Task and TaskAny interfaces can synchronize wait, use
// Task.Wait, TaskAny.Wait and TaskAny.Result to block current
// thread and wait it complete.
//
//	// asynchronous execution and synchronization waiting, blocking
//	// the current thread
//	RunTaskA1[string](func(p string) {
//	    // do something...
//	}).Wait()
//
// TaskAny.Result is used to synchronously get the result of
// asynchronous-task.
//
//	// run task and get the result
//	r := RunTaskF11[bool, string](func(p string) bool {
//	    // do something...
//	    return true
//	}).Result()
//
//	if r {
//	    fmt.Println("task completed")
//	}
//
// The static method ContinueWith is used to change the return value
// type of TaskAny interface.
//
//	t := RunTaskF11(func(t1 string) bool {
//	    // do something...
//	    return true
//	}, nil, "ok")
//
//	// change result type
//	ContinueWith(t, func(b bool, states ...any) string {
//	    if b {
//	        return "ok"
//	    }
//	    return "failed"
//	})
//
// # Thread-pool
//
// The global thread pool is used in certain situations where the number
// of threads needs to be limited. Through pooling management, it effectively
// restricts the occupation of resources.
//
// Use SetWorkPoolMaxThread and SetWorkPoolTimeout to set the parameters
// of pool, use static method QueueWorkItem (...) to enqueue work, for
// example:
//
//	// set the maximum number of threads allowed by the thread pool
//	SetWorkPoolMaxThread(1 << 16 -1) // 65535
//
//	// set the timeout for wait for idle thread
//	SetWorkPoolTimeout(time.Second)  // 1 second
//
//	// enqueue work in global queue
//	QueueWorkItem(func(states ...any) {
//	    fmt.Printf("%s, %d", states[0], states[1]) // "p1, 1"
//	}, func(err error) {
//	    fmt.Println(err.Error())
//	}, "p1", 1)
//
// Use NewThreadQueueLocal to create a local pool, used for situations where
// it is necessary to limit the number of threads locally:
//
//	// create local pool
//	local := NewThreadQueueLocal(1 << 16 -1, time.Second, time.Hour)
//
//	local.QueueWorkItem(func(states ...any) {
//	    fmt.Printf("%s, %d", states[0], states[1]) // "p1, 1"
//	}, func(err error) {
//	    fmt.Println(err.Error())
//	}, "p1", 1)
//
// # Cancellation-Token
//
// Ability of the CancellationTokenSource and CancellationToken
// consistent with context.Context, Mainly used for controlling
// pseudo-asynchronous-task cancellation.
//
// # Semaphore
//
// Supported by WaitHandle interface can be used by any instance
// that implements it. EventWaitHandle is an advanced version of
// WaitHandle interface and has been implemented, can be configured
// as automatic or manual mode. The static method WaitAny(...) and
// WaitAll(...) can be wait array of handle. use CreateEventWaitHandle
// to create new instance of EventWaitHandle interface.
//
// # Core Objects
//
// Thread,
// ThreadQueueLocal,
// Task
// TaskAny
// WaitHandle,
// EventWaitHandle,
// CancellationTokenSource,
// CancellationToken
package threading

//  @ Create by 18lii 2022-5-18
