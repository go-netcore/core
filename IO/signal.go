// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import (
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/go-netcore/core/threading"
)

var (
	signalMonitorLocker sync.Mutex
	signalMonitoring    bool
)

// ErrSignalMonitorRunning indicates that another process-wide signal monitor is
// already active.
var ErrSignalMonitorRunning = errors.New("IO: signal monitor is already running")

// SignalMonitor handles process termination signals until token is cancelled.
// Only one monitor can run at a time in a process. It returns
// ErrSignalMonitorRunning when another monitor already owns the signal channel.
func SignalMonitor[T any](action func(os.Signal, T), token *threading.CancellationToken, delay time.Duration, states ...T) error {
	return TrySignalMonitor(action, token, delay, states...)
}

// TrySignalMonitor is the observable variant of SignalMonitor. It returns
// ErrSignalMonitorRunning when another monitor owns the process signal channel.
func TrySignalMonitor[T any](action func(os.Signal, T), token *threading.CancellationToken, delay time.Duration, states ...T) error {
	if action == nil {
		panic("signal action cannot be nil")
	}
	if token == nil {
		panic("cancellation token cannot be nil")
	}

	signalMonitorLocker.Lock()
	if signalMonitoring {
		signalMonitorLocker.Unlock()
		return ErrSignalMonitorRunning
	}
	signalMonitoring = true
	signalMonitorLocker.Unlock()
	defer func() {
		signalMonitorLocker.Lock()
		signalMonitoring = false
		signalMonitorLocker.Unlock()
	}()

	channel := make(chan os.Signal, 1)
	signal.Notify(channel, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(channel)

	state := *new(T)
	if len(states) > 0 {
		state = states[0]
	}
	if delay <= 0 {
		delay = 5 * time.Second
	}

	for {
		select {
		case <-token.Done():
			return nil
		case received := <-channel:
			action(received, state)
			timer := time.NewTimer(delay)
			select {
			case <-token.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return nil
			case <-timer.C:
			}
		}
	}
}
