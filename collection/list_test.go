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
	for i := 1; i <= 100; i++ {
		c2.Add(&Example{_id: i, _name: strconv.Itoa(i)})
	}
	r := c1.Union(&c2)
	if r == nil || r.Count() != 200 || (*r)[100]._id != 1 {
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
	if r == nil || r.Count() != 50 || (*r)[1]._id != 102 {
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
	if r == nil || r.Count() != 51 || (*r)[1]._id != 51 {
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
		if len(rangeResult) != 3 || rangeResult[0]._id != 2 || rangeResult[2]._id != 4 {
			t.Fatalf("Range returned %#v", rangeResult)
		}
		rangeResult[0] = &Example{_id: 99}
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
