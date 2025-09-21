// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package threading

// **************************************************************************
//* Pseudo-thread pool
//*
//* Create by 18lii 2025-5-29
//*
//* Description:
//* 1. Global pool and local pool are used for current limiting/peak shaving
//*    of high-frequency operations.
//*
//* 2. The global pool is listed using the static method QueueWorkItem.
//*
//* 3. The local pool obtains thread pool localized instances through
//*    the NewThreadQueueLocal
//*
//* 4. Asynchronous operation pooling can reduce memory usage, and setting
//*    max appropriately can reduce CPU load for high-frequency operations.
//*
//***************************************************************************

import (
	"sync"
	"time"
)

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/guid"
)

func init() {
	//str := "Ctor"
	//fmt.Println(hex.EncodeToString([]byte(str)))
	global = core.New[*ThreadQueueLocal]()
	go global.release()
}

var (
	cache  sync.Pool
	global *ThreadQueueLocal
)

// SetWorkPoolMaxThread set the maximum number of threads that the pseudo thread pool can
// accommodate, which defaults to 1<<63-1 (approximately infinite) and can be set multiple
// times.
//
// keep the last set value (thread safe).
func SetWorkPoolMaxThread(count int64) {
	global.locker.Lock()
	defer global.locker.Unlock()
	global.max = count
}

// SetWorkPoolTimeout set timeout for wait thread, after reaching the upper limit of the
// pseudo thread pool, the default waiting time for available threads is 1000ms.
//
// keep the last set value (thread safe).
//func SetWorkPoolTimeout(t time.Duration) {
//	global.locker.Lock()
//	defer global.locker.Unlock()
//	global.timeout = t
//}

// SetWorkPoolReleaseInterval set the interval for releasing idle threads,
// When the time interval between the last usage timestamp of the thread
// and the current time is equal to 't', the idle thread will be released;
//
// keep the last set value (thread safe).
//
// Caution: When the value is set to less than 300 seconds, the default
// value of 3600 seconds will be used.
func SetWorkPoolReleaseInterval(t time.Duration) {
	global.locker.Lock()
	defer global.locker.Unlock()
	if t < 300*time.Second {
		t = 300 * time.Second
	}
	global.interval = t
}

// QueueWorkItem for listing tasks in the global thread pool will manage the
// pseudo threads created by this method. If the thread pool capacity reaches
// its limit, the SetWorkPoolTimeout method will be blocked for the set time
// and return a Boolean value indicating whether the listing was successful,
// The default thread pool capacity is 1<<63-1, Can be set through the
// SetWorkPoolMaxThread method (thread safe).
//
// work: Task delegation to be executed;
//
// state: Practical parameters required for 'work' delegation;
//
// catch: Error capture delegation (can be empty).
func QueueWorkItem(work func(states ...any), catch func(error), states ...any) bool {
	return global.QueueWorkItem(work, catch, states...)
}

// NewThreadQueueLocal crate local thread, The thread pool capacity can be
// set through the 'max' parameter.
//
// max: The maximum number of threads that can be accommodated in a pseudo
// thread pool, default is 1<<63-1.
//
// default waiting time for available threads is 1000ms
//
// interval: Idle thread release interval, default is 3600 seconds.
func NewThreadQueueLocal(max int64, interval time.Duration) *ThreadQueueLocal {
	w := &ThreadQueueLocal{local: true}
	w._Ctor(max, interval)
	go w.release()
	return w
}

type ThreadQueueLocal struct {
	max      int64
	working  int64
	waiting  chan *thread
	interval time.Duration
	idle     []*thread
	locker   sync.Mutex
	local    bool
}

func (t *ThreadQueueLocal) Ctor() {
	t._Ctor(0, 0)
}

func (t *ThreadQueueLocal) _Ctor(max int64, interval time.Duration) {
	t.max = 1<<63 - 1
	t.working = 0
	t.waiting = make(chan *thread, 1)
	t.interval = time.Second * 3600
	t.idle = make([]*thread, 0)
	if max > 0 {
		t.max = max
	}
	if interval > 0 {
		t.interval = interval
	}
}

// QueueWorkItem enqueue task to thread pool, the pseudo threads created by this
// method will be managed by the global thread pool. If the thread pool capacity
// reaches the upper limit, it will block the set timeout and return a Boolean
// value indicating whether the enqueue is successful.
//
// work: Task delegation to be executed;
//
// state: Practical parameters required for 'work' delegation;
//
// catch: Error capture delegation (can be empty).
func (t *ThreadQueueLocal) QueueWorkItem(work func(...any), catch func(error), states ...any) bool {
	if work == nil {
		panic("thread callback cannot be nil")
	}
	e := t.get(work)
	if e == nil {
		return false
	}
	e.StartParameterized(catch, states...)
	return true
}

func (t *ThreadQueueLocal) new() *thread {
	if obj := cache.Get(); obj != nil {
		return obj.(*thread)
	}
	e := &thread{
		_id: guid.NewGuid().ToMicrosoftString(),
		_work: make(chan struct {
			states  []any
			catcher func(err error)
		}, 1),
		_event:   &event{_mode: Manual, _signal: make(chan bool, 1)},
		_abort:   make(chan struct{}),
		_dispose: t.dispose,
	}
	e._state.Store(Created)
	return e
}

func (t *ThreadQueueLocal) get(callback func(...any)) *thread {
	var e *thread
	t.locker.Lock()
	n := len(t.idle) - 1
	if n < 0 {
		if t.working < t.max {
			t.working++
			t.locker.Unlock()
			//当为本地池，并且无空闲线程时，尝试从全局空闲队列获取线程
			if t.local {
				e = global.get(callback)
			} else {
				e = t.new()
			}
		} else {
			return nil
		}
	} else {
		e = t.idle[n]
		e._event = &event{_mode: Manual, _signal: make(chan bool, 1)}
		t.working++
		t.idle[n] = nil
		t.idle = t.idle[:n]
		t.locker.Unlock()
	}
	e._task = callback
	return e
}

func (t *ThreadQueueLocal) release() {
	for {
		time.Sleep(t.interval)
		t.locker.Lock()
		now := time.Now()
		m := len(t.idle)
		n := 0
		idl := t.idle
		var tmp []*thread
		for n < m && now.Sub(idl[n]._timestamp) > t.interval {
			n++
		}
		tmp = append(tmp[:0], idl[:n]...)
		if n > 0 {
			i := copy(idl, idl[n:])
			for n = i; n < m; n++ {
				idl[n] = nil
			}
			t.idle = idl[:i]
		}
		t.locker.Unlock()
		for i, _ := range tmp {
			e := tmp[i]
			tmp[i].Abort()
			tmp[i] = nil
			cache.Put(e)
		}
	}
}

func (t *ThreadQueueLocal) dispose(p *thread) {
	//伪线程完成后，若已达到线程数量上限，则将线程对象写入等待通道，否则置入空闲队列
	//p._event = nil
	t.locker.Lock()
	defer t.locker.Unlock()
	t.working--
	p._timestamp = time.Now()
	p._task = nil
	p._state.Store(Idle)
	t.idle = append(t.idle, p)
}
