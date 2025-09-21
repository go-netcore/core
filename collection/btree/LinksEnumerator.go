// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	_obj  ValueCollection[T]
	_chan chan ILinksNode[T]
	_root ILinksNode[T]
}

func (t *linksEnumerator[T]) Ctor(root ILinksNode[T], count int) {
	t._root = root
	t._chan <- root
}

func (t *linksEnumerator[T]) Current() ValueCollection[T] {
	return t._obj
}

func (t *linksEnumerator[T]) MoveNext() bool {
	select {
	case node := <-t._chan:
		if node != nil {
			t._obj = node.Value()
		}
		if node.Less() != nil {
			t._chan <- node.Less()
		}
		if node.More() != nil {
			t._chan <- node.More()
		}
		return true
	default:
		return false
	}
}

func (t *linksEnumerator[T]) Reset() {
	t._chan = make(chan ILinksNode[T])
}
