// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* linksTree
//*
//* Create by 18lii 2022-4-23
//*
//* Implementation of link type binary tree.
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type linksTree[T collection.IComparer[T]] struct {
	*linksEngine[T]
	_count int
}

func (t *linksTree[T]) IsReadOnly() bool { return false }

func (t *linksTree[T]) Search(value T) []T {
	node := t.linksResolver.Search(value)
	if node == nil {
		return nil
	}
	return append([]T(nil), node._value...)
}

func (t *linksTree[T]) Add(value T) {
	if t.linksResolver.Add(value) {
		t._count++
	}
}

func (t *linksTree[T]) Remove(value T) bool {
	if !t.linksResolver.Remove(value) {
		return false
	}
	t._count--
	return true
}

func (t *linksTree[T]) Clear() {
	t.root = nil
	t._count = 0
}

func (t *linksTree[T]) Max(node ILinksNode[T]) ILinksNode[T] {
	if node == nil {
		return nil
	}
	for node.More() != nil {
		node = node.More()
	}
	return node
}

func (t *linksTree[T]) Min(node ILinksNode[T]) ILinksNode[T] {
	if node == nil {
		return nil
	}
	for node.Less() != nil {
		node = node.Less()
	}
	return node
}

// DLR is preorder traversal.
func (t *linksTree[T]) DLR(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil || action == nil {
		return
	}
	action(node)
	t.DLR(node.Less(), action)
	t.DLR(node.More(), action)
}

// LDR is inorder traversal.
func (t *linksTree[T]) LDR(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil || action == nil {
		return
	}
	t.LDR(node.Less(), action)
	action(node)
	t.LDR(node.More(), action)
}

// LRD is postorder traversal.
func (t *linksTree[T]) LRD(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil || action == nil {
		return
	}
	t.LRD(node.Less(), action)
	t.LRD(node.More(), action)
	action(node)
}

// BFS is breadth-first traversal.
func (t *linksTree[T]) BFS(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil || action == nil {
		return
	}
	queue := []ILinksNode[T]{node}
	for offset := 0; offset < len(queue); offset++ {
		current := queue[offset]
		if current == nil {
			continue
		}
		action(current)
		if less := current.Less(); less != nil {
			queue = append(queue, less)
		}
		if more := current.More(); more != nil {
			queue = append(queue, more)
		}
	}
}

func (t *linksTree[T]) Contains(value T) bool {
	return t.linksResolver.Search(value) != nil
}

func (t *linksTree[T]) Count() int { return t._count }

func (t *linksTree[T]) GetEnumerator() collection.IEnumerator[ValueCollection[T]] {
	enumerator := &linksEnumerator[T]{}
	enumerator.Ctor(t.root, t._count)
	return enumerator
}

func (t *linksTree[T]) ToLinks() ILinksNode[T] {
	if t.root == nil {
		return nil
	}
	return t.root
}

func (t *linksTree[T]) ToList() collection.List[ValueCollection[T]] {
	list := collection.List[ValueCollection[T]]{}
	list.CtorArray(t.ToArray())
	return list
}

func (t *linksTree[T]) ToArray() []ValueCollection[T] {
	result := make([]ValueCollection[T], countLinksNodes(t.root))
	flatValues := make([]T, t._count)
	nodeIndex := 0
	valueOffset := 0
	fillLinksValuesInOrder(t.root, result, flatValues, &nodeIndex, &valueOffset)
	return result
}

func (t *linksTree[T]) ToValues() []T {
	values := make([]T, 0, t._count)
	appendLinksValuesInOrder(t.root, &values)
	return values
}

func countLinksNodes[T collection.IComparer[T]](node *node4links[T]) int {
	if node == nil {
		return 0
	}
	return 1 + countLinksNodes(node._less) + countLinksNodes(node._then)
}

func fillLinksValuesInOrder[T collection.IComparer[T]](node *node4links[T], result []ValueCollection[T], flatValues []T, nodeIndex *int, valueOffset *int) {
	if node == nil {
		return
	}
	fillLinksValuesInOrder(node._less, result, flatValues, nodeIndex, valueOffset)
	start := *valueOffset
	end := start + copy(flatValues[start:], node._value)
	result[*nodeIndex] = flatValues[start:end:end]
	*nodeIndex = *nodeIndex + 1
	*valueOffset = end
	fillLinksValuesInOrder(node._then, result, flatValues, nodeIndex, valueOffset)
}

func appendLinksValuesInOrder[T collection.IComparer[T]](node *node4links[T], result *[]T) {
	if node == nil {
		return
	}
	appendLinksValuesInOrder(node._less, result)
	*result = append(*result, node._value...)
	appendLinksValuesInOrder(node._then, result)
}
