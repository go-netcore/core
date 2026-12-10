// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.
// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* INode
//*
//* Create by 18lii 2022-4-29
//*
//* Abstraction definition of the binary tree node
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type INode[T collection.IComparer[T], TResult any] interface {
	// Value returns a view owned by the tree. Callers must not mutate or retain
	// it beyond the lifetime of the traversal or node access that produced it.
	Value() ValueCollection[T]
	Less() TResult
	More() TResult
	set4equals(T)
	set4less(TResult)
	set4more(TResult)
	correct()
}
