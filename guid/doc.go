// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package guid provides generate globally unique identifiers.
//
// The package provides tow format unique identifiers(GUID/Snowflake).
//
// # GUID-style
//
// GUID can output 2 styles of strings.
//
// GUID.ToString() output normal string, the length is 32
// characters, for example:
//
//	id := guid.NewGuid().ToString()
//	fmt.Println(id) // output: 663a6a4a95008780c79c48786ff3bf5a
//
// GUID.ToMicrosoftString() output microsoft style string,
// the length is 36 characters, for example:
//
//	id := guid.NewGuid().ToString()
//	fmt.Println(id) // output: 663a6a4a-9500-8780-c79c-48786ff3bf5a
//
// # Snowflake-style
//
// Snowflake can output 2 type of identifiers.
//
// Snowflake.ToUint64() output uint64 for identifier, for
// example:
//
//	id := NewSnowFlake(10, 1).ToUint64()
//	fmt.Printf("%d", id) // output: 7366309637194424320
//
// Snowflake.ToString() output string for identifier, for
// example:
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
// NewSnowFlake()
package guid

// @ Create by 18lii 2021-11-21
