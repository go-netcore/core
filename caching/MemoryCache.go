// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package caching

import (
	"container/list"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-netcore/core/threading"
)

const (
	defaultMemoryCacheMaxEntries      = 10_000
	defaultMemoryCacheCleanupInterval = time.Minute
)

// IMemoryCache defines the common in-memory cache contract.
type IMemoryCache interface {
	// Get returns a copy of the cached value for key, or nil when the key is
	// missing or expired.
	Get(key string) []byte
	// Set stores a copy of value for key using the supplied expiration options.
	Set(key string, value []byte, options Options)
	// Remove deletes the cached entry for key.
	Remove(key string)
	// Refresh extends the sliding expiration of an existing entry.
	Refresh(key string)
	// TryGetValue returns a copy of the cached value and reports whether a
	// usable value exists.
	TryGetValue(key string) (any, bool)
}

type memoryCacheEntry struct {
	key       string
	value     []byte
	options   Options
	expiresAt time.Time
	element   *list.Element
}

// MemoryCache is a concurrency-safe, bounded in-memory cache.
type MemoryCache struct {
	_locker      sync.Mutex
	_initLocker  sync.Mutex
	_items       map[string]*memoryCacheEntry
	_lru         *list.List
	_maxEntries  int
	_cleanup     time.Duration
	_stop        chan struct{}
	_initialized atomic.Bool
	_cleanupOnce sync.Once
	_disposeOnce sync.Once
}

// Ctor initializes a cache with production defaults.
func (t *MemoryCache) Ctor() {
	t.initialize(defaultMemoryCacheMaxEntries, defaultMemoryCacheCleanupInterval, false)
}

// Ctor_ initializes a cache with a bounded number of entries.
func (t *MemoryCache) Ctor_(maxEntries int) {
	t.initialize(maxEntries, defaultMemoryCacheCleanupInterval, true)
}

// Ctor__ initializes a cache with explicit capacity and cleanup interval.
// Zero selects the default one-minute interval; a negative interval disables
// the background cleanup loop.
func (t *MemoryCache) Ctor__(maxEntries int, cleanupInterval time.Duration) {
	t.initialize(maxEntries, cleanupInterval, true)
}

func (t *MemoryCache) initialize(maxEntries int, cleanupInterval time.Duration, override bool) {
	if maxEntries <= 0 {
		maxEntries = defaultMemoryCacheMaxEntries
	}
	if cleanupInterval == 0 {
		cleanupInterval = defaultMemoryCacheCleanupInterval
	}

	t._initLocker.Lock()
	defer t._initLocker.Unlock()
	if !t._initialized.Load() {
		t._items = make(map[string]*memoryCacheEntry)
		t._lru = list.New()
		t._maxEntries = maxEntries
		t._cleanup = cleanupInterval
		t._stop = make(chan struct{})
		t._initialized.Store(true)
		return
	}
	if !override {
		return
	}

	// ginject calls the parameterless Ctor before the selected injected
	// constructor. Apply explicit constructor values before the first cache
	// operation starts the cleanup loop.
	t._locker.Lock()
	t._maxEntries = maxEntries
	t._locker.Unlock()
	t._cleanup = cleanupInterval
}

func (t *MemoryCache) ensureInit() {
	t.ensureInitialized()
	t._cleanupOnce.Do(t.startCleanupLoop)
}

func (t *MemoryCache) ensureInitialized() {
	if t._initialized.Load() {
		return
	}
	t.initialize(defaultMemoryCacheMaxEntries, defaultMemoryCacheCleanupInterval, false)
}

func (t *MemoryCache) startCleanupLoop() {
	t._initLocker.Lock()
	interval := t._cleanup
	stop := t._stop
	t._initLocker.Unlock()
	if interval > 0 {
		go t.cleanupLoop(interval, stop)
	}
}

// Dispose stops the background cleanup loop. It is safe to call more than once.
func (t *MemoryCache) Dispose() {
	t.ensureInitialized()
	t._disposeOnce.Do(func() {
		t._initLocker.Lock()
		defer t._initLocker.Unlock()
		close(t._stop)
	})
}

func (t *MemoryCache) cleanupLoop(interval time.Duration, stop <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			t.removeExpired(time.Now())
		case <-stop:
			return
		}
	}
}

func (t *MemoryCache) removeExpired(now time.Time) {
	t._locker.Lock()
	defer t._locker.Unlock()
	for _, entry := range t._items {
		if isExpired(entry, now) {
			t.removeLocked(entry)
		}
	}
}

func isExpired(entry *memoryCacheEntry, now time.Time) bool {
	return !entry.expiresAt.IsZero() && !now.Before(entry.expiresAt)
}

// Get returns a copy of the cached value. The returned slice never aliases the
// cache's internal storage.
func (t *MemoryCache) Get(key string) []byte {
	t.ensureInit()
	now := time.Now()
	t._locker.Lock()
	defer t._locker.Unlock()
	entry, ok := t._items[key]
	if !ok {
		return nil
	}
	if isExpired(entry, now) {
		t.removeLocked(entry)
		return nil
	}
	if entry.options.SlidingExpiration > 0 {
		entry.expiresAt = now.Add(entry.options.SlidingExpiration)
	}
	t._lru.MoveToFront(entry.element)
	return cloneBytes(entry.value)
}

// TryGetValue returns a copy of the cached value and reports whether a usable
// value exists.
func (t *MemoryCache) TryGetValue(key string) (any, bool) {
	value := t.Get(key)
	if value == nil {
		return nil, false
	}
	return value, true
}

// GetAsync is asynchronous version of Get.
func (t *MemoryCache) GetAsync(key string, cancellationToken *threading.CancellationToken) threading.TaskAny[[]byte] {
	return threading.RunTaskF11(func(k string) []byte {
		return t.Get(k)
	}, cancellationToken, key)
}

// Refresh extends the sliding expiration of an existing entry.
func (t *MemoryCache) Refresh(key string) {
	t.ensureInit()
	now := time.Now()
	t._locker.Lock()
	defer t._locker.Unlock()
	entry, ok := t._items[key]
	if !ok {
		return
	}
	if isExpired(entry, now) {
		t.removeLocked(entry)
		return
	}
	if entry.options.SlidingExpiration > 0 {
		entry.expiresAt = now.Add(entry.options.SlidingExpiration)
	}
	t._lru.MoveToFront(entry.element)
}

// RefreshAsync is asynchronous version of Refresh.
func (t *MemoryCache) RefreshAsync(key string, cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTaskA1(func(k string) {
		t.Refresh(k)
	}, cancellationToken, key)
}

// Remove cached data for the specified key.
func (t *MemoryCache) Remove(key string) {
	t.ensureInit()
	t._locker.Lock()
	defer t._locker.Unlock()
	if entry, ok := t._items[key]; ok {
		t.removeLocked(entry)
	}
}

// RemoveAsync is asynchronous version of Remove.
func (t *MemoryCache) RemoveAsync(key string, cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTaskA1(func(k string) {
		t.Remove(k)
	}, cancellationToken, key)
}

// Set stores a copy of the value with the specified expiration policy.
func (t *MemoryCache) Set(key string, value []byte, options Options) {
	t.ensureInit()
	now := time.Now()
	options, expiresAt := normalizeExpiration(options, now)
	t._locker.Lock()
	defer t._locker.Unlock()

	if !expiresAt.IsZero() && !now.Before(expiresAt) {
		if entry, ok := t._items[key]; ok {
			t.removeLocked(entry)
		}
		return
	}
	entry, ok := t._items[key]
	if !ok {
		t.evictLocked(now)
		entry = &memoryCacheEntry{key: key}
		t._items[key] = entry
		entry.element = t._lru.PushFront(entry)
	} else {
		t._lru.MoveToFront(entry.element)
	}
	entry.value = cloneBytes(value)
	entry.options = options
	entry.expiresAt = expiresAt
}

// SetAsync is asynchronous version of Set.
func (t *MemoryCache) SetAsync(key string, value []byte, options Options, cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTaskA3(func(k string, v []byte, o Options) {
		t.Set(k, v, o)
	}, cancellationToken, key, cloneBytes(value), options)
}
func normalizeExpiration(options Options, now time.Time) (Options, time.Time) {
	if options.SlidingExpiration > 0 && (!options.AbsoluteExpiration.IsZero() || options.AbsoluteExpirationRelativeToNow > 0) {
		panic("absolute expiration and sliding expiration cannot be set simultaneously")
	}
	absolute := options.AbsoluteExpiration
	if options.AbsoluteExpirationRelativeToNow > 0 {
		relative := now.Add(options.AbsoluteExpirationRelativeToNow)
		if absolute.IsZero() || relative.Before(absolute) {
			absolute = relative
		}
	}
	if options.SlidingExpiration > 0 {
		return options, now.Add(options.SlidingExpiration)
	}
	return options, absolute
}

func (t *MemoryCache) evictLocked(now time.Time) {
	if len(t._items) < t._maxEntries {
		return
	}
	for _, entry := range t._items {
		if isExpired(entry, now) {
			t.removeLocked(entry)
			if len(t._items) < t._maxEntries {
				return
			}
		}
	}
	for len(t._items) >= t._maxEntries && t._lru.Len() > 0 {
		entry := t._lru.Back().Value.(*memoryCacheEntry)
		t.removeLocked(entry)
	}
}

func (t *MemoryCache) removeLocked(entry *memoryCacheEntry) {
	delete(t._items, entry.key)
	if entry.element != nil {
		t._lru.Remove(entry.element)
		entry.element = nil
	}
}

func cloneBytes(value []byte) []byte {
	if value == nil {
		return nil
	}
	result := make([]byte, len(value))
	copy(result, value)
	return result
}
