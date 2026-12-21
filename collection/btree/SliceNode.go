// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* ISliceNode
//*
//* Create by 18lii 2022-4-29
//*
//* Abstraction definition and implementation of the slice node
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type ISliceNode[T collection.IComparer[T]] interface {
	INode[T, ISliceNode[T]]
	Index() int
	Root() []ValueCollection[T]
}

type node4slice[T collection.IComparer[T]] struct {
	_index int /* 二叉树存储数组中的位置索引 */
	_tree  []ValueCollection[T]
}

func (t *node4slice[T]) Index() int {
	if !t.valid() {
		return -1
	}
	return t._index
}

func (t *node4slice[T]) Root() []ValueCollection[T] {
	if t == nil {
		return nil
	}
	return t._tree
}

func (t *node4slice[T]) Value() ValueCollection[T] {
	if !t.valid() {
		return nil
	}
	return t._tree[t._index]
}

func (t *node4slice[T]) Less() ISliceNode[T] {
	if t == nil {
		return nil
	}
	index := t._index << 1
	child := &node4slice[T]{index, t._tree}
	if child.valid() {
		return child
	}
	return nil
}

func (t *node4slice[T]) More() ISliceNode[T] {
	if t == nil {
		return nil
	}
	index := (t._index << 1) + 1
	child := &node4slice[T]{index, t._tree}
	if child.valid() {
		return child
	}
	return nil
}

func (t *node4slice[T]) set4equals(value T)          {}
func (t *node4slice[T]) set4less(data ISliceNode[T]) {}
func (t *node4slice[T]) set4more(data ISliceNode[T]) {}
func (t *node4slice[T]) get4saturation() int         { return -1 }
func (t *node4slice[T]) set4saturation(x int)        {}
func (t *node4slice[T]) correct()                    {}

func (t *node4slice[T]) valid() bool {
	return t != nil && t._index > 0 && t._index < len(t._tree) && len(t._tree[t._index]) > 0
}
