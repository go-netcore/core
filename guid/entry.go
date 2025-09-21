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

import _ "unsafe"
import "github.com/go-netcore/core/guid/internal"

type GUID = internal.GUID

type Snowflake = internal.Snowflake

// NewGuid return format:
//
//	4 byte time, 4 byte machine ID, 2 byte pid, 6 byte increasing ID
//
//go:linkname NewGuid
func NewGuid() GUID

// NewGuidWithArray generates globally unique identifiers using a
// given array.
//
//go:linkname NewGuidWithArray
func NewGuidWithArray(arr [16]byte) GUID

// NewSnowFlake uses the snowflake algorithm to generate globally
// unique identifiers.
//
// Both parameters cannot be greater than 31.
//
//go:linkname NewSnowFlake
func NewSnowFlake(workerId, machineId int64) Snowflake
