// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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

import _ "unsafe"
import "sync/atomic"
import "github.com/go-netcore/core"

var callbackEvent core.A0

// CancellationToken struct, when create instance, default constructor 'Ctor()'
// must be called. This class must call the default constructor Ctor to initialize.
type CancellationToken struct {
	_isCancel atomic.Bool
	_event    *event
	_callback core.EVENT_A0
}

// Ctor is default constructor, when create
func (t *CancellationToken) Ctor() {
	t._event = &event{_mode: Manual, _signal: make(chan bool, 1)}
	t._callback = callbackEvent
}

// IsCancel is read-only property, indicate whether the current token has been cancelled.
func (t *CancellationToken) IsCancel() bool {
	return t._isCancel.Load()
}

// Register is Token cancellation event registration method, when the token is
// cancelled, the registered delegation will be executed in order
func (t *CancellationToken) Register(callback func(states []any), obj ...any) {
	t._callback = t._callback.Add(func() {
		callback(obj)
	})
}
