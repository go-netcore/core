// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package guid

//***************************************************************************
//* GUID
//*
//* Create by 18lii 2021-11-21
//*
//* Description:
//* 1. GUID follows RFC 9562 UUID version 7.
//* 2. GUID binary layout is compatible with .NET Guid.ToByteArray().
//* 3. Classic snowflake algorithm.
//*
//***************************************************************************

import "github.com/go-netcore/core/guid/internal"

// GUID is the exported alias for the package's 128-bit UUID value type.
type GUID = internal.GUID

// Snowflake is the exported alias for the package's 64-bit snowflake
// identifier type.
type Snowflake = internal.Snowflake

// NewGuid creates an RFC 9562 UUID version 7 using the current Unix
// millisecond timestamp and cryptographically secure random data.
func NewGuid() *GUID {
	return internal.NewGuid()
}

// NewGuidWithArray creates a GUID from bytes in .NET Guid.ToByteArray()
// layout.
func NewGuidWithArray(arr [16]byte) *GUID {
	return internal.NewGuidWithArray(arr)
}

// TryParse parses a GUID in N, D, B, P, or X format. Parsing is
// case-insensitive and ignores leading and trailing whitespace.
//
// Any valid 128-bit value is accepted; UUID version and variant bits are
// not enforced. It returns nil, false when value is not a valid GUID.
func TryParse(value string) (*GUID, bool) {
	return internal.TryParse(value)
}

// NewSnowFlake uses the snowflake algorithm to generate globally
// unique identifiers.
//
// Both parameters cannot be greater than 31.
func NewSnowFlake(workerId, machineId int64) *Snowflake {
	return internal.NewSnowFlake(workerId, machineId)
}
