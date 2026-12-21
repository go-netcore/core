// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

// **************************************************************************
//* Pseudo-thread pool
//*
//* Create by 18lii 2025-5-29
//*
//* Description:
//* 1. The global pool is the only executor for pseudo threads and does not
//*    reject work based on a global concurrency limit.
//*
//* 2. Local pools apply concurrency quotas and always lease their executors
//*    from the global pool. A local pool may optionally retain a bounded
//*    queue while every local lease is active.
//*
//* 3. Idle global executors are reclaimed according to the configured release
//*    interval and the idle worker limit, which reduces memory usage after
//*    traffic bursts without limiting active concurrency.
//*
//**************************************************************************

import (
	"sync"
	"time"
)

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/guid"
)

func init() {
	global = core.New[*ThreadQueueLocal]()
	go global.release()
}

var (
	global *ThreadQueueLocal
)

const (
	minLocalWorkPoolMax      int64 = 8
	minLocalWorkPoolInterval       = 5 * time.Second
	// DefaultWorkPoolMaxIdleWorkers is the default maximum number of idle
	// executors retained by a work pool.
	DefaultWorkPoolMaxIdleWorkers = 4096
)

// ThreadPoolStats is a concurrency-safe snapshot of a work pool. Active is the
// number of executors currently leased by the pool, Idle is the number of cached
// executors, and Queued is the number of local work items waiting for a lease.
// Rejected, Created and Reclaimed are monotonic counters for the pool lifetime.
type ThreadPoolStats struct {
	// MaxConcurrency is the maximum number of concurrent work items allowed by
	// the pool.
	MaxConcurrency int64
	// MaxIdleWorker is the maximum number of idle executors the pool retains.
	MaxIdleWorker int
	// QueueCapacity is the maximum number of local work items retained while all
	// local concurrency leases are active.
	QueueCapacity int
	// Active is the number of executors currently leased by the pool.
	Active int64
	// Idle is the number of cached idle executors.
	Idle int
	// Queued is the number of local work items waiting for a concurrency lease.
	Queued int
	// Rejected is the total number of work submissions rejected by the pool.
	Rejected uint64
	// Created is the total number of executors created by the pool.
	Created uint64
	// Reclaimed is the total number of idle executors stopped and reclaimed.
	Reclaimed uint64
	// Closed reports whether the pool has stopped accepting new work.
	Closed bool
}

type queuedWork struct {
	work   func(...any)
	catch  func(error)
	states []any
}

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

// SetWorkPoolMaxIdle limits the number of global executors retained while
// idle. The limit only affects cached workers; it never limits active work.
// Excess idle workers are stopped immediately. Values below one panic.
func SetWorkPoolMaxIdle(max int) {
	if max <= 0 {
		panic("work pool max idle worker must be greater than zero")
	}
	global.locker.Lock()
	global.maxIdle = max
	retired := global.trimIdleLocked()
	global.locker.Unlock()
	for _, executor := range retired {
		executor.requestStop()
	}
}

// GlobalWorkPoolStats returns a concurrency-safe snapshot of the global pool.
func GlobalWorkPoolStats() ThreadPoolStats {
	return global.Stats()
}

// QueueWorkItem enqueues a task in the global thread pool. The global pool has
// no concurrency limit and always accepts valid work. The Boolean return value
// is retained for source compatibility with local pools.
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
// max: The maximum number of concurrent work items allowed by this local pool.
// A non-positive value means no local limit. Positive values below 8 panic.
//
// The local pool is a concurrency quota over the global executor pool. It does
// not create or retain its own worker goroutines. Its queue capacity defaults to
// zero, which preserves the historical behavior of rejecting work immediately
// when every local lease is active. Use SetQueueCapacity to opt into a bounded
// queue and backpressure.
//
// interval is retained for source compatibility and is ignored by local pools.
func NewThreadQueueLocal(max int64, interval time.Duration) *ThreadQueueLocal {
	w := &ThreadQueueLocal{local: true}
	w._Ctor(max, interval)
	return w
}

// ThreadQueueLocal is a pseudo-thread work pool that leases executors from the
// shared global pool. The package-global instance has no concurrency limit;
// pools created by NewThreadQueueLocal enforce a local concurrency quota and
// may retain a bounded queue of pending work items.
type ThreadQueueLocal struct {
	max           int64
	maxIdle       int
	working       int64
	queueCapacity int
	queue         []queuedWork
	interval      time.Duration
	idle          []*thread
	locker        sync.Mutex
	local         bool
	closed        bool
	rejected      uint64
	created       uint64
	reclaimed     uint64
}

// Ctor initializes the pool with unlimited concurrency, the default idle-worker
// limit, and the default release interval. Use NewThreadQueueLocal to create a
// concurrency-limited local pool.
func (t *ThreadQueueLocal) Ctor() {
	t._Ctor(0, 0)
}

func (t *ThreadQueueLocal) _Ctor(max int64, interval time.Duration) {
	t.max = 1<<63 - 1
	t.maxIdle = DefaultWorkPoolMaxIdleWorkers
	t.working = 0
	t.queueCapacity = 0
	t.queue = nil
	t.interval = time.Second * 3600
	if interval > 0 && interval < minLocalWorkPoolInterval {
		panic("work pool max thread cannot be less than 5 seconds")
	}
	if interval >= minLocalWorkPoolInterval {
		t.interval = interval
	}
	t.idle = make([]*thread, 0)
	if (max < minLocalWorkPoolMax && max > 0) || max < 0 {
		panic("work pool max thread cannot be less than 8")
	}
	if max >= minLocalWorkPoolMax {
		t.max = max
	}
}

// SetQueueCapacity configures a bounded local queue. A positive value allows
// QueueWorkItem to retain at most that many work items while all local leases
// are active. Zero disables queueing and keeps the immediate-rejection behavior.
// Lowering the capacity never drops items that are already queued.
func (t *ThreadQueueLocal) SetQueueCapacity(capacity int) {
	if !t.local {
		panic("global work pool does not support a work queue")
	}
	if capacity < 0 {
		panic("work pool queue capacity cannot be negative")
	}
	t.locker.Lock()
	t.queueCapacity = capacity
	t.locker.Unlock()
}

// Close stops accepting new local work. Work already running or queued is
// allowed to finish. Close is idempotent. It does not stop the global executor
// pool, which is shared by every local pool.
func (t *ThreadQueueLocal) Close() {
	t.locker.Lock()
	t.closed = true
	t.locker.Unlock()
}

// IsClosed reports whether the pool has stopped accepting new work.
func (t *ThreadQueueLocal) IsClosed() bool {
	t.locker.Lock()
	defer t.locker.Unlock()
	return t.closed
}

// Stats returns a consistent snapshot of the pool counters.
func (t *ThreadQueueLocal) Stats() ThreadPoolStats {
	t.locker.Lock()
	defer t.locker.Unlock()
	return ThreadPoolStats{
		MaxConcurrency: t.max,
		MaxIdleWorker:  t.maxIdle,
		QueueCapacity:  t.queueCapacity,
		Active:         t.working,
		Idle:           len(t.idle),
		Queued:         len(t.queue),
		Rejected:       t.rejected,
		Created:        t.created,
		Reclaimed:      t.reclaimed,
		Closed:         t.closed,
	}
}

// QueueWorkItem enqueues a task in the global executor pool. For a local pool,
// a local concurrency lease is acquired before submitting to the global pool.
// When every lease is active, the work is either retained by the optional local
// queue or rejected according to the queue capacity.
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
	if t.local {
		return t.enqueueLocal(queuedWork{work: work, catch: catch, states: states})
	}

	t.locker.Lock()
	if t.closed {
		t.rejected++
		t.locker.Unlock()
		return false
	}
	t.locker.Unlock()

	e := t.get()
	if e == nil {
		return false
	}
	_, started := e.startWork(work, catch, states...)
	if !started {
		t.abandon(e)
		return false
	}
	return true
}

// enqueueLocal reserves an executor lease or places the work in the bounded
// local queue. Queueing does not consume a global executor until a lease becomes
// available, so a full local pool cannot create an unbounded worker fan-out.
func (t *ThreadQueueLocal) enqueueLocal(item queuedWork) bool {
	t.locker.Lock()
	if t.closed {
		t.rejected++
		t.locker.Unlock()
		return false
	}
	if t.working < t.max {
		t.working++
		t.locker.Unlock()
		if t.dispatchLocal(item) {
			return true
		}
		t.completeLocalLease()
		return false
	}
	if t.queueCapacity > 0 && len(t.queue) < t.queueCapacity {
		t.queue = append(t.queue, item)
		t.locker.Unlock()
		return true
	}
	t.rejected++
	t.locker.Unlock()
	return false
}

// dispatchLocal submits one work item while the caller already owns a local
// lease. The deferred completion transfers or releases that lease after the
// delegate exits, including panic unwinding.
func (t *ThreadQueueLocal) dispatchLocal(item queuedWork) bool {
	callback := func(args ...any) {
		defer t.completeLocalLease()
		item.work(args...)
	}
	e := global.get()
	if e == nil {
		return false
	}
	_, started := e.startWork(callback, item.catch, item.states...)
	if !started {
		global.abandon(e)
		return false
	}
	return true
}

// completeLocalLease transfers the finished lease to the next queued item, or
// releases it when the queue is empty. The transfer keeps the active count
// stable and avoids acquiring a second lock-protected lease for the same slot.
func (t *ThreadQueueLocal) completeLocalLease() {
	for {
		t.locker.Lock()
		if len(t.queue) == 0 {
			if t.working > 0 {
				t.working--
			}
			t.locker.Unlock()
			return
		}
		item := t.queue[0]
		t.queue[0] = queuedWork{}
		t.queue = t.queue[1:]
		t.locker.Unlock()

		if t.dispatchLocal(item) {
			return
		}
	}
}

// abandon removes an executor that could not start its dispatch from the pool
// accounting without putting a potentially aborted executor back into the idle
// list.
func (t *ThreadQueueLocal) abandon(p *thread) {
	if p == nil {
		return
	}
	t.locker.Lock()
	if t.working > 0 {
		t.working--
	}
	t.locker.Unlock()
	p.requestStop()
}

func (t *ThreadQueueLocal) new() *thread {
	e := &thread{
		_id:      guid.NewGuid().ToMicrosoftString(),
		_work:    make(chan *dispatch, 1),
		_event:   &event{_mode: Manual},
		_abort:   make(chan struct{}, 1),
		_dispose: t.dispose,
	}
	e._state.Store(Created)
	return e
}

func (t *ThreadQueueLocal) get() *thread {
	var e *thread
	t.locker.Lock()
	n := len(t.idle) - 1
	if n < 0 {
		t.working++
		t.created++
		t.locker.Unlock()
		e = t.new()
	} else {
		e = t.idle[n]
		e._event.Reset()
		t.working++
		t.idle[n] = nil
		t.idle = t.idle[:n]
		t.locker.Unlock()
	}
	return e
}

func (t *ThreadQueueLocal) release() {
	for {
		t.locker.Lock()
		interval := t.interval
		t.locker.Unlock()
		time.Sleep(interval)

		t.locker.Lock()
		now := time.Now()
		expired := 0
		for expired < len(t.idle) && now.Sub(t.idle[expired]._timestamp) > t.interval {
			expired++
		}
		retired := t.takeIdleLocked(expired)
		t.locker.Unlock()
		stopThreads(retired)
	}
}

func (t *ThreadQueueLocal) trimIdleLocked() []*thread {
	overflow := len(t.idle) - t.maxIdle
	if overflow <= 0 {
		return nil
	}
	return t.takeIdleLocked(overflow)
}

func (t *ThreadQueueLocal) takeIdleLocked(count int) []*thread {
	if count <= 0 {
		return nil
	}
	if count > len(t.idle) {
		count = len(t.idle)
	}
	retired := append([]*thread(nil), t.idle[:count]...)
	copy(t.idle, t.idle[count:])
	for i := len(t.idle) - count; i < len(t.idle); i++ {
		t.idle[i] = nil
	}
	t.idle = t.idle[:len(t.idle)-count]
	t.reclaimed += uint64(count)
	return retired
}

func stopThreads(threads []*thread) {
	for _, executor := range threads {
		if executor != nil {
			executor.requestStop()
		}
	}
}

func (t *ThreadQueueLocal) dispose(p *thread) {
	t.locker.Lock()
	if t.working > 0 {
		t.working--
	}
	p._timestamp = time.Now()
	if len(t.idle) >= t.maxIdle {
		t.reclaimed++
		t.locker.Unlock()
		p.requestStop()
		return
	}
	p._state.Store(Idle)
	t.idle = append(t.idle, p)
	t.locker.Unlock()
}
