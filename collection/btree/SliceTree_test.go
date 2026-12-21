// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

func newSliceTree(values ...linksTreeItem) ISliceTree[linksTreeItem] {
	builder := BinaryTreeBuilder[linksTreeItem]()
	builder.AddRange(values)
	return builder.Build().GetSliceTree()
}

func collectSliceValues(tree ISliceTree[linksTreeItem]) []linksTreeItem {
	values := make([]linksTreeItem, 0, tree.Count())
	tree.LDR(1, func(value ValueCollection[linksTreeItem]) {
		values = append(values, value...)
	})
	return values
}

func TestSliceTreeEmptyOperations(t *testing.T) {
	tree := newSliceTree()
	if !tree.IsReadOnly() {
		t.Fatal("slice tree must be read-only")
	}
	if tree.Count() != 0 {
		t.Fatalf("Count() = %d, want 0", tree.Count())
	}
	if tree.IndexOf(1) != -1 || tree.Contains(1) {
		t.Fatal("empty tree must not contain values")
	}
	if tree.Search(1) != nil {
		t.Fatal("Search on an empty tree must return nil")
	}
	tree.DLR(1, func(ValueCollection[linksTreeItem]) {
		t.Fatal("DLR must not invoke the action for an empty tree")
	})
	tree.LDR(0, func(ValueCollection[linksTreeItem]) {
		t.Fatal("LDR must ignore an invalid root index")
	})
	tree.LRD(1, nil)
	tree.BFS(1, nil)
	array := tree.ToArray()
	if len(array) != 1 || array[0] != nil {
		t.Fatalf("ToArray() = %v, want one nil sentinel element", array)
	}
	if tree.GetEnumerator().MoveNext() {
		t.Fatal("empty tree enumerator must not produce values")
	}
}

func TestSliceTreeSearchAndDuplicates(t *testing.T) {
	tree := newSliceTree(2, 1, 2, 3, 2)
	if tree.Count() != 5 {
		t.Fatalf("Count() = %d, want 5", tree.Count())
	}
	index := tree.IndexOf(2)
	if index <= 0 {
		t.Fatalf("IndexOf(2) = %d, want a non-root array index", index)
	}
	values := tree.Search(2)
	if !reflect.DeepEqual(values, ValueCollection[linksTreeItem]{2, 2, 2}) {
		t.Fatalf("Search(2) = %v", values)
	}
	values[0] = 99
	if !reflect.DeepEqual(tree.Search(2), ValueCollection[linksTreeItem]{2, 2, 2}) {
		t.Fatal("Search must return a copy of node values")
	}
	if !tree.Contains(1) || !tree.Contains(3) || tree.Contains(4) {
		t.Fatal("Contains returned an unexpected result")
	}
}

func TestSliceTreeTraversals(t *testing.T) {
	tree := newSliceTree(4, 2, 6, 1, 3, 5, 7)

	var dlr, ldr, lrd, bfs []linksTreeItem
	tree.DLR(1, func(value ValueCollection[linksTreeItem]) {
		dlr = append(dlr, value[0])
	})
	tree.LDR(1, func(value ValueCollection[linksTreeItem]) {
		ldr = append(ldr, value[0])
	})
	tree.LRD(1, func(value ValueCollection[linksTreeItem]) {
		lrd = append(lrd, value[0])
	})
	tree.BFS(1, func(value ValueCollection[linksTreeItem]) {
		bfs = append(bfs, value[0])
	})

	if want := []linksTreeItem{4, 2, 1, 3, 6, 5, 7}; !reflect.DeepEqual(dlr, want) {
		t.Fatalf("DLR = %v, want %v", dlr, want)
	}
	if want := []linksTreeItem{1, 2, 3, 4, 5, 6, 7}; !reflect.DeepEqual(ldr, want) {
		t.Fatalf("LDR = %v, want %v", ldr, want)
	}
	if want := []linksTreeItem{1, 3, 2, 5, 7, 6, 4}; !reflect.DeepEqual(lrd, want) {
		t.Fatalf("LRD = %v, want %v", lrd, want)
	}
	if want := []linksTreeItem{4, 2, 6, 1, 3, 5, 7}; !reflect.DeepEqual(bfs, want) {
		t.Fatalf("BFS = %v, want %v", bfs, want)
	}

	dlr = nil
	tree.DLR(2, func(value ValueCollection[linksTreeItem]) {
		dlr = append(dlr, value[0])
	})
	if want := []linksTreeItem{2, 1, 3}; !reflect.DeepEqual(dlr, want) {
		t.Fatalf("DLR from index 2 = %v, want %v", dlr, want)
	}
}

func TestSliceTreeEnumeratorAndConversions(t *testing.T) {
	tree := newSliceTree(4, 2, 6, 2)
	enumerator := tree.GetEnumerator()
	var first []linksTreeItem
	for enumerator.MoveNext() {
		first = append(first, enumerator.Current()...)
	}
	if want := []linksTreeItem{2, 2, 4, 6}; !reflect.DeepEqual(first, want) {
		t.Fatalf("enumerator values = %v, want %v", first, want)
	}
	enumerator.Reset()
	var second []linksTreeItem
	for enumerator.MoveNext() {
		second = append(second, enumerator.Current()...)
	}
	if !reflect.DeepEqual(second, first) {
		t.Fatal("Reset must restart enumeration")
	}
	independent := tree.GetEnumerator()
	if !independent.MoveNext() {
		t.Fatal("enumerator must contain values")
	}
	firstNode := independent.Current()
	firstNode[0] = 99
	if !reflect.DeepEqual(tree.Search(2), ValueCollection[linksTreeItem]{2, 2}) {
		t.Fatal("enumerator must not expose internal node values")
	}

	array := tree.ToArray()
	if array[0] != nil || !reflect.DeepEqual(array[1], ValueCollection[linksTreeItem]{4}) ||
		!reflect.DeepEqual(array[2], ValueCollection[linksTreeItem]{2, 2}) ||
		!reflect.DeepEqual(array[3], ValueCollection[linksTreeItem]{6}) {
		t.Fatalf("ToArray() = %v", array)
	}
	array[2][0] = 99
	if !reflect.DeepEqual(tree.Search(2), ValueCollection[linksTreeItem]{2, 2}) {
		t.Fatal("ToArray must return copies of node values")
	}
	values := tree.ToValues()
	if want := []linksTreeItem{2, 2, 4, 6}; !reflect.DeepEqual(values, want) {
		t.Fatalf("ToValues() = %v, want %v", values, want)
	}
	values[0] = 99
	if !reflect.DeepEqual(tree.ToValues(), []linksTreeItem{2, 2, 4, 6}) {
		t.Fatal("ToValues must return a copy")
	}

	expected := tree.ToArray()
	target := make([][]linksTreeItem, len(expected)+2)
	tree.CopyTo(target, 2)
	for index := range expected {
		if !reflect.DeepEqual(target[index+2], []linksTreeItem(expected[index])) {
			t.Fatalf("CopyTo target[%d] = %v, want %v", index+2, target[index+2], expected[index])
		}
	}
}

func TestSliceTreeCopyToBounds(t *testing.T) {
	tree := newSliceTree(1, 2, 3)
	array := tree.ToArray()
	for _, index := range []int{-1, len(array), len(array) + 1} {
		index := index
		t.Run(fmt.Sprintf("index_%d", index), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("CopyTo with index %d must panic", index)
				}
			}()
			tree.CopyTo(make([][]linksTreeItem, len(array)), index)
		})
	}
}

func TestSliceTreeRandomizedAgainstLinksTree(t *testing.T) {
	random := rand.New(rand.NewSource(20261210))
	for round := 0; round < 200; round++ {
		values := make([]linksTreeItem, random.Intn(120))
		for index := range values {
			values[index] = linksTreeItem(random.Intn(40))
		}

		builder := BinaryTreeBuilder[linksTreeItem]()
		builder.AddRange(values)
		provider := builder.Build()
		links := provider.GetLinksTree()
		slice := provider.GetSliceTree()

		if links.Count() != slice.Count() {
			t.Fatalf("round %d: Count() mismatch: links=%d slice=%d", round, links.Count(), slice.Count())
		}
		if got, want := collectSliceValues(slice), collectLinksValues(links); !reflect.DeepEqual(got, want) {
			t.Fatalf("round %d: inorder mismatch\ngot:  %v\nwant: %v", round, got, want)
		}
		for value := linksTreeItem(0); value < 45; value++ {
			if links.Contains(value) != slice.Contains(value) {
				t.Fatalf("round %d: Contains(%d) mismatch", round, value)
			}
			if got, want := []linksTreeItem(slice.Search(value)), links.Search(value); !reflect.DeepEqual(got, want) {
				t.Fatalf("round %d: Search(%d) mismatch: got=%v want=%v", round, value, got, want)
			}
			if index := slice.IndexOf(value); index >= 0 && !reflect.DeepEqual(slice.ToArray()[index], slice.Search(value)) {
				t.Fatalf("round %d: IndexOf(%d) returned an invalid node index %d", round, value, index)
			}
		}
		validateSliceTree(t, slice)
	}
}

func TestSliceTreeCompactLayout(t *testing.T) {
	const size = 100_000
	values := make([]linksTreeItem, size)
	for index := range values {
		values[index] = linksTreeItem(index)
	}
	random := rand.New(rand.NewSource(20261211))
	random.Shuffle(len(values), func(i, j int) {
		values[i], values[j] = values[j], values[i]
	})

	builder := BinaryTreeBuilder[linksTreeItem]()
	builder.AddRange(values)
	slice := builder.Build().GetSliceTree()
	tree, ok := slice.(*sliceTree[linksTreeItem])
	if !ok {
		t.Fatalf("GetSliceTree() returned %T, want *sliceTree", slice)
	}

	if tree.Count() != size || len(tree._values) != size {
		t.Fatalf("value counts mismatch: Count()=%d len(_values)=%d want=%d", tree.Count(), len(tree._values), size)
	}
	if len(tree._nodes) != size || len(tree._sparseIndex) != size {
		t.Fatalf("node counts mismatch: len(_nodes)=%d len(_sparseIndex)=%d want=%d", len(tree._nodes), len(tree._sparseIndex), size)
	}
	array := tree.ToArray()
	if len(tree._sparseToNode) != len(array) {
		t.Fatalf("compact index length = %d, ToArray length = %d", len(tree._sparseToNode), len(array))
	}
	if array[0] != nil {
		t.Fatal("compact index must preserve the nil sentinel at index 0")
	}
	if len(tree._sortedKeys) != size || len(tree._sortedSlots) != size {
		t.Fatalf("sorted directory lengths = %d/%d, want %d", len(tree._sortedKeys), len(tree._sortedSlots), size)
	}

	for slot, record := range tree._nodes {
		start := int(record._valueStart)
		end := start + int(record._valueCount)
		if start < 0 || end > len(tree._values) || start >= end {
			t.Fatalf("slot %d has invalid value range [%d:%d]", slot, start, end)
		}
		sparseIndex := tree._sparseIndex[slot]
		arrayIndex := int(sparseIndex)
		if arrayIndex <= 0 || arrayIndex >= len(tree._sparseToNode) ||
			tree._sparseToNode[arrayIndex] != int32(slot+1) || tree.slotAt(arrayIndex) != int32(slot) {
			t.Fatalf("slot %d has inconsistent sparse index %d", slot, sparseIndex)
		}
		if record._less < -1 || record._more < -1 || record._less >= int32(size) || record._more >= int32(size) {
			t.Fatalf("slot %d has an out-of-range child: less=%d more=%d", slot, record._less, record._more)
		}
	}

	for index, slot := range tree._sortedSlots {
		record := &tree._nodes[slot]
		key := tree._values[record._valueStart]
		if key != tree._sortedKeys[index] {
			t.Fatalf("sorted directory entry %d has key %v, want %v", index, tree._sortedKeys[index], key)
		}
		if index > 0 && tree._sortedKeys[index-1].CompareTo(key) >= 0 {
			t.Fatalf("sorted directory is not strictly ascending at %d: %v >= %v", index, tree._sortedKeys[index-1], key)
		}
		if got := tree.IndexOf(key); got != int(tree._sparseIndex[slot]) {
			t.Fatalf("IndexOf(%v) = %d, want %d", key, got, tree._sparseIndex[slot])
		}
	}
}

func TestTreeProviderSliceReflectsLinksChanges(t *testing.T) {
	builder := BinaryTreeBuilder[linksTreeItem]()
	builder.AddRange([]linksTreeItem{1, 2, 3})
	provider := builder.Build()

	links := provider.GetLinksTree()
	links.Add(4)
	if again := provider.GetLinksTree(); !reflect.DeepEqual(again.Search(4), []linksTreeItem{4}) {
		t.Fatal("GetLinksTree must keep the same mutable tree instance")
	}
	slice := provider.GetSliceTree()
	if !slice.Contains(4) || slice.Count() != 4 {
		t.Fatal("GetSliceTree must serialize the current LinksTree state")
	}
}

func validateSliceTree(t *testing.T, tree ISliceTree[linksTreeItem]) {
	t.Helper()
	array := tree.ToArray()
	if len(array) == 0 || array[0] != nil {
		t.Fatalf("slice tree must use a nil sentinel at index 0: %v", array)
	}
	count := 0
	for index := 1; index < len(array); index++ {
		value := array[index]
		if len(value) == 0 {
			continue
		}
		count += len(value)
		for offset := 1; offset < len(value); offset++ {
			if value[offset-1].CompareTo(value[offset]) != 0 {
				t.Fatalf("index %d contains distinct comparison values: %v", index, value)
			}
		}
		if index > 1 {
			parent := array[index>>1]
			if len(parent) == 0 {
				t.Fatalf("index %d has a non-node parent", index)
			}
			comparison := value[0].CompareTo(parent[0])
			if index&1 == 0 && comparison >= 0 {
				t.Fatalf("left child at %d is not less than its parent", index)
			}
			if index&1 == 1 && comparison <= 0 {
				t.Fatalf("right child at %d is not greater than its parent", index)
			}
		}
	}
	if count != tree.Count() {
		t.Fatalf("serialized value count = %d, Count() = %d", count, tree.Count())
	}
}
