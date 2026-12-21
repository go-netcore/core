// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* Implementation of linksEnumerator
//*
//* Create by 18lii 2022-5-10
//*
//* Implementation of link node enumerator
//***************************************************************************

import "github.com/go-netcore/core/collection"

type linksEnumerator[T collection.IComparer[T]] struct {
	_values []ValueCollection[T]
	_index  int
}

func (t *linksEnumerator[T]) Ctor(root ILinksNode[T], count int) {
	t._values = make([]ValueCollection[T], 0, count)
	collectLinkValues(root, &t._values)
	t._index = -1
}

func (t *linksEnumerator[T]) Current() ValueCollection[T] {
	if t._index < 0 || t._index >= len(t._values) {
		panic("invoke 'MoveNext' method before taking the current element")
	}
	return t._values[t._index]
}

func (t *linksEnumerator[T]) MoveNext() bool {
	t._index++
	return t._index < len(t._values)
}

func (t *linksEnumerator[T]) Reset() {
	t._index = -1
}

func collectLinkValues[T collection.IComparer[T]](node ILinksNode[T], result *[]ValueCollection[T]) {
	if node == nil {
		return
	}
	collectLinkValues(node.Less(), result)
	*result = append(*result, node.Value())
	collectLinkValues(node.More(), result)
}
