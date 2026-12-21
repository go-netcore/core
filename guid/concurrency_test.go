// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package guid

import (
	"sync"
	"testing"
)

func TestNewGuidReturnsIndependentSnapshots(t *testing.T) {
	first := NewGuid()
	firstValue := first.ToString()
	_ = NewGuid()
	if first.ToString() != firstValue {
		t.Fatal("a generated GUID was mutated by a later call")
	}
}

func TestNewGuidConcurrentUniqueness(t *testing.T) {
	const workers = 16
	const perWorker = 2000
	results := make(chan string, workers*perWorker)
	var waiters sync.WaitGroup
	for i := 0; i < workers; i++ {
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			for j := 0; j < perWorker; j++ {
				results <- NewGuid().ToString()
			}
		}()
	}
	waiters.Wait()
	close(results)
	seen := make(map[string]struct{}, workers*perWorker)
	for value := range results {
		if _, exists := seen[value]; exists {
			t.Fatalf("duplicate GUID: %s", value)
		}
		seen[value] = struct{}{}
	}
}

func TestNewSnowFlakeConcurrentUniqueness(t *testing.T) {
	const workers = 8
	const perWorker = 3000
	results := make(chan uint64, workers*perWorker)
	var waiters sync.WaitGroup
	for i := 0; i < workers; i++ {
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			for j := 0; j < perWorker; j++ {
				results <- NewSnowFlake(1, 1).ToUint64()
			}
		}()
	}
	waiters.Wait()
	close(results)
	seen := make(map[uint64]struct{}, workers*perWorker)
	for value := range results {
		if _, exists := seen[value]; exists {
			t.Fatalf("duplicate Snowflake ID: %d", value)
		}
		seen[value] = struct{}{}
	}
}

func TestNewSnowFlakeRejectsInvalidIDs(t *testing.T) {
	for _, args := range [][2]int64{{-1, 0}, {0, -1}, {32, 0}, {0, 32}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected panic for IDs %v", args)
				}
			}()
			NewSnowFlake(args[0], args[1])
		}()
	}
}
