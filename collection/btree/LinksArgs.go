// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* arg4links
//*
//* Create by 18lii 2022-4-22
//*
//* Parameter for Resolver
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type arg4links[T collection.IComparer[T]] struct {
	_data ILinksNode[T]
}

func (t *arg4links[T]) get() ILinksNode[T] {
	return t._data
}

func (t *arg4links[T]) set_data(data ILinksNode[T]) {
	t._data = data
}
