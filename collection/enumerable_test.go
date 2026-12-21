// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package collection

import "testing"

func TestAsEnumerableCopiesInputAndOutput(t *testing.T) {
	input := []int{1, 2, 3}
	enumerable := AsEnumerable(input...)
	input[0] = 99
	output := enumerable.ToArray()
	if output[0] != 1 {
		t.Fatalf("AsEnumerable aliased input: %v", output)
	}
	output[0] = 77
	if enumerable.ToArray()[0] != 1 {
		t.Fatal("ToArray exposed internal storage")
	}
	if AsEnumerable[int]().ToArray() == nil {
		t.Fatal("empty ToArray must return a non-nil slice")
	}
}

func TestSelectAndWhereReturnExactCardinality(t *testing.T) {
	source := AsEnumerable(1, 2, 3, 4)
	selected := Select(source, func(v int) int { return v * 2 }).ToArray()
	if len(selected) != 4 || selected[0] != 2 || selected[3] != 8 {
		t.Fatalf("Select returned %v", selected)
	}
	filtered := Where(source, func(v int) bool { return v%2 == 0 }).ToArray()
	if len(filtered) != 2 || filtered[0] != 2 || filtered[1] != 4 {
		t.Fatalf("Where returned %v", filtered)
	}
}
