// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	_links     *linksEngine[T]
	_linksTree ILinksTree[T]
	_tree      []T
}

func (t *engine[T]) Ctor(slice []T) {
	t._links = &linksEngine[T]{}
	t._links.Ctor(slice)
	t._tree = append([]T(nil), slice...)
}

func (t *engine[T]) GetLinksTree() ILinksTree[T] {
	if t._linksTree == nil {
		t._linksTree = t._links.Build(t._tree)
	}
	return t._linksTree
}

func (t *engine[T]) GetSliceTree() ISliceTree[T] {
	slice := &sliceEngine[T]{}
	slice.Ctor(t.GetLinksTree())
	return slice.Build()
}
