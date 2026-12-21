// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"errors"
	"sync/atomic"
	"testing"
)

func assertTaskActionReleased(t *testing.T, value Task) {
	t.Helper()
	impl, ok := value.(*task)
	if !ok {
		t.Fatalf("task type = %T, want *task", value)
	}
	if impl.loadAction() != nil {
		t.Fatal("completed task retained its action closure")
	}
}

func assertTaskAnyActionReleased(t *testing.T, value TaskAny[int]) {
	t.Helper()
	impl, ok := value.(*taskAny[int])
	if !ok {
		t.Fatalf("task type = %T, want *taskAny[int]", value)
	}
	if impl.loadAction() != nil {
		t.Fatal("completed result task retained its action closure")
	}
}

func TestTaskTerminalStateReleasesAction(t *testing.T) {
	t.Run("succeeded task", func(t *testing.T) {
		task := RunTask(func(...any) {}, nil)
		task.Wait()
		assertTaskActionReleased(t, task)
	})

	t.Run("failed task", func(t *testing.T) {
		expected := errors.New("failed")
		task := RunTaskWithError(func(...any) error {
			return expected
		}, nil)
		task.Wait()
		assertTaskActionReleased(t, task)

		failed, ok := task.(TaskWithError)
		if !ok {
			t.Fatal("failed task does not implement TaskWithError")
		}
		if !errors.Is(failed.Error(), expected) {
			t.Fatalf("Error() = %v, want %v", failed.Error(), expected)
		}
	})

	t.Run("panicked task", func(t *testing.T) {
		task := NewTask(func(...any) {
			panic("boom")
		}).Catch(func(error) {})
		task.Start(nil)
		task.Wait()
		assertTaskActionReleased(t, task)

		failed, ok := task.(TaskWithError)
		if !ok || failed.Error() == nil {
			t.Fatal("panicked task did not retain its error")
		}
	})

	t.Run("canceled task before start", func(t *testing.T) {
		source := NewCancellationTokenSource()
		source.Cancel()
		defer source.Dispose()

		var ran atomic.Bool
		task := NewTask(func(...any) {
			ran.Store(true)
		})
		task.Start(source.Token())
		task.Wait()
		assertTaskActionReleased(t, task)
		if ran.Load() {
			t.Fatal("canceled task delegate ran")
		}
	})

	t.Run("succeeded result task", func(t *testing.T) {
		task := RunTaskAny(func(...any) int {
			return 42
		}, nil)
		if result := task.Result(); result != 42 {
			t.Fatalf("Result() = %d, want 42", result)
		}
		assertTaskAnyActionReleased(t, task)
	})

	t.Run("panicked result task", func(t *testing.T) {
		task := NewTaskAny(func(...any) int {
			panic("boom")
		})
		task.Catch(func(error) {})
		task.Start(nil)
		task.Wait()
		assertTaskAnyActionReleased(t, task)

		failed, ok := task.(TaskWithError)
		if !ok || failed.Error() == nil {
			t.Fatal("panicked result task did not retain its error")
		}
	})

	t.Run("canceled result task before start", func(t *testing.T) {
		source := NewCancellationTokenSource()
		source.Cancel()
		defer source.Dispose()

		var ran atomic.Bool
		task := NewTaskAny(func(...any) int {
			ran.Store(true)
			return 1
		})
		task.Start(source.Token())
		task.Wait()
		assertTaskAnyActionReleased(t, task)
		if ran.Load() {
			t.Fatal("canceled result task delegate ran")
		}
	})
}

func TestTaskContinuationTerminalStateReleasesAction(t *testing.T) {
	t.Run("task continuation", func(t *testing.T) {
		continued := RunTask(func(...any) {}, nil).ContinueWith(func(...any) {})
		continued.Wait()
		assertTaskActionReleased(t, continued)
	})

	t.Run("canceled task continuation", func(t *testing.T) {
		source := NewTask(func(...any) {
			panic("boom")
		}).Catch(func(error) {})
		source.Start(nil)
		source.Wait()

		var ran atomic.Bool
		continued := source.ContinueWith(func(...any) {
			ran.Store(true)
		})
		continued.Wait()
		assertTaskActionReleased(t, continued)
		if ran.Load() {
			t.Fatal("canceled continuation delegate ran")
		}
	})

	t.Run("result continuation", func(t *testing.T) {
		continued := RunTaskAny(func(...any) int {
			return 40
		}, nil).ContinueWithF21(func(result int, _ ...any) int {
			return result + 2
		})
		if result := continued.Result(); result != 42 {
			t.Fatalf("Result() = %d, want 42", result)
		}
		assertTaskAnyActionReleased(t, continued)
	})

	t.Run("canceled result continuation", func(t *testing.T) {
		source := NewTaskAny(func(...any) int {
			panic("boom")
		})
		source.Catch(func(error) {})
		source.Start(nil)
		source.Wait()

		var ran atomic.Bool
		continued := source.ContinueWithF21(func(int, ...any) int {
			ran.Store(true)
			return 0
		})
		continued.Wait()
		assertTaskAnyActionReleased(t, continued)
		if ran.Load() {
			t.Fatal("canceled result continuation delegate ran")
		}
	})
}

func TestUnstartedTasksRetainAction(t *testing.T) {
	plain := NewTask(func(...any) {})
	plainImpl, ok := plain.(*task)
	if !ok {
		t.Fatalf("task type = %T, want *task", plain)
	}
	if plainImpl.loadAction() == nil {
		t.Fatal("unstarted task released its action closure")
	}

	result := NewTaskAny(func(...any) int {
		return 1
	})
	resultImpl, ok := result.(*taskAny[int])
	if !ok {
		t.Fatalf("result task type = %T, want *taskAny[int]", result)
	}
	if resultImpl.loadAction() == nil {
		t.Fatal("unstarted result task released its action closure")
	}
}

func TestCanceledContinuationStartIsIgnored(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		source := NewTask(func(...any) {
			panic("boom")
		}).Catch(func(error) {})
		source.Start(nil)
		source.Wait()

		var ran atomic.Bool
		continued := source.ContinueWith(func(...any) {
			ran.Store(true)
		})
		if state := TaskStateOf(continued); state != TaskCanceled {
			t.Fatalf("continuation state = %s, want %s", state, TaskCanceled)
		}

		continued.Start(nil)
		if ran.Load() {
			t.Fatal("canceled continuation delegate ran after Start")
		}
		if state := TaskStateOf(continued); state != TaskCanceled {
			t.Fatalf("continuation state after Start = %s, want %s", state, TaskCanceled)
		}
		assertTaskActionReleased(t, continued)
	})

	t.Run("result task", func(t *testing.T) {
		source := NewTaskAny(func(...any) int {
			panic("boom")
		})
		source.Catch(func(error) {})
		source.Start(nil)
		source.Wait()

		var ran atomic.Bool
		continued := source.ContinueWithF21(func(int, ...any) int {
			ran.Store(true)
			return 0
		})
		if state := TaskStateOf(continued); state != TaskCanceled {
			t.Fatalf("continuation state = %s, want %s", state, TaskCanceled)
		}

		continued.Start(nil)
		if ran.Load() {
			t.Fatal("canceled result continuation delegate ran after Start")
		}
		if state := TaskStateOf(continued); state != TaskCanceled {
			t.Fatalf("continuation state after Start = %s, want %s", state, TaskCanceled)
		}
		assertTaskAnyActionReleased(t, continued)
	})
}
