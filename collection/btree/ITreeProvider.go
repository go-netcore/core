// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* ITreeProvider
//*
//* Create by 18lii 2022-5-2
//*
//* Abstract definition of binary tree provider
//***************************************************************************

import "github.com/go-netcore/core/collection"

type ITreeProvider[T collection.IComparer[T]] interface {
	// GetLinksTree get an instance of a linked list type balanced binary
	// tree operation interface.
	GetLinksTree() ILinksTree[T]
	// GetSliceTree get an instance of an array type balanced binary tree
	// operation interface
	GetSliceTree() ISliceTree[T]
}
