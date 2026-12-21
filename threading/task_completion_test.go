// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestTaskCancellationDoesNotCompleteBeforeDelegateExits(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	source := NewCancellationTokenSource()
	task := RunTask(func(...any) {
		close(started)
		<-release
	}, source.Token())

	<-started
	source.Cancel()
	waitDone := make(chan struct{})
	go func() {
		task.Wait()
		close(waitDone)
	}()

	select {
	case <-waitDone:
		t.Fatal("Wait returned while the task delegate was still running")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	select {
	case <-waitDone:
	case <-time.After(time.Second):
		t.Fatal("Wait did not return after the canceled delegate exited")
	}
	if !task.IsCanceled() {
		t.Fatal("task was not marked canceled after cancellation and delegate exit")
	}
}

func TestTaskPanicRetainsError(t *testing.T) {
	task := RunTask(func(...any) {
		panic("boom")
	}, nil)
	task.Wait()

	if !task.IsCanceled() {
		t.Fatal("panicked task should enter the failed state")
	}
	failed, ok := task.(TaskWithError)
	if !ok {
		t.Fatal("panicked task does not implement TaskWithError")
	}
	if err := failed.Error(); err == nil {
		t.Fatal("panicked task did not retain its panic error")
	}
}

func TestCanceledTaskDoesNotStartDelegate(t *testing.T) {
	source := NewCancellationTokenSource()
	source.Cancel()

	var executed atomic.Bool
	task := NewTask(func(...any) {
		executed.Store(true)
	})
	task.Start(source.Token())
	task.Wait()

	if executed.Load() {
		t.Fatal("delegate ran after the task was canceled before start")
	}
	if !task.IsCanceled() {
		t.Fatal("task canceled before start was not marked canceled")
	}
	if failed, ok := task.(TaskWithError); ok && failed.Error() != nil {
		t.Fatalf("pure cancellation exposed an error: %v", failed.Error())
	}
}

func TestCanceledResultTaskDoesNotBlock(t *testing.T) {
	source := NewCancellationTokenSource()
	source.Cancel()
	task := NewTaskAny(func(...any) int { return 42 })
	task.Start(source.Token())

	done := make(chan struct{})
	go func() {
		_ = task.Result()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Result remained blocked after cancellation before start")
	}
	if !task.IsCanceled() {
		t.Fatal("result task canceled before start was not marked canceled")
	}
}

func TestContinueWithTaskWaitsForSourceDelegate(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	sourceToken := NewCancellationTokenSource()
	source := RunTask(func(...any) {
		close(started)
		<-release
	}, sourceToken.Token())
	var continued atomic.Bool
	next := ContinueWithTask(source, func(error) Task {
		continued.Store(true)
		return CompletedTask()
	})

	<-started
	sourceToken.Cancel()
	if next.IsCompleted() || next.IsCanceled() {
		t.Fatal("continuation finished before the canceled source delegate exited")
	}

	close(release)
	next.Wait()
	if !continued.Load() {
		t.Fatal("continuation delegate did not run after the source delegate exited")
	}
	if next.IsCanceled() {
		t.Fatal("continuation did not recover the source cancellation")
	}
}

func TestThreadSecondStartIsIgnored(t *testing.T) {
	var count atomic.Int32
	th := NewThread(func() {
		count.Add(1)
	})
	th.Start(nil)
	th.Start(nil)
	th.Join(1000)

	if got := count.Load(); got != 1 {
		t.Fatalf("delegate executed %d times, want 1", got)
	}
}

func TestThreadAbortImmediatelyAfterStartRetires(t *testing.T) {
	for i := 0; i < 500; i++ {
		th := NewThread(func() {})
		th.Start(nil)
		th.Abort()
		th.Join(1000)

		state := th.ThreadState()
		if state == Running || state == WaitSleepJoin {
			t.Fatalf("iteration %d: thread remained active after Abort, state=%d", i, state)
		}
	}
}

func TestPooledDispatchReuseKeepsCompletionSignals(t *testing.T) {
	pool := NewThreadQueueLocal(8, time.Hour)
	for i := 0; i < 5000; i++ {
		done := make(chan struct{})
		if !pool.QueueWorkItem(func(...any) { close(done) }, nil) {
			t.Fatalf("iteration %d: work was rejected", i)
		}
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: completion signal was lost", i)
		}
	}
}

func TestRunTaskWithErrorStillRetainsErrorAfterTaskCompletion(t *testing.T) {
	expected := errors.New("expected failure")
	task := RunTaskWithError(func(...any) error {
		return expected
	}, nil)
	task.Wait()

	failed, ok := task.(TaskWithError)
	if !ok {
		t.Fatal("failed task does not implement TaskWithError")
	}
	if !errors.Is(failed.Error(), expected) {
		t.Fatalf("Error() = %v, want %v", failed.Error(), expected)
	}
}
