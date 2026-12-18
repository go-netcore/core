// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* sliceEnumerator
//*
//* Create by 18lii 2022-4-29
//*
//* Implementation of slice node enumerator
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type sliceEnumerator[T collection.IComparer[T]] struct {
	_values []ValueCollection[T]
	_index  int
}

func (t *sliceEnumerator[T]) Ctor(values []ValueCollection[T]) {
	t._values = values
	t._index = -1
}

func (t *sliceEnumerator[T]) Current() ValueCollection[T] {
	if t._index < 0 || t._index >= len(t._values) {
		panic("invoke 'MoveNext' method before taking the current element")
	}
	return t._values[t._index]
}

func (t *sliceEnumerator[T]) MoveNext() bool {
	t._index++
	return t._index < len(t._values)
}

func (t *sliceEnumerator[T]) Reset() {
	t._index = -1
}
