// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package guid

//***************************************************************************
//* GUID
//*
//* Create by 18lii 2021-11-21
//*
//* Description:
//* 1. GUID format -> 4byte + 4byte + 2byte + 6byte
//* 2. Can generate Microsoft style GUID.
//* 2. Classic snowflake algorithm.
//*
//***************************************************************************

import "github.com/go-netcore/core/guid/internal"

type GUID = internal.GUID

type Snowflake = internal.Snowflake

// NewGuid return format:
//
//	4 byte time, 4 byte machine ID, 2 byte pid, 6 byte increasing ID
func NewGuid() *GUID {
	return internal.NewGuid()
}

// NewGuidWithArray generates globally unique identifiers using a
// given array.
func NewGuidWithArray(arr [16]byte) *GUID {
	return internal.NewGuidWithArray(arr)
}

// NewSnowFlake uses the snowflake algorithm to generate globally
// unique identifiers.
//
// Both parameters cannot be greater than 31.
func NewSnowFlake(workerId, machineId int64) *Snowflake {
	return internal.NewSnowFlake(workerId, machineId)
}
