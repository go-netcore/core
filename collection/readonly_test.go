// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package collection

import (
	"sort"
	"testing"
)

type readonlyTestValue int

func (v readonlyTestValue) CompareTo(other readonlyTestValue) int {
	if v < other {
		return -1
	}
	if v > other {
		return 1
	}
	return 0
}

func (v readonlyTestValue) GetHashCode() uint32 { return uint32(v) }

func (v readonlyTestValue) ToString() string { return "readonlyTestValue" }

type readonlyTestEqualityComparer struct{}

func (t *readonlyTestEqualityComparer) Equals(source, target readonlyTestValue) bool {
	return source%10 == target%10
}

func (t *readonlyTestEqualityComparer) GetHashCode(value readonlyTestValue) uint32 {
	return uint32(value % 10)
}

func TestReadonlyCollectionDoesNotExposeStorage(t *testing.T) {
	list := &List[readonlyTestValue]{}
	list.Add(1)
	list.Add(2)
	readonly := list.AsReadOnly()

	values := readonly.ToArray()
	values[0] = 99
	if readonly.ToArray()[0] != 1 {
		t.Fatal("readonly ToArray exposed internal storage")
	}

	var copied []readonlyTestValue
	readonly.CopyTo(&copied, 0, 2)
	copied[0] = 88
	if readonly.ToArray()[0] != 1 {
		t.Fatal("readonly CopyTo exposed internal storage")
	}
}

func TestReadonlyCollectionQueries(t *testing.T) {
	values := &readonly[readonlyTestValue]{3, 1, 2, 1}
	if got := values.IndexOf(1, nil); got != 1 {
		t.Fatalf("IndexOf = %d, want 1", got)
	}
	if got := values.IndexOf(9, nil); got != -1 {
		t.Fatalf("IndexOf missing = %d, want -1", got)
	}
	if !values.Contains(2, nil) || values.Contains(9, nil) {
		t.Fatal("Contains returned an unexpected result")
	}
	comparer := &readonlyTestEqualityComparer{}
	if got := values.IndexOf(11, comparer); got != 1 {
		t.Fatalf("IndexOf with comparer = %d, want 1", got)
	}
	if !values.Contains(12, comparer) {
		t.Fatal("Contains with comparer should find 2")
	}
}

func TestReadonlyCollectionConstructionAndToList(t *testing.T) {
	list := &List[readonlyTestValue]{3, 1, 2}
	var values readonly[readonlyTestValue]
	values.Ctor_(list)
	assertReadonlyValues(t, values.ToArray(), []readonlyTestValue{3, 1, 2})

	list.Add(4)
	assertReadonlyValues(t, values.ToArray(), []readonlyTestValue{3, 1, 2})

	converted := values.ToList()
	if converted.Count() != 3 {
		t.Fatalf("ToList count = %d, want 3", converted.Count())
	}
	(*converted)[0] = 99
	converted.Add(5)
	assertReadonlyValues(t, values.ToArray(), []readonlyTestValue{3, 1, 2})
}

func TestReadonlyCollectionDoesNotExposeMutation(t *testing.T) {
	values := &readonly[readonlyTestValue]{3, 1, 2}
	if _, ok := any(values).(sort.Interface); ok {
		t.Fatal("readonly collection must not implement sort.Interface")
	}
	var empty readonly[readonlyTestValue]
	if empty.ToArray() == nil {
		t.Fatal("empty readonly ToArray must return a non-nil slice")
	}
	var target []readonlyTestValue
	maxInt := int(^uint(0) >> 1)
	assertPanics(t, func() { values.CopyTo(&target, 1, maxInt) })
}

func assertReadonlyValues(t *testing.T, actual, expected []readonlyTestValue) {
	t.Helper()
	if len(actual) != len(expected) {
		t.Fatalf("length = %d, want %d (%v)", len(actual), len(expected), actual)
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("value[%d] = %d, want %d (full: %v)", index, actual[index], expected[index], actual)
		}
	}
}
