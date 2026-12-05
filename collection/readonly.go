// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

type ReadonlyCollection[T any] interface {
	IEnumerable[T]
	IsReadonly() bool /* 只读属性，是否为只读列表 */
	Contains(value T, comparer IEqualityComparer[T]) bool
	CopyTo(array *[]T, index, count int)
}

type readonly[T IComparer[T]] []T

func (t *readonly[T]) Ctor() {}
func (t *readonly[T]) Ctor_(collection IEnumerable[T]) {
	*t = append(*t, collection.ToArray()...)
}

func (t *readonly[T]) IsReadonly() bool { return true }

func (t *readonly[T]) Count() int { return len(*t) }

func (t *readonly[T]) Contains(value T, comparer IEqualityComparer[T]) bool {
	return t.IndexOf(value, comparer) > -1
}

func (t *readonly[T]) GetEnumerator() IEnumerator[T] {
	return &enumerator[T]{_index: -1, _length: len(*t), _array: *t}
}

func (t *readonly[T]) IndexOf(value T, comparer IEqualityComparer[T]) int {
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

func (t *readonly[T]) ToArray() []T { return append([]T(nil), (*t)...) }

func (t *readonly[T]) ToList() *List[T] {
	l := &List[T]{}
	l.AddRange(t)
	return l
}

func (t *readonly[T]) CopyTo(array *[]T, index, count int) {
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

/*Len sort.Interface接口实现 */
func (t *readonly[T]) Len() int { return len(*t) }

/*Less sort.Interface接口实现 */
func (t *readonly[T]) Less(i, j int) bool { return (*t)[i].CompareTo((*t)[j]) < 0 }

/*Swap sort.Interface接口实现 */
func (t *readonly[T]) Swap(i, j int) { (*t)[i], (*t)[j] = (*t)[j], (*t)[i] }
