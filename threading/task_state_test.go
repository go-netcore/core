// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"errors"
	"testing"
	"time"
)

func TestTaskStateLifecycle(t *testing.T) {
	t.Run("created to succeeded", func(t *testing.T) {
		task := NewTask(func(...any) {})
		if state := TaskStateOf(task); state != TaskCreated {
			t.Fatalf("state before start = %s, want created", state)
		}
		task.Start(nil)
		task.Wait()
		if state := TaskStateOf(task); state != TaskSucceeded {
			t.Fatalf("state after wait = %s, want succeeded", state)
		}
	})

	t.Run("canceled", func(t *testing.T) {
		source := NewCancellationTokenSource()
		source.Cancel()
		task := NewTask(func(...any) {
			t.Fatal("canceled task delegate must not run")
		})
		task.Start(source.Token())
		task.Wait()
		if state := TaskStateOf(task); state != TaskCanceled {
			t.Fatalf("state = %s, want canceled", state)
		}
		if err := TaskErrorOf(task); err != nil {
			t.Fatalf("pure cancellation error = %v, want nil", err)
		}
	})

	t.Run("faulted", func(t *testing.T) {
		task := NewTask(func(...any) { panic("boom") }).Catch(func(error) {})
		task.Start(nil)
		task.Wait()
		if state := TaskStateOf(task); state != TaskFaulted {
			t.Fatalf("state = %s, want faulted", state)
		}
		if err := TaskErrorOf(task); err == nil {
			t.Fatal("faulted task did not retain an error")
		}
	})

	t.Run("result task", func(t *testing.T) {
		task := RunTaskAny(func(...any) int { return 42 }, nil)
		if result := task.Result(); result != 42 {
			t.Fatalf("result = %d, want 42", result)
		}
		if state := TaskStateOf(task); state != TaskSucceeded {
			t.Fatalf("result task state = %s, want succeeded", state)
		}
	})

	t.Run("completed and failed factories", func(t *testing.T) {
		if state := TaskStateOf(CompletedTask()); state != TaskSucceeded {
			t.Fatalf("CompletedTask state = %s, want succeeded", state)
		}
		failed := FromError(errors.New("failed"))
		if state := TaskStateOf(failed); state != TaskFaulted {
			t.Fatalf("FromError state = %s, want faulted", state)
		}
	})
}

func TestRunWithoutCancellationTokenKeepsNilLifetime(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		plainTask := RunTask(func(...any) {}, nil)
		plainTask.Wait()

		impl, ok := plainTask.(*task)
		if !ok {
			t.Fatalf("task type = %T, want *task", plainTask)
		}
		if impl.lifetime() != nil {
			t.Fatal("task created without cancellation token should have nil lifetime")
		}
		if state := TaskStateOf(plainTask); state != TaskSucceeded {
			t.Fatalf("task state = %s, want succeeded", state)
		}
	})

	t.Run("result task", func(t *testing.T) {
		task := RunTaskAny(func(...any) int { return 42 }, nil)
		if result := task.Result(); result != 42 {
			t.Fatalf("result = %d, want 42", result)
		}

		impl, ok := task.(*taskAny[int])
		if !ok {
			t.Fatalf("result task type = %T, want *taskAny[int]", task)
		}
		if impl.lifetime() != nil {
			t.Fatal("result task created without cancellation token should have nil lifetime")
		}
		if state := TaskStateOf(task); state != TaskSucceeded {
			t.Fatalf("result task state = %s, want succeeded", state)
		}
	})

	t.Run("explicit token", func(t *testing.T) {
		source := NewCancellationTokenSource()
		defer source.Dispose()
		token := source.Token()

		plainTask := RunTask(func(...any) {}, token)
		plainTask.Wait()
		if impl := plainTask.(*task); impl.lifetime() != token {
			t.Fatal("task did not retain the explicit cancellation token")
		}

		resultTask := RunTaskAny(func(...any) int { return 7 }, token)
		if result := resultTask.Result(); result != 7 {
			t.Fatalf("result = %d, want 7", result)
		}
		if impl := resultTask.(*taskAny[int]); impl.lifetime() != token {
			t.Fatal("result task did not retain the explicit cancellation token")
		}
	})
}

func TestTaskStateString(t *testing.T) {
	tests := []struct {
		state TaskState
		want  string
	}{
		{TaskCreated, "created"},
		{TaskRunning, "running"},
		{TaskSucceeded, "succeeded"},
		{TaskCanceled, "canceled"},
		{TaskFaulted, "faulted"},
		{TaskState(99), "unknown"},
	}
	for _, test := range tests {
		if got := test.state.String(); got != test.want {
			t.Errorf("TaskState(%d).String() = %q, want %q", test.state, got, test.want)
		}
	}
}

func TestEventWaitOneReturnsSelectableChannel(t *testing.T) {
	handle := CreateEventWaitHandle(Manual)
	ch := handle.WaitOne(1000)
	select {
	case <-ch:
		t.Fatal("WaitOne returned a ready channel before the event was set")
	default:
	}

	handle.Set()
	select {
	case ok := <-ch:
		if !ok {
			t.Fatal("WaitOne returned an invalid signal after Set")
		}
	case <-time.After(time.Second):
		t.Fatal("WaitOne channel did not receive the event signal")
	}
}

func TestEventWaitOneDoesNotBlockCaller(t *testing.T) {
	handle := CreateEventWaitHandle(Manual)
	returned := make(chan (<-chan bool), 1)
	go func() {
		returned <- handle.WaitOne(-1)
	}()

	var ch <-chan bool
	select {
	case ch = <-returned:
	case <-time.After(time.Second):
		t.Fatal("WaitOne did not return its wait channel")
	}
	select {
	case <-ch:
		t.Fatal("manual handle delivered a signal before Set")
	default:
	}

	handle.Set()
	select {
	case ok := <-ch:
		if !ok {
			t.Fatal("manual handle delivered an invalid signal after Set")
		}
	case <-time.After(time.Second):
		t.Fatal("manual handle did not deliver its signal")
	}
}

func TestEventWaitOneZeroSamplesCurrentState(t *testing.T) {
	handle := CreateEventWaitHandle(Auto)
	select {
	case ok := <-handle.WaitOne(0):
		if ok {
			t.Fatal("unsignaled auto handle reported a valid signal")
		}
	case <-time.After(time.Second):
		t.Fatal("zero timeout did not return immediately")
	}

	handle.Set()
	if ok := <-handle.WaitOne(0); !ok {
		t.Fatal("signaled auto handle reported an invalid signal")
	}
	select {
	case ok := <-handle.WaitOne(0):
		if ok {
			t.Fatal("auto handle signal was not consumed by the first wait")
		}
	case <-time.After(time.Second):
		t.Fatal("second zero timeout did not return immediately")
	}
}

func TestTaskStateRemainsRunningUntilDelegateExits(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	source := NewCancellationTokenSource()
	task := RunTask(func(...any) {
		close(started)
		<-release
	}, source.Token())

	<-started
	if state := TaskStateOf(task); state != TaskRunning {
		t.Fatalf("running task state = %s, want running", state)
	}
	source.Cancel()
	if state := TaskStateOf(task); state != TaskRunning {
		t.Fatalf("cancel-requested task state = %s, want running", state)
	}

	close(release)
	task.Wait()
	if state := TaskStateOf(task); state != TaskCanceled {
		t.Fatalf("canceled task state = %s, want canceled", state)
	}
}

func TestTaskStateFaultedResultTask(t *testing.T) {
	task := RunTaskAny(func(...any) int {
		panic("result task panic")
	}, nil)
	task.Catch(func(error) {})
	task.Wait()

	if state := TaskStateOf(task); state != TaskFaulted {
		t.Fatalf("result task state = %s, want faulted", state)
	}
	if err := TaskErrorOf(task); err == nil {
		t.Fatal("faulted result task did not retain its panic error")
	}
}

type legacyAsyncResult struct {
	completed bool
	canceled  bool
}

func (legacyAsyncResult) AsyncWaitHandle() WaitHandle { return nil }
func (l legacyAsyncResult) IsCompleted() bool         { return l.completed }
func (l legacyAsyncResult) IsCanceled() bool          { return l.canceled }

func TestTaskStateLegacyFallback(t *testing.T) {
	tests := []struct {
		name  string
		value legacyAsyncResult
		want  TaskState
	}{
		{name: "running", value: legacyAsyncResult{}, want: TaskRunning},
		{name: "succeeded", value: legacyAsyncResult{completed: true}, want: TaskSucceeded},
		{name: "canceled", value: legacyAsyncResult{canceled: true}, want: TaskCanceled},
		{name: "canceled before completed flag", value: legacyAsyncResult{completed: true, canceled: true}, want: TaskCanceled},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := TaskStateOf(test.value); got != test.want {
				t.Fatalf("state = %s, want %s", got, test.want)
			}
		})
	}
}

func TestCatchPanicDoesNotEscapeWorker(t *testing.T) {
	task := NewTask(func(...any) {
		panic("worker panic")
	}).Catch(func(error) {
		panic("handler panic")
	})
	task.Start(nil)

	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("task did not complete after the catch handler panicked")
	}
	if state := TaskStateOf(task); state != TaskFaulted {
		t.Fatalf("state = %s, want faulted", state)
	}
	if err := TaskErrorOf(task); err == nil {
		t.Fatal("original worker panic was lost")
	}
}

func TestFinallyCatchPanicDoesNotBlockCompletion(t *testing.T) {
	source := RunTask(func(...any) {
		panic("source panic")
	}, nil).Catch(func(error) {})
	task := source.Finally(func(...any) {
		panic("finally panic")
	}).Catch(func(error) {
		panic("catch panic")
	})

	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("finally task did not complete after its catch handler panicked")
	}
	if state := TaskStateOf(task); state != TaskFaulted {
		t.Fatalf("finally task state = %s, want faulted", state)
	}
	if err := TaskErrorOf(task); err == nil {
		t.Fatal("finally task lost the source failure")
	}
}

func TestContinueWithTaskPreservesCanceledState(t *testing.T) {
	source := NewCancellationTokenSource()
	source.Cancel()
	canceled := NewTask(func(...any) {})
	canceled.Start(source.Token())
	canceled.Wait()

	result := ContinueWithTask(CompletedTask(), func(error) Task {
		return canceled
	})
	result.Wait()
	if state := TaskStateOf(result); state != TaskCanceled {
		t.Fatalf("continuation state = %s, want canceled", state)
	}
	if err := TaskErrorOf(result); err != nil {
		t.Fatalf("canceled continuation exposed an error: %v", err)
	}
}
