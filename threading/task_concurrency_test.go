// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTaskConcurrentStartExecutesOnce(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		var executed atomic.Int32
		task := NewTask(func(...any) {
			executed.Add(1)
		})

		gate := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				task.Start(nil)
			}()
		}
		close(gate)
		wg.Wait()
		task.Wait()

		if got := executed.Load(); got != 1 {
			t.Fatalf("delegate executed %d times, want 1", got)
		}
		if state := TaskStateOf(task); state != TaskSucceeded {
			t.Fatalf("state = %s, want %s", state, TaskSucceeded)
		}
	})

	t.Run("result task", func(t *testing.T) {
		var executed atomic.Int32
		task := NewTaskAny(func(...any) int {
			executed.Add(1)
			return 42
		})

		gate := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				task.Start(nil)
			}()
		}
		close(gate)
		wg.Wait()

		if got := task.Result(); got != 42 {
			t.Fatalf("Result() = %d, want 42", got)
		}
		if got := executed.Load(); got != 1 {
			t.Fatalf("delegate executed %d times, want 1", got)
		}
		if state := TaskStateOf(task); state != TaskSucceeded {
			t.Fatalf("state = %s, want %s", state, TaskSucceeded)
		}
	})
}

func TestTaskConcurrentStartAndContinueWith(t *testing.T) {
	for i := 0; i < 64; i++ {
		tokenSource := NewCancellationTokenSource()
		token := tokenSource.Token()
		source := NewTask(func(...any) {})
		sourceAny := NewTaskAny(func(...any) int {
			return i
		})

		gate := make(chan struct{})
		var wg sync.WaitGroup
		var continued Task
		var continuedAny TaskAny[int]
		wg.Add(4)
		go func() {
			defer wg.Done()
			<-gate
			source.Start(token)
		}()
		go func() {
			defer wg.Done()
			<-gate
			continued = source.ContinueWith(func(...any) {})
		}()
		go func() {
			defer wg.Done()
			<-gate
			sourceAny.Start(token)
		}()
		go func() {
			defer wg.Done()
			<-gate
			continuedAny = sourceAny.ContinueWithF21(func(result int, _ ...any) int {
				return result + 1
			})
		}()

		close(gate)
		wg.Wait()
		source.Wait()
		continued.Wait()
		sourceAny.Wait()

		if got := continuedAny.Result(); got != i+1 {
			t.Fatalf("iteration %d: Result() = %d, want %d", i, got, i+1)
		}
		tokenSource.Dispose()
	}
}

func TestTaskConcurrentStartAndCancelFinish(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		for i := 0; i < 256; i++ {
			value := NewTask(func(...any) {})
			impl := value.(*task)
			gate := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-gate
				value.Start(nil)
			}()
			go func() {
				defer wg.Done()
				<-gate
				impl.cancelInline()
			}()
			close(gate)
			wg.Wait()
			value.Wait()

			if state := TaskStateOf(value); !isTerminalTaskState(state) {
				t.Fatalf("iteration %d: state = %s, want terminal", i, state)
			}
			if impl.loadAction() != nil {
				t.Fatalf("iteration %d: completed task retained its action", i)
			}
		}
	})

	t.Run("result task", func(t *testing.T) {
		for i := 0; i < 256; i++ {
			task := NewTaskAny(func(...any) int {
				return 7
			})
			impl := task.(*taskAny[int])
			gate := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-gate
				task.Start(nil)
			}()
			go func() {
				defer wg.Done()
				<-gate
				impl.cancelInline()
			}()
			close(gate)
			wg.Wait()
			task.Wait()

			state := TaskStateOf(task)
			if !isTerminalTaskState(state) {
				t.Fatalf("iteration %d: state = %s, want terminal", i, state)
			}
			result := task.Result()
			if state == TaskSucceeded && result != 7 {
				t.Fatalf("iteration %d: Result() = %d, want 7", i, result)
			}
			if state != TaskSucceeded && result != 0 {
				t.Fatalf("iteration %d: canceled Result() = %d, want 0", i, result)
			}
			if impl.loadAction() != nil {
				t.Fatalf("iteration %d: completed result task retained its action", i)
			}
		}
	})
}

func TestTaskConcurrentWaitAndObservation(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	task := RunTaskAny(func(...any) int {
		close(started)
		<-release
		return 42
	}, nil)
	<-started

	const observers = 16
	gate := make(chan struct{})
	results := make(chan int, observers)
	var wg sync.WaitGroup
	wg.Add(observers)
	for i := 0; i < observers; i++ {
		go func() {
			defer wg.Done()
			<-gate
			_ = task.IsCompleted()
			_ = task.IsCanceled()
			_ = TaskStateOf(task)
			_ = TaskErrorOf(task)
			results <- task.Result()
		}()
	}

	hookDone := make(chan struct{})
	go func() {
		<-gate
		task.Catch(func(error) {})
		WhenCompleted(task, func() {
			close(hookDone)
		})
	}()

	close(gate)
	close(release)
	wg.Wait()
	close(results)

	for result := range results {
		if result != 42 {
			t.Fatalf("Result() = %d, want 42", result)
		}
	}
	task.Wait()
	select {
	case <-hookDone:
	case <-time.After(time.Second):
		t.Fatal("completion hook did not run")
	}
}

func TestTaskConcurrentCatchAndFailure(t *testing.T) {
	for i := 0; i < 64; i++ {
		started := make(chan struct{})
		release := make(chan struct{})
		value := NewTask(func(...any) {
			close(started)
			<-release
			panic("boom")
		}).Catch(func(error) {})
		value.Start(nil)
		<-started

		gate := make(chan struct{})
		catchDone := make(chan struct{})
		go func() {
			<-gate
			value.Catch(func(error) {})
			close(catchDone)
		}()

		close(gate)
		close(release)
		<-catchDone
		value.Wait()

		if state := TaskStateOf(value); state != TaskFaulted {
			t.Fatalf("iteration %d: state = %s, want %s", i, state, TaskFaulted)
		}
		if impl := value.(*task); impl.loadAction() != nil {
			t.Fatalf("iteration %d: faulted task retained its action", i)
		}
	}
}

func TestTaskConcurrentContinuationStartAndCancellation(t *testing.T) {
	for i := 0; i < 128; i++ {
		started := make(chan struct{})
		release := make(chan struct{})
		source := NewTask(func(...any) {
			close(started)
			<-release
			panic("boom")
		}).Catch(func(error) {})
		source.Start(nil)
		<-started

		var executed atomic.Bool
		continued := source.ContinueWith(func(...any) {
			executed.Store(true)
		})

		gate := make(chan struct{})
		startDone := make(chan struct{})
		go func() {
			<-gate
			continued.Start(nil)
			close(startDone)
		}()

		close(gate)
		close(release)
		<-startDone
		continued.Wait()

		if state := TaskStateOf(continued); !isTerminalTaskState(state) {
			t.Fatalf("iteration %d: continuation state = %s, want terminal", i, state)
		}
		impl, ok := continued.(*task)
		if !ok {
			t.Fatalf("iteration %d: continuation type = %T, want *task", i, continued)
		}
		if impl.loadAction() != nil {
			t.Fatalf("iteration %d: continuation retained its action", i)
		}
	}
}
