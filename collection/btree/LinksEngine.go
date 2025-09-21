// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* linksEngine
//*
//* Create by 18lii 2022-5-10
//*
//* Implementation of a linked binary tree engine
//***************************************************************************

import "github.com/go-netcore/core/collection"

type linksEngine[T collection.IComparer[T]] struct {
	*linksResolver[T]
}

func (t *linksEngine[T]) Ctor(slice []T) {
	t.linksResolver = &linksResolver[T]{}
	t.linksResolver.Ctor(len(slice))
}

func (t *linksEngine[T]) GetContext(pos location, act selector, root ILinksNode[T]) *site[T, ILinksNode[T]] {
	return &site[T, ILinksNode[T]]{pos, act, root}
}

func (t *linksEngine[T]) Build(slice []T) ILinksTree[T] {
	count := len(slice)
	for i := 0; i < count; i++ {
		data := &node4links[T]{_value: ValueCollection[T]{slice[i]}, _layer: 1} /* 更新上下文中的当前节点值 */
		t.root = t.Resolve(t.GetContext(0, attach, t.root), data)               /* 调用添加方法 */
	}
	return &linksTree[T]{t, count}
}
