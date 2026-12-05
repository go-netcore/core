package collection

import (
	"reflect"
	"testing"
)

type doublePieceValue int

func (v doublePieceValue) CompareTo(other doublePieceValue) int {
	switch {
	case v < other:
		return -1
	case v > other:
		return 1
	default:
		return 0
	}
}

func (v doublePieceValue) GetHashCode() uint32 { return uint32(v) }
func (v doublePieceValue) ToString() string    { return "value" }

func TestDoublePieceReturnsIndexesInOrder(t *testing.T) {
	values := []doublePieceValue{1, 2, 3, 4, 5}
	indexes, elements := DoublePiece(values, func(v doublePieceValue) bool { return v%2 == 0 })
	if !reflect.DeepEqual(indexes, []int{1, 3}) {
		t.Fatalf("indexes = %v, want [1 3]", indexes)
	}
	if !reflect.DeepEqual(elements, []doublePieceValue{2, 4}) {
		t.Fatalf("elements = %v, want [2 4]", elements)
	}
}

func TestDoublePiecePropagatesPredicatePanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("predicate panic should propagate")
		}
	}()
	DoublePiece([]doublePieceValue{1}, func(doublePieceValue) bool { panic("predicate failure") })
}
