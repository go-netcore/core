// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	"sync"
	"sync/atomic"
	"time"
)

// WaitHandle provides operations of wait-handle.
type WaitHandle interface {
	// WaitOne waits for a signal, blocks until a signal is received or
	// timeout, and returns a boolean value indicating whether the signal
	// is valid. Both valid and invalid signals are treated as signals.
	//
	// Parameter 'millisecond' is timeout setting
	//
	// If a signal is received within the timeout period, return signal;
	// otherwise, return false. If the timeout value is less than 0, it
	// means waiting indefinitely for a signal. When the value is 0, it
	// indicates an immediate timeout, and false is returned.
	WaitOne(millisecond int) <-chan bool
}

// WaitAny wait for any signal, keep blocking. The return value is
// whether the signal is valid;
//
// Both valid/invalid signals are considered as having a signal.
//
// 'handles' is wait handle collection;
//
// 'millisecond' is timeout setting, in milliseconds.
func WaitAny(handles []WaitHandle, millisecond int) bool {
	ok := make(chan bool, 1)
	ch := make(chan struct{}, len(handles)-1)
	for _, handle := range handles {
		if handle == nil {
			continue
		}
		go func(h WaitHandle, o chan bool, c chan struct{}, size int) {
			select {
			case o <- <-h.WaitOne(millisecond):
				for i := 0; i < size-1; i++ {
					c <- struct{}{}
				}
				return
			case <-c:
				return
			}
		}(handle, ok, ch, len(handles))
	}
	return <-ok
}

// WaitAll wait for all signal, keep blocking. The return value is
// whether the signal is valid;
//
// Both valid/invalid signals are considered as having a signal.
//
// 'handles' is wait handle collection;
//
// 'millisecond' is timeout setting, in milliseconds.
func WaitAll(handles []WaitHandle, millisecond int) bool {
	size := len(handles)
	all := make(chan bool, size)     /* 创建等待句柄信号队列 */
	for _, handle := range handles { /* 遍历等待句柄集合 */
		if handle == nil {
			continue
		}
		go func(h WaitHandle, e chan bool) {
			all <- <-h.WaitOne(millisecond) /* 协程委托等待句柄有信号，并入列 */
		}(handle, all)
	}

	count := 0 /* 初始化有信号的等待句柄数量 */
	for {
		select {
		case <-all:
			count++ /* 有信号时，完成数自增 */
			if count == size {
				return true /* 当完成数与等待句柄集合元素数一致时，全部完成标识入列 */
			}
		case <-time.After(time.Millisecond * time.Duration(millisecond)):
			return false
		}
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
	// WaitOne waits for a signal, blocks until a signal is received or
	// timeout, and returns a boolean value indicating whether the signal
	// is valid. Both valid and invalid signals are treated as signals.
	//
	// Parameter 'millisecond' is timeout setting
	//
	// If a signal is received within the timeout period, return signal;
	// otherwise, return false. If the timeout value is less than 0, it
	// means waiting indefinitely for a signal. When the value is 0, it
	// indicates an immediate timeout, and false is returned.
	WaitOne(millisecond int) <-chan bool
	// Set the semaphore to signal, the signal is valid
	Set()
	// Reset the semaphore to signal, the signal is invalid
	Reset()
}

type event struct {
	_mode   WaitHandleResetMode
	_signal chan bool
	_state  atomic.Bool
	_locker sync.Mutex
}

func (t *event) WaitOne(millisecond int) <-chan bool {
	t._locker.Lock()
	defer t._locker.Unlock()
	if t._state.Load() { /* 判断信号量当前的状态 */
		if t._mode {
			t._state.Swap(false)
		} else {
			r := make(chan bool, 1)
			r <- true
			return r /* 自动模式，有信号，则直接返回true */
		}
	}
	if millisecond < 0 { /* 判断超时参数是否有效 */
		signaled := <-t._signal /* timeout无效时，等待句柄通道消息，由Set()或Reset()方法提供 */
		if signaled {           /* 判断句柄通道中消息的布尔值 */
			if t._mode {
				t._state.Swap(false) /* 若当前信号量为自动模式，则对信号量的状态进行复位 */
			}
		}
		r := make(chan bool, 1)
		r <- signaled
		return r /* 返回信号量等待结果 */
	} else {
		select {
		case signaled := <-t._signal: /* 等待句柄消息通道，由Set()或Reset()方法提供 */
			if signaled {
				if t._mode {
					t._state.Swap(false)
				}
			}
			r := make(chan bool, 1)
			r <- signaled
			return r
		case <-time.After(time.Millisecond * time.Duration(millisecond)): /* 等待取消令牌超时信号 */
			if t._mode {
				t._state.Swap(false)
			}
			r := make(chan bool, 1)
			r <- false
			return r
		}
	}
}

func (t *event) Set() {
	t._state.Store(true)
	select {
	case <-t._signal:
	default:
		t._signal <- true
	}
}

func (t *event) Reset() {
	t._state.Store(false)
	select {
	case <-t._signal:
	default:
		t._signal <- false
	}
}

// CreateEventWaitHandle create a waiting handle instance, parameter 'mode' is waiting mode,
// auto or manual.
func CreateEventWaitHandle(mode WaitHandleResetMode) EventWaitHandle {
	return &event{_mode: mode, _signal: make(chan bool, 1)}
}
