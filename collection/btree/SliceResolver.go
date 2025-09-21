// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* resolver4slice
//*
//* Create by 18lii 2022-4-29
//*
//* Implementation of the slice resolver
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type resolver4slice[T collection.IComparer[T]] struct {
	*visitor[T, ISliceNode[T], *arg4slice[T]]
}

func (t *resolver4slice[T]) Ctor() {
	t.visitor = &visitor[T, ISliceNode[T], *arg4slice[T]]{}
	t.visitor.Ctor()
	t.locations[less] = t.less
	t.locations[more] = t.more
	t.selectors[search] = t.search
}

func (t *resolver4slice[T]) Resolve(context *site[T, ISliceNode[T]], data ISliceNode[T]) ISliceNode[T] {
	return t.visit(context, &arg4slice[T]{data})
}

func (t *resolver4slice[T]) search(context *site[T, ISliceNode[T]], arg *arg4slice[T]) ISliceNode[T] {
	if context.root == nil {
		return context.root
	}
	pos := location(arg._data.Value()[0].CompareTo(context.root.Value()[0]))
	if pos == 0 {
		return context.root
	}
	context.root = t.visit(&site[T, ISliceNode[T]]{pos, get, context.root}, arg)
	return t.visit(context, arg)
}
