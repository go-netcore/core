# GO-NETCORE caching component

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/caching.svg)](https://pkg.go.dev/github.com/go-netcore/core/caching)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/caching)

## Design

* [ICache](https://pkg.go.dev/github.com/go-netcore/core/caching#ICache) defines synchronous and asynchronous cache operations.
* [MemoryCache](https://pkg.go.dev/github.com/go-netcore/core/caching#MemoryCache) is a concurrency-safe, entry-bounded in-memory implementation with LRU eviction.
* The default entry limit is `10000`, and background cleanup runs once per minute. A cleanup interval of `0` selects the default; a negative value disables background cleanup.
* `Get` and `Set` copy `[]byte` values, so callers cannot mutate internal cache storage through aliases.
* Expiration policies include absolute time, relative-to-now time, and sliding expiration. Absolute and sliding expiration cannot be combined.
* The cache limits entry count, not total bytes. Callers must separately bound large values.

## Example

```go
cache := core.New[*caching.MemoryCache](10_000)
defer cache.Dispose()

cache.Set("key", []byte("value"), caching.Options{
    SlidingExpiration: time.Minute,
})

value := cache.Get("key")
```

Asynchronous methods submit work to the global `core/threading` task pool. Callers remain responsible for timeout, cancellation, and upstream load control.
