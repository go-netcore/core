// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package generic

// Create by 18lii 2022-4-20

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

// KeyValuePair provides the key-value pair struct where the key implements
// the IComparer interface.
type KeyValuePair[TKey collection.IComparer[TKey], TValue any] struct {
	_key   TKey
	_value TValue
}

func (t *KeyValuePair[TKey, TValue]) Ctor() {}

func (t *KeyValuePair[TKey, TValue]) Ctor_(key TKey, val TValue) {
	t._key = key
	t._value = val
}

func (t KeyValuePair[TKey, TValue]) Key() TKey {
	return t._key
}

func (t KeyValuePair[TKey, TValue]) Value() TValue {
	return t._value
}

func (t KeyValuePair[TKey, TValue]) CompareTo(target KeyValuePair[TKey, TValue]) int {
	return t._key.CompareTo(target._key)
}
func (t KeyValuePair[TKey, TValue]) GetHashCode() uint32 { return core.GetType(t).GetHashCode() }
func (t KeyValuePair[TKey, TValue]) ToString() string    { return core.GetType(t).ToString() }
