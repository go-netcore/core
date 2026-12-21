// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

//***************************************************************************
//* Pseudo-Event
//*
//* Create by 18lii 2022-3-9
//*
//* Definition and Implementation of Pseudo-Event, has the following
//* characteristics:
//* 1. Allow adding multiple events on an instance.
//* 2. Chain execution event.
//*
//***************************************************************************

// EVENT_A0 is an event that takes no input parameters and returns no value.
type EVENT_A0 interface {
	Add(A0) EVENT_A0
	Invoke()
}
type event_a0 struct {
	tail    bool
	root    EVENT_A0
	current A0
	next    EVENT_A0
}

func (t *event_a0) Add(event A0) EVENT_A0 {
	t.next = &event_a0{root: t.root, current: event}
	return t.next
}
func (t *event_a0) Invoke() {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke()
	} else {
		t.current()
		if t.next != nil {
			t.next.Invoke()
		}
	}
}

// EVENT_A1 is an event that accepts 1 input parameter and returns no value.
type EVENT_A1[T1 any] interface {
	// Add new event to execution chain.
	Add(A1[T1]) EVENT_A1[T1]
	// Invoke all registered events.
	Invoke(T1)
}
type event_a1[T1 any] struct {
	tail    bool
	root    EVENT_A1[T1]
	current A1[T1]
	next    EVENT_A1[T1]
}

func (t *event_a1[T1]) Add(event A1[T1]) EVENT_A1[T1] {
	t.next = &event_a1[T1]{root: t.root, current: event}
	return t.next
}
func (t *event_a1[T1]) Invoke(t1 T1) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1)
	} else {
		t.current(t1)
		if t.next != nil {
			t.next.Invoke(t1)
		}
	}
}

// EVENT_A2 is an event that accepts 2 input parameter and returns no value.
type EVENT_A2[T1 any, T2 any] interface {
	// Add new event to execution chain.
	Add(A2[T1, T2]) EVENT_A2[T1, T2]
	// Invoke all registered events.
	Invoke(T1, T2)
}
type event_a2[T1 any, T2 any] struct {
	tail    bool
	root    EVENT_A2[T1, T2]
	current A2[T1, T2]
	next    EVENT_A2[T1, T2]
}

func (t *event_a2[T1, T2]) Add(event A2[T1, T2]) EVENT_A2[T1, T2] {
	t.next = &event_a2[T1, T2]{root: t.root, current: event}
	return t.next
}
func (t *event_a2[T1, T2]) Invoke(t1 T1, t2 T2) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2)
	} else {
		t.current(t1, t2)
		if t.next != nil {
			t.next.Invoke(t1, t2)
		}
	}
}

// EVENT_A3 is an event that accepts 3 input parameter and returns no value.
type EVENT_A3[T1 any, T2 any, T3 any] interface {
	// Add new event to execution chain.
	Add(A3[T1, T2, T3]) EVENT_A3[T1, T2, T3]
	// Invoke all registered events.
	Invoke(T1, T2, T3)
}
type event_a3[T1 any, T2 any, T3 any] struct {
	tail    bool
	root    EVENT_A3[T1, T2, T3]
	current A3[T1, T2, T3]
	next    EVENT_A3[T1, T2, T3]
}

func (t *event_a3[T1, T2, T3]) Add(event A3[T1, T2, T3]) EVENT_A3[T1, T2, T3] {
	t.next = &event_a3[T1, T2, T3]{root: t.root, current: event}
	return t.next
}
func (t *event_a3[T1, T2, T3]) Invoke(t1 T1, t2 T2, t3 T3) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3)
	} else {
		t.current(t1, t2, t3)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3)
		}
	}
}

// EVENT_A4 is an event that accepts 4 input parameter and returns no value.
type EVENT_A4[T1 any, T2 any, T3 any, T4 any] interface {
	// Add new event to execution chain.
	Add(A4[T1, T2, T3, T4]) EVENT_A4[T1, T2, T3, T4]
	// Invoke all registered events.
	Invoke(T1, T2, T3, T4)
}
type event_a4[T1 any, T2 any, T3 any, T4 any] struct {
	tail    bool
	root    EVENT_A4[T1, T2, T3, T4]
	current A4[T1, T2, T3, T4]
	next    EVENT_A4[T1, T2, T3, T4]
}

func (t *event_a4[T1, T2, T3, T4]) Add(event A4[T1, T2, T3, T4]) EVENT_A4[T1, T2, T3, T4] {
	t.next = &event_a4[T1, T2, T3, T4]{root: t.root, current: event}
	return t.next
}
func (t *event_a4[T1, T2, T3, T4]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3, t4)
	} else {
		t.current(t1, t2, t3, t4)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3, t4)
		}
	}
}

// EVENT_A5 is an event that accepts 5 input parameter and returns no value.
type EVENT_A5[T1 any, T2 any, T3 any, T4 any, T5 any] interface {
	// Add new event to execution chain.
	Add(A5[T1, T2, T3, T4, T5]) EVENT_A5[T1, T2, T3, T4, T5]
	// Invoke all registered events.
	Invoke(T1, T2, T3, T4, T5)
}
type event_a5[T1 any, T2 any, T3 any, T4 any, T5 any] struct {
	tail    bool
	root    EVENT_A5[T1, T2, T3, T4, T5]
	current A5[T1, T2, T3, T4, T5]
	next    EVENT_A5[T1, T2, T3, T4, T5]
}

func (t *event_a5[T1, T2, T3, T4, T5]) Add(event A5[T1, T2, T3, T4, T5]) EVENT_A5[T1, T2, T3, T4, T5] {
	t.next = &event_a5[T1, T2, T3, T4, T5]{root: t.root, current: event}
	return t.next
}
func (t *event_a5[T1, T2, T3, T4, T5]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3, t4, t5)
	} else {
		t.current(t1, t2, t3, t4, t5)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3, t4, t5)
		}
	}
}

// EVENT_A6 is an event that accepts 6 input parameter and returns no value.
type EVENT_A6[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any] interface {
	// Add new event to execution chain.
	Add(A6[T1, T2, T3, T4, T5, T6]) EVENT_A6[T1, T2, T3, T4, T5, T6]
	// Invoke all registered events.
	Invoke(T1, T2, T3, T4, T5, T6)
}
type event_a6[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any] struct {
	tail    bool
	root    EVENT_A6[T1, T2, T3, T4, T5, T6]
	current A6[T1, T2, T3, T4, T5, T6]
	next    EVENT_A6[T1, T2, T3, T4, T5, T6]
}

func (t *event_a6[T1, T2, T3, T4, T5, T6]) Add(event A6[T1, T2, T3, T4, T5, T6]) EVENT_A6[T1, T2, T3, T4, T5, T6] {
	t.next = &event_a6[T1, T2, T3, T4, T5, T6]{root: t.root, current: event}
	return t.next
}
func (t *event_a6[T1, T2, T3, T4, T5, T6]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3, t4, t5, t6)
	} else {
		t.current(t1, t2, t3, t4, t5, t6)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3, t4, t5, t6)
		}
	}
}

// EVENT_A7 is an event that accepts 7 input parameter and returns no value.
type EVENT_A7[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any, T7 any] interface {
	// Add new event to execution chain.
	Add(A7[T1, T2, T3, T4, T5, T6, T7]) EVENT_A7[T1, T2, T3, T4, T5, T6, T7]
	// Invoke all registered events.
	Invoke(T1, T2, T3, T4, T5, T6, T7)
}
type event_a7[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any, T7 any] struct {
	tail    bool
	root    EVENT_A7[T1, T2, T3, T4, T5, T6, T7]
	current A7[T1, T2, T3, T4, T5, T6, T7]
	next    EVENT_A7[T1, T2, T3, T4, T5, T6, T7]
}

func (t *event_a7[T1, T2, T3, T4, T5, T6, T7]) Add(event A7[T1, T2, T3, T4, T5, T6, T7]) EVENT_A7[T1, T2, T3, T4, T5, T6, T7] {
	t.next = &event_a7[T1, T2, T3, T4, T5, T6, T7]{root: t.root, current: event}
	return t.next
}
func (t *event_a7[T1, T2, T3, T4, T5, T6, T7]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, t7 T7) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3, t4, t5, t6, t7)
	} else {
		t.current(t1, t2, t3, t4, t5, t6, t7)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3, t4, t5, t6, t7)
		}
	}
}

// EVENT_A8 is an event that accepts 8 input parameter and returns no value.
type EVENT_A8[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any, T7 any, T8 any] interface {
	// Add new event to execution chain.
	Add(A8[T1, T2, T3, T4, T5, T6, T7, T8]) EVENT_A8[T1, T2, T3, T4, T5, T6, T7, T8]
	// Invoke all registered events.
	Invoke(T1, T2, T3, T4, T5, T6, T7, T8)
}
type event_a8[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any, T7 any, T8 any] struct {
	tail    bool
	root    EVENT_A8[T1, T2, T3, T4, T5, T6, T7, T8]
	current A8[T1, T2, T3, T4, T5, T6, T7, T8]
	next    EVENT_A8[T1, T2, T3, T4, T5, T6, T7, T8]
}

func (t *event_a8[T1, T2, T3, T4, T5, T6, T7, T8]) Add(event A8[T1, T2, T3, T4, T5, T6, T7, T8]) EVENT_A8[T1, T2, T3, T4, T5, T6, T7, T8] {
	t.next = &event_a8[T1, T2, T3, T4, T5, T6, T7, T8]{root: t.root, current: event}
	return t.next
}
func (t *event_a8[T1, T2, T3, T4, T5, T6, T7, T8]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, t7 T7, t8 T8) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3, t4, t5, t6, t7, t8)
	} else {
		t.current(t1, t2, t3, t4, t5, t6, t7, t8)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3, t4, t5, t6, t7, t8)
		}
	}
}

// EVENT_A9 is an event that accepts 9 input parameter and returns no value.
type EVENT_A9[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any, T7 any, T8 any, T9 any] interface {
	// Add new event to execution chain.
	Add(A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) EVENT_A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]
	// Invoke all registered events.
	Invoke(T1, T2, T3, T4, T5, T6, T7, T8, T9)
}
type event_a9[T1 any, T2 any, T3 any, T4 any, T5 any, T6 any, T7 any, T8 any, T9 any] struct {
	tail    bool
	root    EVENT_A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]
	current A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]
	next    EVENT_A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]
}

func (t *event_a9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Add(event A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) EVENT_A9[T1, T2, T3, T4, T5, T6, T7, T8, T9] {
	t.next = &event_a9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{root: t.root, current: event}
	return t.next
}
func (t *event_a9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, t7 T7, t8 T8, t9 T9) {
	if t.next == nil && !t.tail {
		t.tail = true
		t.root.Invoke(t1, t2, t3, t4, t5, t6, t7, t8, t9)
	} else {
		t.current(t1, t2, t3, t4, t5, t6, t7, t8, t9)
		if t.next != nil {
			t.next.Invoke(t1, t2, t3, t4, t5, t6, t7, t8, t9)
		}
	}
}
