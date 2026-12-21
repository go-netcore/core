// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewTaskDoesNotLeaseGlobalWorkers(t *testing.T) {
	warmGlobalWorkPool(t, 4)
	before := GlobalWorkPoolStats()

	pending := make([]any, 0, 48)
	for i := 0; i < 32; i++ {
		pending = append(pending, NewTask(func(...any) {}))
	}
	pending = append(pending,
		NewTaskWithError(func(...any) error { return nil }),
		NewTaskA1(func(int) {}),
		NewTaskAny(func(...any) int { return 0 }),
		NewTaskF11(func(int) int { return 0 }),
	)

	after := GlobalWorkPoolStats()
	if after.Active != before.Active || after.Idle != before.Idle || after.Created != before.Created {
		t.Fatalf("constructing tasks leased workers: before=%+v after=%+v", before, after)
	}
	for i, task := range pending {
		if state := TaskStateOf(task); state != TaskCreated {
			t.Fatalf("pending task %d state = %s, want %s", i, state, TaskCreated)
		}
	}
}

func TestCanceledTasksDoNotLeaseGlobalWorkers(t *testing.T) {
	warmGlobalWorkPool(t, 4)
	before := GlobalWorkPoolStats()

	source := NewCancellationTokenSource()
	source.Cancel()
	defer source.Dispose()
	token := source.Token()

	var ran atomic.Bool
	pending := NewTask(func(...any) { ran.Store(true) })
	pending.Start(token)

	tasks := []Task{
		RunTask(func(...any) { ran.Store(true) }, token),
		RunTaskA1(func(int) { ran.Store(true) }, token, 1),
		RunTaskWithError(func(...any) error {
			ran.Store(true)
			return errors.New("unexpected execution")
		}, token),
		pending,
	}
	resultTasks := []TaskAny[int]{
		RunTaskAny(func(...any) int {
			ran.Store(true)
			return 0
		}, token),
		RunTaskF11(func(int) int {
			ran.Store(true)
			return 0
		}, token, 1),
	}

	for i, task := range tasks {
		task.Wait()
		if state := TaskStateOf(task); state != TaskCanceled {
			t.Fatalf("canceled task %d state = %s, want %s", i, state, TaskCanceled)
		}
	}
	for i, task := range resultTasks {
		task.Wait()
		if state := TaskStateOf(task); state != TaskCanceled {
			t.Fatalf("canceled result task %d state = %s, want %s", i, state, TaskCanceled)
		}
	}

	after := GlobalWorkPoolStats()
	if after.Active != before.Active || after.Idle != before.Idle || after.Created != before.Created {
		t.Fatalf("canceled tasks leased workers: before=%+v after=%+v", before, after)
	}
	if ran.Load() {
		t.Fatal("canceled task delegate executed")
	}
}

func TestContinueWithCanceledSourceDoesNotLeaseGlobalWorkers(t *testing.T) {
	warmGlobalWorkPool(t, 4)
	before := GlobalWorkPoolStats()

	var ran atomic.Bool

	sourceTask := &task{}
	sourceTask.Ctor(nil, &context{})
	sourceTask._state.Store(int32(TaskRunning))
	sourceTask.cancelInline()
	continuedTask := sourceTask.ContinueWith(func(...any) { ran.Store(true) })

	sourceAny := &taskAny[int]{}
	sourceAny.Ctor(nil, &contextResult[int]{})
	sourceAny._state.Store(int32(TaskRunning))
	sourceAny.cancelInline()
	continuedAny := sourceAny.ContinueWith(func(...any) { ran.Store(true) })
	continuedA2 := sourceAny.ContinueWithA2(func(int, ...any) { ran.Store(true) })
	continuedF21 := sourceAny.ContinueWithF21(func(int, ...any) int {
		ran.Store(true)
		return 0
	})
	continuedAnyResult := sourceAny.ContinueWithAny(func(int, ...any) any {
		ran.Store(true)
		return nil
	})

	continuations := []any{
		continuedTask,
		continuedAny,
		continuedA2,
		continuedF21,
		continuedAnyResult,
	}
	for i, task := range continuations {
		if state := TaskStateOf(task); state != TaskCanceled {
			t.Fatalf("continuation %d state = %s, want %s", i, state, TaskCanceled)
		}
	}

	after := GlobalWorkPoolStats()
	if after.Active != before.Active || after.Idle != before.Idle || after.Created != before.Created {
		t.Fatalf("canceled continuations leased workers: before=%+v after=%+v", before, after)
	}
	if ran.Load() {
		t.Fatal("canceled continuation delegate executed")
	}
}

func TestTaskLeasesReturnAfterCancelRace(t *testing.T) {
	warmGlobalWorkPool(t, 4)

	var ran atomic.Bool
	for i := 0; i < 128; i++ {
		source := NewCancellationTokenSource()
		task := RunTask(func(...any) { ran.Store(true) }, source.Token())
		source.Cancel()
		task.Wait()
		source.Dispose()
	}

	for i := 0; i < 64; i++ {
		task := NewTask(func(...any) { ran.Store(true) })
		task.Start(nil)
		task.Wait()
	}
	waitForGlobalPoolActive(t, 0)
}

func warmGlobalWorkPool(t *testing.T, workers int) {
	t.Helper()
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		if !QueueWorkItem(func(...any) {
			wg.Done()
		}, nil) {
			t.Fatal("global work item was unexpectedly rejected")
		}
	}
	wg.Wait()
	waitForGlobalPoolActive(t, 0)
}

func waitForGlobalPoolActive(t *testing.T, want int64) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		stats := GlobalWorkPoolStats()
		if stats.Active == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("global work pool active = %d, want %d; stats=%+v", stats.Active, want, stats)
		}
		time.Sleep(time.Millisecond)
	}
}
