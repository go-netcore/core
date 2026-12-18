// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

// Object is an abstract class that implements the IComparer interface
// and inherits from it to obtain common object properties.
type Object[T any] struct{}

func (*Object[T]) Equals(target T) bool { return TypeOf[T]().CompareTo(GetType(target)) == 0 }

func (*Object[T]) CompareTo(target T) int { return TypeOf[T]().CompareTo(GetType(target)) }

func (*Object[T]) GetHashCode() uint32 { return TypeOf[T]().GetHashCode() }

func (*Object[T]) ToString() string { return TypeOf[T]().FullName() }

func (*Object[T]) GetType() Type { return TypeOf[T]() }
