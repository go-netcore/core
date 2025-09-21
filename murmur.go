// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package core

//***************************************************************************
//* Murmur_x86_32 hash algorithm
//*
//* Create by 18lii 2022-3-28
//*
//* Description:
//* 1. Hash algorithm created by Austin Appleby, public knowledge,
//*    to reduce the impact of reflection on performance;
//* 2. Calculated based on 32-bit word length;
//* 3. The Type interface and implementation have been modified,
//*    using this method to add a guide
//*
//***************************************************************************

import "unsafe"

const (
	// The optimal parameters obtained from simulated annealing are said to be good constants, not calculated by me ^_^!!
	c1_32 uint32 = 0xcc9e2d51
	c2_32 uint32 = 0x1b873593 /* ditto */
	l1_32 uint32 = 15
	r1_32 uint32 = 17
	l2_32 uint32 = 13
	r2_32 uint32 = 19
	m1_32 uint32 = 5
	n1_32 uint32 = 0xe6546b64
	t1_32 uint32 = 0x85ebca6b
	t2_32 uint32 = 0xc2b2ae35
)

// MurmurHash is murmur hash code creation method, classic hash algorithm.
// parameter 'data' is string byte array, return coded uint32.
func MurmurHash(data []byte) uint32 {
	var h1 uint32 = 37 /* Random number */

	nblocks := len(data) / 4 /* Divide every 4 bytes into 1 group, calculate the number of groups, divide by */
	var p uintptr
	if len(data) > 0 {
		p = uintptr(unsafe.Pointer(&data[0])) /* get pointer to byte array index 0 */
	}

	p1 := p + uintptr(4*nblocks) /* Pointer boundary, when divided equally by four bytes, align the pointer boundary here */
	for ; p < p1; p += 4 {       /* Loop within the boundary, with a pointer offset of 1 word each time */
		k1 := *(*uint32)(unsafe.Pointer(p)) /* Get 1 word of data, ignore the warnings here, do not have OCD! */
		k1 *= c1_32                         /* Changed value 1 */
		k1 = (k1 << l1_32) | (k1 >> r1_32)  /* Rotate */
		k1 *= c2_32                         /* Changed value 2*/

		h1 ^= k1                           /* XOR random number */
		h1 = (h1 << l2_32) | (h1 >> r2_32) /* Rotate */
		h1 = h1*m1_32 + n1_32              /* Assign the next set of random numbers */
	}

	tail := data[nblocks*4:] /* Not enough tail data for 1 word */

	var k1 uint32
	switch len(tail) & 3 { /* Starting selection by byte count */
	case 3:
		k1 ^= uint32(tail[2]) << 16 /* Rotate */
		fallthrough                 /* Force execution of the next case, which involves performing an operation on the next byte */
	case 2:
		k1 ^= uint32(tail[1]) << 8 /* Rotate */
		fallthrough
	case 1:
		k1 ^= uint32(tail[0]) /* Rotate */
		k1 *= c1_32
		k1 = (k1 << l1_32) | (k1 >> r1_32)
		k1 *= c2_32
		h1 ^= k1
	}

	h1 ^= uint32(len(data)) /* The following are operations to enhance input sensitivity, XOR-multiply-XOR-multiply-rotate */
	h1 ^= h1 >> 16
	h1 *= t1_32
	h1 ^= h1 >> 13
	h1 *= t2_32
	h1 ^= h1 >> 16
	return (h1 << 24) | (((h1 >> 8) << 16) & 0xFF0000) | (((h1 >> 16) << 8) & 0xFF00) | (h1 >> 24)
}
