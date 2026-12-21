// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package caching

import (
	"bytes"
	"sync"
	"testing"
	"time"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

func TestMemoryCacheConstructors(t *testing.T) {
	defaults := core.New[*MemoryCache]()
	defer defaults.Dispose()
	if defaults._maxEntries != defaultMemoryCacheMaxEntries {
		t.Fatalf("default max entries = %d, want %d", defaults._maxEntries, defaultMemoryCacheMaxEntries)
	}
	if defaults._cleanup != defaultMemoryCacheCleanupInterval {
		t.Fatalf("default cleanup interval = %s, want %s", defaults._cleanup, defaultMemoryCacheCleanupInterval)
	}

	bounded := core.New[*MemoryCache](3)
	defer bounded.Dispose()
	if bounded._maxEntries != 3 {
		t.Fatalf("bounded max entries = %d, want 3", bounded._maxEntries)
	}

	cleanup := core.New[*MemoryCache](7, 2*time.Millisecond)
	defer cleanup.Dispose()
	if cleanup._maxEntries != 7 || cleanup._cleanup != 2*time.Millisecond {
		t.Fatalf("explicit constructor = (%d, %s), want (7, 2ms)", cleanup._maxEntries, cleanup._cleanup)
	}
}

func TestMemoryCacheInjectedConstructorOverridesDefaultInitialization(t *testing.T) {
	cache := core.New[*MemoryCache]()
	cache.Ctor_(2)
	defer cache.Dispose()

	cache.Set("a", []byte("a"), Options{})
	cache.Set("b", []byte("b"), Options{})
	cache.Set("c", []byte("c"), Options{})
	if cache._maxEntries != 2 || len(cache._items) != 2 {
		t.Fatalf("injected constructor left %d entries with max %d, want 2 and 2", len(cache._items), cache._maxEntries)
	}

	cleanup := core.New[*MemoryCache]()
	cleanup.Ctor__(3, -time.Second)
	defer cleanup.Dispose()
	if cleanup._maxEntries != 3 || cleanup._cleanup != -time.Second {
		t.Fatalf("injected cleanup constructor = (%d, %s), want (3, -1s)", cleanup._maxEntries, cleanup._cleanup)
	}
}

func TestMemoryCacheCopiesInputAndOutput(t *testing.T) {
	cache := core.New[*MemoryCache](10)
	defer cache.Dispose()
	value := []byte("original")
	cache.Set("key", value, Options{})
	value[0] = 'X'
	first := cache.Get("key")
	if !bytes.Equal(first, []byte("original")) {
		t.Fatalf("cache was polluted by caller input: %q", first)
	}
	first[0] = 'Y'
	second := cache.Get("key")
	if !bytes.Equal(second, []byte("original")) {
		t.Fatalf("cache returned an aliased value: %q", second)
	}
}

func TestMemoryCacheTryGetValue(t *testing.T) {
	cache := core.New[*MemoryCache](10)
	defer cache.Dispose()

	if value, ok := cache.TryGetValue("missing"); ok || value != nil {
		t.Fatalf("TryGetValue(missing) = (%#v, %v), want (nil, false)", value, ok)
	}

	cache.Set("key", []byte("value"), Options{})
	value, ok := cache.TryGetValue("key")
	if !ok {
		t.Fatal("TryGetValue should find an existing entry")
	}
	first, ok := value.([]byte)
	if !ok || !bytes.Equal(first, []byte("value")) {
		t.Fatalf("TryGetValue returned %#v, want []byte(\"value\")", value)
	}
	first[0] = 'X'
	if again, ok := cache.TryGetValue("key"); !ok || !bytes.Equal(again.([]byte), []byte("value")) {
		t.Fatalf("TryGetValue returned an aliased value: %#v", again)
	}

	cache.Set("empty", []byte{}, Options{})
	if value, ok := cache.TryGetValue("empty"); !ok || len(value.([]byte)) != 0 {
		t.Fatalf("TryGetValue(empty) = (%#v, %v), want non-nil empty value and true", value, ok)
	}

	cache.Set("expired", []byte("value"), Options{AbsoluteExpirationRelativeToNow: 20 * time.Millisecond})
	time.Sleep(40 * time.Millisecond)
	if value, ok := cache.TryGetValue("expired"); ok || value != nil {
		t.Fatalf("TryGetValue(expired) = (%#v, %v), want (nil, false)", value, ok)
	}
}

func TestMemoryCacheRelativeExpiration(t *testing.T) {
	cache := core.New[*MemoryCache](10)
	defer cache.Dispose()
	cache.Set("key", []byte("value"), Options{AbsoluteExpirationRelativeToNow: 20 * time.Millisecond})
	if cache.Get("key") == nil {
		t.Fatal("entry should exist before expiration")
	}
	time.Sleep(40 * time.Millisecond)
	if cache.Get("key") != nil {
		t.Fatal("entry should expire using a duration, independent of wall-clock seconds")
	}
}

func TestMemoryCacheSlidingExpirationAndRefresh(t *testing.T) {
	cache := core.New[*MemoryCache](10)
	defer cache.Dispose()
	cache.Set("key", []byte("value"), Options{SlidingExpiration: 50 * time.Millisecond})
	time.Sleep(30 * time.Millisecond)
	cache.Refresh("key")
	time.Sleep(30 * time.Millisecond)
	if cache.Get("key") == nil {
		t.Fatal("Refresh should extend sliding expiration")
	}
	time.Sleep(70 * time.Millisecond)
	if cache.Get("key") != nil {
		t.Fatal("entry should expire after sliding interval elapses")
	}
}

func TestMemoryCacheEvictsLeastRecentlyUsed(t *testing.T) {
	cache := core.New[*MemoryCache](2)
	defer cache.Dispose()
	cache.Set("a", []byte("a"), Options{})
	cache.Set("b", []byte("b"), Options{})
	if cache.Get("a") == nil {
		t.Fatal("expected a to exist")
	}
	cache.Set("c", []byte("c"), Options{})
	if cache.Get("b") != nil {
		t.Fatal("least recently used entry b should be evicted")
	}
	if cache.Get("a") == nil || cache.Get("c") == nil {
		t.Fatal("recently used entries must remain")
	}
}

func TestMemoryCacheRejectsMixedExpiration(t *testing.T) {
	cache := core.New[*MemoryCache](10)
	defer cache.Dispose()
	defer func() {
		if recover() == nil {
			t.Fatal("expected mixed absolute and sliding expiration to panic")
		}
	}()
	cache.Set("key", nil, Options{
		AbsoluteExpirationRelativeToNow: time.Second,
		SlidingExpiration:               time.Second,
	})
}

func TestMemoryCacheAsyncAndConcurrentAccess(t *testing.T) {
	cache := core.New[*MemoryCache](64)
	defer cache.Dispose()
	task := cache.SetAsync("key", []byte("value"), Options{}, nil)
	task.Wait()
	if !task.IsCompleted() {
		t.Fatal("SetAsync should complete")
	}
	if result := cache.GetAsync("key", nil).Result(); !bytes.Equal(result, []byte("value")) {
		t.Fatalf("GetAsync returned %q", result)
	}

	var waiters sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		waiters.Add(1)
		go func(id int) {
			defer waiters.Done()
			for i := 0; i < 100; i++ {
				key := string(rune('a' + id%4))
				cache.Set(key, []byte{byte(i)}, Options{SlidingExpiration: time.Minute})
				_ = cache.Get(key)
				cache.Refresh(key)
			}
		}(worker)
	}
	waiters.Wait()
}

func TestMemoryCacheDisposeIsIdempotent(t *testing.T) {
	cache := core.New[*MemoryCache](10, time.Millisecond)
	cache.Dispose()
	cache.Dispose()
}

func TestMemoryCacheCancelledAsyncTask(t *testing.T) {
	cache := core.New[*MemoryCache](10)
	defer cache.Dispose()
	source := threading.NewCancellationTokenSource()
	source.Cancel()
	task := cache.GetAsync("missing", source.Token())
	task.Wait()
	if !task.IsCanceled() && !task.IsCompleted() {
		t.Fatal("cancelled async task should finish")
	}
}
