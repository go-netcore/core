// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* linksTree
//*
//* Create by 18lii 2022-4-23
//*
//* Implementation of link type binary tree.
//
//***************************************************************************

import "github.com/go-netcore/core/collection"

type linksTree[T collection.IComparer[T]] struct {
	*linksEngine[T]
	_count int
}

func (t *linksTree[T]) IsReadOnly() bool {
	return false
}

func (t *linksTree[T]) Search(value T) []T {
	return t.Resolve(t.GetContext(0, search, t.root), &node4links[T]{_value: ValueCollection[T]{value}}).Value()
}

func (t *linksTree[T]) Add(value T) {
	node := &node4links[T]{_value: ValueCollection[T]{value}}
	t.root = t.Resolve(t.GetContext(0, attach, t.root), node)
	t._count++
}

func (t *linksTree[T]) Remove(value T) bool {
	result := t.Resolve(t.GetContext(0, detach, t.root), &node4links[T]{_value: ValueCollection[T]{value}})
	if result != nil {
		t.linksEngine.visitor.root = result
		t._count--
		return true
	}
	return false
}

func (t *linksTree[T]) Clear() {
	t.root = nil
	t._count = 0
}

func (t *linksTree[T]) Max(node ILinksNode[T]) ILinksNode[T] {
	if node.More() != nil {
		return t.Max(node.More())
	} else {
		return node
	}
}

func (t *linksTree[T]) Min(node ILinksNode[T]) ILinksNode[T] {
	if node.Less() != nil {
		return t.Min(node.Less())
	} else {
		return node
	}
}

/* 前序 */
func (t *linksTree[T]) DLR(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil {
		return
	}
	action(node)
	t.LRD(node.Less(), action)
	t.LRD(node.More(), action)
}

/* 中序 */
func (t *linksTree[T]) LDR(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil {
		return
	}
	t.LRD(node.Less(), action)
	action(node)
	t.LRD(node.More(), action)
}

/* 后序 */
func (t *linksTree[T]) LRD(node ILinksNode[T], action func(ILinksNode[T])) {
	if node == nil {
		return
	}
	t.LRD(node.Less(), action)
	t.LRD(node.More(), action)
	action(node)
}

/* 层序 */
func (t *linksTree[T]) BFS(node ILinksNode[T], action func(ILinksNode[T])) {
	n_ch := make(chan ILinksNode[T], t._count)
	i_ch := make(chan ILinksNode[T], t._count)
	n_ch <- node
	var y T
	temp := []T{}
	c := 0
	for {
		select {
		case n := <-n_ch:
			action(n)
			c++
			if n == nil {
				temp = append(temp, y)
			} else {
				temp = append(temp, n.Value()[0])
			}

			i_ch <- n
			// if n != nil {
			// 	if n.Less() == nil && n.Then() == nil { continue }
			// 	i_ch <- n.Less()
			// 	i_ch <- n.Then()
			// }
		case i := <-i_ch:
			if i != nil {
				if t.root.get4layer() > 1 {
					n_ch <- i.Less()
					n_ch <- i.More()
				}
				// if i.Less() == nil && i.Then() == nil { continue }
				// n_ch <- i.Less()
				// n_ch <- i.Then()
			}
		default:
			return
		}
	}
}

func (t *linksTree[T]) Contains(value T) bool {
	return t.Resolve(t.GetContext(0, search, t.root), &node4links[T]{_value: ValueCollection[T]{value}}) != nil
}

func (t *linksTree[T]) Count() int { return t._count }

func (t *linksTree[T]) GetEnumerator() collection.IEnumerator[ValueCollection[T]] {
	enumerator := &linksEnumerator[T]{}
	enumerator.Ctor(t.root, t._count)
	return enumerator
}

func (t *linksTree[T]) ToLinks() ILinksNode[T] {
	return t.root
}
func (t *linksTree[T]) ToList() collection.List[ValueCollection[T]] { return nil }
func (t *linksTree[T]) ToArray() []ValueCollection[T]               { return nil }
