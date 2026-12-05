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
