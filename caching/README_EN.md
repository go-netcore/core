# GO-NETCORE caching component

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/caching.svg)](https://pkg.go.dev/github.com/go-netcore/core/caching)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/caching)

## Design

`core/caching` provides a minimal byte-cache abstraction that only handles storage, expiration, and eviction. It does not own business semantics:

* [ICache](https://pkg.go.dev/github.com/go-netcore/core/caching#ICache) operates on opaque `[]byte` values and does not perform serialization, deserialization, or business data formatting.
* It does not decide whether a cache miss is an error, and it does not own fallback, logging, or alerting policy.
* Caching is best-effort: misses, missing keys, empty values, and backend failures all appear at the interface as "no usable value" or a no-op without disrupting the caller.
* It provides no distributed locking, transactions, strong consistency, or cross-instance coordination, and it must not be treated as the only reliable data store.

## Interface Contract

* `Get` returns `nil` when no usable value is available. Misses, expired entries, empty values, and backend failures are not distinguished by the interface; callers should explicitly check for `nil` or `len(value) == 0`.
* `Set`, `Refresh`, and `Remove` are best-effort operations without return values. Callers cannot use them to confirm persistence, refresh success, or deletion success.
* The interface has no hit-status flag. Whether an empty byte slice counts as a miss is a caller or wrapper decision.
* `ICache` accepts no context or deadline. A `CancellationToken` on an asynchronous method only controls task scheduling and pre-start cancellation; it cannot guarantee cancellation of a cache call that has already started.
* Concrete implementations must own connection pooling, read/write timeouts, reconnection, and concurrency safety. Callers cannot rely on `ICache` to propagate timeouts or assume that a blocking call will be cancelled.

## Caller Wrapper Responsibilities

Applications should normally add a business cache layer above `ICache` that centralizes:

* Explicit empty checks after reads, followed by a decision to fall back to the database, return a default value, or log the event.
* Unified serialization, expiration mapping, empty-value fallback, error degradation, retries, and circuit breaking.
* Hit-rate, latency, and error metrics; `ICache` does not collect statistics.
* Key conventions including environment, tenant, business domain, and version so that accidental cross-environment reuse fails visibly instead of corrupting data.

Businesses that need to distinguish an empty byte slice from a miss should make that decision in the wrapper. Cached data must not be treated as the authoritative source of truth.

## Implementer Responsibilities

* Backend failures such as connection errors, network errors, and storage timeouts should be handled inside the implementation, for example by logging or recording metrics and then returning `nil` or performing a no-op. They must not be returned to the caller or raised as panics for recoverable backend faults.
* Invalid arguments and configuration should still be validated during configuration or before the call; for example, `MemoryCache` panics when absolute and sliding expiration are configured together.
* If an implementation uses internal goroutines, it must ensure that panics cannot escape those goroutines and crash the process.
* Implementations store and retrieve by the supplied key only; key normalization belongs to the wrapper layer.
* Stateful consumers such as `session` must account for the fact that cache unavailability appears as a miss and may cause session recreation or key rotation, while a silently failed write cannot be confirmed through the interface. Their reliability depends on the concrete implementation and its timeout configuration.

## MemoryCache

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
