// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	_index  int
	_length int
	_array  []T
}

func (e *enumerator[T]) Current() T {
	if e._index < 0 || e._index >= e._length {
		panic("enumerator is not positioned on an element")
	}
	return e._array[e._index]
}

func (e *enumerator[T]) MoveNext() bool {
	e._index++
	return e._index < e._length
}

func (e *enumerator[T]) Reset() {
	e._index = -1
}
