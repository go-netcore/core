// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

import (
	"reflect"
	"testing"
)

type valueCollectionItem int

func (v valueCollectionItem) CompareTo(other valueCollectionItem) int {
	switch {
	case v < other:
		return -1
	case v > other:
		return 1
	default:
		return 0
	}
}

func (v valueCollectionItem) GetHashCode() uint32 { return uint32(v) }
func (v valueCollectionItem) ToString() string    { return string(rune('0' + v)) }

func TestValueCollectionBasicOperations(t *testing.T) {
	values := ValueCollection[valueCollectionItem]{1, 2, 3}
	if !values.Contains(2) || values.Contains(4) {
		t.Fatal("Contains returned an unexpected result")
	}

	target := make([]valueCollectionItem, 5)
	values.CopyTo(target, 1)
	if !reflect.DeepEqual(target, []valueCollectionItem{0, 1, 2, 3, 0}) {
		t.Fatalf("CopyTo produced %v", target)
	}

	if values.CompareTo(ValueCollection[valueCollectionItem]{1, 2, 3}) != 0 {
		t.Fatal("equal collections should compare equal")
	}
	if values.CompareTo(ValueCollection[valueCollectionItem]{1, 2}) <= 0 {
		t.Fatal("longer collection should compare greater")
	}
	if values.GetHashCode() == (ValueCollection[valueCollectionItem]{3, 2, 1}).GetHashCode() {
		t.Fatal("different collections should have different hashes")
	}
	if values.ToString() != "[1 2 3]" {
		t.Fatalf("ToString() = %q", values.ToString())
	}

	copy := values.ToArray()
	copy[0] = 9
	if values[0] != 1 {
		t.Fatal("ToArray must not expose the backing slice")
	}
}
