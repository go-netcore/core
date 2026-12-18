// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

//***************************************************************************
//* Cancellation token
//*
//* Create by 18lii 2022-5-18
//*
//* Description:
//* Cancel token used for asynchronous task.
//*
//***************************************************************************

import (
	"sync"
	"sync/atomic"
)

type tokenCallback struct {
	id uint64
	fn func()
}

var cancelledTokenDone = func() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}()

// CancellationToken struct, when create instance, default constructor 'Ctor()'
// must be called. This class must call the default constructor Ctor to initialize.
type CancellationToken struct {
	_isCancel  atomic.Bool
	_done      chan struct{}
	_locker    sync.Mutex
	_nextID    uint64
	_callbacks []tokenCallback
}

// Ctor is default constructor, when create
func (t *CancellationToken) Ctor() {
	t._done = nil
	t._callbacks = make([]tokenCallback, 0)
}

// IsCancel is read-only property, indicate whether the current token has been cancelled.
func (t *CancellationToken) IsCancel() bool {
	return t._isCancel.Load()
}

// Done returns a channel that is closed when the token is cancelled.
func (t *CancellationToken) Done() <-chan struct{} {
	if t._isCancel.Load() {
		return cancelledTokenDone
	}
	t._locker.Lock()
	if t._done != nil {
		done := t._done
		t._locker.Unlock()
		return done
	}
	if t._isCancel.Load() {
		t._locker.Unlock()
		return cancelledTokenDone
	}
	done := make(chan struct{})
	t._done = done
	t._locker.Unlock()
	return done
}

// Register is Token cancellation event registration method, when the token is
// cancelled, the registered delegation will be executed in order.
//
// If the token has already been cancelled, callback is executed immediately.
func (t *CancellationToken) Register(callback func(states []any), obj ...any) {
	t.RegisterDisposable(callback, obj...)
}

// RegisterDisposable registers a cancellation callback and returns a function
// that removes the callback. The returned function is idempotent and must be
// called when the callback's lifetime ends.
//
// If the token has already been cancelled, callback is executed immediately and
// the returned function is a no-op.
func (t *CancellationToken) RegisterDisposable(callback func(states []any), obj ...any) func() {
	if callback == nil {
		return func() {}
	}
	fn := func() { callback(obj) }

	t._locker.Lock()
	if t._isCancel.Load() {
		t._locker.Unlock()
		fn()
		return func() {}
	}
	t._nextID++
	id := t._nextID
	t._callbacks = append(t._callbacks, tokenCallback{id: id, fn: fn})
	t._locker.Unlock()

	return func() {
		t._locker.Lock()
		for i := range t._callbacks {
			if t._callbacks[i].id == id {
				copy(t._callbacks[i:], t._callbacks[i+1:])
				t._callbacks[len(t._callbacks)-1] = tokenCallback{}
				t._callbacks = t._callbacks[:len(t._callbacks)-1]
				break
			}
		}
		t._locker.Unlock()
	}
}

func (t *CancellationToken) cancel() bool {
	t._locker.Lock()
	if t._isCancel.Load() {
		t._locker.Unlock()
		return false
	}
	t._isCancel.Store(true)
	callbacks := t._callbacks
	t._callbacks = nil
	done := t._done
	t._done = nil
	if done != nil {
		close(done)
	}
	t._locker.Unlock()

	// 先唤醒等待 Done 的调用方，再执行用户回调。回调表已经脱离锁，
	// 因此回调内部再次 Register、Cancel 或 Dispose 不会死锁。
	for _, callback := range callbacks {
		callback.fn()
	}
	return true
}
