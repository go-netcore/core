// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* IEnumerator[T]
//*
//* Create by 18lii 2022-4-16
//*
//* Abstract definition of generic collection iterators.
//*
//***************************************************************************

// IEnumerator is abstract of iterator interface
type IEnumerator[T any] interface {
	// Current get the element by the current index.
	Current() T
	// MoveNext point the current index to the next element.
	MoveNext() bool
	// Reset point the current index to the first element.
	Reset()
}

/* 泛型集合迭代器接口内部实现 */
type enumerator[T any] struct {
	_obj    T
	_index  int
	_length int
	_array  []T
}

func (e *enumerator[T]) Ctor(array []T) {
	e._index = -1
	e._length = len(array)
	e._array = array
}

func (e *enumerator[T]) Current() T {
	if e._index == -1 {
		panic("invoke 'MoveNext' method before take current element")
	}
	return e._obj
}

func (e *enumerator[T]) MoveNext() bool {
	e._index++
	next := e._index < e._length
	if next {
		e._obj = e._array[e._index]
	}
	return next
}

func (e *enumerator[T]) Reset() {
	e._index = -1
	var t T
	e._obj = t
}
