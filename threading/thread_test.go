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
// Test: NewThread
// ============================================================================

func TestNewThread(t *testing.T) {
	t.Run("create thread with nil task", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic for nil task")
			}
		}()
		NewThread(nil)
	})

	t.Run("create thread with valid task", func(t *testing.T) {
		var executed atomic.Bool
		th := NewThread(func() {
			executed.Store(true)
		})
		if th == nil {
			t.Fatal("expected thread to not be nil")
		}
		if th.Id() == "" {
			t.Error("expected thread ID to not be empty")
		}
		if th.ThreadState() != Created {
			t.Errorf("expected initial state to be Created (%d), got %d", Created, th.ThreadState())
		}
	})
}

func TestNewThreadParameterized(t *testing.T) {
	t.Run("create parameterized thread", func(t *testing.T) {
		var result atomic.Int32
		th := NewThreadParameterized(func(args ...any) {
			if len(args) > 0 {
				result.Store(int32(args[0].(int)))
			}
		})
		if th == nil {
			t.Fatal("expected thread to not be nil")
		}

		th.StartParameterized(nil, 42)
		th.Join(1000)

		if result.Load() != 42 {
			t.Errorf("expected result to be 42, got %d", result.Load())
		}
	})
}

// ============================================================================
// Test: Thread Start and Execution
// ============================================================================

func TestThread_Start(t *testing.T) {
	t.Run("start thread and execute task", func(t *testing.T) {
		var executed atomic.Bool
		th := NewThread(func() {
			executed.Store(true)
		})

		th.Start(nil)
		th.Join(1000)

		if !executed.Load() {
			t.Error("expected task to be executed")
		}
	})

	t.Run("thread state transitions", func(t *testing.T) {
		th := NewThread(func() {
			time.Sleep(10 * time.Millisecond)
		})

		if th.ThreadState() != Created {
			t.Errorf("expected initial state Created (%d), got %d", Created, th.ThreadState())
		}

		th.Start(nil)
		time.Sleep(5 * time.Millisecond) // Give time for goroutine to start

		// After start, state should be Running or Stopped
		state := th.ThreadState()
		if state != Running && state != Stopped {
			t.Errorf("expected state Running (%d) or Stopped (%d), got %d", Running, Stopped, state)
		}

		th.Join(1000)

		if th.ThreadState() != Stopped {
			t.Errorf("expected final state Stopped (%d), got %d", Stopped, th.ThreadState())
		}
	})
}

// ============================================================================
// Test: Thread Abort
// ============================================================================

func TestThread_Abort(t *testing.T) {
	t.Run("abort thread", func(t *testing.T) {
		var executed atomic.Bool
		th := NewThread(func() {
			time.Sleep(100 * time.Millisecond)
			executed.Store(true)
		})

		th.Start(nil)
		time.Sleep(10 * time.Millisecond) // Let thread start
		th.Abort()
		th.Join(200)

		// Thread may or may not have executed depending on timing
		_ = executed.Load()
	})
}

// ============================================================================
// Test: Thread Join
// ============================================================================

func TestThread_Join(t *testing.T) {
	t.Run("join waits for completion", func(t *testing.T) {
		var executed atomic.Bool
		th := NewThread(func() {
			time.Sleep(50 * time.Millisecond)
			executed.Store(true)
		})

		start := time.Now()
		th.Start(nil)
		th.Join(1000)
		elapsed := time.Since(start)

		if elapsed < 50*time.Millisecond {
			t.Error("expected Join to wait for task completion")
		}
		if !executed.Load() {
			t.Error("expected task to be executed")
		}
	})

	t.Run("join with timeout", func(t *testing.T) {
		th := NewThread(func() {
			time.Sleep(200 * time.Millisecond)
		})

		th.Start(nil)
		th.Join(50) // Timeout before task completes

		// Thread should still be running or waiting
		state := th.ThreadState()
		if state != WaitSleepJoin && state != Running && state != Stopped {
			t.Errorf("unexpected state after join timeout: %d", state)
		}
	})
}

// ============================================================================
// Test: Thread with Exception Handler
// ============================================================================

func TestThread_Catch(t *testing.T) {
	t.Run("catch panic in thread", func(t *testing.T) {
		var caught atomic.Bool
		th := NewThreadParameterized(func(args ...any) {
			panic("test panic")
		})

		th.StartParameterized(func(err error) {
			if err != nil {
				caught.Store(true)
			}
		})

		th.Join(1000)
		time.Sleep(50 * time.Millisecond) // Give time for error handler

		if !caught.Load() {
			t.Error("expected panic to be caught")
		}
	})

	t.Run("thread state after panic", func(t *testing.T) {
		th := NewThread(func() {
			panic("test panic")
		})

		th.Start(func(err error) {
			// Error handler
		})

		th.Join(1000)
		time.Sleep(50 * time.Millisecond)

		// After panic and abort, state should be Aborted
		state := th.ThreadState()
		if state != Aborted && state != Stopped {
			t.Errorf("expected state Aborted (%d) or Stopped (%d), got %d", Aborted, Stopped, state)
		}
	})
}

// ============================================================================
// Test: IAsyncResult Interface
// ============================================================================

func TestThread_IAsyncResult(t *testing.T) {
	t.Run("thread implements IAsyncResult via event", func(t *testing.T) {
		th := NewThread(func() {
			time.Sleep(10 * time.Millisecond)
		})

		// Access internal event for testing
		thread := th.(*thread)
		handle := thread._event
		if handle == nil {
			t.Fatal("expected wait handle to not be nil")
		}

		th.Start(nil)

		// Wait for completion signal
		select {
		case ok := <-handle.WaitOne(1000):
			if !ok {
				t.Error("expected valid signal")
			}
		case <-time.After(time.Second):
			t.Error("timeout waiting for signal")
		}
	})
}

// ============================================================================
// Test: Thread Parameterized Variants
// ============================================================================

func TestNewThreadParameterizedA1(t *testing.T) {
	t.Run("thread with 1 parameter", func(t *testing.T) {
		var result atomic.Int32
		th := NewThreadParameterizedA1(func(n int) {
			result.Store(int32(n))
		})

		th.StartParameterized(nil, 42)
		th.Join(1000)

		if result.Load() != 42 {
			t.Errorf("expected result to be 42, got %d", result.Load())
		}
	})
}

func TestNewThreadParameterizedA2(t *testing.T) {
	t.Run("thread with 2 parameters", func(t *testing.T) {
		var sum atomic.Int32
		th := NewThreadParameterizedA2(func(a, b int) {
			sum.Store(int32(a + b))
		})

		th.StartParameterized(nil, 10, 32)
		th.Join(1000)

		if sum.Load() != 42 {
			t.Errorf("expected sum to be 42, got %d", sum.Load())
		}
	})
}

func TestNewThreadParameterizedA3(t *testing.T) {
	t.Run("thread with 3 parameters", func(t *testing.T) {
		var result atomic.Int32
		th := NewThreadParameterizedA3(func(a, b, c int) {
			result.Store(int32(a + b + c))
		})

		th.StartParameterized(nil, 10, 20, 12)
		th.Join(1000)

		if result.Load() != 42 {
			t.Errorf("expected result to be 42, got %d", result.Load())
		}
	})
}

// ============================================================================
// Test: Thread States
// ============================================================================

func TestThread_States(t *testing.T) {
	t.Run("verify state constants", func(t *testing.T) {
		// Verify state constants are properly defined
		states := map[string]int32{
			"Running":       Running,
			"Background":    Background,
			"Created":       Created,
			"Stopped":       Stopped,
			"WaitSleepJoin": WaitSleepJoin,
			"Idle":          Idle,
			"Aborted":       Aborted,
		}

		expected := map[string]int32{
			"Running":       0,
			"Background":    1,
			"Created":       2,
			"Stopped":       3,
			"WaitSleepJoin": 4,
			"Idle":          5,
			"Aborted":       6,
		}

		for name, value := range expected {
			if states[name] != value {
				t.Errorf("expected %s to be %d, got %d", name, value, states[name])
			}
		}
	})
}

// ============================================================================
// Benchmark Tests
// ============================================================================

func BenchmarkNewThread(b *testing.B) {
	for i := 0; i < b.N; i++ {
		th := NewThread(func() {})
		_ = th
	}
}

func BenchmarkThreadStart(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var done atomic.Bool
		th := NewThread(func() {
			done.Store(true)
		})
		th.Start(nil)
		th.Join(1000)
		if !done.Load() {
			b.Fatal("task not executed")
		}
	}
}
