# GO-NETCORE basic logging component

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/logging.svg)](https://pkg.go.dev/github.com/go-netcore/core/logging)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/logging)

## Behavior and defaults

* Supports `DEBUG`, `INFO`, `WARNING`, and `ERROR`; all levels are enabled by default.
* `IsEnabled`, `Log`, `LogPrefixedf`, and `LogRecord` panic consistently for unknown levels.
* Writes to `os.Stdout` with color enabled by default. The formatting buffer defaults to `32 KiB`.
* `Logger` is concurrency-safe. Writes from one instance are serialized by a mutex. It is a synchronous logger and may block the caller when the writer is slow.
* Formatting buffers are reused through `sync.Pool`; log writes are not moved to an asynchronous queue.
* Plain, argument-free formats without `%` use a bounded template cache (at most 256 entries) to skip `fmt` parsing.
* Configuration is immutable after first use. Later calls to `Ctor` or `CtorOptions` do not replace an existing configuration.
* `LastError()` exposes the most recent writer error so applications can monitor logging failures.

## Configuration example

```go
options := logging.Options{}
options.Ctor()
options.SetLevel(logging.INFORMATION)
options.SetWriter(os.Stdout)
options.SetColor(false)

logger := &logging.Logger{}
logger.CtorOptions(options)
logger.Information("server started")
```

## Log format

`yyyy-MM-dd HH:mm:ss [LEVEL] message`

`LogCore(core.Type, LogLevel, format, args...)` adds the caller's type information after the level. Example:

```text
2025-07-24 16:38:01 [INFO] github.com/go-netcore/example - this is example log
```

`LogPrefixedf(LogLevel, prefix, format, args...)` accepts a precomputed prefix and formats the prefix and message directly into the reusable buffer. An empty prefix omits the separator.

`LogRecord(LogLevel, prefix, message []byte)` accepts an already encoded message, skips `fmt` parsing, and copies it into the reusable buffer. It is intended for pre-serialized structured logs or high-frequency fixed text.

> This component favors simplicity, predictable behavior, and thread safety over high-throughput logging. High-volume or audit-critical workloads should use a dedicated logging backend.
