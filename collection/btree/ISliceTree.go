// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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

type ISliceTree[T collection.IComparer[T]] interface {
	// collection.IEnumerable[ValueCollection[T]]

	IsReadOnly() bool
	Search(value T) ValueCollection[T]

	Contains(value T) bool

	CopyTo(array [][]T, index int)

	// ToList() collection.List[ValueCollection[T]]

	/*
		前序遍历

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>深度优先，前序遍历二叉树，并使用提供的委托处理节点</description>
	*/
	DLR(node int, action func(ValueCollection[T]))

	/*
		<title>中序遍历</title>

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>深度优先，中序遍历二叉树，并使用提供的委托处理节点</description>
	*/
	LDR(node int, action func(ValueCollection[T]))

	/*
		<title>后序遍历</title>

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>深度优先，后序遍历二叉树，并使用提供的委托处理节点</description>
	*/
	LRD(node int, action func(ValueCollection[T]))

	/*
		<title>层序遍历</title>

		<param name="action">处理委托</param>

		<returns>void</returns>

		<description>广度优先，层序遍历二叉树，并使用提供的委托处理节点</description>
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
