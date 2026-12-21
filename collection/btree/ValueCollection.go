// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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

import (
	"strings"

	"github.com/go-netcore/core/collection"
)

type ValueCollection[T collection.IComparer[T]] []T

func (t ValueCollection[T]) Ctor()            {}
func (t ValueCollection[T]) IsReadOnly() bool { return true }
func (t ValueCollection[T]) Contains(value T) bool {
	for _, current := range t {
		if current.CompareTo(value) == 0 {
			return true
		}
	}
	return false
}
func (t ValueCollection[T]) Count() int { return len(t) }
func (t ValueCollection[T]) GetEnumerator() collection.IEnumerator[T] {
	return &vc_enumerator[T]{_index: -1, _length: len(t), _root: t}
}

func (t ValueCollection[T]) CopyTo(array []T, index int) {
	if index < 0 || index > len(array) {
		panic("index value out of bounds")
	}
	copy(array[index:], t)
}

func (t ValueCollection[T]) CompareTo(target ValueCollection[T]) int {
	length := len(t)
	if len(target) < length {
		length = len(target)
	}
	for i := 0; i < length; i++ {
		if result := t[i].CompareTo(target[i]); result != 0 {
			return result
		}
	}
	switch {
	case len(t) < len(target):
		return -1
	case len(t) > len(target):
		return 1
	default:
		return 0
	}
}

func (t ValueCollection[T]) GetHashCode() uint32 {
	hash := uint32(2166136261)
	for _, value := range t {
		hash ^= value.GetHashCode()
		hash *= 16777619
	}
	return hash
}

func (t ValueCollection[T]) ToString() string {
	var builder strings.Builder
	builder.WriteByte('[')
	for i, value := range t {
		if i > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(value.ToString())
	}
	builder.WriteByte(']')
	return builder.String()
}

func (t ValueCollection[T]) ToArray() []T { return append([]T(nil), t...) }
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
