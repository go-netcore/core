// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package btree provides ordered in-memory binary trees.
//
// # Status
//
// The AVL-backed LinksTree and the read-only SliceTree are available for
// controlled use. They support duplicate values, ordered traversals, lookup,
// conversion, randomized differential tests, and 100K-scale layout tests.
// The package is not yet declared production GA: it has no range-query API,
// no built-in synchronization, and its mutable LinksTree requires external
// coordination when shared by goroutines.
//
// Traversal callbacks and the LinksTree enumerator expose borrowed node value
// views. Callers must not mutate or retain those views after the callback or
// iteration completes. Search, ToArray, ToValues, and SliceTree enumeration
// return copies. SliceTree is a read-only snapshot and can be read concurrently
// only when callbacks do not mutate borrowed views.
//
// GetSliceTree rebuilds the snapshot on every call. When only a flat ordered
// result is required, prefer ToValues over ToArray to avoid the complete sparse
// array allocation.
//
// # Guide
//
// https://guide.go-netcore.net/btree
//
// https://doc.go-netcore.net/core/collection/btree
package btree

// @ Create by 18lii 2022-4-23
