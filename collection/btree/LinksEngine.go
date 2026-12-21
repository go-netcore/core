// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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

func (t *linksEngine[T]) Build(slice []T) ILinksTree[T] {
	t.linksResolver.root = nil
	count := 0
	for _, value := range slice {
		if t.linksResolver.Add(value) {
			count++
		}
	}
	return &linksTree[T]{linksEngine: t, _count: count}
}
