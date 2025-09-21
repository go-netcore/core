// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package caching

import (
	"sync"
	"time"
)
import "github.com/go-netcore/core/threading"

// MemoryCache is memory-based caching.
type MemoryCache struct {
	_c map[string][]byte
	_o map[string]Options
	_l *sync.Mutex
}

func (t *MemoryCache) Ctor() {
	t._c = make(map[string][]byte)
	t._o = make(map[string]Options)
	t._l = &sync.Mutex{}
}

// Get cached data for the specified key.
func (t *MemoryCache) Get(key string) []byte {
	t._l.Lock()
	defer t._l.Unlock()
	return t._c[key]
}

// GetAsync is asynchronous version of Get.
func (t *MemoryCache) GetAsync(key string, cancellationToken *threading.CancellationToken) threading.TaskAny[[]byte] {
	return threading.RunTaskF11(func(k string) []byte {
		return t.Get(k)
	}, cancellationToken, key)
}

// Refresh Not required, Not implemented
func (t *MemoryCache) Refresh(string) {}

// RefreshAsync is asynchronous version of Refresh.
func (t *MemoryCache) RefreshAsync(string, *threading.CancellationToken) threading.Task {
	return threading.CompletedTask()
}

// Remove cached data for the specified key.
func (t *MemoryCache) Remove(key string) {
	t._l.Lock()
	defer t._l.Unlock()
	delete(t._c, key)
}

// RemoveAsync is asynchronous version of Remove.
func (t *MemoryCache) RemoveAsync(key string, cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTaskA1(func(k string) {
		t.Remove(k)
	}, cancellationToken, key)
}

// Set the data of the specified key to the cache.
func (t *MemoryCache) Set(key string, value []byte, options Options) {
	if !options.AbsoluteExpiration.IsZero() && options.SlidingExpiration > 0 {
		panic("absolute expiration and sliding expiration cannot be set simultaneously")
	}
	t._l.Lock()
	defer t._l.Unlock()
	t._c[key] = value
	t._o[key] = options
	threading.RunTaskA2(func(k string, o Options) {
		c := o.AbsoluteExpiration.Second() - time.Now().Second()
		if c > 0 {
			a := threading.CreateEventWaitHandle(threading.Auto)
			a.WaitOne(c)
			t.Remove(k)
		}
	}, nil, key, options).ContinueWith(func(obj ...any) {
		obj[0].(*MemoryCache).Remove(obj[1].(string))
	}, t)
}

// SetAsync is asynchronous version of Set.
func (t *MemoryCache) SetAsync(key string, value []byte, options Options, cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTaskA3(func(k string, v []byte, o Options) {
		t.Set(k, v, o)
	}, cancellationToken, key, value, options)
}
