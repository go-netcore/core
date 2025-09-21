// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* ILinksTree
//*
//* Create by 18lii 2022-4-29
//*
//* Abstract definition of linked list type balanced binary tree
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type ILinksTree[T collection.IComparer[T]] interface {
	// IsReadOnly represents whether it is a read-only tree.
	IsReadOnly() bool
	// Search the specified element.
	Search(T) []T
	// Add element.
	Add(value T)
	Contains(value T) bool
	// Remove specified element.
	Remove(value T) bool
	Clear()
	Count() int
	// GetEnumerator get the iterator of the tree
	GetEnumerator() collection.IEnumerator[ValueCollection[T]]
	// DLR is preorder Traversal, and use the parameter 'action' delegation
	// to process nodes, depth first.
	DLR(node ILinksNode[T], action func(ILinksNode[T]))
	// LDR is inorder traversal, and use the parameter 'action' delegation
	// to process nodes, depth first.
	LDR(node ILinksNode[T], action func(ILinksNode[T]))
	// LRD is postorder traversal, and use the parameter 'action' delegation
	// to process nodes, depth first.
	LRD(node ILinksNode[T], action func(ILinksNode[T]))
	// BFS is level-order traversal, and use the parameter 'action' delegation
	// to process nodes, breadth first.
	BFS(node ILinksNode[T], action func(ILinksNode[T]))
	// ToLinks build a balanced binary tree based on slices and return the
	// binary tree in array form.
	ToLinks() ILinksNode[T]
	ToList() collection.List[ValueCollection[T]]
	ToArray() []ValueCollection[T]
}
