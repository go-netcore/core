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
)

const guidMax uint64 = 1<<32 - 1

type guidGenerator struct {
	_locker sync.Mutex
	_seq    uint64
	_last   int64
	machine [4]byte
	process [2]byte
}

var defaultGUIDGenerator = newGUIDGenerator()

type GUID struct {
	_value [16]byte
}

func newGUIDGenerator() *guidGenerator {
	generator := &guidGenerator{}
	copy(generator.machine[:], machineId)
	pid := os.Getpid()
	generator.process[0] = byte(pid >> 8)
	generator.process[1] = byte(pid)
	return generator
}

// NewGuid returns a new immutable GUID snapshot.
func NewGuid() *GUID {
	return &GUID{_value: defaultGUIDGenerator.next()}
}

// NewGuidWithArray creates an immutable GUID from the supplied bytes.
func NewGuidWithArray(arr [16]byte) *GUID {
	return &GUID{_value: arr}
}

func (t *guidGenerator) next() [16]byte {
	t._locker.Lock()
	defer t._locker.Unlock()
	now := time.Now().UnixMilli()
	if now < t._last {
		now = t._last
	}
	if now == t._last {
		t._seq++
		if t._seq > guidMax {
			for now <= t._last {
				time.Sleep(time.Millisecond)
				now = time.Now().UnixMilli()
			}
			t._seq = 0
		}
	} else {
		t._seq = 0
	}
	t._last = now

	var value [16]byte
	var timestamp [8]byte
	binary.BigEndian.PutUint64(timestamp[:], uint64(now))
	copy(value[0:6], timestamp[2:])
	copy(value[6:10], t.machine[:])
	copy(value[10:12], t.process[:])
	binary.BigEndian.PutUint32(value[12:16], uint32(t._seq))
	return value
}

// ToString outputs the GUID as a 32-character hexadecimal string.
func (t *GUID) ToString() string {
	value := t.Bytes()
	return hex.EncodeToString(value[:])
}

// ToMicrosoftString outputs the GUID in Microsoft style.
func (t *GUID) ToMicrosoftString() string {
	value := t.ToString()
	return strings.Join([]string{value[:8], value[8:12], value[12:16], value[16:20], value[20:]}, "-")
}

// Bytes returns a copy of the GUID bytes.
func (t *GUID) Bytes() [16]byte {
	return t._value
}
