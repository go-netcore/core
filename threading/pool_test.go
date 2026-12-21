// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"testing"
	"time"
)

func TestThreadPoolFullCapacityDoesNotDeadlock(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	for i := 0; i < 8; i++ {
		if !pool.QueueWorkItem(func(...any) {
			started <- struct{}{}
			<-release
		}, nil) {
			t.Fatalf("work item %d should be accepted", i)
		}
	}
	for i := 0; i < 8; i++ {
		<-started
	}

	accepted := make(chan bool, 1)
	go func() {
		accepted <- pool.QueueWorkItem(func(...any) {}, nil)
	}()
	select {
	case ok := <-accepted:
		if ok {
			t.Fatal("second work item should be rejected at capacity")
		}
	case <-time.After(time.Second):
		t.Fatal("full pool path deadlocked")
	}
	close(release)
}

func TestThreadPoolLocalCapacityIsReusable(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	for i := 0; i < 10; i++ {
		done := make(chan struct{})
		if !pool.QueueWorkItem(func(...any) { close(done) }, nil) {
			t.Fatalf("work item %d was rejected after the pool became idle", i)
		}
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("work item %d did not complete", i)
		}
		waitForLocalPoolIdle(t, pool)
	}
}

func TestThreadPoolLocalRejectsOnlyWhileAtCapacity(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	started := make(chan struct{}, 8)
	release := make(chan struct{})
	for i := 0; i < 8; i++ {
		if !pool.QueueWorkItem(func(...any) {
			started <- struct{}{}
			<-release
		}, nil) {
			t.Fatalf("work item %d should be accepted", i)
		}
	}
	for i := 0; i < 8; i++ {
		<-started
	}
	if pool.QueueWorkItem(func(...any) {}, nil) {
		t.Fatal("work item should be rejected while all local leases are active")
	}
	close(release)
	waitForLocalPoolIdle(t, pool)
	if !pool.QueueWorkItem(func(...any) {}, nil) {
		t.Fatal("work item should be accepted after local leases are returned")
	}
}

func waitForLocalPoolIdle(t *testing.T, pool *ThreadQueueLocal) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		pool.locker.Lock()
		working := pool.working
		pool.locker.Unlock()
		if working == 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("local pool leases were not returned")
}

func TestGlobalWorkPoolHasNoConcurrencyLimit(t *testing.T) {
	const workers = 64
	started := make(chan struct{}, workers)
	release := make(chan struct{})
	for i := 0; i < workers; i++ {
		if !QueueWorkItem(func(...any) {
			started <- struct{}{}
			<-release
		}, func(error) {}) {
			t.Fatalf("global work item %d was rejected", i)
		}
	}
	for i := 0; i < workers; i++ {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of %d global work items started", i, workers)
		}
	}
	close(release)
}

func TestPooledExecutorsDoNotRetainTaskCallbacks(t *testing.T) {
	globalDone := make(chan struct{})
	if !QueueWorkItem(func(...any) {
		close(globalDone)
	}, nil) {
		t.Fatal("global work item was rejected")
	}
	select {
	case <-globalDone:
	case <-time.After(time.Second):
		t.Fatal("global work item did not complete")
	}
	waitForGlobalPoolActive(t, 0)
	assertIdleExecutorsHaveNoTask(t)

	task := RunTask(func(...any) {}, nil)
	task.Wait()
	waitForGlobalPoolActive(t, 0)
	assertIdleExecutorsHaveNoTask(t)

	pool := NewThreadQueueLocal(8, time.Hour)
	localDone := make(chan struct{})
	if !pool.QueueWorkItem(func(...any) {
		close(localDone)
	}, nil) {
		t.Fatal("local work item was rejected")
	}
	select {
	case <-localDone:
	case <-time.After(time.Second):
		t.Fatal("local work item did not complete")
	}
	waitForLocalPoolIdle(t, pool)
	waitForGlobalPoolActive(t, 0)
	assertIdleExecutorsHaveNoTask(t)
}

func assertIdleExecutorsHaveNoTask(t *testing.T) {
	t.Helper()
	global.locker.Lock()
	defer global.locker.Unlock()
	if len(global.idle) == 0 {
		t.Fatal("expected at least one idle executor")
	}
	for index, executor := range global.idle {
		if executor != nil && executor._task != nil {
			t.Fatalf("idle executor %d retained a task callback", index)
		}
	}
}

func TestLocalWorkPoolRejectsBelowMinimum(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewThreadQueueLocal(7, 0) should panic")
		}
	}()
	NewThreadQueueLocal(7, 0)
}

func TestLocalWorkPoolQueueTransfersLeaseAndReportsStats(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	pool.SetQueueCapacity(2)

	started := make(chan struct{}, 8)
	release := make(chan struct{})
	done := make(chan struct{}, 10)
	for i := 0; i < 8; i++ {
		if !pool.QueueWorkItem(func(...any) {
			started <- struct{}{}
			<-release
			done <- struct{}{}
		}, nil) {
			t.Fatalf("active work item %d should be accepted", i)
		}
	}
	for i := 0; i < 8; i++ {
		<-started
	}
	for i := 0; i < 2; i++ {
		if !pool.QueueWorkItem(func(...any) {
			done <- struct{}{}
		}, nil) {
			t.Fatalf("queued work item %d should be accepted", i)
		}
	}
	if pool.QueueWorkItem(func(...any) {}, nil) {
		t.Fatal("work item beyond the bounded queue should be rejected")
	}

	stats := pool.Stats()
	if stats.Active != 8 || stats.Queued != 2 || stats.QueueCapacity != 2 {
		t.Fatalf("unexpected saturated stats: %+v", stats)
	}
	if stats.Rejected != 1 {
		t.Fatalf("Rejected = %d, want 1", stats.Rejected)
	}

	close(release)
	for i := 0; i < 10; i++ {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("only %d of 10 work items completed", i)
		}
	}
	waitForLocalPoolIdle(t, pool)

	stats = pool.Stats()
	if stats.Active != 0 || stats.Queued != 0 {
		t.Fatalf("leases or queue leaked after completion: %+v", stats)
	}
}

func TestLocalWorkPoolCloseRejectsNewWorkAndDrainsQueue(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	pool.SetQueueCapacity(1)

	started := make(chan struct{}, 8)
	release := make(chan struct{})
	queuedDone := make(chan struct{}, 1)
	for i := 0; i < 8; i++ {
		if !pool.QueueWorkItem(func(...any) {
			started <- struct{}{}
			<-release
		}, nil) {
			t.Fatalf("active work item %d should be accepted", i)
		}
	}
	for i := 0; i < 8; i++ {
		<-started
	}
	if !pool.QueueWorkItem(func(...any) {
		queuedDone <- struct{}{}
	}, nil) {
		t.Fatal("queued work item should be accepted before Close")
	}

	pool.Close()
	if !pool.IsClosed() {
		t.Fatal("pool should report closed")
	}
	if pool.QueueWorkItem(func(...any) {}, nil) {
		t.Fatal("closed pool accepted new work")
	}
	if stats := pool.Stats(); stats.Rejected != 1 || !stats.Closed {
		t.Fatalf("unexpected closed stats: %+v", stats)
	}

	close(release)
	select {
	case <-queuedDone:
	case <-time.After(2 * time.Second):
		t.Fatal("queued work was not drained after Close")
	}
	waitForLocalPoolIdle(t, pool)
	if stats := pool.Stats(); stats.Active != 0 || stats.Queued != 0 {
		t.Fatalf("closed pool leaked leases or queued work: %+v", stats)
	}
}

func TestGlobalWorkPoolIdleWorkersAreCapped(t *testing.T) {
	previous := GlobalWorkPoolStats().MaxIdleWorker
	SetWorkPoolMaxIdle(8)
	defer SetWorkPoolMaxIdle(previous)

	const workers = 64
	started := make(chan struct{}, workers)
	release := make(chan struct{})
	done := make(chan struct{}, workers)
	before := GlobalWorkPoolStats()
	for i := 0; i < workers; i++ {
		if !QueueWorkItem(func(...any) {
			started <- struct{}{}
			<-release
			done <- struct{}{}
		}, nil) {
			t.Fatalf("global work item %d was rejected", i)
		}
	}
	for i := 0; i < workers; i++ {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of %d global work items started", i, workers)
		}
	}
	close(release)
	for i := 0; i < workers; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of %d global work items completed", i, workers)
		}
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stats := GlobalWorkPoolStats()
		if stats.Idle <= 8 && stats.Reclaimed > before.Reclaimed {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("idle workers were not capped: %+v", GlobalWorkPoolStats())
}

func TestGlobalWorkPoolMaxIdleRejectsNonPositive(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("SetWorkPoolMaxIdle(0) should panic")
		}
	}()
	SetWorkPoolMaxIdle(0)
}

func TestLocalWorkPoolRejectsNegativeQueueCapacity(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	defer func() {
		if recover() == nil {
			t.Fatal("SetQueueCapacity(-1) should panic")
		}
	}()
	pool.SetQueueCapacity(-1)
}
