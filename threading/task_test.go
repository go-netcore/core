// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"sync/atomic"
	"testing"
	"time"
)

// ============================================================================
// Test: RunTask
// ============================================================================

func TestRunTask(t *testing.T) {
	t.Run("run task with no parameters", func(t *testing.T) {
		var executed atomic.Bool
		task := RunTask(func(args ...any) {
			executed.Store(true)
		}, nil)

		if task == nil {
			t.Fatal("expected task to not be nil")
		}

		task.Wait()

		if !executed.Load() {
			t.Error("expected task to be executed")
		}
		if !task.IsCompleted() {
			t.Error("expected task to be completed")
		}
	})

	t.Run("run task with parameters", func(t *testing.T) {
		var result atomic.Int32
		task := RunTask(func(args ...any) {
			if len(args) > 0 {
				result.Store(int32(args[0].(int)))
			}
		}, nil, 42)

		task.Wait()

		if result.Load() != 42 {
			t.Errorf("expected result to be 42, got %d", result.Load())
		}
	})

	t.Run("task has valid ID", func(t *testing.T) {
		task := RunTask(func(args ...any) {}, nil)

		if task.Id() == 0 {
			t.Error("expected task ID to not be zero")
		}
	})
}

func TestRunTaskA1(t *testing.T) {
	t.Run("run task with 1 parameter", func(t *testing.T) {
		var result atomic.Int32
		task := RunTaskA1(func(n int) {
			result.Store(int32(n))
		}, nil, 42)

		task.Wait()

		if result.Load() != 42 {
			t.Errorf("expected result to be 42, got %d", result.Load())
		}
	})
}

func TestRunTaskA2(t *testing.T) {
	t.Run("run task with 2 parameters", func(t *testing.T) {
		var sum atomic.Int32
		task := RunTaskA2(func(a, b int) {
			sum.Store(int32(a + b))
		}, nil, 10, 32)

		task.Wait()

		if sum.Load() != 42 {
			t.Errorf("expected sum to be 42, got %d", sum.Load())
		}
	})
}

// ============================================================================
// Test: NewTask and Start
// ============================================================================

func TestNewTask(t *testing.T) {
	t.Run("create and start task", func(t *testing.T) {
		var executed atomic.Bool
		task := NewTask(func(args ...any) {
			executed.Store(true)
		})

		if task.IsCompleted() {
			t.Error("expected task to not be completed before start")
		}

		task.Start(nil)
		task.Wait()

		if !executed.Load() {
			t.Error("expected task to be executed")
		}
	})

	t.Run("task cannot be started twice", func(t *testing.T) {
		var count atomic.Int32
		task := NewTask(func(args ...any) {
			count.Add(1)
		})

		task.Start(nil)
		task.Start(nil) // Second start should be ignored
		task.Wait()

		if count.Load() != 1 {
			t.Errorf("expected task to execute once, got %d", count.Load())
		}
	})
}

func TestTaskFactoriesUseCorrectArgumentIndexes(t *testing.T) {
	t.Run("run task f41", func(t *testing.T) {
		task := RunTaskF41(func(a, b, c, d int) int { return a + b + c + d }, nil, 1, 2, 3, 4)
		if result := task.Result(); result != 10 {
			t.Fatalf("RunTaskF41 result = %d, want 10", result)
		}
	})

	t.Run("run task f81", func(t *testing.T) {
		task := RunTaskF81(func(a, b, c, d, e, f, g, h int) int {
			return a + b + c + d + e + f + g + h
		}, nil, 1, 2, 3, 4, 5, 6, 7, 8)
		if result := task.Result(); result != 36 {
			t.Fatalf("RunTaskF81 result = %d, want 36", result)
		}
	})

	t.Run("new task f51", func(t *testing.T) {
		task := NewTaskF51(func(a, b, c, d, e int) int { return a + b + c + d + e })
		task.Start(nil, 1, 2, 3, 4, 5)
		if result := task.Result(); result != 15 {
			t.Fatalf("NewTaskF51 result = %d, want 15", result)
		}
	})

	t.Run("task any receives only user states", func(t *testing.T) {
		task := RunTaskAny(func(states ...any) int { return len(states) }, nil, 1, 2, 3)
		if result := task.Result(); result != 3 {
			t.Fatalf("RunTaskAny saw %d states, want 3", result)
		}
	})
}

// ============================================================================
// Test: Task Wait
// ============================================================================

func TestTask_Wait(t *testing.T) {
	t.Run("wait for task completion", func(t *testing.T) {
		var executed atomic.Bool
		task := RunTask(func(args ...any) {
			time.Sleep(50 * time.Millisecond)
			executed.Store(true)
		}, nil)

		start := time.Now()
		task.Wait()
		elapsed := time.Since(start)

		if elapsed < 50*time.Millisecond {
			t.Error("expected Wait to block until task completion")
		}
		if !executed.Load() {
			t.Error("expected task to be executed")
		}
	})

	t.Run("wait returns same task", func(t *testing.T) {
		task := RunTask(func(args ...any) {}, nil)
		result := task.Wait()

		if result != task {
			t.Error("expected Wait to return the same task")
		}
	})
}

// ============================================================================
// Test: Task Catch
// ============================================================================

func TestTask_Catch(t *testing.T) {
	t.Run("catch panic in task", func(t *testing.T) {
		var caught atomic.Bool
		task := NewTask(func(args ...any) {
			panic("test panic")
		}).Catch(func(err error) {
			if err != nil {
				caught.Store(true)
			}
		})

		task.Start(nil)
		task.Wait()
		time.Sleep(50 * time.Millisecond) // Give time for error handler

		if !caught.Load() {
			t.Error("expected panic to be caught")
		}
	})

	t.Run("catch returns same task", func(t *testing.T) {
		task := NewTask(func(args ...any) {})
		result := task.Catch(func(err error) {})

		if result != task {
			t.Error("expected Catch to return the same task")
		}
	})
}

func TestTaskPanicUnblocksWait(t *testing.T) {
	task := RunTask(func(args ...any) {
		panic("boom")
	}, nil)
	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Wait remained blocked after a task panic")
	}
	if !task.IsCanceled() {
		t.Fatal("a panicked task should be marked as canceled")
	}
}

func TestTaskAnyPanicUnblocksResult(t *testing.T) {
	task := RunTaskF11(func(int) int {
		panic("boom")
	}, nil, 1)
	done := make(chan struct{})
	go func() {
		_ = task.Result()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Result remained blocked after a task panic")
	}
	if !task.IsCanceled() {
		t.Fatal("a panicked result task should be marked as canceled")
	}
}

// ============================================================================
// Test: ContinueWith
// ============================================================================

func TestTask_ContinueWith(t *testing.T) {
	t.Run("continue with another task", func(t *testing.T) {
		var order []int
		var mu atomic.Value
		mu.Store(&order)

		task := RunTask(func(args ...any) {
			order = append(order, 1)
		}, nil)

		continued := task.ContinueWith(func(args ...any) {
			order = append(order, 2)
		})

		continued.Wait()
		time.Sleep(50 * time.Millisecond) // Give time for continuation

		// Verify both tasks executed
		if len(order) < 2 {
			t.Errorf("expected both tasks to execute, got order: %v", order)
		}
	})

	t.Run("continuation receives parameters", func(t *testing.T) {
		var result atomic.Int32
		task := RunTask(func(args ...any) {}, nil)

		continued := task.ContinueWith(func(args ...any) {
			if len(args) > 0 {
				result.Store(int32(args[0].(int)))
			}
		}, 42)

		continued.Wait()
		time.Sleep(50 * time.Millisecond)

		if result.Load() != 42 {
			t.Errorf("expected result to be 42, got %d", result.Load())
		}
	})
}

// ============================================================================
// Test: CompletedTask
// ============================================================================

func TestCompletedTask(t *testing.T) {
	t.Run("completed task is already done", func(t *testing.T) {
		task := CompletedTask()

		if !task.IsCompleted() {
			t.Error("expected completed task to be marked as completed")
		}

		// Wait should return immediately
		result := task.Wait()
		if result != task {
			t.Error("expected Wait to return the same task")
		}
	})
}

// ============================================================================
// Test: WaitAnyTask and WaitAllTask
// ============================================================================

func TestWaitAnyTask(t *testing.T) {
	t.Run("wait for any task to complete", func(t *testing.T) {
		task1 := RunTask(func(args ...any) {
			time.Sleep(100 * time.Millisecond)
		}, nil)
		task2 := RunTask(func(args ...any) {
			time.Sleep(10 * time.Millisecond)
		}, nil)

		start := time.Now()
		ok := WaitAnyTask(task1, task2)
		elapsed := time.Since(start)

		if !ok {
			t.Error("expected WaitAnyTask to return true")
		}
		if elapsed > 50*time.Millisecond {
			t.Error("expected WaitAnyTask to return when first task completes")
		}
	})

	t.Run("wait any with nil task panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic for nil task")
			}
		}()

		WaitAnyTask(nil)
	})
}

func TestWaitAllTask(t *testing.T) {
	t.Run("wait for all tasks to complete", func(t *testing.T) {
		var count atomic.Int32

		task1 := RunTask(func(args ...any) {
			time.Sleep(50 * time.Millisecond)
			count.Add(1)
		}, nil)
		task2 := RunTask(func(args ...any) {
			time.Sleep(30 * time.Millisecond)
			count.Add(1)
		}, nil)

		WaitAllTask(task1, task2)

		if count.Load() != 2 {
			t.Errorf("expected both tasks to complete, got %d", count.Load())
		}
	})

	t.Run("wait all with nil task panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic for nil task")
			}
		}()

		WaitAllTask(nil)
	})
}

// ============================================================================
// Test: WhenAnyTask and WhenAllTask
// ============================================================================

func TestWhenAnyTask(t *testing.T) {
	t.Run("when any returns first completed", func(t *testing.T) {
		task1 := RunTask(func(args ...any) {
			time.Sleep(100 * time.Millisecond)
		}, nil)
		task2 := RunTask(func(args ...any) {
			time.Sleep(10 * time.Millisecond)
		}, nil)

		anyTask := WhenAnyTask(task1, task2)
		result := anyTask.Result()

		if result == nil {
			t.Error("expected result to not be nil")
		}
		if !result.IsCompleted() {
			t.Error("expected result task to be completed")
		}
	})
}

func TestWhenAllTask(t *testing.T) {
	t.Run("when all waits for all tasks", func(t *testing.T) {
		var count atomic.Int32

		task1 := RunTask(func(args ...any) {
			time.Sleep(50 * time.Millisecond)
			count.Add(1)
		}, nil)
		task2 := RunTask(func(args ...any) {
			time.Sleep(30 * time.Millisecond)
			count.Add(1)
		}, nil)

		allTask := WhenAllTask(task1, task2)
		allTask.Wait()

		if count.Load() != 2 {
			t.Errorf("expected both tasks to complete, got %d", count.Load())
		}
	})
}

// ============================================================================
// Test: RunTaskAny (Task with Result)
// ============================================================================

func TestRunTaskAny(t *testing.T) {
	t.Run("task with result", func(t *testing.T) {
		task := RunTaskAny(func(args ...any) int {
			return 42
		}, nil)

		result := task.Result()

		if result != 42 {
			t.Errorf("expected result to be 42, got %d", result)
		}
	})

	t.Run("task with result and parameters", func(t *testing.T) {
		task := RunTaskAny(func(args ...any) int {
			if len(args) >= 2 {
				return args[0].(int) + args[1].(int)
			}
			return 0
		}, nil, 20, 22)

		result := task.Result()

		if result != 42 {
			t.Errorf("expected result to be 42, got %d", result)
		}
	})
}

func TestRunTaskF11(t *testing.T) {
	t.Run("task with 1 param and result", func(t *testing.T) {
		task := RunTaskF11(func(n int) int {
			return n * 2
		}, nil, 21)

		result := task.Result()

		if result != 42 {
			t.Errorf("expected result to be 42, got %d", result)
		}
	})
}

func TestRunTaskF21(t *testing.T) {
	t.Run("task with 2 params and result", func(t *testing.T) {
		task := RunTaskF21(func(a, b int) int {
			return a + b
		}, nil, 20, 22)

		result := task.Result()

		if result != 42 {
			t.Errorf("expected result to be 42, got %d", result)
		}
	})
}

// ============================================================================
// Test: FromResult
// ============================================================================

func TestFromResult(t *testing.T) {
	t.Run("create completed task with result", func(t *testing.T) {
		task := FromResult(42)

		if !task.IsCompleted() {
			t.Error("expected task to be completed")
		}

		result := task.Result()
		if result != 42 {
			t.Errorf("expected result to be 42, got %d", result)
		}
	})
}

// ============================================================================
// Test: ContinueWith for TaskAny
// ============================================================================

func TestTaskAny_ContinueWith(t *testing.T) {
	t.Run("continue with result", func(t *testing.T) {
		task := RunTaskAny(func(args ...any) int {
			return 21
		}, nil)

		continued := task.ContinueWith(func(args ...any) {
			// Continuation task
		})

		continued.Wait()

		if !continued.IsCompleted() {
			t.Error("expected continued task to be completed")
		}
	})

	t.Run("continue with result A2", func(t *testing.T) {
		task := RunTaskAny(func(args ...any) int {
			return 21
		}, nil)

		continued := task.ContinueWithA2(func(result int, args ...any) {
			// Continuation with result
			_ = result
		})

		continued.Wait()

		if !continued.IsCompleted() {
			t.Error("expected continued task to be completed")
		}
	})

	t.Run("continue with result F21", func(t *testing.T) {
		task := RunTaskAny(func(args ...any) int {
			return 21
		}, nil)

		continued := task.ContinueWithF21(func(result int, args ...any) int {
			return result * 2
		})

		result := continued.Result()

		if result != 42 {
			t.Errorf("expected result to be 42, got %d", result)
		}
	})
}

func TestTaskAnyImmediateContinuationChain(t *testing.T) {
	for i := 0; i < 100; i++ {
		first := RunTaskF21(func(value int, _ bool) int {
			return value + 1
		}, nil, i, true)
		second := first.ContinueWithF21(func(value int, _ ...any) int {
			return value + 1
		})
		third := second.ContinueWithF21(func(value int, _ ...any) int {
			return value + 1
		})
		if got, want := third.Result(), i+3; got != want {
			t.Fatalf("result = %d, want %d", got, want)
		}
	}
}

// ============================================================================
// Test: WhenAnyResult and WhenAllResult
// ============================================================================

func TestWhenAnyResult(t *testing.T) {
	t.Run("when any result", func(t *testing.T) {
		task1 := RunTaskAny(func(args ...any) int {
			time.Sleep(100 * time.Millisecond)
			return 1
		}, nil)
		task2 := RunTaskAny(func(args ...any) int {
			time.Sleep(10 * time.Millisecond)
			return 2
		}, nil)

		anyTask := WhenAnyResult(task1, task2)
		firstCompleted := anyTask.Result()
		result := firstCompleted.Result()

		if result != 2 {
			t.Errorf("expected first completed result to be 2, got %d", result)
		}
	})
}

func TestWhenAllResult(t *testing.T) {
	t.Run("when all results", func(t *testing.T) {
		task1 := RunTaskAny(func(args ...any) int {
			return 1
		}, nil)
		task2 := RunTaskAny(func(args ...any) int {
			return 2
		}, nil)
		task3 := RunTaskAny(func(args ...any) int {
			return 3
		}, nil)

		allTask := WhenAllResult(task1, task2, task3)
		results := allTask.Result()

		if len(results) != 3 {
			t.Errorf("expected 3 results, got %d", len(results))
		}

		expected := []int{1, 2, 3}
		for i, v := range expected {
			if results[i] != v {
				t.Errorf("expected results[%d] to be %d, got %d", i, v, results[i])
			}
		}
	})
}

// ============================================================================
// Test: ContinueWith helper function
// ============================================================================

func TestContinueWith(t *testing.T) {
	t.Run("continue with type change", func(t *testing.T) {
		src := RunTaskAny(func(args ...any) int {
			return 21
		}, nil)

		continued := ContinueWith(src, func(result int, args ...any) string {
			return "result: " + string(rune('0'+result/10)) + string(rune('0'+result%10))
		})

		// Wait for completion
		continued.Wait()

		if !continued.IsCompleted() {
			t.Error("expected continued task to be completed")
		}
	})
}

// ============================================================================
// Benchmark Tests
// ============================================================================

func BenchmarkRunTask(b *testing.B) {
	for i := 0; i < b.N; i++ {
		task := RunTask(func(args ...any) {}, nil)
		task.Wait()
	}
}

func BenchmarkRunTaskAny(b *testing.B) {
	for i := 0; i < b.N; i++ {
		task := RunTaskAny(func(args ...any) int {
			return 42
		}, nil)
		task.Result()
	}
}

func BenchmarkTaskContinueWith(b *testing.B) {
	for i := 0; i < b.N; i++ {
		task := RunTask(func(args ...any) {}, nil)
		continued := task.ContinueWith(func(args ...any) {})
		continued.Wait()
	}
}
