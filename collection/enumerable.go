// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* IEnumerable[T]
//*
//* Create by 18lii 2022-4-16
//*
//* Abstract definition of generic iterable collection.
//*
//***************************************************************************

import "unsafe"

// IEnumerable provides the basic operation for collections
type IEnumerable[T any] interface {
	// GetEnumerator get the enumerator of the current collection.
	GetEnumerator() IEnumerator[T]
	// Count the number of elements in the current collection.
	Count() int
	// ToArray converts the current collection to a slice.
	ToArray() []T
}

// AsEnumerable convert slice to IEnumerable [T] interface type.
func AsEnumerable[T any](collection ...T) IEnumerable[T] {
	r := &enumerable[T]{}
	*(*enumerable[T])(unsafe.Pointer(r)) = append(*r, collection...)
	return *r
}

// Select each element of a sequence into a new form
func Select[T any, TResult any](source IEnumerable[T], selector func(T) TResult) IEnumerable[TResult] {
	e := source.GetEnumerator()
	t := make([]TResult, source.Count())
	for e.MoveNext() {
		t = append(t, selector(e.Current()))
	}
	return AsEnumerable(t...)
}

// Where filter a sequence of values based on predicate.
func Where[T any](source IEnumerable[T], predicate func(T) bool) IEnumerable[T] {
	e := source.GetEnumerator()
	t := make([]T, source.Count())
	for e.MoveNext() {
		c := e.Current()
		if predicate(c) {
			t = append(t, c)
		}
	}
	return AsEnumerable(t...)
}

// ToList Convert any collection instance that implements the IEnumerable[T]
// interface to *List[T].
func ToList[T IComparer[T]](array IEnumerable[T]) *List[T] {
	r := &List[T]{}
	r.AddRange(array)
	return r
}

type enumerable[T any] []T

func (t enumerable[T]) GetEnumerator() IEnumerator[T] {
	return &enumerator[T]{_index: -1, _length: len(t), _array: t}
}

func (t enumerable[T]) Count() int {
	return len(t)
}

func (t enumerable[T]) ToArray() []T {
	return t
}
