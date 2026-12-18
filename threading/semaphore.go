// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

//***************************************************************************
//* WaitHandle
//*
//* Create by 18lii 2022-5-18
//*
//* Define the interface for wait-handle and implement related extension
//* methods.
//***************************************************************************

import (
	"reflect"
	"sync"
	"time"
)

// WaitHandle provides operations of wait-handle.
type WaitHandle interface {
	// WaitOne returns immediately with a buffered channel that receives one
	// boolean result when the handle is signaled or the timeout expires.
	// The boolean indicates whether the signal is valid; both valid and
	// invalid results are delivered exactly once.
	//
	// Parameter 'millisecond' is timeout setting
	//
	// If the timeout value is less than 0, the returned channel waits
	// indefinitely for a signal. When the value is 0, the current state is
	// sampled immediately and false is returned on timeout. Callers must
	// receive from the returned channel to release the waiter.
	WaitOne(millisecond int) <-chan bool
}

type cancellableWaitHandle interface {
	waitCancelable(millisecond int) (<-chan bool, func())
}

// WaitAny waits until at least one handle is signaled or the timeout expires.
//
// Nil handles are ignored. An empty collection returns false. A negative
// timeout waits indefinitely.
func WaitAny(handles []WaitHandle, millisecond int) bool {
	channels, cancels := prepareWaits(handles, millisecond)
	defer cancelWaits(cancels)
	if len(channels) == 0 {
		return false
	}
	cases := make([]reflect.SelectCase, len(channels))
	for i, ch := range channels {
		cases[i] = reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ch)}
	}
	_, value, _ := reflect.Select(cases)
	return value.Bool()
}

// WaitAll waits until all handles are signaled or their timeout expires.
//
// Nil handles are ignored. An empty collection returns true. A negative
// timeout waits indefinitely. The result is true only when every received
// signal is valid.
func WaitAll(handles []WaitHandle, millisecond int) bool {
	channels, cancels := prepareWaits(handles, millisecond)
	defer cancelWaits(cancels)
	if len(channels) == 0 {
		return true
	}

	remaining := make([]reflect.SelectCase, len(channels))
	for i, ch := range channels {
		remaining[i] = reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ch)}
	}
	allValid := true
	for len(remaining) > 0 {
		chosen, value, _ := reflect.Select(remaining)
		if !value.Bool() {
			allValid = false
		}
		remaining = append(remaining[:chosen], remaining[chosen+1:]...)
	}
	return allValid
}

func prepareWaits(handles []WaitHandle, millisecond int) ([]<-chan bool, []func()) {
	channels := make([]<-chan bool, 0, len(handles))
	cancels := make([]func(), 0, len(handles))
	for _, handle := range handles {
		if handle == nil {
			continue
		}
		if wait, ok := handle.(cancellableWaitHandle); ok {
			ch, cancel := wait.waitCancelable(millisecond)
			channels = append(channels, ch)
			cancels = append(cancels, cancel)
			continue
		}
		ch := make(chan bool, 1)
		go func() {
			ch <- <-handle.WaitOne(millisecond)
		}()
		channels = append(channels, ch)
		cancels = append(cancels, func() {})
	}
	return channels, cancels
}

func cancelWaits(cancels []func()) {
	for _, cancel := range cancels {
		cancel()
	}
}

//***************************************************************************
//* EventWaitHandle
//*
//* Create by 18lii 2022-5-18
//*
//* Simulate semaphore, definition and implementation of wait-handle,
//* including automatic/manual reset mode.
//*
//***************************************************************************

// WaitHandleResetMode represents mode of semaphore.
type WaitHandleResetMode bool

const (
	Auto   WaitHandleResetMode = true  /* auto reset mode */
	Manual WaitHandleResetMode = false /* manual reset mode */
)

// EventWaitHandle define the basic behavior of wait-handle for semaphores.
type EventWaitHandle interface {
	// WaitOne returns immediately with a buffered channel that receives one
	// boolean result when the handle is signaled or the timeout expires.
	// The boolean indicates whether the signal is valid; both valid and
	// invalid results are delivered exactly once.
	//
	// Parameter 'millisecond' is timeout setting
	//
	// If the timeout value is less than 0, the returned channel waits
	// indefinitely for a signal. When the value is 0, the current state is
	// sampled immediately and false is returned on timeout. Callers must
	// receive from the returned channel to release the waiter.
	WaitOne(millisecond int) <-chan bool
	// Set the semaphore to signal, the signal is valid
	Set()
	// Reset the semaphore to signal, the signal is invalid
	Reset()
}

type eventWaiter struct {
	ch    chan bool
	timer *time.Timer
	done  bool
}

type event struct {
	_mode    WaitHandleResetMode
	_state   bool
	_failed  bool
	_locker  sync.Mutex
	_waiters map[*eventWaiter]struct{}
}

func (t *event) WaitOne(millisecond int) <-chan bool {
	return t.wait(millisecond)
}

func (t *event) wait(millisecond int) <-chan bool {
	ch, _ := t.waitCancelable(millisecond)
	return ch
}

func (t *event) waitCancelable(millisecond int) (<-chan bool, func()) {
	ch := make(chan bool, 1)
	if millisecond == 0 {
		t._locker.Lock()
		if t._state {
			if t._mode == Auto {
				t._state = false
			}
			ch <- true
		} else if t._failed {
			if t._mode == Auto {
				t._failed = false
			}
			ch <- false
		} else {
			ch <- false
		}
		t._locker.Unlock()
		return ch, func() {}
	}

	t._locker.Lock()
	if t._state {
		if t._mode == Auto {
			t._state = false
		}
		ch <- true
		t._locker.Unlock()
		return ch, func() {}
	}
	if t._failed {
		if t._mode == Auto {
			t._failed = false
		}
		ch <- false
		t._locker.Unlock()
		return ch, func() {}
	}
	if t._waiters == nil {
		t._waiters = make(map[*eventWaiter]struct{})
	}
	waiter := &eventWaiter{ch: ch}
	t._waiters[waiter] = struct{}{}
	if millisecond > 0 {
		waiter.timer = time.AfterFunc(time.Duration(millisecond)*time.Millisecond, func() {
			t.timeout(waiter)
		})
	}
	t._locker.Unlock()

	return ch, func() {
		t._locker.Lock()
		t.cancelLocked(waiter)
		t._locker.Unlock()
	}
}

func (t *event) timeout(waiter *eventWaiter) {
	t._locker.Lock()
	t.resolveLocked(waiter, false)
	t._locker.Unlock()
}

func (t *event) cancelLocked(waiter *eventWaiter) {
	if waiter.done {
		return
	}
	waiter.done = true
	delete(t._waiters, waiter)
	if waiter.timer != nil {
		waiter.timer.Stop()
	}
}

func (t *event) resolveLocked(waiter *eventWaiter, value bool) {
	if waiter.done {
		return
	}
	t.cancelLocked(waiter)
	waiter.ch <- value
}

func (t *event) resolveAllLocked(value bool) {
	for waiter := range t._waiters {
		t.resolveLocked(waiter, value)
	}
}

func (t *event) Set() {
	t._locker.Lock()
	defer t._locker.Unlock()
	t._failed = false
	if t._mode == Auto {
		for waiter := range t._waiters {
			t.resolveLocked(waiter, true)
			return
		}
		t._state = true
		return
	}
	t._state = true
	t.resolveAllLocked(true)
}

func (t *event) fail() {
	t._locker.Lock()
	defer t._locker.Unlock()
	t._state = false
	t._failed = true
	t.resolveAllLocked(false)
}

func (t *event) Reset() {
	t._locker.Lock()
	defer t._locker.Unlock()
	t._state = false
	t._failed = false
	t.resolveAllLocked(false)
}

// CreateEventWaitHandle create a waiting handle instance, parameter 'mode' is waiting mode,
// auto or manual.
func CreateEventWaitHandle(mode WaitHandleResetMode) EventWaitHandle {
	return &event{_mode: mode}
}
