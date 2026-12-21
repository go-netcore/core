// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

type linksTreeItem int

func (v linksTreeItem) CompareTo(other linksTreeItem) int {
	switch {
	case v < other:
		return -1
	case v > other:
		return 1
	default:
		return 0
	}
}

func (v linksTreeItem) GetHashCode() uint32 { return uint32(v) }
func (v linksTreeItem) ToString() string    { return string(rune('0' + v)) }

type wideCompareItem int

func (v wideCompareItem) CompareTo(other wideCompareItem) int {
	return int(v-other) * 10
}

func (v wideCompareItem) GetHashCode() uint32 { return uint32(v) }
func (v wideCompareItem) ToString() string    { return string(rune('0' + v)) }

func newLinksTree(values ...linksTreeItem) ILinksTree[linksTreeItem] {
	builder := BinaryTreeBuilder[linksTreeItem]()
	builder.AddRange(values)
	return builder.Build().GetLinksTree()
}

func collectLinksValues(tree ILinksTree[linksTreeItem]) []linksTreeItem {
	values := make([]linksTreeItem, 0, tree.Count())
	tree.LDR(tree.ToLinks(), func(node ILinksNode[linksTreeItem]) {
		values = append(values, node.Value()...)
	})
	return values
}

func TestLinksTreeEmptyOperations(t *testing.T) {
	tree := newLinksTree()
	if tree.Count() != 0 {
		t.Fatalf("Count() = %d, want 0", tree.Count())
	}
	if tree.Contains(1) {
		t.Fatal("empty tree must not contain values")
	}
	if tree.Search(1) != nil {
		t.Fatal("Search on an empty tree must return nil")
	}
	if tree.Remove(1) {
		t.Fatal("Remove on an empty tree must return false")
	}
	tree.DLR(nil, func(ILinksNode[linksTreeItem]) {
		t.Fatal("DLR must not invoke the action for an empty tree")
	})
	tree.Clear()
	if tree.Count() != 0 {
		t.Fatal("Clear must leave the tree empty")
	}
}

func TestLinksTreeAddSearchAndDuplicates(t *testing.T) {
	tree := newLinksTree(2, 1, 2, 3, 2)
	if tree.Count() != 5 {
		t.Fatalf("Count() = %d, want 5", tree.Count())
	}
	values := tree.Search(2)
	if !reflect.DeepEqual(values, []linksTreeItem{2, 2, 2}) {
		t.Fatalf("Search(2) = %v", values)
	}
	values[0] = 99
	if !reflect.DeepEqual(tree.Search(2), []linksTreeItem{2, 2, 2}) {
		t.Fatal("Search must return a copy of the node value collection")
	}
	if !tree.Contains(3) || tree.Contains(4) {
		t.Fatal("Contains returned an unexpected result")
	}

	tree.Add(2)
	if tree.Count() != 6 || len(tree.Search(2)) != 4 {
		t.Fatalf("duplicate Add produced count=%d values=%v", tree.Count(), tree.Search(2))
	}
}

func TestLinksTreeRemoveShapes(t *testing.T) {
	tree := newLinksTree(4, 2, 6, 1, 3, 5, 7)
	if !tree.Remove(1) || tree.Contains(1) || tree.Count() != 6 {
		t.Fatal("leaf removal failed")
	}
	if !tree.Remove(4) || tree.Contains(4) || tree.Count() != 5 {
		t.Fatal("root removal failed")
	}
	if !tree.Remove(2) || tree.Contains(2) || tree.Count() != 4 {
		t.Fatal("internal node removal failed")
	}
	if tree.Remove(999) || tree.Count() != 4 {
		t.Fatal("removing a missing value must return false")
	}
	if got, want := collectLinksValues(tree), []linksTreeItem{3, 5, 6, 7}; !reflect.DeepEqual(got, want) {
		t.Fatalf("inorder after removals = %v, want %v", got, want)
	}

	tree.Clear()
	if tree.Count() != 0 || tree.ToLinks() != nil {
		t.Fatal("Clear must reset the root and count")
	}
}

func TestLinksNodeInlineValueStorage(t *testing.T) {
	node := newLinksNode(linksTreeItem(1))
	if &node._value[0] != &node._valueInline[0] {
		t.Fatal("new node must store its first value inline")
	}
	node._value = append(node._value, 1)
	if &node._value[0] == &node._valueInline[0] {
		t.Fatal("duplicate values must use overflow storage")
	}
	node._value = node._value[:1]
	node.compactValueStorage()
	if &node._value[0] != &node._valueInline[0] {
		t.Fatal("single remaining value must return to inline storage")
	}
}

func TestLinksTreeNonNormalizedComparer(t *testing.T) {
	builder := BinaryTreeBuilder[wideCompareItem]()
	builder.AddRange([]wideCompareItem{4, 2, 6, 2})
	provider := builder.Build()
	links := provider.GetLinksTree()
	slice := provider.GetSliceTree()

	if !reflect.DeepEqual(links.Search(2), []wideCompareItem{2, 2}) {
		t.Fatalf("LinksTree Search(2) = %v", links.Search(2))
	}
	if !slice.Contains(4) || slice.Contains(5) {
		t.Fatal("SliceTree failed with a non-normalized comparer")
	}
	if !reflect.DeepEqual(slice.Search(2), ValueCollection[wideCompareItem]{2, 2}) {
		t.Fatalf("SliceTree Search(2) = %v", slice.Search(2))
	}
	if !links.Remove(2) || !links.Contains(2) {
		t.Fatal("Remove must delete only one duplicate with a non-normalized comparer")
	}
}

func TestLinksTreeTraversals(t *testing.T) {
	tree := newLinksTree(4, 2, 6, 1, 3, 5, 7)
	root := tree.ToLinks()

	var dlr, ldr, lrd, bfs []linksTreeItem
	tree.DLR(root, func(node ILinksNode[linksTreeItem]) {
		dlr = append(dlr, node.Value()[0])
	})
	tree.LDR(root, func(node ILinksNode[linksTreeItem]) {
		ldr = append(ldr, node.Value()[0])
	})
	tree.LRD(root, func(node ILinksNode[linksTreeItem]) {
		lrd = append(lrd, node.Value()[0])
	})
	tree.BFS(root, func(node ILinksNode[linksTreeItem]) {
		if node != nil {
			bfs = append(bfs, node.Value()[0])
		}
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
}

func TestLinksTreeEnumeratorAndConversions(t *testing.T) {
	tree := newLinksTree(4, 2, 6, 2)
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

	array := tree.ToArray()
	if len(array) != 3 || !reflect.DeepEqual(array[0], ValueCollection[linksTreeItem]{2, 2}) {
		t.Fatalf("ToArray() = %v", array)
	}
	array[0][0] = 99
	if !reflect.DeepEqual(tree.Search(2), []linksTreeItem{2, 2}) {
		t.Fatal("ToArray must return copies of node values")
	}
	list := tree.ToList()
	if list.Count() != 3 {
		t.Fatalf("ToList().Count() = %d, want 3", list.Count())
	}
	values := tree.ToValues()
	if want := []linksTreeItem{2, 2, 4, 6}; !reflect.DeepEqual(values, want) {
		t.Fatalf("ToValues() = %v, want %v", values, want)
	}
	values[0] = 99
	if !reflect.DeepEqual(tree.ToValues(), []linksTreeItem{2, 2, 4, 6}) {
		t.Fatal("ToValues must return a copy")
	}
}

func TestLinksTreeRandomizedAgainstModel(t *testing.T) {
	random := rand.New(rand.NewSource(20261210))
	tree := newLinksTree()
	model := make(map[linksTreeItem]int)

	for step := 0; step < 5000; step++ {
		value := linksTreeItem(random.Intn(100))
		switch operation := random.Intn(100); {
		case operation < 55:
			tree.Add(value)
			model[value]++
		case operation < 90:
			removed := tree.Remove(value)
			if model[value] > 0 {
				if !removed {
					t.Fatalf("step %d: Remove(%d) returned false", step, value)
				}
				model[value]--
				if model[value] == 0 {
					delete(model, value)
				}
			} else if removed {
				t.Fatalf("step %d: Remove(%d) removed a missing value", step, value)
			}
		default:
			if tree.Contains(value) != (model[value] > 0) {
				t.Fatalf("step %d: Contains(%d) disagrees with the model", step, value)
			}
			if len(tree.Search(value)) != model[value] {
				t.Fatalf("step %d: Search(%d) count disagrees with the model", step, value)
			}
		}
		if tree.Count() != modelCount(model) {
			t.Fatalf("step %d: Count() = %d, model = %d", step, tree.Count(), modelCount(model))
		}
	}

	keys := make([]linksTreeItem, 0, len(model))
	for value := range model {
		keys = append(keys, value)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	expected := make([]linksTreeItem, 0, tree.Count())
	for _, value := range keys {
		for count := 0; count < model[value]; count++ {
			expected = append(expected, value)
		}
	}
	if got := collectLinksValues(tree); !reflect.DeepEqual(got, expected) {
		t.Fatalf("inorder values disagree with the model\ngot:  %v\nwant: %v", got, expected)
	}

	implementation, ok := tree.(*linksTree[linksTreeItem])
	if !ok {
		t.Fatal("unexpected links tree implementation")
	}
	validateLinksNode(t, implementation.root, nil)
}

func validateLinksNode(t *testing.T, node *node4links[linksTreeItem], parent *node4links[linksTreeItem]) int {
	t.Helper()
	if node == nil {
		return 0
	}
	if node._parent != parent {
		t.Fatalf("node %v has the wrong parent", node._value)
	}
	for index := 1; index < len(node._value); index++ {
		if node._value[index-1].CompareTo(node._value[index]) != 0 {
			t.Fatalf("node contains different comparison values: %v", node._value)
		}
	}
	left := validateLinksNode(t, node._less, node)
	right := validateLinksNode(t, node._then, node)
	if node._layer != maxInt(left, right)+1 {
		t.Fatalf("node %v has layer %d, children have %d and %d", node._value, node._layer, left, right)
	}
	balance := left - right
	if balance < -1 || balance > 1 {
		t.Fatalf("node %v is unbalanced: left=%d right=%d", node._value, left, right)
	}
	if node._BF != balance {
		t.Fatalf("node %v has BF=%d, want %d", node._value, node._BF, balance)
	}
	return node._layer
}

func modelCount(model map[linksTreeItem]int) int {
	count := 0
	for _, value := range model {
		count += value
	}
	return count
}
