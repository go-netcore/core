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
	_ "unsafe"
)

// CancellationTokenSource is used to create CancellationToken instances
// and control them. This class must call the default constructor Ctor
// to initialize.
type CancellationTokenSource struct {
	_token  *CancellationToken
	_locker sync.Mutex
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
	if !t._token._isCancel.Swap(true) {
		t._token._event.Set()
		t._token._callback.Invoke()
	}
}

// CancelAfter a specified time, set the token to cancel state with
// a parameter of milliseconds.
func (t *CancellationTokenSource) CancelAfter(millisecond int) {
	if millisecond <= 0 {
		return
	}
	go func(s *CancellationTokenSource) {
		s._token._event.WaitOne(millisecond)
		s.Cancel()
	}(t)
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
			token.Register(func(a []any) {
				a[0].(*CancellationTokenSource).Cancel()
			}, r)
			r._token.Register(func(a []any) {
				ct := a[0].(*CancellationToken)
				if !ct.IsCancel() {
					ct._event.Set()
					ct._isCancel.Swap(true)
					ct._callback.Invoke()
				}
			}, token)
		}
	}
	return r
}
