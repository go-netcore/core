// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package collection

import (
	"github.com/go-netcore/core"
	"os"
	"strconv"
	"testing"
)

type Example struct {
	_id   int
	_name string
}

func (t *Example) Ctor() {}

func (t *Example) CtorDefault(id int, name string) {
	t._id = id
	t._name = name
}

func (t *Example) CompareTo(target *Example) int {
	return t._id - target._id
}
func (t *Example) GetHashCode() uint32 {
	return 0
}
func (t *Example) ToString() string {
	return t._name
}

func (t *Example) Name() string {
	return t._name
}

type ExampleEqualityComparer struct{}

func (t *ExampleEqualityComparer) Equals(source *Example, target *Example) bool {
	return source.Name() == target.Name()
}

func (t *ExampleEqualityComparer) GetHashCode(str *Example) uint32 {
	return 0
}

type listTestValue int

func (t listTestValue) CompareTo(target listTestValue) int {
	switch {
	case t < target:
		return -1
	case t > target:
		return 1
	default:
		return 0
	}
}

func (t listTestValue) GetHashCode() uint32 { return uint32(t) }
func (t listTestValue) ToString() string    { return strconv.Itoa(int(t)) }

type collidingListComparer struct{}

func (t *collidingListComparer) Equals(source, target listTestValue) bool {
	return source == target
}

func (t *collidingListComparer) GetHashCode(value listTestValue) uint32 {
	return uint32(value) % 2
}

type moduloListComparer struct{}

func (t *moduloListComparer) Equals(source, target listTestValue) bool {
	return source%10 == target%10
}

func (t *moduloListComparer) GetHashCode(value listTestValue) uint32 {
	return uint32(value % 10)
}

type stableSortValue struct {
	_key   int
	_order int
}

func (t stableSortValue) CompareTo(target stableSortValue) int {
	switch {
	case t._key < target._key:
		return -1
	case t._key > target._key:
		return 1
	default:
		return 0
	}
}

func (t stableSortValue) GetHashCode() uint32 { return uint32(t._key) }
func (t stableSortValue) ToString() string    { return strconv.Itoa(t._order) }

func TestMain(m *testing.M) {
	rc := m.Run()
	os.Exit(rc)
}

func TestList_CtorRange(t *testing.T) {
	a := make([]*Example, 0)
	for i := 1; i <= 100; i++ {
		a = append(a, &Example{_id: i, _name: strconv.Itoa(i)})
	}
	c := core.New[List[*Example]](a)
	if c.Count() != 100 {
		t.Fail()
	}
}

func TestListAdd(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	c.Distinct(&ExampleEqualityComparer{})
	if c.Count() != 100 {
		t.Fail()
	}
}

func TestList_AddRange(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	e := []*Example{{_id: 99, _name: "99"}, {_id: 100, _name: "100"}}
	c.AddRange(AsEnumerable(e...))
	w := c.Where(func(example *Example) bool {
		return example._id == 99 || example._id == 100
	})
	if w.Count() != 4 {
		t.Fail()
	}
}

func TestList_CountBy(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	w := c.CountBy(func(example *Example) bool {
		return example._id > 50
	})
	if w != 50 {
		t.Fail()
	}
}

func TestList_First(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	e := c.First(func(example *Example) bool {
		return example._id > 50
	})
	if e._id != 51 {
		t.Fail()
	}
}

func TestList_FirstOrDefault(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	e := c.FirstOrDefault(func(example *Example) bool {
		return example._id > 60
	})
	if e == nil || e._id != 61 {
		t.Fail()
	}
}

func TestList_Last(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	e := c.Last(func(example *Example) bool {
		return example._id > 50
	})
	if e._id != 100 {
		t.Fail()
	}
}
func TestList_LastOrDefault(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	e := c.LastOrDefault(func(example *Example) bool {
		return example._id < 50
	})
	if e == nil || e._id != 49 {
		t.Fail()
	}
}
func TestList_Where(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Where(func(example *Example) bool {
		return example._id > 20 && example._id < 50
	})
	if r == nil || r.Count() != 29 || c.Count() != 100 {
		t.Fail()
	}
}

func TestList_All(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.All(func(example *Example) bool {
		return example._id < 101
	})
	if !r {
		t.Fail()
	}
}

func TestList_Any(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Any(func(example *Example) bool {
		return example._id == 50
	})
	if !r {
		t.Fail()
	}
}

func TestList_Insert(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	c.Insert(2, &Example{_id: 101, _name: "101"})
	if c[2] == nil || c[2]._id != 101 || c.Count() != 101 {
		t.Fail()
	}
}

func TestList_Remove(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Remove(&Example{_id: 60, _name: "60"}, nil)
	if !r || c.Count() != 99 {
		t.Fail()
	}
}

func TestList_RemoveAt(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.RemoveAt(1)
	if !r || c.Count() != 99 || c[1]._id == 2 {
		t.Fail()
	}
}

func TestList_IndexOf(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	e := c[2]
	r := c.IndexOf(e, nil)
	if r != 2 {
		t.Fail()
	}
}

func TestList_ElementAt(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.ElementAt(2)
	if r == nil || r._id != 3 {
		t.Fail()
	}
}

func TestList_Skip(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Skip(10)
	if r == nil || r.Count() != 90 || (*r)[0]._id != 11 {
		t.Fail()
	}
}

func TestList_Take(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Skip(10).Take(10)
	if r == nil || r.Count() != 10 || (*r)[9]._id != 20 {
		t.Fail()
	}
}

func TestList_Reverse(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	c.Reverse()
	if c[0]._id != 100 {
		t.Fail()
	}
}

func TestList_Union(t *testing.T) {
	c1 := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c1.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	c2 := List[*Example]{}
	for i := 50; i <= 150; i++ {
		c2.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c1.Union(&c2)
	if r == nil || r.Count() != 150 || (*r)[0]._id != 1 || (*r)[149]._id != 150 {
		t.Fail()
	}
}

func TestList_Except(t *testing.T) {
	c1 := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c1.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	c2 := List[*Example]{}
	for i := 50; i <= 150; i++ {
		c2.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c1.Except(&c2, nil)
	if r == nil || r.Count() != 49 || (*r)[0]._id != 1 || (*r)[48]._id != 49 {
		t.Fail()
	}
}

func TestList_Intersect(t *testing.T) {
	c1 := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c1.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	c2 := List[*Example]{}
	for i := 50; i <= 150; i++ {
		c2.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c1.Intersect(&c2, nil)
	if r == nil || r.Count() != 51 || (*r)[0]._id != 50 || (*r)[50]._id != 100 {
		t.Fail()
	}
}

func TestList_Distinct(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	for i := 50; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Distinct(nil)
	if r == nil || r.Count() != 100 {
		t.Fail()
	}
}

func TestList_ForEach(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	m := make(map[int]int)
	c.ForEach(func(index int, element *Example) {
		m[element._id] = index
	})
	if len(m) != 100 || m[50] != 49 {
		t.Fail()
	}
}

func TestList_GetEnumerator(t *testing.T) {
	source := List[listTestValue]{1, 2}
	enumerator := source.GetEnumerator()
	assertPanics(t, func() { enumerator.Current() })
	if !enumerator.MoveNext() || enumerator.Current() != 1 {
		t.Fatal("enumerator did not return the first element")
	}
	if !enumerator.MoveNext() || enumerator.Current() != 2 {
		t.Fatal("enumerator did not return the second element")
	}
	if enumerator.MoveNext() {
		t.Fatal("enumerator advanced beyond the end")
	}
	assertPanics(t, func() { enumerator.Current() })
	enumerator.Reset()
	assertPanics(t, func() { enumerator.Current() })
	if !enumerator.MoveNext() || enumerator.Current() != 1 {
		t.Fatal("enumerator reset did not return to the first element")
	}
}

func TestList_Sort(t *testing.T) {
	list := List[listTestValue]{3, 1, 2}
	list.Sort(func(left, right listTestValue) bool { return left > right })
	assertListValues(t, list, []listTestValue{3, 2, 1})

	list.Sort(nil)
	assertListValues(t, list, []listTestValue{1, 2, 3})

	stable := List[stableSortValue]{
		{_key: 2, _order: 1},
		{_key: 1, _order: 2},
		{_key: 2, _order: 3},
		{_key: 1, _order: 4},
	}
	stable.Sort(func(left, right stableSortValue) bool { return left._key < right._key })
	expectedOrder := []int{2, 4, 1, 3}
	for index, value := range stable {
		if value._order != expectedOrder[index] {
			t.Fatalf("stable sort order[%d] = %d, want %d", index, value._order, expectedOrder[index])
		}
	}

	empty := List[listTestValue]{}
	empty.Sort(nil)
	if empty.Count() != 0 {
		t.Fatal("sorting an empty list must keep it empty")
	}
}

func TestList_Contains(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c.Contains(&Example{_id: 40, _name: "40"}, nil)
	if !r {
		t.Fail()
	}
	f := c.Contains(&Example{_id: 101, _name: "101"}, nil)
	if f {
		t.Fail()
	}
}

func TestList_CopyTo(t *testing.T) {
	c := List[*Example]{}
	for i := 1; i <= 100; i++ {
		c.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := make([]*Example, 0)
	c.CopyTo(&r, 50, 50)
	if len(r) != 50 || r[0]._id != 51 {
		t.Fail()
	}
}

func TestList_ProductionEdgeCases(t *testing.T) {
	build := func() List[*Example] {
		list := List[*Example]{}
		for i := 1; i <= 5; i++ {
			list.Add(&Example{_id: i, _name: strconv.Itoa(i)})
		}
		return list
	}

	t.Run("nil predicates", func(t *testing.T) {
		list := build()
		if list.First(nil)._id != 1 {
			t.Fatal("First(nil) should return the first element")
		}
		if list.FirstOrDefault(nil)._id != 1 {
			t.Fatal("FirstOrDefault(nil) should return the first element")
		}
		if list.Last(nil)._id != 5 {
			t.Fatal("Last(nil) should return the last element")
		}
		if list.LastOrDefault(nil)._id != 5 {
			t.Fatal("LastOrDefault(nil) should return the last element")
		}
		empty := List[*Example]{}
		if empty.FirstOrDefault(nil) != nil || empty.LastOrDefault(nil) != nil {
			t.Fatal("default methods on empty lists should return the zero value")
		}
	})

	t.Run("remove and insert bounds", func(t *testing.T) {
		list := build()
		if list.RemoveAt(len(list)) {
			t.Fatal("RemoveAt(len) must return false")
		}
		list.Insert(len(list), &Example{_id: 6})
		if list.Last(nil)._id != 6 {
			t.Fatal("Insert at len should append")
		}
	})

	t.Run("range skip and take", func(t *testing.T) {
		list := build()
		rangeResult := list.Range(1, 3)
		if rangeResult.Count() != 3 || (*rangeResult)[0]._id != 2 || (*rangeResult)[2]._id != 4 {
			t.Fatalf("Range returned %#v", rangeResult)
		}
		(*rangeResult)[0] = &Example{_id: 99}
		if list[1]._id != 2 {
			t.Fatal("Range must not alias the source list")
		}
		if list.Skip(100).Count() != 0 {
			t.Fatal("Skip beyond the list should return an empty list")
		}
		if list.Take(-1).Count() != 0 {
			t.Fatal("Take with a negative count should return an empty list")
		}
	})

	t.Run("range and copy bounds", func(t *testing.T) {
		list := build()
		maxInt := int(^uint(0) >> 1)
		assertPanics(t, func() { list.Range(1, maxInt) })
		var target []*Example
		assertPanics(t, func() { list.CopyTo(&target, 1, maxInt) })
		var emptyList List[*Example]
		if emptyList.ToArray() == nil {
			t.Fatal("empty ToArray must return a non-nil slice")
		}
	})

	t.Run("copies do not alias", func(t *testing.T) {
		list := build()
		array := list.ToArray()
		array[0] = &Example{_id: 100}
		if list[0]._id != 1 {
			t.Fatal("ToArray must not expose internal storage")
		}
		var copied []*Example
		list.CopyTo(&copied, 1, 2)
		copied[0] = &Example{_id: 100}
		if list[1]._id != 2 {
			t.Fatal("CopyTo must not expose internal storage")
		}
	})
}

func TestListOptimizedMutationAndRange(t *testing.T) {
	list := List[listTestValue]{1, 2, 3}
	list.Insert(0, 0)
	list.Insert(2, 10)
	list.Insert(list.Count(), 4)
	assertListValues(t, list, []listTestValue{0, 1, 10, 2, 3, 4})

	if list.RemoveAt(-1) || list.RemoveAt(list.Count()) {
		t.Fatal("RemoveAt must reject out-of-range indexes")
	}
	if !list.RemoveAt(2) {
		t.Fatal("RemoveAt should remove a valid index")
	}
	if !list.RemoveAt(list.Count() - 1) {
		t.Fatal("RemoveAt should remove the final element")
	}
	assertListValues(t, list, []listTestValue{0, 1, 2, 3})

	list.AddRange(&list)
	assertListValues(t, list, []listTestValue{0, 1, 2, 3, 0, 1, 2, 3})

	var constructed List[listTestValue]
	constructed.CtorRange(AsEnumerable(listTestValue(7), listTestValue(8)))
	assertListValues(t, constructed, []listTestValue{7, 8})
}

func TestListOptimizedQueries(t *testing.T) {
	list := List[listTestValue]{3, 1, 2, 1}
	if got := list.IndexOf(1, nil); got != 1 {
		t.Fatalf("IndexOf = %d, want 1", got)
	}
	if got := list.IndexOf(9, nil); got != -1 {
		t.Fatalf("IndexOf missing = %d, want -1", got)
	}
	if !list.Contains(2, nil) || list.Contains(9, nil) {
		t.Fatal("Contains returned an unexpected result")
	}
	if !list.Any(func(value listTestValue) bool { return value == 2 }) {
		t.Fatal("Any should find a matching value")
	}
	if list.Any(func(value listTestValue) bool { return value == 9 }) {
		t.Fatal("Any should reject a non-matching value")
	}
	if list.All(func(value listTestValue) bool { return value > 0 }) != true {
		t.Fatal("All should return true when every value matches")
	}
	if list.All(func(value listTestValue) bool { return value > 1 }) {
		t.Fatal("All should return false when any value does not match")
	}
	if got := list.CountBy(func(value listTestValue) bool { return value == 1 }); got != 2 {
		t.Fatalf("CountBy = %d, want 2", got)
	}
	assertListValues(t, *list.Where(func(value listTestValue) bool { return value > 1 }), []listTestValue{3, 2})

	var empty List[listTestValue]
	if !empty.All(func(value listTestValue) bool { return false }) {
		t.Fatal("All on an empty list must be true")
	}

	assertPanics(t, func() { empty.Any(nil) })
	assertPanics(t, func() { list.Any(nil) })
	assertPanics(t, func() { empty.CountBy(nil) })
	assertPanics(t, func() { empty.Where(nil) })
	assertPanics(t, func() { empty.All(nil) })
}

func TestListOptimizedSetOperations(t *testing.T) {
	list := List[listTestValue]{3, 1, 2, 1, 3, 4}
	assertListValues(t, *list.Distinct(nil), []listTestValue{3, 1, 2, 4})

	colliding := List[listTestValue]{1, 3, 2, 4, 1, 2}
	assertListValues(t, *colliding.Distinct(&collidingListComparer{}), []listTestValue{1, 3, 2, 4})

	larger := List[listTestValue]{1, 2, 3, 4}
	smaller := List[listTestValue]{2, 4}
	assertListValues(t, *larger.Except(&smaller, &collidingListComparer{}), []listTestValue{1, 3})
	assertListValues(t, *larger.Intersect(&smaller, &collidingListComparer{}), []listTestValue{2, 4})

	assertListValues(t, *smaller.Except(&larger, nil), []listTestValue{})
	assertListValues(t, *smaller.Intersect(&larger, nil), []listTestValue{2, 4})

	duplicates := List[listTestValue]{1, 1, 2, 3, 2}
	assertListValues(t, *duplicates.Except(&smaller, nil), []listTestValue{1, 3})
	assertListValues(t, *duplicates.Intersect(&smaller, nil), []listTestValue{2})

	left := List[listTestValue]{1, 1, 2}
	right := List[listTestValue]{2, 3, 3}
	assertListValues(t, *left.Union(&right), []listTestValue{1, 2, 3})

	moduloLeft := List[listTestValue]{1, 11}
	moduloRight := List[listTestValue]{21, 2}
	assertListValues(t, *moduloLeft.UnionWithComparer(&moduloRight, &moduloListComparer{}), []listTestValue{1, 2})
}

func assertListValues(t *testing.T, list List[listTestValue], expected []listTestValue) {
	t.Helper()
	actual := list.ToArray()
	if len(actual) != len(expected) {
		t.Fatalf("list length = %d, want %d (%v)", len(actual), len(expected), actual)
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("list[%d] = %d, want %d (full: %v)", index, actual[index], expected[index], actual)
		}
	}
}

func assertPanics(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	action()
}
