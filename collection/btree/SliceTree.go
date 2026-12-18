// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* sliceTree
//*
//* Create by 18lii 2022-4-29
//*
//* Implementation of the slice tree
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type sliceTreeNode struct {
	_less       int32
	_more       int32
	_valueStart int32
	_valueCount int32
}

type sliceTree[T collection.IComparer[T]] struct {
	_sparseToNode []int32
	_nodes        []sliceTreeNode
	_sparseIndex  []int32
	_values       []T
	_sortedKeys   []T
	_sortedSlots  []int32
	_count        int
}

func (t *sliceTree[T]) IsReadOnly() bool { return true }

func (t *sliceTree[T]) IndexOf(value T) int {
	slot := t.findSlot(value)
	if slot < 0 {
		return -1
	}
	return int(t._sparseIndex[slot])
}

func (t *sliceTree[T]) findSlot(value T) int32 {
	low, high := 0, len(t._sortedKeys)
	for low < high {
		middle := low + (high-low)>>1
		switch compare := compareLinksValue(value, t._sortedKeys[middle]); {
		case compare < 0:
			high = middle
		case compare > 0:
			low = middle + 1
		default:
			return t._sortedSlots[middle]
		}
	}
	return -1
}

func (t *sliceTree[T]) Search(value T) ValueCollection[T] {
	slot := t.findSlot(value)
	if slot < 0 {
		return nil
	}
	return append(ValueCollection[T](nil), t.valueAtSlot(slot)...)
}

func (t *sliceTree[T]) Contains(value T) bool {
	return t.findSlot(value) >= 0
}

func (t *sliceTree[T]) DLR(node int, action func(ValueCollection[T])) {
	t.dlrSlot(t.slotAt(node), action)
}

func (t *sliceTree[T]) dlrSlot(slot int32, action func(ValueCollection[T])) {
	if slot < 0 || action == nil {
		return
	}
	action(t.valueAtSlot(slot))
	record := &t._nodes[slot]
	t.dlrSlot(record._less, action)
	t.dlrSlot(record._more, action)
}

func (t *sliceTree[T]) LDR(node int, action func(ValueCollection[T])) {
	t.ldrSlot(t.slotAt(node), action)
}

func (t *sliceTree[T]) ldrSlot(slot int32, action func(ValueCollection[T])) {
	if slot < 0 || action == nil {
		return
	}
	record := &t._nodes[slot]
	t.ldrSlot(record._less, action)
	action(t.valueAtSlot(slot))
	t.ldrSlot(record._more, action)
}

func (t *sliceTree[T]) LRD(node int, action func(ValueCollection[T])) {
	t.lrdSlot(t.slotAt(node), action)
}

func (t *sliceTree[T]) lrdSlot(slot int32, action func(ValueCollection[T])) {
	if slot < 0 || action == nil {
		return
	}
	record := &t._nodes[slot]
	t.lrdSlot(record._less, action)
	t.lrdSlot(record._more, action)
	action(t.valueAtSlot(slot))
}

func (t *sliceTree[T]) BFS(node int, action func(ValueCollection[T])) {
	if action == nil {
		return
	}
	queue := []int32{t.slotAt(node)}
	for offset := 0; offset < len(queue); offset++ {
		slot := queue[offset]
		if slot < 0 {
			continue
		}
		action(t.valueAtSlot(slot))
		record := &t._nodes[slot]
		if record._less >= 0 {
			queue = append(queue, record._less)
		}
		if record._more >= 0 {
			queue = append(queue, record._more)
		}
	}
}

func (t *sliceTree[T]) Count() int { return t._count }

func (t *sliceTree[T]) GetEnumerator() collection.IEnumerator[ValueCollection[T]] {
	values := make([]ValueCollection[T], 0, len(t._nodes))
	if root := t.slotAt(1); root >= 0 {
		flatValues := make([]T, t._count)
		offset := 0
		t.appendInOrder(root, flatValues, &offset, &values)
	}
	enumerator := &sliceEnumerator[T]{}
	enumerator.Ctor(values)
	return enumerator
}

func (t *sliceTree[T]) CopyTo(target [][]T, index int) {
	if index < 0 || index > len(target) || len(t._sparseToNode) > len(target)-index {
		panic("index value out of bounds")
	}
	targetSlice := target[index : index+len(t._sparseToNode)]
	clear(targetSlice)
	if t._count == 0 {
		return
	}
	flatValues := make([]T, t._count)
	offset := 0
	for slot, record := range t._nodes {
		start := offset
		valueStart := int(record._valueStart)
		end := start + copy(flatValues[start:], t._values[valueStart:valueStart+int(record._valueCount)])
		offset = end
		targetSlice[t._sparseIndex[slot]] = flatValues[start:end:end]
	}
}

func (t *sliceTree[T]) ToArray() []ValueCollection[T] {
	result := make([]ValueCollection[T], len(t._sparseToNode))
	if t._count == 0 {
		return result
	}
	flatValues := make([]T, t._count)
	offset := 0
	for slot, record := range t._nodes {
		start := offset
		valueStart := int(record._valueStart)
		end := start + copy(flatValues[start:], t._values[valueStart:valueStart+int(record._valueCount)])
		offset = end
		result[t._sparseIndex[slot]] = flatValues[start:end:end]
	}
	return result
}

func (t *sliceTree[T]) ToValues() []T {
	values := make([]T, 0, t._count)
	t.appendInOrderValues(t.slotAt(1), &values)
	return values
}

func (t *sliceTree[T]) appendInOrder(slot int32, flatValues []T, offset *int, result *[]ValueCollection[T]) {
	if slot < 0 {
		return
	}
	record := &t._nodes[slot]
	t.appendInOrder(record._less, flatValues, offset, result)
	start := *offset
	valueStart := int(record._valueStart)
	end := start + copy(flatValues[start:], t._values[valueStart:valueStart+int(record._valueCount)])
	*offset = end
	*result = append(*result, flatValues[start:end:end])
	t.appendInOrder(record._more, flatValues, offset, result)
}

func (t *sliceTree[T]) appendInOrderValues(slot int32, result *[]T) {
	if slot < 0 {
		return
	}
	record := &t._nodes[slot]
	t.appendInOrderValues(record._less, result)
	valueStart := int(record._valueStart)
	*result = append(*result, t._values[valueStart:valueStart+int(record._valueCount)]...)
	t.appendInOrderValues(record._more, result)
}

func (t *sliceTree[T]) slotAt(index int) int32 {
	if index <= 0 || index >= len(t._sparseToNode) {
		return -1
	}
	entry := t._sparseToNode[index]
	if entry == 0 {
		return -1
	}
	return entry - 1
}

func (t *sliceTree[T]) valueAtSlot(slot int32) ValueCollection[T] {
	if slot < 0 || int(slot) >= len(t._nodes) {
		return nil
	}
	record := &t._nodes[slot]
	start := int(record._valueStart)
	return t._values[start : start+int(record._valueCount) : start+int(record._valueCount)]
}
