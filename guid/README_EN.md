# GO-NETCORE unique identifier component

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/guid.svg)](https://pkg.go.dev/github.com/go-netcore/core/guid)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/guid)

## GUID

`NewGuid()` generates a 16-byte identifier from time, machine identity, process ID, and an incrementing sequence. `NewGuidWithArray` wraps caller-provided bytes in an immutable GUID value.

```go
id := guid.NewGuid()
plain := id.ToString()              // 32 hexadecimal characters
microsoft := id.ToMicrosoftString() // 36-character Microsoft style
```

Examples:

* Plain: `66603ea538408780c79c47ddc57f548b`
* Microsoft style: `66603ea5-3840-8780-c79c-47ddc57f548b`

## Snowflake

`NewSnowFlake(workerId, machineId)` generates immutable Snowflake identifiers. Both IDs must be in the inclusive range `0` to `31`. Generation is concurrency-safe and monotonic for each worker/machine pair.

```go
id := guid.NewSnowFlake(1, 1)
value := id.ToUint64()
text := id.ToString()
```

> GUIDs and Snowflake IDs are identifiers, not cryptographically secure random values. Do not use them directly as access tokens, passwords, or secrets.
