// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* ILinksNode
//*
//* Create by 18lii 2022-5-3
//*
//* Abstraction definition and implementation of the link node
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type ILinksNode[T collection.IComparer[T]] interface {
	INode[T, ILinksNode[T]]
	Less() ILinksNode[T]
	More() ILinksNode[T]
	Parent() ILinksNode[T]
	Saturation() int
	get4layer() int
	set4layer(int)
	get4BF() int
	get4saturation() int
	set4saturation(x int)
	set4parent(ILinksNode[T])
}

type node4links[T collection.IComparer[T]] struct {
	_valueInline [1]T
	_value       ValueCollection[T]
	_layer       int
	_BF          int
	_saturation  int
	_less        *node4links[T]
	_then        *node4links[T]
	_parent      *node4links[T]
}

func newLinksNode[T collection.IComparer[T]](value T) *node4links[T] {
	node := &node4links[T]{_layer: 1}
	node._valueInline[0] = value
	node._value = node._valueInline[:]
	return node
}

func (t *node4links[T]) Less() ILinksNode[T] {
	if t == nil || t._less == nil {
		return nil
	}
	return t._less
}

func (t *node4links[T]) More() ILinksNode[T] {
	if t == nil || t._then == nil {
		return nil
	}
	return t._then
}

func (t *node4links[T]) Parent() ILinksNode[T] {
	if t == nil || t._parent == nil {
		return nil
	}
	return t._parent
}

func (t *node4links[T]) Value() ValueCollection[T] {
	if t == nil {
		return nil
	}
	return t._value
}

func (t *node4links[T]) Saturation() int {
	if t == nil {
		return 0
	}
	return t._saturation
}

func (t *node4links[T]) get4saturation() int {
	if t == nil {
		return 0
	}
	return t._saturation
}

func (t *node4links[T]) set4saturation(x int) {
	if t != nil {
		t._saturation = x
	}
}

func (t *node4links[T]) get4layer() int {
	if t == nil {
		return 0
	}
	return t._layer
}

func (t *node4links[T]) set4layer(x int) {
	if t != nil {
		t._layer = x
	}
}

func (t *node4links[T]) get4BF() int {
	if t == nil {
		return 0
	}
	return t._BF
}

func (t *node4links[T]) set4equals(value T) {
	if t != nil {
		t._value = append(t._value, value)
	}
}

func (t *node4links[T]) compactValueStorage() {
	if t == nil || len(t._value) != 1 || &t._value[0] == &t._valueInline[0] {
		return
	}
	t._valueInline[0] = t._value[0]
	t._value = t._valueInline[:]
}

func (t *node4links[T]) set4less(x ILinksNode[T]) {
	if t == nil {
		return
	}
	t._less = asLinksNode(x)
	if t._less != nil {
		t._less._parent = t
	}
	refreshLinksNode(t)
}

func (t *node4links[T]) set4more(x ILinksNode[T]) {
	if t == nil {
		return
	}
	t._then = asLinksNode(x)
	if t._then != nil {
		t._then._parent = t
	}
	refreshLinksNode(t)
}

func (t *node4links[T]) set4parent(x ILinksNode[T]) {
	if t != nil {
		t._parent = asLinksNode(x)
	}
}

func (t *node4links[T]) correct() {
	refreshLinksNode(t)
}

func asLinksNode[T collection.IComparer[T]](node ILinksNode[T]) *node4links[T] {
	if node == nil {
		return nil
	}
	result, ok := node.(*node4links[T])
	if !ok {
		panic("unsupported links node implementation")
	}
	return result
}

func refreshLinksNode[T collection.IComparer[T]](node *node4links[T]) {
	if node == nil {
		return
	}
	leftHeight := nodeHeight(node._less)
	rightHeight := nodeHeight(node._then)
	node._layer = maxInt(leftHeight, rightHeight) + 1
	node._BF = leftHeight - rightHeight
	switch {
	case node._less == nil && node._then == nil:
		node._saturation = 0
	case node._then == nil:
		node._saturation = -1
	case node._less == nil:
		node._saturation = 1
	default:
		node._saturation = 2
	}
}

func nodeHeight[T collection.IComparer[T]](node *node4links[T]) int {
	if node == nil {
		return 0
	}
	return node._layer
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
