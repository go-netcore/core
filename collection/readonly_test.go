package collection

import "testing"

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
