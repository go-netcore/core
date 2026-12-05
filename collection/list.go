// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* List
//*
//* Create by 18lii 2022-4-17
//*
//* Definition and implementation of interface IList
//*
//***************************************************************************

import (
	"sort"
)

// IList is an abstract encapsulation of collection operation;
// Implemented by default as List.
type IList[T IComparer[T]] interface {
	ICollection[T]
	// IndexOf get the index of the specified element in the collection;
	//
	// Performance may be lower than the system's native methods, use with caution!
	IndexOf(value T, comparer IEqualityComparer[T]) int
	// Insert elements into the specified position of the collection, and the indexes
	// of all elements after parameter 'index' will change accordingly.
	Insert(index int, value T)
	// RemoveAt remove the elements with the specified index from the collection, and
	// the indexes of all elements after the parameter index will change accordingly.
	RemoveAt(index int) bool
	// ForEach is built in traversal method; for convenience^_^
	ForEach(action func(i int, item T))
}

// List is slice operation class encapsulated by slice, which implements indexing,
// querying, adding, removing, iterating, and other complex operations.
//
// Performance is not as good as slice, use with caution.
// TODO: Need optimization to solve problem Struct has methods on both value and pointer receivers
type List[T IComparer[T]] []T

// Ctor is default constructor.
func (t *List[T]) Ctor() {}

// Capacity returns capacity of list.
func (t *List[T]) Capacity() int { return cap(*t) }

// CtorRange initialize List using specified IEnumerable instance.
func (t *List[T]) CtorRange(collection IEnumerable[T]) {
	*t = append(*t, collection.ToArray()...)
}

// CtorSlice initialize List using specified slice instance.
func (t *List[T]) CtorSlice(items ...T) {
	*t = append(*t, items...)
}

// CtorArray initialize List using specified slice instance.
func (t *List[T]) CtorArray(items []T) {
	*t = append(*t, items...)
}

// IsReadonly determine whether the current collection is read-only.
func (t *List[T]) IsReadonly() bool { return false }

// Add specified element to the end of the list.
func (t *List[T]) Add(value T) { *t = append(*t, value) }

// AddRange add the collection of elements to the List
func (t *List[T]) AddRange(collection IEnumerable[T]) {
	r := make([]T, 0)
	e := collection.GetEnumerator()
	for e.MoveNext() {
		r = append(r, e.Current())
	}
	*t = append(*t, r...)
}

// Insert the specified element into the specified position of the List.
func (t *List[T]) Insert(index int, item T) {
	if index < 0 || index > len(*t) {
		panic("index out of range")
	}
	p := append([]T{}, (*t)[:index]...)
	n := append([]T{}, (*t)[index:]...)
	p = append(p, item)
	*t = append(p, n...)
}

// Remove the specified element and return the successfully removed element;
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Remove(item T, comparer IEqualityComparer[T]) bool {
	index := t.IndexOf(item, comparer)
	return t.RemoveAt(index)
}

// RemoveAt remove the elements with the specified index from the collection, and
// the indexes of all elements after the parameter index will change accordingly.
func (t *List[T]) RemoveAt(index int) bool {
	if index >= len(*t) || index < 0 {
		return false
	}
	p := append([]T{}, (*t)[:index]...)
	n := append([]T{}, (*t)[index+1:]...)
	*t = append(p, n...)
	return true
}

// Clear the elements in the collection, keeping the references
// to the collection unchanged.
func (t *List[T]) Clear() { *t = List[T]{} }

// ForEach is built in traversal method; for convenience^_^
func (t *List[T]) ForEach(action func(index int, element T)) {
	for i, v := range *t {
		action(i, v)
	}
}

// IndexOf get the index of the specified element in the collection;
// 'comparer' can be nil.
//
// Performance may be lower than the system's native methods, use with caution!
func (t *List[T]) IndexOf(value T, comparer IEqualityComparer[T]) int {
	i, _ := DoublePiece(*t, func(a T) bool {
		if comparer != nil {
			return comparer.Equals(a, value)
		} else {
			return a.CompareTo(value) == 0
		}
	})

	if len(i) > 0 {
		return i[0]
	} else {
		return -1
	}
}

// Sort the elements in the List according to the specified comparison delegation.
func (t *List[T]) Sort(comparer func(T, T) bool) {
	sort.SliceStable(t, func(i, j int) bool { return comparer((*t)[i], (*t)[j]) })
}

// Count the number of elements in the current collection.
func (t *List[T]) Count() int { return len(*t) }

// CountBy count the number of elements by the specified predicate.
func (t *List[T]) CountBy(predicate func(T) bool) int {
	i, _ := DoublePiece(*t, func(a T) bool { return predicate(a) })
	return len(i)
}

// All test whether all elements meet the specified predicate. The
// condition parameter cannot be nil, otherwise an exception will
// be thrown.
//
// Performance may be lower than the system's native methods, use with caution!
func (t *List[T]) All(predicate func(T) bool) bool {
	if predicate == nil {
		panic("the predicate delegate cannot be nil")
	}
	return t.CountBy(predicate) == len(*t)
}

// Any test whether any elements meet the specified predicate. The
// condition parameter cannot be nil, otherwise an exception will
// be thrown.
//
// Performance may be lower than the system's native methods, use with caution!
func (t *List[T]) Any(predicate func(T) bool) bool {
	if predicate == nil {
		return len(*t) > 0
	}
	_, i := DoublePiece(*t, func(a T) bool { return predicate(a) })
	return len(i) > 0
}

// Contains test whether the collection contains the specified element.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Contains(value T, comparer IEqualityComparer[T]) bool {
	return t.Any(func(a T) bool {
		if comparer != nil {
			return comparer.Equals(a, value)
		} else {
			return a.CompareTo(value) == 0
		}
	})
}

// ElementAt get the element of the specified index.
func (t *List[T]) ElementAt(index int) T {
	count := t.Count()
	if count > 0 && index > -1 && index < count {
		return (*t)[index]
	}
	panic("Index value out of bounds")
}

// Empty return the new instance of List, the number of elements is 0.
func (t *List[T]) Empty() *List[T] { return &List[T]{} }

// Distinct remove duplicate elements from the collection.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Distinct(comparer IEqualityComparer[T]) *List[T] {
	result := &List[T]{}
	for _, v := range *t {
		if !result.Any(func(a T) bool {
			if comparer == nil {
				return v.CompareTo(a) == 0
			} else {
				return comparer.Equals(v, a)
			}
		}) {
			result.Add(v)
		}
	}
	return result
}

// Except get the difference set between the instance and the target set.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Except(target IEnumerable[T], comparer IEqualityComparer[T]) *List[T] {
	r := &List[T]{}
	t.collect(target, func(inside List[T], enumerator IEnumerator[T]) {
		for enumerator.MoveNext() {
			if !inside.Any(func(a T) bool {
				if comparer != nil {
					return comparer.Equals(enumerator.Current(), a)
				} else {
					return enumerator.Current().CompareTo(a) == 0
				}
			}) {
				r.Add(enumerator.Current())
			}
		}
	})
	return r
}

// Intersect get the intersection between the instance and the target set.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Intersect(target IEnumerable[T], comparer IEqualityComparer[T]) *List[T] {
	r := &List[T]{}
	t.collect(target, func(inside List[T], enumerator IEnumerator[T]) {
		for enumerator.MoveNext() {
			if inside.Any(func(a T) bool {
				if comparer != nil {
					return comparer.Equals(enumerator.Current(), a)
				} else {
					return enumerator.Current().CompareTo(a) == 0
				}
			}) {
				r.Add(enumerator.Current())
			}
		}
	})
	return r
}

// Union get the union between the instance and the target set.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Union(target IEnumerable[T]) *List[T] {
	result := &List[T]{}
	result.AddRange(t)
	result.AddRange(target)
	return result
}

// First get the first element of the specified predicate. When the
// 'predicate' is nil, return element of index 0. If there are no
// elements that meet the condition or the collection is empty, throw
// an exception.
func (t *List[T]) First(predicate func(T) bool) T {
	if len(*t) == 0 {
		panic("not found element in this collection")
	}
	if predicate == nil {
		return (*t)[0]
	}
	e := t.GetEnumerator()
	for e.MoveNext() {
		if predicate(e.Current()) {
			return e.Current()
		}
	}
	panic("not found element in this collection")
}

// FirstOrDefault get the first element of the specified predicate.
// When the 'predicate' is nil, return element of index 0. If there
// are no elements that meet the condition or the collection is empty,
// return the default value of T.
func (t *List[T]) FirstOrDefault(predicate func(T) bool) T {
	if len(*t) == 0 {
		var zero T
		return zero
	}
	if predicate == nil {
		return (*t)[0]
	}
	e := t.GetEnumerator()
	for e.MoveNext() {
		if predicate(e.Current()) {
			return e.Current()
		}
	}
	var r T
	return r
}

// Last get the last element of the specified predicate. When the
// 'predicate' is nil, return element of index . If there are no
// elements that meet the condition or the collection is empty, throw
// an exception.
func (t *List[T]) Last(predicate func(T) bool) T {
	if len(*t) == 0 {
		panic("not found element in this collection")
	}
	if predicate == nil {
		return (*t)[len(*t)-1]
	}
	for i := len(*t) - 1; i >= 0; i-- {
		if predicate((*t)[i]) {
			return (*t)[i]
		}
	}
	panic("not found element in this collection")
}

// LastOrDefault get the last element of the specified predicate.
// When the 'predicate' is nil, return element of index 0. If there
// are no elements that meet the condition or the collection is empty,
// return the default value of T.
func (t *List[T]) LastOrDefault(predicate func(T) bool) T {
	if len(*t) == 0 {
		var zero T
		return zero
	}
	if predicate == nil {
		return (*t)[len(*t)-1]
	}
	for i := len(*t) - 1; i >= 0; i-- {
		r := (*t)[i]
		if predicate(r) {
			return r
		}
	}
	var r T
	return r
}

// Range get elements within a specified range and return a new collection,
// following the same principle as regular slicing operations; If the index
// is out of bounds, throw an exception.
func (t *List[T]) Range(start int, count int) List[T] {
	if start < 0 || count < 0 || start > len(*t) || start+count > len(*t) {
		panic("Index value out of bounds")
	}
	result := make(List[T], count)
	copy(result, (*t)[start:start+count])
	return result
}

// Skip the specified number of elements, returns all subsequent elements,
// start from index 0. When the parameter is greater than the number of
// elements in the collection, it is 0, meaning no elements are skip.
func (t *List[T]) Skip(count int) *List[T] {
	if count < 0 {
		count = 0
	}
	if count >= len(*t) {
		return &List[T]{}
	}
	r := append(List[T]{}, (*t)[count:]...)
	return &r
}

// Take the specified number of elements in the collection, starting
// from index 0. When the parameter is greater than the number of
// elements in the collection, it is number of elements in the collection.
func (t *List[T]) Take(count int) *List[T] {
	if count < 0 {
		count = 0
	}
	if count > len(*t) {
		count = len(*t)
	}
	r := append(List[T]{}, (*t)[:count]...)
	return &r
}

// Reverse the order of the collection.
func (t *List[T]) Reverse() *List[T] {
	for i := 0; i < len(*t)/2; i++ {
		f := (*t)[i]
		(*t)[i] = (*t)[(len(*t)-1)-i]
		(*t)[(len(*t)-1)-i] = f
	}
	return t
}

// Where get the elements by the specified predicate
func (t *List[T]) Where(predicate func(T) bool) *List[T] {
	_, v := DoublePiece(*t, predicate)
	r := &List[T]{}
	r.CtorSlice(v...)
	return r
}

func (t *List[T]) AsEnumerable() IEnumerable[T] { return t }
func (t *List[T]) GetEnumerator() IEnumerator[T] {
	return &enumerator[T]{_index: -1, _length: len(*t), _array: *t}
}
func (t *List[T]) AsReadOnly() ReadonlyCollection[T] {
	r := append(readonly[T]{}, *t...)
	return &r
}

func (t *List[T]) CopyTo(array *[]T, index, count int) {
	if array == nil {
		panic("target array cannot be nil")
	}
	if index < 0 || count < 0 || index > len(*t) || index+count > len(*t) {
		panic("Index value out of bounds")
	}
	result := make([]T, count)
	copy(result, (*t)[index:index+count])
	*array = result
}

func (t *List[T]) ToArray() []T { return append([]T{}, (*t)...) }

func (t *List[T]) Len() int { return len(*t) }

func (t *List[T]) Less(i, j int) bool { return (*t)[i].CompareTo((*t)[j]) < 0 }

func (t *List[T]) Swap(i, j int) { (*t)[i], (*t)[j] = (*t)[j], (*t)[i] }

func (t *List[T]) collect(target IEnumerable[T], predicate func(List[T], IEnumerator[T])) {
	p := List[T]{}
	p.AddRange(target)
	var e IEnumerator[T]
	var inside List[T]
	if t.Count()-target.Count() > 0 { //判断哪个集合长度大
		inside = p            /* 如果t集合长度大于target集合，那么target集合为内侧集合 */
		e = t.GetEnumerator() /* 如果t集合长度大于target集合，那么t集合为外侧迭代集合 */
	} else {
		inside = *t
		e = target.GetEnumerator()
	}
	predicate(inside, e)
}
