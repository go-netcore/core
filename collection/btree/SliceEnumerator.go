// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	_obj    ValueCollection[T]
	_index  int
	_length int
	_root   []ValueCollection[T]
}

func (t *sliceEnumerator[T]) Ctor() {}
func (t *sliceEnumerator[T]) Current() ValueCollection[T] {
	if t._index == -1 {
		panic("invoke 'MoveNext' methoe before take current element")
	}
	return t._obj
}

func (t *sliceEnumerator[T]) MoveNext() bool {
	t._index++
	next := t._index < t._length
	if next {
		t._obj = t._root[t._index]
	}
	return next
}

func (t *sliceEnumerator[T]) Reset() {
	t._index = -1
}
