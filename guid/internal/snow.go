// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"strconv"
	"sync"
	"time"
)

const (
	snowMax           int64  = 1<<12 - 1
	nodeMax           int64  = 1<<5 - 1
	nodeCount                = 1 << 5
	snowWaitAttempts         = 5
	snowTimestampMask uint64 = 1<<42 - 1
)

type snowflakeState struct {
	_locker   sync.Mutex
	_sequence int64
	_last     int64
}

type snowflakeGenerator struct {
	_states [nodeCount][nodeCount]snowflakeState
	_now    func() int64
	_sleep  func(time.Duration)
}

var defaultSnowflakeGenerator = newSnowflakeGenerator()

func newSnowflakeGenerator() *snowflakeGenerator {
	return &snowflakeGenerator{
		_now: func() int64 { return time.Now().UnixMilli() },
		_sleep: func(duration time.Duration) {
			time.Sleep(duration)
		},
	}
}

// Snowflake is an immutable generated ID snapshot.
type Snowflake struct {
	_value uint64
}

// NewSnowFlake creates a new immutable Snowflake ID. Worker and machine IDs
// must be in the inclusive range [0, 31].
func NewSnowFlake(workerId, machineId int64) *Snowflake {
	return &Snowflake{_value: defaultSnowflakeGenerator.next(workerId, machineId)}
}

func (t *snowflakeGenerator) next(workerId, machineId int64) uint64 {
	if workerId < 0 || workerId > nodeMax {
		panic("workerId must be between 0 and 31")
	}
	if machineId < 0 || machineId > nodeMax {
		panic("machineId must be between 0 and 31")
	}
	state := &t._states[workerId][machineId]
	state._locker.Lock()
	defer state._locker.Unlock()

	now := t._now()
	if now > state._last {
		state._last = now
		state._sequence = 0
	} else if state._sequence < snowMax {
		state._sequence++
	} else if now == state._last {
		state._last = t.waitNextMillis(state._last)
		state._sequence = 0
	} else {
		state._last++
		state._sequence = 0
	}

	timestamp := uint64(state._last) & snowTimestampMask
	return (timestamp << 22) | (uint64(machineId) << 17) | (uint64(workerId) << 12) | uint64(state._sequence)
}

func (t *snowflakeGenerator) waitNextMillis(last int64) int64 {
	for attempt := 0; attempt < snowWaitAttempts; attempt++ {
		t._sleep(time.Millisecond)
		if now := t._now(); now > last {
			return now
		}
	}
	return last + 1
}

// ToUint64 returns the Snowflake ID as an unsigned integer.
func (t *Snowflake) ToUint64() uint64 {
	return t._value
}

// ToString returns the Snowflake ID as a decimal string.
func (t *Snowflake) ToString() string {
	return strconv.FormatUint(t._value, 10)
}
