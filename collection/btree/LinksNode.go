// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	_value      ValueCollection[T]
	_layer      int           /* 节点层级 */
	_BF         int           /* 平衡因子 */
	_saturation int           /* 节点饱和度，仅左-1， 仅右1，满2, 无0*/
	_less       ILinksNode[T] /* 左节点*/
	_then       ILinksNode[T] /* 右节点 */
	_parent     ILinksNode[T] /* 父节点 */
	_max        int
}

func (t *node4links[T]) Less() ILinksNode[T] { return t._less }

func (t *node4links[T]) More() ILinksNode[T] { return t._then }

func (t *node4links[T]) Parent() ILinksNode[T] { return t._parent }

func (t *node4links[T]) Value() ValueCollection[T] { return t._value }

func (t *node4links[T]) Saturation() int { return t._saturation }

func (t *node4links[T]) get4saturation() int { return t._saturation }

func (t *node4links[T]) set4saturation(x int) { t._saturation = x }

func (t *node4links[T]) get4layer() int { return t._layer }

func (t *node4links[T]) set4layer(x int) { t._layer = x }

func (t *node4links[T]) get4BF() int { return t._BF }

func (t *node4links[T]) set4equals(value T) { t._value = append(t._value, value) }

func (t *node4links[T]) set4less(x ILinksNode[T]) {
	t._less = x
	t.correct()
}

func (t *node4links[T]) set4more(x ILinksNode[T]) {
	t._then = x
	t.correct()
}

func (t *node4links[T]) set4parent(x ILinksNode[T]) { t._parent = x }

// 计算/纠正层级值、平衡因子值，纠正不平衡情况
func (t *node4links[T]) correct() {
	switch {
	case t._less == nil && t._then == nil:
		t._layer = 1      /* 左右为空，层级值为1 */
		t._BF = 0         /* 左右为空，平衡因子为0 */
		t._saturation = 0 /* 左右为空，饱和度为0 */
	case t._then == nil:
		t._layer = t._less.get4layer() + 1 /* 计算当前层级 */
		t._BF = t._less.get4layer()        /* 计算平衡因子 */
		t._saturation = int(less)          /* 右侧为空，饱和度为左侧方向值 */
	case t._less == nil:
		t._layer = t._then.get4layer() + 1
		t._BF = -t._then.get4layer() /* 计算平衡因子 */
		t._saturation = int(more)    /* 左侧为空，饱和度为右侧方向值 */
	default:
		bal := t._less.get4layer() - t._then.get4layer() /* 计算左侧与右侧的层级差 */
		switch {
		case bal == 0: /* 层级差是否为0，左右相等 */
			t._layer = t._less.get4layer() + 1 /* 随便选一边计算层级 */
		case bal > 0: /* 层级差是否大于0，左大右小 */
			t._layer = t._less.get4layer() + 1 /* 取回左边的层级值并计算当前层级 */
		case bal < 0: /* 层级差是否小于0，左小右大 */
			t._layer = t._then.get4layer() + 1 /* 取回右边的层级值并计算当前层级 */
		}
		t._BF = bal       /* 左右层级差即是当前节点的平衡因子值 */
		t._saturation = 2 /* 左右不为空，饱和度为2 */
	}
	if t._layer > t._max {
		t._max = t._layer
	}
}
