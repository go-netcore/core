// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* ValueCollection
//*
//* Create by 18lii 2022-4-29
//*
//* Implemented a collection class of values used by binary tree nodes.
//* Default implementation of collection.IComparer[T]
//***************************************************************************

import "github.com/go-netcore/core/collection"

type ValueCollection[T collection.IComparer[T]] []T

func (t ValueCollection[T]) Ctor()                 {}
func (t ValueCollection[T]) IsReadOnly() bool      { return true }
func (t ValueCollection[T]) Contains(value T) bool { return true }
func (t ValueCollection[T]) Count() int            { return len(t) }
func (t ValueCollection[T]) GetEnumerator() collection.IEnumerator[T] {
	return &vc_enumerator[T]{_index: -1, _length: len(t), _root: t}
}

func (t ValueCollection[T]) CopyTo(array []T, index int) {}

func (t ValueCollection[T]) CompareTo(target ValueCollection[T]) int { return 0 }
func (t ValueCollection[T]) GetHashCode() uint32                     { return 0 }
func (t ValueCollection[T]) ToString() string                        { return "" }
func (t ValueCollection[T]) ToArray() []T                            { return t }
func (t ValueCollection[T]) ToList() collection.List[T] {
	l := collection.List[T]{}
	l.CtorRange(t)
	return l
}

type vc_enumerator[T any] struct {
	_index  int
	_length int
	_root   []T
}

func (t *vc_enumerator[T]) Current() T { return t._root[t._index] }

func (t *vc_enumerator[T]) MoveNext() bool {
	t._index++
	return t._index < t._length
}

func (t *vc_enumerator[T]) Reset() { t._index = -1 }
