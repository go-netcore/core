# GO-NETCORE unique identifier component

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/guid.svg)](https://pkg.go.dev/github.com/go-netcore/core/guid)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/guid)

## GUID

`NewGuid()` generates an RFC 9562 UUID version 7 containing a 48-bit Unix millisecond timestamp, version and variant bits, and 74 cryptographically secure random bits.

The internal representation uses the RFC byte order. `Bytes()` and `NewGuidWithArray` use the `.NET Guid.ToByteArray()` binary layout, allowing values to be exchanged with .NET applications.

```go
id := guid.NewGuid()
plain := id.ToString()              // N format, 32 lowercase hexadecimal characters
microsoft := id.ToMicrosoftString() // D format, the default 36-character .NET representation

parsed, ok := guid.TryParse(microsoft)
```

Examples:

* N format: `01923f7e8a1b7012b456789abcdef011`
* D format: `01923f7e-8a1b-7012-b456-789abcdef011`

`TryParse` supports the `N`, `D`, `B`, `P`, and `X` formats. Parsing is case-insensitive and ignores leading and trailing whitespace. It returns `nil, false` when parsing fails. Any valid 128-bit value is accepted; UUID version and variant bits are not enforced.

## Snowflake

`NewSnowFlake(workerId, machineId)` generates immutable Snowflake identifiers. Both IDs must be in the inclusive range `0` to `31`. Generation is concurrency-safe and monotonic for each worker/machine pair.

```go
id := guid.NewSnowFlake(1, 1)
value := id.ToUint64()
text := id.ToString()
```

> GUIDs and Snowflake IDs are identifiers and should not be used directly as access tokens, passwords, or secrets. The text and binary forms of a UUID v7 expose its 48-bit timestamp.
