// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* arg4slice
//*
//* Create by 18lii 2022-4-29
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type arg4slice[T collection.IComparer[T]] struct {
	_data ISliceNode[T]
}

func (t *arg4slice[T]) get() ISliceNode[T] {
	return t._data
}

func (t *arg4slice[T]) set_data(data ISliceNode[T]) {
	t._data = data
}
