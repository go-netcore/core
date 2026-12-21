// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

// Object is a generic base type that provides common object operations for
// the type parameter T. Embed Object[T] in a concrete type to inherit methods
// similar to .NET System.Object.
//
// Object methods operate on the type metadata of T and do not inspect the
// receiver's fields or values. Its pointer method set satisfies the
// collection.IComparer[T] contract, but CompareTo, GetHashCode, and ToString
// expose type-level semantics rather than value-level behavior.
type Object[T any] struct{}

// Equals reports whether the runtime type of target matches T.
//
// It compares type metadata through TypeOf[T], not field values. Passing a nil
// interface value as target panics.
func (*Object[T]) Equals(target T) bool { return TypeOf[T]().CompareTo(GetType(target)) == 0 }

// CompareTo compares the type metadata of T with the runtime type of target
// through Type.CompareTo and returns a negative value, zero, or a positive
// value.
//
// It orders types, not values. Passing a nil interface value as target panics.
func (*Object[T]) CompareTo(target T) int { return TypeOf[T]().CompareTo(GetType(target)) }

// GetHashCode returns the hash code of type T. The result depends only on T and
// is shared by every instance; it is not a hash of the receiver's field values.
func (*Object[T]) GetHashCode() uint32 { return TypeOf[T]().GetHashCode() }

// ToString returns the full name of type T. It does not format the receiver's
// field values.
func (*Object[T]) ToString() string { return TypeOf[T]().FullName() }

// GetType returns the type metadata of T. The result is determined by the
// generic type parameter rather than the receiver's dynamic type.
func (*Object[T]) GetType() Type { return TypeOf[T]() }

// IDisposable defines the contract for types that own resources requiring
// deterministic cleanup, such as goroutines, timers, subscriptions, files, or
// connections.
//
// Implementations should release their resources in Dispose, should normally
// be idempotent, and should not be used after disposal. Go's garbage collector
// does not guarantee timely finalization, so callers, hosts, or
// dependency-injection containers must invoke Dispose explicitly.
type IDisposable interface {
	// Dispose releases resources held by the implementation.
	Dispose()
}
