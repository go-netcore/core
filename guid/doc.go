// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package guid provides generators for globally unique identifiers.
//
// The package provides two identifier formats: GUID and Snowflake.
//
// # GUID-style
//
// NewGuid creates an RFC 9562 UUID version 7 containing a 48-bit Unix
// millisecond timestamp, version and variant bits, and 74 random bits.
// The internal representation uses the RFC byte order, while Bytes and
// NewGuidWithArray use the .NET Guid.ToByteArray layout so values can be
// exchanged with .NET applications.
//
// GUID.ToString() outputs the N format: 32 lowercase hexadecimal
// characters without hyphens. For example:
//
//	id := guid.NewGuid().ToString()
//	fmt.Println(id) // output: 01923f7e8a1b7012b456789abcdef011
//
// GUID.ToMicrosoftString() outputs the .NET default D format: 36
// lowercase hexadecimal characters separated by hyphens. For example:
//
//	id := guid.NewGuid().ToMicrosoftString()
//	fmt.Println(id) // output: 01923f7e-8a1b-7012-b456-789abcdef011
//
// TryParse reads N, D, B, P, and X formats, matching .NET Guid.TryParse
// for standard representations. For example:
//
//	id, ok := guid.TryParse("01923f7e-8a1b-7012-b456-789abcdef011")
//	fmt.Println(ok, id.ToString()) // output: true 01923f7e8a1b7012b456789abcdef011
//
// # Snowflake-style
//
// Snowflake can output two identifier representations.
//
// Snowflake.ToUint64() outputs a uint64 identifier. For example:
//
//	id := NewSnowFlake(10, 1).ToUint64()
//	fmt.Printf("%d", id) // output: 7366309637194424320
//
// Snowflake.ToString() outputs a decimal string identifier. For example:
//
//	id := NewSnowFlake(10, 1).ToString()
//	fmt.Printf("%s", id) // output: 7366309637194424320
//
// # Core Object
//
// GUID,
// Snowflake,
// NewGuid(),
// NewGuidWithArray(),
// TryParse(),
// NewSnowFlake()
package guid

// @ Create by 18lii 2021-11-21
