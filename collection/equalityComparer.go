// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* IEqualityComparer[T]
//*
//* Create by 18lii 2022-4-16
//*
//* Generic interface, third-person equality comparator.
//***************************************************************************

// IEqualityComparer provides a third-person equal comparison method.
type IEqualityComparer[T any] interface {
	// Equals for comparing whether objects are equal.
	Equals(source T, target T) bool
	// GetHashCode get the hash code of object.
	GetHashCode(obj T) uint32
}
