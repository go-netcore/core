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

func TestCancellationTokenSourceCancelAfterFires(t *testing.T) {
	source := NewCancellationTokenSource()
	callbackDone := make(chan struct{})
	source.Token().Register(func([]any) { close(callbackDone) })

	source.CancelAfter(20)
	select {
	case <-source.Token().Done():
	case <-time.After(time.Second):
		t.Fatal("token was not cancelled after the timeout")
	}
	if !source.Token().IsCancel() {
		t.Fatal("token state was not updated after cancellation")
	}
	select {
	case <-callbackDone:
	case <-time.After(time.Second):
		t.Fatal("cancellation callback was not invoked")
	}
	source.StopAfter()
	source.StopAfter()
}

func TestCancellationTokenSourceStopAfterIsIdempotent(t *testing.T) {
	source := NewCancellationTokenSource()
	source.CancelAfter(100)

	source.StopAfter()
	source.StopAfter()
	select {
	case <-source.Token().Done():
		t.Fatal("stopped timer still cancelled the token")
	case <-time.After(150 * time.Millisecond):
	}
}

func TestCancellationTokenSourceCancelAfterReplacesPendingTimer(t *testing.T) {
	source := NewCancellationTokenSource()
	source.CancelAfter(200)
	source.CancelAfter(20)

	select {
	case <-source.Token().Done():
	case <-time.After(time.Second):
		t.Fatal("replacement timer did not cancel the token")
	}
}

func TestCancellationTokenSourceCancelStopsTimer(t *testing.T) {
	source := NewCancellationTokenSource()
	source.CancelAfter(100)
	source.Cancel()

	source._locker.Lock()
	timer := source._timer
	source._locker.Unlock()
	if timer != nil {
		t.Fatal("Cancel did not clear the pending timer")
	}

	source.CancelAfter(20)
	time.Sleep(40 * time.Millisecond)
	source._locker.Lock()
	timer = source._timer
	source._locker.Unlock()
	if timer != nil {
		t.Fatal("CancelAfter started a timer after cancellation")
	}
}

func TestCancellationTokenConcurrentRegistrationIsExactlyOnce(t *testing.T) {
	source := NewCancellationTokenSource()
	const registrations = 128
	var registered sync.WaitGroup
	var invoked atomic.Int32
	registered.Add(registrations)
	for i := 0; i < registrations; i++ {
		go func() {
			source.Token().Register(func([]any) { invoked.Add(1) })
			registered.Done()
		}()
	}
	registered.Wait()
	source.Cancel()
	source.Cancel()
	if got := invoked.Load(); got != registrations {
		t.Fatalf("invoked callbacks = %d, want %d", got, registrations)
	}
}

func TestCancellationTokenRegisterAfterCancelInvokesImmediately(t *testing.T) {
	source := NewCancellationTokenSource()
	source.Cancel()
	invoked := false
	source.Token().Register(func([]any) { invoked = true })
	if !invoked {
		t.Fatal("registering on a cancelled token should invoke immediately")
	}
}

func TestLinkedTokenInheritsCancelledParent(t *testing.T) {
	parent := NewCancellationTokenSource()
	parent.Cancel()
	linked := CreateLinkedTokenSource(parent.Token())
	defer linked.Dispose()
	if !linked.Token().IsCancel() {
		t.Fatal("linked token did not inherit parent cancellation")
	}
	grandchild := CreateLinkedTokenSource(linked.Token())
	defer grandchild.Dispose()
	if !grandchild.Token().IsCancel() {
		t.Fatal("grandchild token did not inherit linked cancellation")
	}
}

func TestLinkedTokenDisposeUnregistersParentCallbacks(t *testing.T) {
	parent := NewCancellationTokenSource()
	for i := 0; i < 100; i++ {
		linked := CreateLinkedTokenSource(parent.Token())
		linked.Dispose()
	}
	parent.Token()._locker.Lock()
	callbacks := len(parent.Token()._callbacks)
	parent.Token()._locker.Unlock()
	if callbacks != 0 {
		t.Fatalf("parent callbacks = %d after dispose, want 0", callbacks)
	}

	linked := CreateLinkedTokenSource(parent.Token())
	linked.Dispose()
	parent.Cancel()
	if linked.Token().IsCancel() {
		t.Fatal("disposed linked source was cancelled by its parent")
	}
}
