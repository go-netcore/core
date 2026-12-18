// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/go-netcore/core/threading"
)

func TestSignalMonitorStopsOnCancellationAndCanRestart(t *testing.T) {
	firstSource := threading.NewCancellationTokenSource()
	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		SignalMonitor(func(os.Signal, int) {}, firstSource.Token(), time.Millisecond, 1)
	}()
	time.Sleep(10 * time.Millisecond)
	firstSource.Cancel()
	select {
	case <-firstDone:
	case <-time.After(time.Second):
		t.Fatal("SignalMonitor did not stop after cancellation")
	}

	secondSource := threading.NewCancellationTokenSource()
	secondSource.Cancel()
	secondDone := make(chan struct{})
	go func() {
		defer close(secondDone)
		SignalMonitor(func(os.Signal, int) {}, secondSource.Token(), time.Millisecond, 1)
	}()
	select {
	case <-secondDone:
	case <-time.After(time.Second):
		t.Fatal("SignalMonitor could not be restarted")
	}
}

func TestSignalMonitorRejectsNilArguments(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected nil action to panic")
		}
	}()
	SignalMonitor[int](nil, threading.NewCancellationTokenSource().Token(), time.Millisecond)
}

func TestTrySignalMonitorReportsBusyMonitor(t *testing.T) {
	firstSource := threading.NewCancellationTokenSource()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = TrySignalMonitor(func(os.Signal, int) {}, firstSource.Token(), time.Millisecond, 1)
	}()
	waitForSignalMonitorRegistration(t)

	secondSource := threading.NewCancellationTokenSource()
	defer secondSource.Cancel()
	err := TrySignalMonitor(func(os.Signal, int) {}, secondSource.Token(), time.Millisecond, 1)
	if !errors.Is(err, ErrSignalMonitorRunning) {
		t.Fatalf("TrySignalMonitor() error = %v, want %v", err, ErrSignalMonitorRunning)
	}
	firstSource.Cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("first signal monitor did not stop")
	}
}

func waitForSignalMonitorRegistration(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		signalMonitorLocker.Lock()
		running := signalMonitoring
		signalMonitorLocker.Unlock()
		if running {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("signal monitor was not registered")
}
