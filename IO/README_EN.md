# GO-NETCORE I/O components

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/IO.svg)](https://pkg.go.dev/github.com/go-netcore/core/IO)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/IO)

## Overview

This package defines the I/O stream abstractions used by GO-NETCORE and adds asynchronous operations, timeouts, and file watching on top of the Go standard library. It includes:

* `Stream` and `StreamBase`: stream contract and default implementation.
* `FileWatcher`: polling-based file change detection with `Watch`, `Unwatch`, and `Stop`.
* `SignalMonitor`: delivers catchable process signals to a callback and can be stopped through a cancellation token.

> This package is primarily an internal framework API. Applications that only need standard I/O should prefer the Go standard library.
