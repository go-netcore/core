// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* ISliceTree
//*
//* Create by 18lii 2022-4-29
//*
//* Abstraction definition of array type balanced binary tree
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

// ISliceTree is a read-only sparse-array snapshot. Concurrent reads are safe
// when traversal callbacks do not mutate or retain borrowed value views.
type ISliceTree[T collection.IComparer[T]] interface {
	// IsReadOnly reports whether the tree can be modified.
	IsReadOnly() bool

	// IndexOf returns the array index of the node that owns value, or -1.
	IndexOf(value T) int

	// Search returns a copy of the values stored at the matching node.
	// It returns nil when value does not exist.
	Search(value T) ValueCollection[T]

	// Contains reports whether value exists in the tree.
	Contains(value T) bool

	// Count returns the total number of values, including duplicates.
	Count() int

	// GetEnumerator enumerates copied node value collections in ascending order.
	GetEnumerator() collection.IEnumerator[ValueCollection[T]]

	// CopyTo copies the sparse array representation into array starting at index.
	CopyTo(array [][]T, index int)

	// ToArray returns a deep copy of the sparse array representation.
	ToArray() []ValueCollection[T]

	// ToValues returns all values in ascending order, including duplicates.
	ToValues() []T

	/*
		前序遍历

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>深度优先，前序遍历二叉树，并使用提供的委托处理节点；value 为借用视图，不得修改或跨回调保留</description>
	*/
	DLR(node int, action func(ValueCollection[T]))

	/*
		<title>中序遍历</title>

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>深度优先，中序遍历二叉树，并使用提供的委托处理节点；value 为借用视图，不得修改或跨回调保留</description>
	*/
	LDR(node int, action func(ValueCollection[T]))

	/*
		<title>后序遍历</title>

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>深度优先，后序遍历二叉树，并使用提供的委托处理节点；value 为借用视图，不得修改或跨回调保留</description>
	*/
	LRD(node int, action func(ValueCollection[T]))

	/*
		<title>层序遍历</title>

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>广度优先，层序遍历二叉树，并使用提供的委托处理节点；value 为借用视图，不得修改或跨回调保留</description>
	*/
	BFS(node int, action func(ValueCollection[T]))

	/*
		<title>输出二叉树数组方法</title>

		<returns>IBinaryTree[T]</returns>

		<description>
			根据切片构建一个平衡二叉树，返回数组形式的二叉树，root位于索引1位置，如下：
			_____________________________
			| nil | [1] | [2] | [3] | ...
		</description>
	*/
}
