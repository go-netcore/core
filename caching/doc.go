// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package caching provides a minimal byte-cache abstraction and a bounded
// in-memory implementation.
//
// # Thin cache contract
//
// ICache operates on opaque []byte values. It does not serialize objects,
// interpret business data, decide whether a miss is an error, or own fallback,
// logging, or alerting policy. Caching is best-effort: misses, missing keys,
// empty values, and backend failures all appear at the interface as no usable
// value or a no-op without disrupting the caller.
//
// Get returns nil when no usable value is available. Set, Refresh, and Remove
// have no return values and provide no confirmation that an operation reached
// the backend. ICache has no context or deadline parameter; cancellation tokens
// on asynchronous methods only control scheduling and pre-start cancellation.
//
// # Caller responsibilities
//
// Callers should explicitly check for nil or an empty byte slice after Get and
// decide whether to fall back to a database, return a default value, or log the
// event. Serialization, expiration mapping, empty-value handling, degradation,
// metrics, and key conventions belong in a wrapper layer. Implementations must
// handle recoverable backend failures internally without returning errors or
// panicking to the caller, and must own connection pooling, timeouts,
// reconnection, and concurrency safety.
//
// # Memory-based cache
//
// MemoryCache is a concurrency-safe, entry-bounded in-memory implementation of
// ICache with LRU eviction, expiration handling, and background cleanup. Get
// and Set copy []byte values so callers cannot mutate internal storage. It
// limits entry count, not total bytes.
//
// # Core Object
//
// ICache,
// MemoryCache,
// Options
package caching

// @ Create by 18lii 2025-8-8
