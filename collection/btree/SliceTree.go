// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* sliceTree
//*
//* Create by 18lii 2022-4-29
//*
//* Implementation of the slice tree
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type sliceTree[T collection.IComparer[T]] struct {
	*sliceEngine[T]
}

func (t *sliceTree[T]) IsReadOnly() bool { return true }

func (t *sliceTree[T]) IndexOf(value T) int {
	return t.Resolve(t.GetContext(0, search), &node4slice[T]{0, []ValueCollection[T]{[]T{value}}}).Index()
}

func (t *sliceTree[T]) Search(value T) ValueCollection[T] {
	return t.Resolve(t.GetContext(0, search), &node4slice[T]{0, []ValueCollection[T]{[]T{value}}}).Value()
}

func (t *sliceTree[T]) Contains(value T) bool {
	return t.IndexOf(value) >= 0
}

func (t *sliceTree[T]) DLR(node int, action func(ValueCollection[T])) {
	if node == 0 {
		return
	}
	action(t.root.Root()[node])
	t.DLR(node<<1, action)
	t.DLR((node<<1)+1, action)
}

func (t *sliceTree[T]) LDR(node int, action func(ValueCollection[T])) {
	if node == 0 {
		return
	}
	t.DLR(node<<1, action)
	action(t.root.Root()[node])
	t.DLR((node<<1)+1, action)
}

func (t *sliceTree[T]) LRD(node int, action func(ValueCollection[T])) {
	if node == 0 {
		return
	}
	t.DLR(node<<1, action)
	t.DLR((node<<1)+1, action)
	action(t.root.Root()[node])
}

func (t *sliceTree[T]) BFS(node int, action func(ValueCollection[T])) {
	for i := node; i < len(t.root.Root()); i++ {
		action(t.root.Root()[i])
	}
}

func (t *sliceTree[T]) Count() int { return len(t.root.Root()) }

func (t *sliceTree[T]) GetEnumerator() collection.IEnumerator[ValueCollection[T]] {
	return &sliceEnumerator[T]{_index: -1, _length: len(t.root.Root()), _root: t.root.Root()}
}

func (t *sliceTree[T]) CopyTo(target [][]T, index int) {

}

func (t *sliceTree[T]) ToArray() []ValueCollection[T] { return t.root.Root() }

func (t *sliceTree[T]) GetContext(pos location, act selector) *site[T, ISliceNode[T]] {
	return &site[T, ISliceNode[T]]{pos, act, &node4slice[T]{1, t.root.Root()}}
}
