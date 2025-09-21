// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package generic

//***************************************************************************
//* Thread safe dictionary
//*
//* Create by 18lii 2022-4-16
//*
//* 1. Usability encapsulation of sync.Map type
//* 2. I'm not sure how to compare keys, just follow the rules of sync.Map
//*    to use it.
//*
//***************************************************************************

import (
	"sync"
	"unsafe"
)

// ConcurrentDictionary is the definition of a thread safe dictionary.
//
// Follow the rules of sync.Map to use it.
type ConcurrentDictionary[TKey any, TValue any] sync.Map

func (t *ConcurrentDictionary[TKey, TValue]) Ctor() {}

// TryAdd try adding a key value pair, failed to add when the key is
// already included in the dictionary.
func (t *ConcurrentDictionary[TKey, TValue]) TryAdd(key TKey, value TValue) bool {
	_, ok := (*(*sync.Map)(unsafe.Pointer(t))).Load(key)
	if !ok {
		(*(*sync.Map)(unsafe.Pointer(t))).Store(key, value)
	}
	return ok
}

// TryGet try go getting the value corresponding to the specified key,
// return false when the key does not exist in the dictionary.
func (t *ConcurrentDictionary[TKey, TValue]) TryGet(key TKey) (TValue, bool) {
	var result TValue
	var obj any
	var success, ok bool
	obj, success = (*(*sync.Map)(unsafe.Pointer(t))).Load(key)
	if success {
		result, ok = obj.(TValue)
	}
	return result, success && ok
}

// TryRemove try go removing the value corresponding to the specified key,
// // return false when the key does not exist in the dictionary.
func (t *ConcurrentDictionary[TKey, TValue]) TryRemove(key TKey) (TValue, bool) {
	var result TValue
	var obj any
	var ok bool
	obj, ok = (*(*sync.Map)(unsafe.Pointer(t))).Load(key)
	if ok {
		result = obj.(TValue)
		(*(*sync.Map)(unsafe.Pointer(t))).Delete(key)
	}
	return result, ok
}

// GetOrAdd get or add key value pairs to dictionary, and return the corresponding
// value when the specified key exists in the dictionary; When the specified key
// does not exist in the dictionary, add a key value pair and return the value.
func (t *ConcurrentDictionary[TKey, TValue]) GetOrAdd(key TKey, value TValue) (TValue, bool) {
	v, _ := (*(*sync.Map)(unsafe.Pointer(t))).LoadOrStore(key, value)
	result, ok := v.(TValue)
	return result, ok
}

// ContainsKey test whether the specified key exist in the dictionary.
func (t *ConcurrentDictionary[TKey, TValue]) ContainsKey(key TKey) bool {
	_, ok := (*(*sync.Map)(unsafe.Pointer(t))).Load(key)
	return ok
}

// ForEach traverse the dictionary using the specified delegation.
func (t *ConcurrentDictionary[TKey, TValue]) ForEach(action func(TKey, TValue)) {
	(*(*sync.Map)(unsafe.Pointer(t))).Range(func(key, value any) bool {
		k := key.(TKey)
		v := value.(TValue)
		action(k, v)
		return true

	})
}
