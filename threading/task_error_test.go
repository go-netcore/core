// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"errors"
	"testing"
	"time"
)

func TestRunTaskWithErrorRecordsErrorAndUnblocksWait(t *testing.T) {
	expected := errors.New("write failed")
	task := RunTaskWithError(func(...any) error {
		return expected
	}, nil)

	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Wait remained blocked after a task returned an error")
	}
	if !task.IsCanceled() {
		t.Fatal("a failed task should be marked as canceled")
	}
	withError, ok := task.(TaskWithError)
	if !ok {
		t.Fatal("RunTaskWithError task does not implement TaskWithError")
	}
	if err := withError.Error(); !errors.Is(err, expected) {
		t.Fatalf("Error() = %v, want %v", err, expected)
	}
}

func TestRunTaskWithErrorCompletesSuccessfullyWithoutError(t *testing.T) {
	task := RunTaskWithError(func(...any) error {
		return nil
	}, nil)
	task.Wait()
	if task.IsCanceled() {
		t.Fatal("a successful task should not be canceled")
	}
	withError, ok := task.(TaskWithError)
	if !ok {
		t.Fatal("RunTaskWithError task does not implement TaskWithError")
	}
	if err := withError.Error(); err != nil {
		t.Fatalf("Error() = %v, want nil", err)
	}
}

func TestTaskFinallyRunsAfterSuccess(t *testing.T) {
	finalized := make(chan struct{})
	task := RunTask(func(...any) {}, nil).Finally(func(...any) {
		close(finalized)
	})
	task.Wait()

	select {
	case <-finalized:
	case <-time.After(time.Second):
		t.Fatal("finally delegate did not run after success")
	}
	if task.IsCanceled() {
		t.Fatal("finally task inherited a canceled state from a successful source")
	}
}

func TestTaskFinallyRunsAfterErrorAndPreservesError(t *testing.T) {
	expected := errors.New("endpoint failed")
	finalized := make(chan struct{})
	task := RunTaskWithError(func(...any) error {
		return expected
	}, nil).Finally(func(...any) {
		close(finalized)
	})
	task.Wait()

	select {
	case <-finalized:
	case <-time.After(time.Second):
		t.Fatal("finally delegate did not run after failure")
	}
	if !task.IsCanceled() {
		t.Fatal("finally task did not inherit the source failure state")
	}
	failed, ok := task.(TaskWithError)
	if !ok {
		t.Fatal("finally task does not expose TaskWithError")
	}
	if err := failed.Error(); !errors.Is(err, expected) {
		t.Fatalf("Error() = %v, want %v", err, expected)
	}
}

func TestTaskFinallyRunsAfterCancellation(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	source := NewCancellationTokenSource()
	finalized := make(chan struct{})
	task := RunTask(func(...any) {
		close(started)
		<-release
	}, source.Token()).Finally(func(...any) {
		close(finalized)
	})
	<-started
	source.Cancel()

	select {
	case <-finalized:
		t.Fatal("finally delegate ran before the canceled delegate exited")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	task.Wait()

	select {
	case <-finalized:
	case <-time.After(time.Second):
		t.Fatal("finally delegate did not run after cancellation")
	}
	if !task.IsCanceled() {
		t.Fatal("finally task did not inherit the source cancellation state")
	}
}

func TestTaskFinallyRunsAfterPanic(t *testing.T) {
	finalized := make(chan struct{})
	source := NewTask(func(...any) {
		panic("endpoint panic")
	}).Catch(func(error) {})
	source.Start(nil)
	task := source.Finally(func(...any) {
		close(finalized)
	})
	task.Wait()

	select {
	case <-finalized:
	case <-time.After(time.Second):
		t.Fatal("finally delegate did not run after panic")
	}
	if !task.IsCanceled() {
		t.Fatal("finally task did not inherit the source panic state")
	}
}

func TestTaskFinallyDoesNotRequireWorker(t *testing.T) {
	finalized := make(chan struct{})
	task := CompletedTask().Finally(func(...any) {
		close(finalized)
	})
	task.Wait()

	select {
	case <-finalized:
	case <-time.After(time.Second):
		t.Fatal("finally delegate required a work pool worker")
	}
}

func TestTaskCancellationDoesNotStopReusedExecutor(t *testing.T) {
	for i := 0; i < 200; i++ {
		source := NewCancellationTokenSource()
		ran := make(chan struct{})
		task := RunTask(func(...any) {
			close(ran)
		}, source.Token())
		<-ran
		source.Cancel()
		task.Wait()

		nextRan := make(chan struct{})
		next := RunTask(func(...any) {
			close(nextRan)
		}, nil)
		select {
		case <-nextRan:
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: cancellation stopped the reused executor", i)
		}
		next.Wait()
		if next.IsCanceled() {
			t.Fatalf("iteration %d: a successful reused task was canceled", i)
		}
	}
}
