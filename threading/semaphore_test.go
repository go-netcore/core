// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"sync"
	"testing"
	"time"
)

func TestWaitAnyAndWaitAllEmpty(t *testing.T) {
	if WaitAny(nil, -1) {
		t.Fatal("WaitAny with no handles must return false")
	}
	if !WaitAll(nil, -1) {
		t.Fatal("WaitAll with no handles must return true")
	}
}

func TestWaitAllNegativeTimeoutWaitsForAll(t *testing.T) {
	first := CreateEventWaitHandle(Auto)
	second := CreateEventWaitHandle(Auto)
	done := make(chan bool, 1)
	go func() {
		done <- WaitAll([]WaitHandle{first, second}, -1)
	}()
	time.Sleep(10 * time.Millisecond)
	first.Set()
	select {
	case <-done:
		t.Fatal("WaitAll returned before every handle was signaled")
	case <-time.After(10 * time.Millisecond):
	}
	second.Set()
	select {
	case result := <-done:
		if !result {
			t.Fatal("expected WaitAll to return true")
		}
	case <-time.After(time.Second):
		t.Fatal("WaitAll did not observe both signals")
	}
}

func TestWaitAnyNegativeTimeout(t *testing.T) {
	first := CreateEventWaitHandle(Auto)
	second := CreateEventWaitHandle(Auto)
	go first.Set()
	if !WaitAny([]WaitHandle{first, second}, -1) {
		t.Fatal("expected WaitAny to return the valid signal")
	}
}

func TestEventManualModeSupportsMultipleWaiters(t *testing.T) {
	event := CreateEventWaitHandle(Manual)
	results := make(chan bool, 2)
	var waiters sync.WaitGroup
	waiters.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer waiters.Done()
			results <- <-event.WaitOne(-1)
		}()
	}
	time.Sleep(10 * time.Millisecond)
	event.Set()
	waiters.Wait()
	close(results)
	for result := range results {
		if !result {
			t.Fatal("manual event must notify every current waiter")
		}
	}
}

func TestEventAutoModeConsumesSingleSignal(t *testing.T) {
	event := CreateEventWaitHandle(Auto)
	event.Set()
	if !<-event.WaitOne(20) {
		t.Fatal("first wait should consume the auto-reset signal")
	}
	if <-event.WaitOne(10) {
		t.Fatal("second wait should time out after auto-reset consumed the signal")
	}
}

func TestEventTimeoutAndReset(t *testing.T) {
	event := CreateEventWaitHandle(Manual)
	if <-event.WaitOne(5) {
		t.Fatal("expected timeout on an unsignaled event")
	}
	event.Set()
	if !<-event.WaitOne(-1) {
		t.Fatal("expected manual event to remain signaled")
	}
	event.Reset()
	if <-event.WaitOne(5) {
		t.Fatal("expected reset event to be unsignaled")
	}
}
