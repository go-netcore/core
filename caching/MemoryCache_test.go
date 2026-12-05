package caching

import (
	"bytes"
	"sync"
	"testing"
	"time"

	"github.com/go-netcore/core/threading"
)

func TestMemoryCacheCopiesInputAndOutput(t *testing.T) {
	cache := NewMemoryCache(10)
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

func TestMemoryCacheRelativeExpiration(t *testing.T) {
	cache := NewMemoryCache(10)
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
	cache := NewMemoryCache(10)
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
	cache := NewMemoryCache(2)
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
	cache := NewMemoryCache(10)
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
	cache := NewMemoryCache(64)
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
	cache := NewMemoryCacheWithCleanup(10, time.Millisecond)
	cache.Dispose()
	cache.Dispose()
}

func TestMemoryCacheCancelledAsyncTask(t *testing.T) {
	cache := NewMemoryCache(10)
	defer cache.Dispose()
	source := threading.NewCancellationTokenSource()
	source.Cancel()
	task := cache.GetAsync("missing", source.Token())
	task.Wait()
	if !task.IsCanceled() && !task.IsCompleted() {
		t.Fatal("cancelled async task should finish")
	}
}
