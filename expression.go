// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

//***************************************************************************
//* Special delegation encapsulation
//*
//* Create by 18lii 2022-3-9
//*
//***************************************************************************

import "unsafe"

// A0 is the delegation with no input parameter and no return value,
// and it's also the implementation of the EVENT_A0 interface.
type A0 func()

func (t A0) CompareTo(f A0) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A0) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A0) ToString() string    { return TypeOf[A0]().FullName() }
func (t A0) Add(event A0) EVENT_A0 {
	if t == nil {
		*(*A0)(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a0{false, nil, t, &event_a0{current: event}}
		(root.next.(*event_a0)).root = root
		return root.next
	}
}
func (t A0) Invoke() {
	if t != nil {
		t()
	}
}

// A1 is the delegation with 1 input parameter and no return value,
// and it's also the implementation of the EVENT_A1 interface.
type A1[T any] func(T)

func (t A1[T]) CompareTo(f A1[T]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A1[T]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A1[T]) ToString() string    { return TypeOf[A1[T]]().FullName() }
func (t A1[T]) Add(event A1[T]) EVENT_A1[T] {
	if t == nil {
		*(*A1[T])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a1[T]{false, nil, t, &event_a1[T]{current: event}}
		(root.next.(*event_a1[T])).root = root
		return root.next
	}
}
func (t A1[T]) Invoke(t1 T) {
	if t != nil {
		t(t1)
	}
}

// A2 is the delegation with 2 input parameters and no return value,
// and it's also the implementation of the EVENT_A2 interface.
type A2[T1, T2 any] func(T1, T2)

func (t A2[T1, T2]) CompareTo(f A2[T1, T2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A2[T1, T2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A2[T1, T2]) ToString() string    { return TypeOf[A2[T1, T2]]().FullName() }
func (t A2[T1, T2]) Add(event A2[T1, T2]) EVENT_A2[T1, T2] {
	if t == nil {
		*(*A2[T1, T2])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a2[T1, T2]{false, nil, t, &event_a2[T1, T2]{current: event}}
		(root.next.(*event_a2[T1, T2])).root = root
		return root.next
	}
}
func (t A2[T1, T2]) Invoke(t1 T1, t2 T2) {
	if t != nil {
		t(t1, t2)
	}
}

// A3 is the delegation with 3 input parameters and no return value,
// and it's also the implementation of the EVENT_A3 interface.
type A3[T1, T2, T3 any] func(T1, T2, T3)

func (t A3[T1, T2, T3]) CompareTo(f A3[T1, T2, T3]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A3[T1, T2, T3]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A3[T1, T2, T3]) ToString() string    { return TypeOf[A3[T1, T2, T3]]().FullName() }
func (t A3[T1, T2, T3]) Add(event A3[T1, T2, T3]) EVENT_A3[T1, T2, T3] {
	if t == nil {
		*(*A3[T1, T2, T3])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a3[T1, T2, T3]{false, nil, t, &event_a3[T1, T2, T3]{current: event}}
		(root.next.(*event_a3[T1, T2, T3])).root = root
		return root.next
	}
}
func (t A3[T1, T2, T3]) Invoke(t1 T1, t2 T2, t3 T3) {
	if t != nil {
		t(t1, t2, t3)
	}
}

// A4 is the delegation with 4 input parameters and no return value,
// and it's also the implementation of the EVENT_A4 interface.
type A4[T1, T2, T3, T4 any] func(T1, T2, T3, T4)

func (t A4[T1, T2, T3, T4]) CompareTo(f A4[T1, T2, T3, T4]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A4[T1, T2, T3, T4]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A4[T1, T2, T3, T4]) ToString() string    { return TypeOf[A4[T1, T2, T3, T4]]().FullName() }
func (t A4[T1, T2, T3, T4]) Add(event A4[T1, T2, T3, T4]) EVENT_A4[T1, T2, T3, T4] {
	if t == nil {
		*(*A4[T1, T2, T3, T4])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a4[T1, T2, T3, T4]{false, nil, t, &event_a4[T1, T2, T3, T4]{current: event}}
		(root.next.(*event_a4[T1, T2, T3, T4])).root = root
		return root.next
	}
}
func (t A4[T1, T2, T3, T4]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4) {
	if t != nil {
		t(t1, t2, t3, t4)
	}
}

// A5 is the delegation with 5 input parameters and no return value,
// and it's also the implementation of the EVENT_A5 interface.
type A5[T1, T2, T3, T4, T5 any] func(T1, T2, T3, T4, T5)

func (t A5[T1, T2, T3, T4, T5]) CompareTo(f A5[T1, T2, T3, T4, T5]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A5[T1, T2, T3, T4, T5]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A5[T1, T2, T3, T4, T5]) ToString() string    { return TypeOf[A5[T1, T2, T3, T4, T5]]().FullName() }
func (t A5[T1, T2, T3, T4, T5]) Add(event A5[T1, T2, T3, T4, T5]) EVENT_A5[T1, T2, T3, T4, T5] {
	if t == nil {
		*(*A5[T1, T2, T3, T4, T5])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a5[T1, T2, T3, T4, T5]{false, nil, t, &event_a5[T1, T2, T3, T4, T5]{current: event}}
		(root.next.(*event_a5[T1, T2, T3, T4, T5])).root = root
		return root.next
	}
}

func (t A5[T1, T2, T3, T4, T5]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5) {
	if t != nil {
		t(t1, t2, t3, t4, t5)
	}
}

// A6 is the delegation with 6 input parameters and no return value,
// and it's also the implementation of the EVENT_A6 interface.
type A6[T1, T2, T3, T4, T5, T6 any] func(T1, T2, T3, T4, T5, T6)

func (t A6[T1, T2, T3, T4, T5, T6]) CompareTo(f A6[T1, T2, T3, T4, T5, T6]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A6[T1, T2, T3, T4, T5, T6]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A6[T1, T2, T3, T4, T5, T6]) ToString() string {
	return TypeOf[A6[T1, T2, T3, T4, T5, T6]]().FullName()
}
func (t A6[T1, T2, T3, T4, T5, T6]) Add(event A6[T1, T2, T3, T4, T5, T6]) EVENT_A6[T1, T2, T3, T4, T5, T6] {
	if t == nil {
		*(*A6[T1, T2, T3, T4, T5, T6])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a6[T1, T2, T3, T4, T5, T6]{false, nil, t, &event_a6[T1, T2, T3, T4, T5, T6]{current: event}}
		(root.next.(*event_a6[T1, T2, T3, T4, T5, T6])).root = root
		return root.next
	}
}
func (t A6[T1, T2, T3, T4, T5, T6]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6) {
	if t != nil {
		t(t1, t2, t3, t4, t5, t6)
	}
}

// A7 is the delegation with 7 input parameters and no return value,
// and it's also the implementation of the EVENT_A7 interface.
type A7[T1, T2, T3, T4, T5, T6, T7 any] func(T1, T2, T3, T4, T5, T6, T7)

func (t A7[T1, T2, T3, T4, T5, T6, T7]) CompareTo(f A7[T1, T2, T3, T4, T5, T6, T7]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A7[T1, T2, T3, T4, T5, T6, T7]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A7[T1, T2, T3, T4, T5, T6, T7]) ToString() string {
	return TypeOf[A7[T1, T2, T3, T4, T5, T6, T7]]().FullName()
}
func (t A7[T1, T2, T3, T4, T5, T6, T7]) Add(event A7[T1, T2, T3, T4, T5, T6, T7]) EVENT_A7[T1, T2, T3, T4, T5, T6, T7] {
	if t == nil {
		*(*A7[T1, T2, T3, T4, T5, T6, T7])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a7[T1, T2, T3, T4, T5, T6, T7]{false, nil, t, &event_a7[T1, T2, T3, T4, T5, T6, T7]{current: event}}
		(root.next.(*event_a7[T1, T2, T3, T4, T5, T6, T7])).root = root
		return root.next
	}
}
func (t A7[T1, T2, T3, T4, T5, T6, T7]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, t7 T7) {
	if t != nil {
		t(t1, t2, t3, t4, t5, t6, t7)
	}
}

// A8 is the delegation with 8 input parameters and no return value,
// and it's also the implementation of the EVENT_A8 interface.
type A8[T1, T2, T3, T4, T5, T6, T7, T8 any] func(T1, T2, T3, T4, T5, T6, T7, T8)

func (t A8[T1, T2, T3, T4, T5, T6, T7, T8]) CompareTo(f A8[T1, T2, T3, T4, T5, T6, T7, T8]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A8[T1, T2, T3, T4, T5, T6, T7, T8]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t A8[T1, T2, T3, T4, T5, T6, T7, T8]) ToString() string {
	return TypeOf[A8[T1, T2, T3, T4, T5, T6, T7, T8]]().FullName()
}
func (t A8[T1, T2, T3, T4, T5, T6, T7, T8]) Add(event A8[T1, T2, T3, T4, T5, T6, T7, T8]) EVENT_A8[T1, T2, T3, T4, T5, T6, T7, T8] {
	if t == nil {
		*(*A8[T1, T2, T3, T4, T5, T6, T7, T8])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a8[T1, T2, T3, T4, T5, T6, T7, T8]{false, nil, t, &event_a8[T1, T2, T3, T4, T5, T6, T7, T8]{current: event}}
		(root.next.(*event_a8[T1, T2, T3, T4, T5, T6, T7, T8])).root = root
		return root.next
	}
}
func (t A8[T1, T2, T3, T4, T5, T6, T7, T8]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, t7 T7, t8 T8) {
	if t != nil {
		t(t1, t2, t3, t4, t5, t6, t7, t8)
	}
}

// A9 is the delegation with 9 input parameters and no return value,
// and it's also the implementation of the EVENT_A9 interface.
type A9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any] func(T1, T2, T3, T4, T5, T6, T7, T8, T9)

func (t A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) CompareTo(f A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) ToString() string {
	return TypeOf[A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]]().FullName()
}
func (t A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Add(event A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) EVENT_A9[T1, T2, T3, T4, T5, T6, T7, T8, T9] {
	if t == nil {
		*(*A9[T1, T2, T3, T4, T5, T6, T7, T8, T9])(unsafe.Pointer(&t)) = event
		return t
	} else {
		root := &event_a9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{false, nil, t, &event_a9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{current: event}}
		(root.next.(*event_a9[T1, T2, T3, T4, T5, T6, T7, T8, T9])).root = root
		return root.next
	}
}
func (t A9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Invoke(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, t7 T7, t8 T8, t9 T9) {
	if t != nil {
		t(t1, t2, t3, t4, t5, t6, t7, t8, t9)
	}
}

// F01 is the delegation with no input parameter and 1 return value.
type F01[TOut any] func() TOut

func (t F01[TOut]) CompareTo(f F01[TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F01[TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F01[TOut]) ToString() string    { return TypeOf[F01[TOut]]().FullName() }

// F11 is the delegation with 1 input parameter and 1 return value.
type F11[T1, TOut any] func(T1) TOut

func (t F11[T1, TOut]) CompareTo(f F11[T1, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F11[T1, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F11[T1, TOut]) ToString() string    { return TypeOf[F11[T1, TOut]]().FullName() }

// F21 is the delegation with 2 input parameters and 1 return value.
type F21[T1, T2, TOut any] func(T1, T2) TOut

func (t F21[T1, T2, TOut]) CompareTo(f F21[T1, T2, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F21[T1, T2, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F21[T1, T2, TOut]) ToString() string    { return TypeOf[F21[T1, T2, TOut]]().FullName() }

// F31 is the delegation with 3 input parameters and 1 return value.
type F31[T1, T2, T3, TOut any] func(T1, T2, T3) TOut

func (t F31[T1, T2, T3, TOut]) CompareTo(f F31[T1, T2, T3, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F31[T1, T2, T3, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F31[T1, T2, T3, TOut]) ToString() string    { return TypeOf[F31[T1, T2, T3, TOut]]().FullName() }

// F41 is the delegation with 4 input parameters and 1 return value.
type F41[T1, T2, T3, T4, TOut any] func(T1, T2, T3, T4) TOut

func (t F41[T1, T2, T3, T4, TOut]) CompareTo(f F41[T1, T2, T3, T4, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F41[T1, T2, T3, T4, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F41[T1, T2, T3, T4, TOut]) ToString() string {
	return TypeOf[F41[T1, T2, T3, T4, TOut]]().FullName()
}

// F51 is the delegation with 5 input parameters and 1 return value.
type F51[T1, T2, T3, T4, T5, TOut any] func(T1, T2, T3, T4, T5) TOut

func (t F51[T1, T2, T3, T4, T5, TOut]) CompareTo(f F51[T1, T2, T3, T4, T5, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F51[T1, T2, T3, T4, T5, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F51[T1, T2, T3, T4, T5, TOut]) ToString() string {
	return TypeOf[F51[T1, T2, T3, T4, T5, TOut]]().FullName()
}

// F61 is the delegation with 6 input parameters and 1 return value.
type F61[T1, T2, T3, T4, T5, T6, TOut any] func(T1, T2, T3, T4, T5, T6) TOut

func (t F61[T1, T2, T3, T4, T5, T6, TOut]) CompareTo(f F61[T1, T2, T3, T4, T5, T6, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F61[T1, T2, T3, T4, T5, T6, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F61[T1, T2, T3, T4, T5, T6, TOut]) ToString() string {
	return TypeOf[F61[T1, T2, T3, T4, T5, T6, TOut]]().FullName()
}

// F71 is the delegation with 7 input parameters and 1 return value.
type F71[T1, T2, T3, T4, T5, T6, T7, TOut any] func(T1, T2, T3, T4, T5, T6, T7) TOut

func (t F71[T1, T2, T3, T4, T5, T6, T7, TOut]) CompareTo(f F71[T1, T2, T3, T4, T5, T6, T7, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F71[T1, T2, T3, T4, T5, T6, T7, TOut]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F71[T1, T2, T3, T4, T5, T6, T7, TOut]) ToString() string {
	return TypeOf[F71[T1, T2, T3, T4, T5, T6, T7, TOut]]().FullName()
}

// F81 is the delegation with 8 input parameters and 1 return value.
type F81[T1, T2, T3, T4, T5, T6, T7, T8, TOut any] func(T1, T2, T3, T4, T5, T6, T7, T8) TOut

func (t F81[T1, T2, T3, T4, T5, T6, T7, T8, TOut]) CompareTo(f F81[T1, T2, T3, T4, T5, T6, T7, T8, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F81[T1, T2, T3, T4, T5, T6, T7, T8, TOut]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t F81[T1, T2, T3, T4, T5, T6, T7, T8, TOut]) ToString() string {
	return TypeOf[F81[T1, T2, T3, T4, T5, T6, T7, T8, TOut]]().FullName()
}

// F91 is the delegation with 9 input parameters and 1 return value.
type F91[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut any] func(T1, T2, T3, T4, T5, T6, T7, T8, T9) TOut

func (t F91[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut]) CompareTo(f F91[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F91[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t F91[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut]) ToString() string {
	return TypeOf[F91[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut]]().FullName()
}

// F02 is the delegation with no input parameter and 2 return values.
type F02[TOut1, TOut2 any] func() (TOut1, TOut2)

func (t F02[TOut1, TOut2]) CompareTo(f F02[TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F02[TOut1, TOut2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F02[TOut1, TOut2]) ToString() string    { return TypeOf[F02[TOut1, TOut2]]().FullName() }

// F12 is the delegation with 1 input parameter and 2 return values.
type F12[T1, TOut1, TOut2 any] func(T1) (TOut1, TOut2)

func (t F12[T1, TOut1, TOut2]) CompareTo(f F12[T1, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F12[T1, TOut1, TOut2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F12[T1, TOut1, TOut2]) ToString() string    { return TypeOf[F12[T1, TOut1, TOut2]]().FullName() }

// F22 is the delegation with 2 input parameters and 2 return values.
type F22[T1, T2, TOut1, TOut2 any] func(T1, T2) (TOut1, TOut2)

func (t F22[T1, T2, TOut1, TOut2]) CompareTo(f F22[T1, T2, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F22[T1, T2, TOut1, TOut2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F22[T1, T2, TOut1, TOut2]) ToString() string {
	return TypeOf[F22[T1, T2, TOut1, TOut2]]().FullName()
}

// F32 is the delegation with 3 input parameters and 2 return values.
type F32[T1, T2, T3, TOut1, TOut2 any] func(T1, T2, T3) (TOut1, TOut2)

func (t F32[T1, T2, T3, TOut1, TOut2]) CompareTo(f F32[T1, T2, T3, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F32[T1, T2, T3, TOut1, TOut2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F32[T1, T2, T3, TOut1, TOut2]) ToString() string {
	return TypeOf[F32[T1, T2, T3, TOut1, TOut2]]().FullName()
}

// F42 is the delegation with 4 input parameters and 2 return values.
type F42[T1, T2, T3, T4, TOut1, TOut2 any] func(T1, T2, T3, T4) (TOut1, TOut2)

func (t F42[T1, T2, T3, T4, TOut1, TOut2]) CompareTo(f F42[T1, T2, T3, T4, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F42[T1, T2, T3, T4, TOut1, TOut2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F42[T1, T2, T3, T4, TOut1, TOut2]) ToString() string {
	return TypeOf[F42[T1, T2, T3, T4, TOut1, TOut2]]().FullName()
}

// F52 is the delegation with 5 input parameters and 2 return values.
type F52[T1, T2, T3, T4, T5, TOut1, TOut2 any] func(T1, T2, T3, T4, T5) (TOut1, TOut2)

func (t F52[T1, T2, T3, T4, T5, TOut1, TOut2]) CompareTo(f F52[T1, T2, T3, T4, T5, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F52[T1, T2, T3, T4, T5, TOut1, TOut2]) GetHashCode() uint32 { return GetType(&t).GetHashCode() }
func (t F52[T1, T2, T3, T4, T5, TOut1, TOut2]) ToString() string {
	return TypeOf[F52[T1, T2, T3, T4, T5, TOut1, TOut2]]().FullName()
}

// F62 is the delegation with 6 input parameters and 2 return values.
type F62[T1, T2, T3, T4, T5, T6, TOut1, TOut2 any] func(T1, T2, T3, T4, T5, T6) (TOut1, TOut2)

func (t F62[T1, T2, T3, T4, T5, T6, TOut1, TOut2]) CompareTo(f F62[T1, T2, T3, T4, T5, T6, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F62[T1, T2, T3, T4, T5, T6, TOut1, TOut2]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t F62[T1, T2, T3, T4, T5, T6, TOut1, TOut2]) ToString() string {
	return TypeOf[F62[T1, T2, T3, T4, T5, T6, TOut1, TOut2]]().FullName()
}

// F72 is the delegation with 7 input parameters and 2 return values.
type F72[T1, T2, T3, T4, T5, T6, T7, TOut1, TOut2 any] func(T1, T2, T3, T4, T5, T6, T7) (TOut1, TOut2)

func (t F72[T1, T2, T3, T4, T5, T6, T7, TOut1, TOut2]) CompareTo(f F72[T1, T2, T3, T4, T5, T6, T7, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F72[T1, T2, T3, T4, T5, T6, T7, TOut1, TOut2]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t F72[T1, T2, T3, T4, T5, T6, T7, TOut1, TOut2]) ToString() string {
	return TypeOf[F72[T1, T2, T3, T4, T5, T6, T7, TOut1, TOut2]]().FullName()
}

// F82 is the delegation with 8 input parameters and 2 return values.
type F82[T1, T2, T3, T4, T5, T6, T7, T8, TOut1, TOut2 any] func(T1, T2, T3, T4, T5, T6, T7, T8) (TOut1, TOut2)

func (t F82[T1, T2, T3, T4, T5, T6, T7, T8, TOut1, TOut2]) CompareTo(f F82[T1, T2, T3, T4, T5, T6, T7, T8, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F82[T1, T2, T3, T4, T5, T6, T7, T8, TOut1, TOut2]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t F82[T1, T2, T3, T4, T5, T6, T7, T8, TOut1, TOut2]) ToString() string {
	return TypeOf[F82[T1, T2, T3, T4, T5, T6, T7, T8, TOut1, TOut2]]().FullName()
}

// F92 is the delegation with 9 input parameters and 2 return values.
type F92[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut1, TOut2 any] func(T1, T2, T3, T4, T5, T6, T7, T8, T9) (TOut1, TOut2)

func (t F92[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut1, TOut2]) CompareTo(f F92[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut1, TOut2]) int {
	if unsafe.Pointer(&t) == unsafe.Pointer(&f) {
		return 0
	} else {
		return 1
	}
}
func (t F92[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut1, TOut2]) GetHashCode() uint32 {
	return GetType(&t).GetHashCode()
}
func (t F92[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut1, TOut2]) ToString() string {
	return TypeOf[F92[T1, T2, T3, T4, T5, T6, T7, T8, T9, TOut1, TOut2]]().FullName()
}

type Predicate[T any] func(T) bool

type Comparison[T any] func(T, T) bool

type Converter[TIn any, TOut any] func(TIn) TOut
