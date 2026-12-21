// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"errors"
	"testing"
	"time"
)

func TestContinueWithTaskReceivesFailureAndCanRecover(t *testing.T) {
	expected := errors.New("source failed")
	seen := make(chan error, 1)
	source := RunTaskWithError(func(...any) error {
		return expected
	}, nil)
	task := ContinueWithTask(source, func(err error) Task {
		seen <- err
		return CompletedTask()
	})
	task.Wait()

	if !errors.Is(<-seen, expected) {
		t.Fatal("continuation did not receive the source error")
	}
	if task.IsCanceled() {
		t.Fatal("continuation did not recover the source failure")
	}
}

func TestContinueWithTaskPropagatesContinuationFailure(t *testing.T) {
	expected := errors.New("continuation failed")
	task := ContinueWithTask(CompletedTask(), func(error) Task {
		return RunTaskWithError(func(...any) error {
			return expected
		}, nil)
	})
	task.Wait()

	if !task.IsCanceled() {
		t.Fatal("continuation failure was not propagated")
	}
	failed, ok := task.(TaskWithError)
	if !ok || !errors.Is(failed.Error(), expected) {
		t.Fatalf("continuation error = %v", failed.Error())
	}
}

func TestContinueWithTaskResultMapsCancellationToResult(t *testing.T) {
	source := NewTask(func(...any) {
		panic("source failed")
	}).Catch(func(error) {})
	source.Start(nil)
	result := ContinueWithTaskResult[string](source, func(err error) TaskAny[string] {
		if err == nil {
			return FromResult("unexpected success")
		}
		return FromResult("recovered")
	})

	if got := result.Result(); got != "recovered" {
		t.Fatalf("result = %q, want recovered", got)
	}
	if result.IsCanceled() {
		t.Fatal("result continuation did not recover the source failure")
	}
}

func TestContinueWithTaskDoesNotRequireWorker(t *testing.T) {
	task := ContinueWithTask(CompletedTask(), func(error) Task {
		return CompletedTask()
	})
	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("continuation required an available work pool worker")
	}
}

func TestFromErrorDoesNotRequireWorker(t *testing.T) {
	expected := errors.New("event failed")
	task := FromError(expected)
	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("FromError required an available work pool worker")
	}
	if !task.IsCanceled() {
		t.Fatal("FromError task should be canceled")
	}
	failed, ok := task.(TaskWithError)
	if !ok {
		t.Fatal("FromError task does not implement TaskWithError")
	}
	if !errors.Is(failed.Error(), expected) {
		t.Fatalf("FromError error = %v, want %v", failed.Error(), expected)
	}

}
