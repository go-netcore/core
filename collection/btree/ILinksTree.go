// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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

// ILinksTree is a mutable AVL tree. It provides no internal synchronization;
// callers must serialize all access when the tree may be shared by goroutines.
type ILinksTree[T collection.IComparer[T]] interface {
	// IsReadOnly represents whether it is a read-only tree.
	IsReadOnly() bool
	// Search returns a copy of the values stored at the matching node.
	Search(T) []T
	// Add inserts an element. It is not safe for concurrent use.
	Add(value T)
	Contains(value T) bool
	// Remove deletes one matching element. It is not safe for concurrent use.
	Remove(value T) bool
	Clear()
	Count() int
	// GetEnumerator returns an in-order iterator. Its Current values are
	// borrowed node views and must not be mutated or retained by the caller.
	GetEnumerator() collection.IEnumerator[ValueCollection[T]]
	// DLR is preorder Traversal, and use the parameter 'action' delegation
	// to process nodes, depth first. ILinksNode.Value returns a borrowed view.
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
	// ToLinks returns the mutable root node, or nil for an empty tree.
	ToLinks() ILinksNode[T]
	// ToList returns an in-order copy of node values.
	ToList() collection.List[ValueCollection[T]]
	// ToArray returns an in-order copy of node values.
	ToArray() []ValueCollection[T]
	// ToValues returns all values in ascending order, including duplicates.
	ToValues() []T
}
