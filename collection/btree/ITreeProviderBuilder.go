// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* Abstraction definition of binary tree builder
//*
//* Create by 18lii 2022-4-29
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

/*
ITreeProviderBuilder 二叉树构建接口，泛型参数T为元素类型，T类型必须实现 collection.IComparer 接口
*/
type ITreeProviderBuilder[T collection.IComparer[T]] interface {
	Add(item T) ITreeProviderBuilder[T]
	AddRange(items []T) ITreeProviderBuilder[T]
	// Build 构建二叉树提供器方法，根据切片在内部构建一个平衡二叉树，返回二叉树提供器接口 ITreeProvider 类型 实例
	Build() ITreeProvider[T]
}
