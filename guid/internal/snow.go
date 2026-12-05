// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import (
	"strconv"
	"sync"
	"time"
)

const (
	snowMax int64 = 1<<12 - 1
	nodeMax int64 = 1<<5 - 1
)

type snowflakeState struct {
	sequence int64
	last     int64
}

type snowflakeKey struct {
	worker  int64
	machine int64
}

var snowflakeLocker sync.Mutex
var snowflakeStates = make(map[snowflakeKey]*snowflakeState)

// Snowflake is an immutable generated ID snapshot.
type Snowflake struct {
	_value uint64
}

// NewSnowFlake creates a new immutable Snowflake ID. Worker and machine IDs
// must be in the inclusive range [0, 31].
func NewSnowFlake(workerId, machineId int64) *Snowflake {
	if workerId < 0 || workerId > nodeMax {
		panic("workerId must be between 0 and 31")
	}
	if machineId < 0 || machineId > nodeMax {
		panic("machineId must be between 0 and 31")
	}
	key := snowflakeKey{worker: workerId, machine: machineId}
	now := time.Now().UnixMilli()

	snowflakeLocker.Lock()
	state := snowflakeStates[key]
	if state == nil {
		state = &snowflakeState{}
		snowflakeStates[key] = state
	}
	if now < state.last {
		now = state.last
	}
	if now == state.last {
		state.sequence = (state.sequence + 1) & snowMax
		if state.sequence == 0 {
			for now <= state.last {
				time.Sleep(time.Millisecond)
				now = time.Now().UnixMilli()
			}
		}
	} else {
		state.sequence = 0
	}
	state.last = now
	value := uint64((now << 22) | (machineId << 17) | (workerId << 12) | state.sequence)
	snowflakeLocker.Unlock()

	return &Snowflake{_value: value}
}

// ToUint64 returns the Snowflake ID as an unsigned integer.
func (t *Snowflake) ToUint64() uint64 {
	return t._value
}

// ToString returns the Snowflake ID as a decimal string.
func (t *Snowflake) ToString() string {
	return strconv.FormatUint(t._value, 10)
}
