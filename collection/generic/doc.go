// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package generic provides the implementation of a universal collection data structure.
//
// The package implements some general utility classes to facilitate data operations,
// mostly based on built-in objects.
//
// # Concurrent dictionary
//
// ConcurrentDictionary[TKey, TValue] is a thread-safe dictionary based on
// sync.Map implementation, which is a generic version of sync.Map.
//
// # Key-Value pair
//
// KeyValuePair[TKey, TValue] is a key-value pair struct where the key
// implements the IComparer interface.
//
// # Extension of string
//
// StringValue implements the collection.IComparer interface for strings
// and extends some commonly used operation methods.
//
// # Core Object
//
// ConcurrentDictionary[TKey, TValue],
// KeyValuePair[TKey, TValue],
// StringValue
package generic

// @ Create by 18lii 2022-4-15
