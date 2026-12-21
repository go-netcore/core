// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* IComparer[T]
//*
//* Create by 18lii 2022-4-16
//*
//* A generic interface defines the basic properties and behaviors
//* of comparable types.
//***************************************************************************

// IComparer provides methods to compare objects.
type IComparer[T any] interface {
	// CompareTo is an object comparison method that returns an int value:
	//
	// 1: Greater than
	//
	// 0: Equal
	//
	// -1: Less than
	CompareTo(target T) int
	// GetHashCode get a hash code of the object.
	GetHashCode() uint32
	// ToString get a string of the object.
	ToString() string
}
