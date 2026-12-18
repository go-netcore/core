// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* ICollection[T]
//*
//* Create by 18lii 2022-4-17
//*
//* A generic interface, defines the basic properties
//* and behaviors of a collection.
//***************************************************************************

// ICollection provides the regular operations of a collections.
type ICollection[T any] interface {
	IEnumerable[T]
	// IsReadonly represents whether the set is read-only or not
	IsReadonly() bool
	// Add an element to the end of the collection.
	Add(value T)
	// Clear the elements in the collection, keeping the references
	// to the collection unchanged.
	Clear()
	// Remove the first matching element from the collection.
	//
	// Allow the use of custom equality comparators.
	Remove(value T, comparer IEqualityComparer[T]) bool
	// Contains test whether the collection contains the specified element.
	//
	// Allow the use of custom equality comparators.
	Contains(value T, comparer IEqualityComparer[T]) bool
	// CopyTo allocates a new slice containing count elements beginning at the
	// source index and assigns it to array. It does not overwrite an existing
	// destination buffer.
	CopyTo(array *[]T, index, count int)
}
