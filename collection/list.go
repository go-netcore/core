// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	"slices"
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
type List[T IComparer[T]] []T

type listSorter[T IComparer[T]] struct {
	_list *List[T]
	_less func(T, T) bool
}

func (t listSorter[T]) Len() int           { return len(*t._list) }
func (t listSorter[T]) Less(i, j int) bool { return t._less((*t._list)[i], (*t._list)[j]) }
func (t listSorter[T]) Swap(i, j int)      { (*t._list)[i], (*t._list)[j] = (*t._list)[j], (*t._list)[i] }

// Ctor is default constructor.
func (t *List[T]) Ctor() {}

// Capacity returns capacity of list.
func (t *List[T]) Capacity() int { return cap(*t) }

// CtorRange initialize List using specified IEnumerable instance.
func (t *List[T]) CtorRange(collection IEnumerable[T]) {
	t.AddRange(collection)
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
	if count := collection.Count(); count > 0 {
		*t = slices.Grow(*t, count)
	}
	e := collection.GetEnumerator()
	for e.MoveNext() {
		*t = append(*t, e.Current())
	}
}

// Insert the specified element into the specified position of the List.
func (t *List[T]) Insert(index int, item T) {
	if index < 0 || index > len(*t) {
		panic("index out of range")
	}
	var zero T
	*t = append(*t, zero)
	copy((*t)[index+1:], (*t)[index:])
	(*t)[index] = item
}

// Remove the first matching element and report whether an element was removed.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Remove(item T, comparer IEqualityComparer[T]) bool {
	index := t.IndexOf(item, comparer)
	return t.RemoveAt(index)
}

// RemoveAt remove the elements with the specified index from the collection, and
// the indexes of all elements after the parameter index will change accordingly.
func (t *List[T]) RemoveAt(index int) bool {
	length := len(*t)
	if index >= length || index < 0 {
		return false
	}
	copy((*t)[index:], (*t)[index+1:length])
	var zero T
	(*t)[length-1] = zero
	*t = (*t)[:length-1]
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
	for index, item := range *t {
		if comparer != nil {
			if comparer.Equals(item, value) {
				return index
			}
		} else if item.CompareTo(value) == 0 {
			return index
		}
	}
	return -1
}

// Sort the elements in the List in place using a stable sort. If comparer is
// nil, elements are compared using CompareTo.
func (t *List[T]) Sort(comparer func(T, T) bool) {
	if comparer == nil {
		sort.Stable(t)
		return
	}
	sort.Stable(listSorter[T]{_list: t, _less: comparer})
}

// Count the number of elements in the current collection.
func (t *List[T]) Count() int { return len(*t) }

// CountBy count the number of elements by the specified predicate.
func (t *List[T]) CountBy(predicate func(T) bool) int {
	if predicate == nil {
		panic("the predicate delegate cannot be nil")
	}
	count := 0
	for _, item := range *t {
		if predicate(item) {
			count++
		}
	}
	return count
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
	for _, item := range *t {
		if !predicate(item) {
			return false
		}
	}
	return true
}

// Any test whether any elements meet the specified predicate. The
// condition parameter cannot be nil, otherwise an exception will
// be thrown.
//
// Performance may be lower than the system's native methods, use with caution!
func (t *List[T]) Any(predicate func(T) bool) bool {
	if predicate == nil {
		panic("the predicate delegate cannot be nil")
	}
	for _, item := range *t {
		if predicate(item) {
			return true
		}
	}
	return false
}

// Contains test whether the collection contains the specified element.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Contains(value T, comparer IEqualityComparer[T]) bool {
	for _, item := range *t {
		if comparer != nil {
			if comparer.Equals(item, value) {
				return true
			}
		} else if item.CompareTo(value) == 0 {
			return true
		}
	}
	return false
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
	if len(*t) == 0 {
		return result
	}
	seen := newListHashSet[T](len(*t))
	for _, value := range *t {
		if seen.add(value, comparer) {
			result.Add(value)
		}
	}
	return result
}

// Except get the difference set between the instance and the target set.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Except(target IEnumerable[T], comparer IEqualityComparer[T]) *List[T] {
	result := &List[T]{}
	if len(*t) == 0 {
		return result
	}
	targetSet := newListHashSetFrom(target, comparer)
	emitted := newListHashSet[T](len(*t))
	for _, value := range *t {
		if !targetSet.contains(value, comparer) && emitted.add(value, comparer) {
			result.Add(value)
		}
	}
	return result
}

// Intersect get the intersection between the instance and the target set.
//
// Allow the use of custom equality comparators, 'comparer' can be nil.
func (t *List[T]) Intersect(target IEnumerable[T], comparer IEqualityComparer[T]) *List[T] {
	result := &List[T]{}
	if len(*t) == 0 {
		return result
	}
	targetSet := newListHashSetFrom(target, comparer)
	emitted := newListHashSet[T](len(*t))
	for _, value := range *t {
		if targetSet.contains(value, comparer) && emitted.add(value, comparer) {
			result.Add(value)
		}
	}
	return result
}

// Union returns a new List containing the distinct elements of the instance
// followed by the distinct elements of target which are not already present.
// Element equality uses CompareTo and GetHashCode.
func (t *List[T]) Union(target IEnumerable[T]) *List[T] {
	return t.UnionWithComparer(target, nil)
}

// UnionWithComparer returns a new List containing the distinct elements of
// the instance followed by the distinct elements of target which are not
// already present. The comparer may be nil.
func (t *List[T]) UnionWithComparer(target IEnumerable[T], comparer IEqualityComparer[T]) *List[T] {
	result := &List[T]{}
	seen := newListHashSet[T](len(*t) + target.Count())
	for _, value := range *t {
		if seen.add(value, comparer) {
			result.Add(value)
		}
	}
	e := target.GetEnumerator()
	for e.MoveNext() {
		value := e.Current()
		if seen.add(value, comparer) {
			result.Add(value)
		}
	}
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
	for _, item := range *t {
		if predicate(item) {
			return item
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
	for _, item := range *t {
		if predicate(item) {
			return item
		}
	}
	var r T
	return r
}

// Last get the last element of the specified predicate. When the
// 'predicate' is nil, return element of the last index. If there are no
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
// When the 'predicate' is nil, return element of the last index. If there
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
func (t *List[T]) Range(start int, count int) *List[T] {
	if start < 0 || count < 0 || start > len(*t) || count > len(*t)-start {
		panic("Index value out of bounds")
	}
	result := make(List[T], count)
	copy(result, (*t)[start:start+count])
	return &result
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
	if predicate == nil {
		panic("the predicate delegate cannot be nil")
	}
	result := &List[T]{}
	for _, item := range *t {
		if predicate(item) {
			result.Add(item)
		}
	}
	return result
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
	if index < 0 || count < 0 || index > len(*t) || count > len(*t)-index {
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

type listHashSet[T IComparer[T]] struct {
	first map[uint32]T
	more  map[uint32][]T
}

func newListHashSet[T IComparer[T]](capacity int) listHashSet[T] {
	if capacity < 0 {
		capacity = 0
	}
	var result listHashSet[T]
	if capacity > 0 {
		result.first = make(map[uint32]T, capacity)
	}
	return result
}

func newListHashSetFrom[T IComparer[T]](collection IEnumerable[T], comparer IEqualityComparer[T]) listHashSet[T] {
	result := newListHashSet[T](collection.Count())
	e := collection.GetEnumerator()
	for e.MoveNext() {
		result.add(e.Current(), comparer)
	}
	return result
}

func (t *listHashSet[T]) add(value T, comparer IEqualityComparer[T]) bool {
	if t.first == nil {
		t.first = make(map[uint32]T)
	}
	hash := listValueHash(value, comparer)
	first, ok := t.first[hash]
	if !ok {
		t.first[hash] = value
		return true
	}
	if listValueEqual(value, first, comparer) {
		return false
	}
	bucket := t.more[hash]
	for _, existing := range bucket {
		if listValueEqual(value, existing, comparer) {
			return false
		}
	}
	if t.more == nil {
		t.more = make(map[uint32][]T)
	}
	t.more[hash] = append(bucket, value)
	return true
}

func (t *listHashSet[T]) contains(value T, comparer IEqualityComparer[T]) bool {
	if t.first == nil {
		return false
	}
	hash := listValueHash(value, comparer)
	first, ok := t.first[hash]
	if !ok {
		return false
	}
	if listValueEqual(value, first, comparer) {
		return true
	}
	for _, existing := range t.more[hash] {
		if listValueEqual(value, existing, comparer) {
			return true
		}
	}
	return false
}

func listValueHash[T IComparer[T]](value T, comparer IEqualityComparer[T]) uint32 {
	if comparer != nil {
		return comparer.GetHashCode(value)
	}
	return value.GetHashCode()
}

func listValueEqual[T IComparer[T]](left, right T, comparer IEqualityComparer[T]) bool {
	if comparer != nil {
		return comparer.Equals(left, right)
	}
	return left.CompareTo(right) == 0
}
