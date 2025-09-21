// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import (
	"strconv"
	"sync"
	"time"
	_ "unsafe"
)

const (
	snowMax int64 = int64(-1) ^ (int64(-1) << 12)
	nodeMax int64 = int64(-1) ^ (int64(-1) << 5)
)

var sid *Snowflake

func init() {
	sid = &Snowflake{_locker: &sync.Mutex{}}
}

type Snowflake struct {
	_locker *sync.Mutex
	_sequ64 int64
	_last64 int64
	_work64 int64
	_mach64 int64
}

func (t Snowflake) new(workerId, machineId int64) Snowflake {
	t._locker.Lock()
	defer t._locker.Unlock()
	t._work64 = workerId
	t._mach64 = machineId
	now := time.Now().UnixNano() / 1e6
	if now < t._last64 {
		panic("time stamp backwards error")
	}
	if t._last64 == now {
		t._sequ64 = (t._sequ64 + 1) & guidMax
		if t._sequ64 == 0 {
			for now <= t._last64 {
				now = time.Now().UnixNano() / 1e6
			}
		}
	} else {
		t._sequ64 = 0
	}
	t._last64 = now
	return t
}

func (t Snowflake) ToUint64() uint64 {
	return uint64((t._last64 << 22) | (t._mach64 << 17) | (t._work64 << 12) | t._sequ64)
}

func (t Snowflake) ToString() string {
	return strconv.FormatUint(t.ToUint64(), 10)
}

//go:linkname newSnowFlake github.com/go-netcore/core/guid.NewSnowFlake
func newSnowFlake(workerId, machineId int64) Snowflake {
	if workerId > nodeMax {
		panic("workerId cannot great than 31!")
	}
	if machineId > nodeMax {
		panic("machineId cannot great than 31!")
	}
	return sid.new(workerId, machineId)
}
