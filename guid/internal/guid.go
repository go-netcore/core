// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import (
	"encoding/binary"
	"encoding/hex"
	"os"
	"strings"
	"sync"
	"time"
	_ "unsafe"
)

const (
	guidMax int64 = int64(-1) ^ (int64(-1) << 32)
	t1_32   int64 = 0x85ebca6b
	t2_32   int64 = 0xc2b2ae35
)

var guid GUID = GUID{}

type GUID struct {
	_locker    sync.Mutex
	_seq64     int64
	_last64    int64
	_timestamp [8]byte
	_machineId [4]byte
	_processId [2]byte
	_sequences [4]byte
}

func (t GUID) new4byte(bytes [16]byte) GUID {
	t._timestamp[0] = bytes[0]
	t._timestamp[1] = bytes[1]
	t._timestamp[2] = bytes[2]
	t._timestamp[3] = bytes[3]
	t._timestamp[4] = bytes[4]
	t._timestamp[5] = bytes[5]
	t._machineId[0] = bytes[6]
	t._machineId[1] = bytes[7]
	t._machineId[2] = bytes[8]
	t._machineId[3] = bytes[9]
	t._processId[0] = bytes[10]
	t._processId[1] = bytes[11]
	t._sequences[0] = bytes[12]
	t._sequences[1] = bytes[13]
	t._sequences[2] = bytes[14]
	t._sequences[3] = bytes[15]
	return t
}

func (t GUID) new() GUID {
	t._locker.Lock()
	defer t._locker.Unlock()
	now := time.Now().UnixNano() / 1e6
	if now < t._last64 {
		panic("time stamp backwards error")
	}
	if t._last64 == now {
		t._seq64 = (t._seq64 + 1) & guidMax
		if t._seq64 == 0 {
			for now <= t._last64 {
				now = time.Now().UnixNano() / 1e6
			}
		}
	} else {
		t._seq64 = 0
	}
	t._last64 = now
	// var tid [8]byte
	binary.BigEndian.PutUint64(t._timestamp[:], uint64(now<<22))
	p := os.Getpid()
	// var pid [2]byte
	t._processId[0] = byte(p >> 8)
	t._processId[1] = byte(p)

	// var mid [4]byte
	t._machineId[0] = machineId[0]
	t._machineId[1] = machineId[1]
	t._machineId[2] = machineId[2]
	t._machineId[3] = machineId[3]

	// var sid [4]byte
	h1 := t._last64
	h1 ^= t._seq64
	h1 ^= h1 >> 16
	h1 *= t1_32
	h1 ^= h1 >> 13
	h1 *= t2_32
	h1 ^= h1 >> 16
	r := (h1 << 24) | (((h1 >> 8) << 16) & 0xFF0000) | (((h1 >> 16) << 8) & 0xFF00) | (h1 >> 24)
	t._sequences[0] = byte(r >> 24)
	t._sequences[1] = byte(r >> 16)
	t._sequences[2] = byte(r >> 8)
	t._sequences[3] = byte(r)
	return t
}

// ToString output string of GUID by normal.
func (t GUID) ToString() string {
	b := t.Bytes()
	return hex.EncodeToString(b[:])
}

// ToMicrosoftString output string of GUID by microsoft style.
func (t GUID) ToMicrosoftString() string {
	r := t.ToString()
	return strings.Join([]string{r[:8], r[8:12], r[12:16], r[16:20], r[20:]}, "-")
}

// Bytes returns byte array of GUID.
func (t GUID) Bytes() [16]byte {
	var b [16]byte
	b[0] = t._timestamp[0]
	b[1] = t._timestamp[1]
	b[2] = t._timestamp[2]
	b[3] = t._timestamp[3]
	b[4] = t._timestamp[4]
	b[5] = t._timestamp[5]
	b[6] = t._machineId[0]
	b[7] = t._machineId[1]
	b[8] = t._machineId[2]
	b[9] = t._machineId[3]
	b[10] = t._processId[0]
	b[11] = t._processId[1]
	b[12] = t._sequences[0]
	b[13] = t._sequences[1]
	b[14] = t._sequences[2]
	b[15] = t._sequences[3]
	return b
}

//go:linkname n github.com/go-netcore/core/guid.NewGuid
func n() GUID {
	return guid.new()
}

//go:linkname nwa github.com/go-netcore/core/guid.NewGuidWithArray
func nwa(arr [16]byte) GUID {
	return guid.new4byte(arr)
}
