// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* sliceEngine
//*
//* Create by 18lii 2022-5-10
//*
//* Implementation of a slice binary tree engine
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type sliceEngine[T collection.IComparer[T]] struct {
	*resolver4slice[T]
	_links ILinksTree[T]
}

func (t *sliceEngine[T]) Ctor() {
	t.resolver4slice = &resolver4slice[T]{}
	t.resolver4slice.Ctor()
}

func (t *sliceEngine[T]) Build() ISliceTree[T] {
	node := &node4slice[T]{1, []ValueCollection[T]{nil}}
	t._links.BFS(t._links.ToLinks(), func(i ILinksNode[T]) {
		if i != nil {
			node._tree = append(node._tree, i.Value())
		} else {
			node._tree = append(node._tree, nil)
		}
	})
	t.root = node
	return &sliceTree[T]{t}
}

func (t *sliceEngine[T]) GetContext(pos location, act selector, root ISliceNode[T]) *site[T, ISliceNode[T]] {
	return &site[T, ISliceNode[T]]{pos, act, root}
}
