// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* sliceEngine
//*
//* Create by 18lii 2022-5-10
//*
//* Implementation of a slice binary tree engine
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type sliceEngine[T collection.IComparer[T]] struct {
	_links ILinksTree[T]
}

func (t *sliceEngine[T]) Ctor(links ILinksTree[T]) {
	t._links = links
}

func (t *sliceEngine[T]) Build() ISliceTree[T] {
	var root ILinksNode[T]
	if t._links != nil {
		root = t._links.ToLinks()
	}
	return serializeSliceTree(root)
}

func serializeSliceTree[T collection.IComparer[T]](root ILinksNode[T]) *sliceTree[T] {
	shape := sliceTreeShape{}
	if root != nil {
		measureSliceTree(root, 1, &shape)
	}
	if shape.maxIndex > maxSliceTreeIndex || shape.valueCount > maxSliceTreeIndex || shape.nodeCount > maxSliceTreeIndex {
		panic("btree: slice tree exceeds int32 compact index capacity")
	}

	tree := &sliceTree[T]{
		_sparseToNode: make([]int32, shape.maxIndex+1),
		_nodes:        make([]sliceTreeNode, shape.nodeCount),
		_sparseIndex:  make([]int32, shape.nodeCount),
		_values:       make([]T, shape.valueCount),
		_sortedKeys:   make([]T, shape.nodeCount),
		_sortedSlots:  make([]int32, shape.nodeCount),
		_count:        shape.valueCount,
	}
	if root == nil {
		return tree
	}

	slotCount := 0
	valueOffset := 0
	rootSlot := fillSliceTree(root, 1, tree, &slotCount, &valueOffset)
	if slotCount != shape.nodeCount || valueOffset != shape.valueCount {
		panic("btree: slice tree serialization count mismatch")
	}
	sortedOffset := 0
	collectSliceTreeDirectory(rootSlot, tree, &sortedOffset)
	return tree
}

const maxSliceTreeIndex = int(^uint32(0) >> 1)

type sliceTreeShape struct {
	maxIndex   int
	valueCount int
	nodeCount  int
}

func measureSliceTree[T collection.IComparer[T]](node ILinksNode[T], index int, shape *sliceTreeShape) {
	if node == nil {
		return
	}
	if index > shape.maxIndex {
		shape.maxIndex = index
	}
	shape.valueCount += len(node.Value())
	shape.nodeCount++
	measureSliceTree(node.Less(), index<<1, shape)
	measureSliceTree(node.More(), (index<<1)+1, shape)
}

func fillSliceTree[T collection.IComparer[T]](node ILinksNode[T], index int, tree *sliceTree[T], slotCount *int, valueOffset *int) int32 {
	if node == nil {
		return -1
	}
	slot := int32(*slotCount)
	*slotCount = *slotCount + 1
	record := &tree._nodes[slot]
	record._less = -1
	record._more = -1
	tree._sparseToNode[index] = slot + 1
	tree._sparseIndex[slot] = int32(index)

	value := node.Value()
	start := *valueOffset
	end := start + copy(tree._values[start:], value)
	*valueOffset = end
	record._valueStart = int32(start)
	record._valueCount = int32(end - start)

	if less := node.Less(); less != nil {
		record._less = int32(*slotCount)
		fillSliceTree(less, index<<1, tree, slotCount, valueOffset)
	}
	if more := node.More(); more != nil {
		record._more = int32(*slotCount)
		fillSliceTree(more, (index<<1)+1, tree, slotCount, valueOffset)
	}
	return slot
}

func collectSliceTreeDirectory[T collection.IComparer[T]](slot int32, tree *sliceTree[T], offset *int) {
	if slot < 0 {
		return
	}
	record := &tree._nodes[slot]
	collectSliceTreeDirectory(record._less, tree, offset)
	tree._sortedSlots[*offset] = slot
	tree._sortedKeys[*offset] = tree._values[record._valueStart]
	*offset = *offset + 1
	collectSliceTreeDirectory(record._more, tree, offset)
}
