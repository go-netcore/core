// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* Implementation of binary tree engine
//*
//* Create by 18lii 2022-5-2
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type engine[T collection.IComparer[T]] struct {
	_links *linksEngine[T]
	_slice *sliceEngine[T]
	_tree  []T
}

func (t *engine[T]) Ctor(slice []T) {
	t._links = &linksEngine[T]{}
	t._links.Ctor(slice)
	t._tree = slice
}

func (t *engine[T]) GetLinksTree() ILinksTree[T] {
	t._slice = &sliceEngine[T]{_links: t._links.Build(t._tree)}
	t._slice.Ctor()
	return t._slice._links
}

func (t *engine[T]) GetSliceTree() ISliceTree[T] {
	if t._links.root == nil {
		t._slice = &sliceEngine[T]{_links: t._links.Build(t._tree)}
		t._slice.Ctor()
	}
	return t._slice.Build()
}
