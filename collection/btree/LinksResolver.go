// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* linksResolver
//*
//* Create by 18lii 2022-4-22
//*
//* AVL implementation for the linked-node tree. The historical visitor
//* dispatch has been removed so that insertion, removal and balancing have
//* one explicit path that can be verified by randomized tests.
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type linksResolver[T collection.IComparer[T]] struct {
	root *node4links[T]
}

func (t *linksResolver[T]) Ctor(count int) {
	t.root = nil
}

func (t *linksResolver[T]) Add(value T) bool {
	root, added := insertLinksNode(t.root, value)
	t.root = root
	if t.root != nil {
		t.root._parent = nil
	}
	return added
}

func (t *linksResolver[T]) Remove(value T) bool {
	root, removed := removeLinksNode(t.root, value)
	t.root = root
	if t.root != nil {
		t.root._parent = nil
	}
	return removed
}

func (t *linksResolver[T]) Search(value T) *node4links[T] {
	return findLinksNode(t.root, value)
}

func insertLinksNode[T collection.IComparer[T]](root *node4links[T], value T) (*node4links[T], bool) {
	if root == nil {
		return newLinksNode(value), true
	}

	switch compare := compareLinksValue(value, root._value[0]); {
	case compare == 0:
		root._value = append(root._value, value)
		return root, true
	case compare < 0:
		child, _ := insertLinksNode(root._less, value)
		root._less = child
		if child != nil {
			child._parent = root
		}
	default:
		child, _ := insertLinksNode(root._then, value)
		root._then = child
		if child != nil {
			child._parent = root
		}
	}

	refreshLinksNode(root)
	return balanceLinksNode(root), true
}

func removeLinksNode[T collection.IComparer[T]](root *node4links[T], value T) (*node4links[T], bool) {
	if root == nil {
		return nil, false
	}

	switch compare := compareLinksValue(value, root._value[0]); {
	case compare < 0:
		child, removed := removeLinksNode(root._less, value)
		if !removed {
			return root, false
		}
		root._less = child
		if child != nil {
			child._parent = root
		}
		refreshLinksNode(root)
		return balanceLinksNode(root), true
	case compare > 0:
		child, removed := removeLinksNode(root._then, value)
		if !removed {
			return root, false
		}
		root._then = child
		if child != nil {
			child._parent = root
		}
		refreshLinksNode(root)
		return balanceLinksNode(root), true
	}

	if len(root._value) > 1 {
		root._value = root._value[:len(root._value)-1]
		root.compactValueStorage()
		return root, true
	}
	if root._less == nil {
		child := root._then
		if child != nil {
			child._parent = root._parent
		}
		root._then = nil
		root._parent = nil
		return child, true
	}
	if root._then == nil {
		child := root._less
		if child != nil {
			child._parent = root._parent
		}
		root._less = nil
		root._parent = nil
		return child, true
	}

	right, successor := removeLinksMinimum(root._then)
	successor._less = root._less
	successor._then = right
	successor._parent = root._parent
	if successor._less != nil {
		successor._less._parent = successor
	}
	if successor._then != nil {
		successor._then._parent = successor
	}
	root._less = nil
	root._then = nil
	root._parent = nil
	refreshLinksNode(successor)
	return balanceLinksNode(successor), true
}

func removeLinksMinimum[T collection.IComparer[T]](root *node4links[T]) (*node4links[T], *node4links[T]) {
	if root._less == nil {
		child := root._then
		if child != nil {
			child._parent = root._parent
		}
		root._then = nil
		root._parent = nil
		return child, root
	}

	left, minimum := removeLinksMinimum(root._less)
	root._less = left
	if left != nil {
		left._parent = root
	}
	refreshLinksNode(root)
	return balanceLinksNode(root), minimum
}

func findLinksNode[T collection.IComparer[T]](root *node4links[T], value T) *node4links[T] {
	for root != nil {
		switch compare := compareLinksValue(value, root._value[0]); {
		case compare < 0:
			root = root._less
		case compare > 0:
			root = root._then
		default:
			return root
		}
	}
	return nil
}

func balanceLinksNode[T collection.IComparer[T]](root *node4links[T]) *node4links[T] {
	if root == nil {
		return nil
	}
	refreshLinksNode(root)
	if root._BF > 1 {
		if root._less != nil && root._less._BF < 0 {
			root._less = rotateLinksLeft(root._less)
			if root._less != nil {
				root._less._parent = root
			}
		}
		return rotateLinksRight(root)
	}
	if root._BF < -1 {
		if root._then != nil && root._then._BF > 0 {
			root._then = rotateLinksRight(root._then)
			if root._then != nil {
				root._then._parent = root
			}
		}
		return rotateLinksLeft(root)
	}
	return root
}

func rotateLinksLeft[T collection.IComparer[T]](root *node4links[T]) *node4links[T] {
	next := root._then
	if next == nil {
		return root
	}
	parent := root._parent
	root._then = next._less
	if root._then != nil {
		root._then._parent = root
	}
	next._less = root
	next._parent = parent
	root._parent = next
	refreshLinksNode(root)
	refreshLinksNode(next)
	return next
}

func rotateLinksRight[T collection.IComparer[T]](root *node4links[T]) *node4links[T] {
	next := root._less
	if next == nil {
		return root
	}
	parent := root._parent
	root._less = next._then
	if root._less != nil {
		root._less._parent = root
	}
	next._then = root
	next._parent = parent
	root._parent = next
	refreshLinksNode(root)
	refreshLinksNode(next)
	return next
}

func compareLinksValue[T collection.IComparer[T]](current T, target T) int {
	return current.CompareTo(target)
}
