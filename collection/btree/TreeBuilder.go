// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* Implementation of binary tree builder
//*
//* Create by 18lii 2022-4-29
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type TreeBuilder[T collection.IComparer[T]] struct {
	_collection []T
}

func (t *TreeBuilder[T]) Ctor() {}

func (t *TreeBuilder[T]) Add(item T) ITreeProviderBuilder[T] {
	t._collection = append(t._collection, item)
	return t
}

func (t *TreeBuilder[T]) AddRange(items []T) ITreeProviderBuilder[T] {
	t._collection = append(t._collection, items...)
	return t
}

// Build 构建二叉树提供器方法，根据提供的切片构建二叉树提供程序
func (t *TreeBuilder[T]) Build() ITreeProvider[T] {
	engine := &engine[T]{}
	engine.Ctor(t._collection)
	return engine
}

// BinaryTreeBuilder returns an AVL tree builder.
func BinaryTreeBuilder[T collection.IComparer[T]]() ITreeProviderBuilder[T] {
	return &TreeBuilder[T]{[]T{}}
}
