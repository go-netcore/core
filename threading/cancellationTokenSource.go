// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package threading

//***************************************************************************
//* Cancellation token source
//*
//* Create by 18lii 2022-5-18
//*
//* Description:
//* 1. Definition of cancellation token source.
//* 2. Definition of token association method.
//***************************************************************************

import (
	"sync"
	"time"
	_ "unsafe"
)

// CancellationTokenSource is used to create CancellationToken instances
// and control them. This class must call the default constructor Ctor
// to initialize.
type CancellationTokenSource struct {
	_token       *CancellationToken
	_locker      sync.Mutex
	_timer       *time.Timer
	_disposables []func()
	_disposed    bool
}

func (t *CancellationTokenSource) Ctor() {
	t._token = &CancellationToken{}
	t._token.Ctor()
}

// Token get cancellation token.
func (t *CancellationTokenSource) Token() *CancellationToken {
	return t._token
}

// Cancel set the token to cancel status.
func (t *CancellationTokenSource) Cancel() {
	t._token.cancel()
	t.StopAfter()
}

// CancelAfter a specified time, set the token to cancel state with
// a parameter of milliseconds.
func (t *CancellationTokenSource) CancelAfter(millisecond int) {
	if millisecond <= 0 {
		return
	}
	t._locker.Lock()
	defer t._locker.Unlock()
	if t._disposed || t._token.IsCancel() {
		return
	}
	if t._timer != nil {
		t._timer.Stop()
		t._timer = nil
	}
	t._timer = time.AfterFunc(time.Duration(millisecond)*time.Millisecond, t.Cancel)
}

// StopAfter stops the timer started by CancelAfter without cancelling the token.
// It is safe to call multiple times and after the timer has already fired.
func (t *CancellationTokenSource) StopAfter() {
	t._locker.Lock()
	timer := t._timer
	t._timer = nil
	t._locker.Unlock()
	if timer != nil {
		timer.Stop()
	}
}

// Dispose releases resources owned by the source, including the timer and
// links registered on parent tokens. It does not cancel the token itself.
// Dispose is idempotent and safe to call concurrently with Cancel.
func (t *CancellationTokenSource) Dispose() {
	t.StopAfter()

	t._locker.Lock()
	if t._disposed {
		t._locker.Unlock()
		return
	}
	t._disposed = true
	disposables := t._disposables
	t._disposables = nil
	t._locker.Unlock()

	for _, dispose := range disposables {
		dispose()
	}
}

// NewCancellationTokenSource create instance of cancellation token source
func NewCancellationTokenSource() *CancellationTokenSource {
	r := &CancellationTokenSource{}
	r.Ctor()
	return r
}

// CreateLinkedTokenSource create an associated token source, if any token in
// the new token source and its associated tokens is cancelled, all tokens will
// be cancelled.
func CreateLinkedTokenSource(tokens ...*CancellationToken) *CancellationTokenSource {
	r := &CancellationTokenSource{}
	r.Ctor()
	for _, token := range tokens {
		if token != nil {
			dispose := token.RegisterDisposable(func(a []any) {
				a[0].(*CancellationTokenSource).Cancel()
			}, r)
			r._disposables = append(r._disposables, dispose)
		}
	}
	return r
}
