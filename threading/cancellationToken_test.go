// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"sync"
	"testing"
)

func TestCancellationTokenDoneIsLazyAndStable(t *testing.T) {
	source := NewCancellationTokenSource()
	token := source.Token()
	if token._done != nil {
		t.Fatal("Ctor() allocated the Done channel eagerly")
	}

	first := token.Done()
	if first == nil {
		t.Fatal("Done() returned a nil channel")
	}
	if second := token.Done(); second != first {
		t.Fatal("Done() returned a different channel before cancellation")
	}

	source.Cancel()
	select {
	case <-first:
	default:
		t.Fatal("Done() channel was not closed after cancellation")
	}
}

func TestCancellationTokenDoneAfterCancelUsesSharedClosedChannel(t *testing.T) {
	firstSource := NewCancellationTokenSource()
	firstSource.Cancel()
	first := firstSource.Token().Done()

	secondSource := NewCancellationTokenSource()
	secondSource.Cancel()
	second := secondSource.Token().Done()

	if first != second {
		t.Fatal("cancelled tokens did not share the closed Done channel")
	}
	select {
	case <-first:
	default:
		t.Fatal("shared Done channel was not closed")
	}
}

func TestCancellationTokenDoneConcurrentWithCancel(t *testing.T) {
	const rounds = 32
	const callers = 16
	for round := 0; round < rounds; round++ {
		source := NewCancellationTokenSource()
		start := make(chan struct{})
		doneChannels := make(chan (<-chan struct{}), callers)
		var wait sync.WaitGroup
		wait.Add(callers)
		for caller := 0; caller < callers; caller++ {
			go func() {
				defer wait.Done()
				<-start
				doneChannels <- source.Token().Done()
			}()
		}
		close(start)
		source.Cancel()
		wait.Wait()
		close(doneChannels)
		for done := range doneChannels {
			select {
			case <-done:
			default:
				t.Fatal("Done() channel was not closed after concurrent cancellation")
			}
		}
	}
}

func BenchmarkNewCancellationTokenSource(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		source := NewCancellationTokenSource()
		_ = source.Token().IsCancel()
	}
}
