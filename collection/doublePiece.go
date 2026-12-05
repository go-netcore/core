// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* DoublePiece
//*
//* Create by 18lii 2022-4-16
//*
//* Deterministic predicate search used by List and ReadonlyCollection.
//***************************************************************************

// DoublePiece returns the indexes and elements that satisfy predicate.
//
// The result is produced in ascending index order. The implementation is
// intentionally sequential: list queries are hot paths and must not create
// goroutines per call. Predicate panics propagate to the caller.
func DoublePiece[T IComparer[T]](t []T, predicate func(T) bool) (i []int, e []T) {
	if predicate == nil {
		panic("the predicate delegate cannot be nil")
	}
	for index, value := range t {
		if predicate(value) {
			i = append(i, index)
			e = append(e, value)
		}
	}
	return i, e
}
