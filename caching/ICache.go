// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package caching

import "time"
import "github.com/go-netcore/core/threading"

// ICache is a unified standard abstraction for caching classes, allowing for
// different implementations of caching on different requirements.
type ICache interface {
	// Get cached data for the specified key
	Get(key string) []byte
	// GetAsync is asynchronous method, get cached data for the specified key
	GetAsync(key string, cancellationToken *threading.CancellationToken) threading.TaskAny[[]byte]
	// Refresh catch data
	Refresh(key string)
	// RefreshAsync is Asynchronous method, refresh catch data
	RefreshAsync(key string, cancellationToken *threading.CancellationToken) threading.Task
	// Remove cached data for the specified key
	Remove(key string)
	// RemoveAsync is Asynchronous method, remove cached data for the specified key
	RemoveAsync(key string, cancellationToken *threading.CancellationToken) threading.Task
	// Set the data of the specified key to the cache
	Set(key string, value []byte, options Options)
	// SetAsync  is Asynchronous method, set the data of the specified key to th cache
	SetAsync(key string, value []byte, options Options, cancellationToken *threading.CancellationToken) threading.Task
}

// Options cache configuration options
type Options struct {
	// Absolute expiration time, this parameter cannot be used together with SlidingExpiration,
	// otherwise an exception will be thrown.
	AbsoluteExpiration time.Time
	// Compared to the current absolute expiration date.
	AbsoluteExpirationRelativeToNow time.Duration
	// Sliding expiration time，this parameter cannot be used together with AbsoluteExpiration,
	// otherwise exception will be thrown.
	SlidingExpiration time.Duration
}
