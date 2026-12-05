// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	// Remove elements from the specified index in the collection.
	//
	// Allow the use of custom equality comparators.
	Remove(value T, comparer IEqualityComparer[T]) bool
	// Contains test whether the collection contains the specified element.
	//
	// Allow the use of custom equality comparators.
	Contains(value T, comparer IEqualityComparer[T]) bool
	// CopyTo copy the collection to the target slice, consistent with the
	// built-in 'copy' function.
	CopyTo(array *[]T, index, count int)
}
