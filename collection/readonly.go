// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package collection

import "slices"

type ReadonlyCollection[T any] interface {
	IEnumerable[T]
	IsReadonly() bool /* 只读属性，是否为只读列表 */
	Contains(value T, comparer IEqualityComparer[T]) bool
	CopyTo(array *[]T, index, count int)
}

type readonly[T IComparer[T]] []T

func (t *readonly[T]) Ctor() {}
func (t *readonly[T]) Ctor_(collection IEnumerable[T]) {
	if count := collection.Count(); count > 0 {
		*t = slices.Grow(*t, count)
	}
	e := collection.GetEnumerator()
	for e.MoveNext() {
		*t = append(*t, e.Current())
	}
}

func (t *readonly[T]) IsReadonly() bool { return true }

func (t *readonly[T]) Count() int { return len(*t) }

func (t *readonly[T]) Contains(value T, comparer IEqualityComparer[T]) bool {
	return t.IndexOf(value, comparer) >= 0
}

func (t *readonly[T]) GetEnumerator() IEnumerator[T] {
	return &enumerator[T]{_index: -1, _length: len(*t), _array: *t}
}

func (t *readonly[T]) IndexOf(value T, comparer IEqualityComparer[T]) int {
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

func (t *readonly[T]) ToArray() []T { return append([]T{}, (*t)...) }

func (t *readonly[T]) ToList() *List[T] {
	result := &List[T]{}
	result.CtorArray(*t)
	return result
}

func (t *readonly[T]) CopyTo(array *[]T, index, count int) {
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
