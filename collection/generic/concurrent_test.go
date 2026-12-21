// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package generic

import (
	"sync"
	"testing"
)

func TestConcurrentDictionaryTryAddSemantics(t *testing.T) {
	dictionary := &ConcurrentDictionary[string, int]{}
	if !dictionary.TryAdd("a", 1) {
		t.Fatal("first TryAdd should report success")
	}
	if dictionary.TryAdd("a", 2) {
		t.Fatal("duplicate TryAdd should report failure")
	}
	value, ok := dictionary.TryGet("a")
	if !ok || value != 1 {
		t.Fatalf("TryGet returned (%d, %v), want (1, true)", value, ok)
	}
}

func TestConcurrentDictionaryRemoveAndZeroValue(t *testing.T) {
	var dictionary ConcurrentDictionary[string, int]
	if _, ok := dictionary.TryRemove("missing"); ok {
		t.Fatal("TryRemove should return false for a missing key")
	}
	dictionary.GetOrAdd("a", 7)
	value, ok := dictionary.TryRemove("a")
	if !ok || value != 7 {
		t.Fatalf("TryRemove returned (%d, %v), want (7, true)", value, ok)
	}
	if dictionary.ContainsKey("a") {
		t.Fatal("removed key should not be present")
	}
}

func TestConcurrentDictionaryConcurrentAccess(t *testing.T) {
	var dictionary ConcurrentDictionary[int, int]
	var waiters sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		waiters.Add(1)
		go func(worker int) {
			defer waiters.Done()
			for i := 0; i < 500; i++ {
				key := worker*500 + i
				if !dictionary.TryAdd(key, key*2) {
					t.Errorf("TryAdd failed for key %d", key)
					return
				}
				if value, ok := dictionary.TryGet(key); !ok || value != key*2 {
					t.Errorf("TryGet(%d) returned (%d, %v)", key, value, ok)
					return
				}
			}
		}(worker)
	}
	waiters.Wait()
}
