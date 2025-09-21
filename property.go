// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package core

//***************************************************************************
//* simulate attribute extension
//*
//* Create by 18lii 2022-4-14
//*
//* Description:
//* 1. Simulate structural fields as attributes
//* 2. Implement get and set access for attributes
//*
//***************************************************************************

// Property simulates automatic property. (read and write)
type Property[T any] interface {
	Get() T
	Set(T)
}

type prop__[T any] struct {
	value  T
	getter func() T
	setter func(T)
}

// PropertyFactory creates an automatic property instance by specified delegates.
func PropertyFactory[T any](getter func() T, setter func(T)) Property[T] {
	return &prop__[T]{getter: getter, setter: setter}
}

func (p *prop__[T]) Get() T {
	return p.getter()
}

func (p *prop__[T]) Set(value T) {
	p.setter(value)
}
