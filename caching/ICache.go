// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package caching

import "time"
import "github.com/go-netcore/core/threading"

// ICache is a minimal, best-effort byte-cache abstraction. Implementations
// store opaque []byte values and do not own serialization, business data
// formatting, fallback, logging, or alerting policy.
//
// Cache misses, missing keys, empty values, and recoverable backend failures are
// not surfaced as errors. Callers must explicitly check for nil or an empty
// value and decide whether that means a miss. Implementations should handle
// backend failures internally without panicking to the caller and must own
// connection pooling, timeouts, reconnection, and concurrency safety.
type ICache interface {
	// Get returns the cached value for key, or nil when no usable value is
	// available. Misses, expired entries, empty values, and backend failures are
	// not distinguished by the interface.
	Get(key string) []byte
	// GetAsync is the asynchronous form of Get. The cancellation token controls
	// task scheduling and pre-start cancellation; it does not guarantee
	// interruption of a cache operation that has already started.
	GetAsync(key string, cancellationToken *threading.CancellationToken) threading.TaskAny[[]byte]
	// Refresh refreshes the cache entry for key on a best-effort basis. It has
	// no result and must not panic to the caller for recoverable backend
	// failures.
	Refresh(key string)
	// RefreshAsync is the asynchronous form of Refresh.
	RefreshAsync(key string, cancellationToken *threading.CancellationToken) threading.Task
	// Remove deletes the cache entry for key on a best-effort basis. It has no
	// result and must not panic to the caller for recoverable backend failures.
	Remove(key string)
	// RemoveAsync is the asynchronous form of Remove.
	RemoveAsync(key string, cancellationToken *threading.CancellationToken) threading.Task
	// Set stores value for key on a best-effort basis. It has no result and must
	// not panic to the caller for recoverable backend failures.
	Set(key string, value []byte, options Options)
	// SetAsync is the asynchronous form of Set.
	SetAsync(key string, value []byte, options Options, cancellationToken *threading.CancellationToken) threading.Task
}

// Options configures cache entry expiration.
type Options struct {
	// AbsoluteExpiration is the fixed expiration time. It cannot be combined
	// with SlidingExpiration in MemoryCache.
	AbsoluteExpiration time.Time
	// AbsoluteExpirationRelativeToNow is an absolute expiration relative to
	// the time of the write.
	AbsoluteExpirationRelativeToNow time.Duration
	// SlidingExpiration extends the entry lifetime on access. It cannot be
	// combined with AbsoluteExpiration in MemoryCache.
	SlidingExpiration time.Duration
}
