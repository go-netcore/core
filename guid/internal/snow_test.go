// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"testing"
	"time"
)

func decodeSnowflake(value uint64) (timestamp uint64, machine int64, worker int64, sequence int64) {
	timestamp = value >> 22
	machine = int64((value >> 17) & uint64(nodeMax))
	worker = int64((value >> 12) & uint64(nodeMax))
	sequence = int64(value & uint64(snowMax))
	return
}

func newTestSnowflakeGenerator(current *int64, sleep func(time.Duration)) *snowflakeGenerator {
	return &snowflakeGenerator{
		_now: func() int64 { return *current },
		_sleep: func(duration time.Duration) {
			if sleep != nil {
				sleep(duration)
			}
		},
	}
}

func TestSnowflakeGeneratorLayoutAndSequence(t *testing.T) {
	current := int64(1_700_000_000_000)
	generator := newTestSnowflakeGenerator(&current, nil)

	first := generator.next(5, 7)
	second := generator.next(5, 7)
	timestamp, machine, worker, sequence := decodeSnowflake(first)

	if timestamp != uint64(current) || machine != 7 || worker != 5 || sequence != 0 {
		t.Fatalf("first parts = (%d, %d, %d, %d)", timestamp, machine, worker, sequence)
	}
	if got := decodeSequence(second); got != 1 {
		t.Fatalf("second sequence = %d, want 1", got)
	}
}

func TestSnowflakeGeneratorRolloverWaitsForNextMillis(t *testing.T) {
	current := int64(1000)
	sleeps := 0
	generator := newTestSnowflakeGenerator(&current, func(time.Duration) {
		sleeps++
		current++
	})

	for index := int64(0); index < snowMax+1; index++ {
		generator.next(1, 1)
	}
	if sleeps != 0 {
		t.Fatalf("sleeps before sequence exhaustion = %d, want 0", sleeps)
	}

	next := generator.next(1, 1)
	if sleeps != 1 {
		t.Fatalf("sleeps after sequence exhaustion = %d, want 1", sleeps)
	}
	timestamp, _, _, sequence := decodeSnowflake(next)
	if timestamp != 1001 || sequence != 0 {
		t.Fatalf("rollover parts = (%d, %d), want (1001, 0)", timestamp, sequence)
	}
}

func TestSnowflakeGeneratorClockRollbackAdvancesLogicalTime(t *testing.T) {
	current := int64(5000)
	sleeps := 0
	generator := newTestSnowflakeGenerator(&current, func(time.Duration) {
		sleeps++
	})

	first := generator.next(1, 1)
	current = 1000
	second := generator.next(1, 1)
	if sleeps != 0 {
		t.Fatal("clock rollback must not wait for wall time")
	}
	firstTimestamp, firstMachine, firstWorker, firstSequence := decodeSnowflake(first)
	secondTimestamp, secondMachine, secondWorker, secondSequence := decodeSnowflake(second)
	if firstTimestamp != 5000 || firstMachine != 1 || firstWorker != 1 || firstSequence != 0 {
		t.Fatalf("first parts = (%d, %d, %d, %d)", firstTimestamp, firstMachine, firstWorker, firstSequence)
	}
	if secondTimestamp != 5000 || secondMachine != 1 || secondWorker != 1 || secondSequence != 1 {
		t.Fatalf("second parts = (%d, %d, %d, %d)", secondTimestamp, secondMachine, secondWorker, secondSequence)
	}

	for index := int64(0); index < snowMax-1; index++ {
		generator.next(1, 1)
	}
	wrapped := generator.next(1, 1)
	if sleeps != 0 {
		t.Fatalf("clock rollback wrapped with %d sleeps", sleeps)
	}
	timestamp, _, _, sequence := decodeSnowflake(wrapped)
	if timestamp != 5001 || sequence != 0 {
		t.Fatalf("wrapped parts = (%d, %d), want (5001, 0)", timestamp, sequence)
	}
}

func TestSnowflakeGeneratorFrozenClockFallsBackToLogicalTime(t *testing.T) {
	current := int64(1000)
	sleeps := 0
	generator := newTestSnowflakeGenerator(&current, func(time.Duration) {
		sleeps++
	})

	for index := int64(0); index < snowMax+1; index++ {
		generator.next(1, 1)
	}
	next := generator.next(1, 1)
	if sleeps != snowWaitAttempts {
		t.Fatalf("sleeps = %d, want %d", sleeps, snowWaitAttempts)
	}
	timestamp, _, _, sequence := decodeSnowflake(next)
	if timestamp != 1001 || sequence != 0 {
		t.Fatalf("frozen clock parts = (%d, %d), want (1001, 0)", timestamp, sequence)
	}
}

func TestSnowflakeGeneratorNodeStatesAreIndependent(t *testing.T) {
	current := int64(1000)
	generator := newTestSnowflakeGenerator(&current, nil)

	first := generator.next(1, 2)
	second := generator.next(3, 4)
	firstTimestamp, firstMachine, firstWorker, firstSequence := decodeSnowflake(first)
	secondTimestamp, secondMachine, secondWorker, secondSequence := decodeSnowflake(second)
	if firstTimestamp != 1000 || firstMachine != 2 || firstWorker != 1 || firstSequence != 0 {
		t.Fatalf("first parts = (%d, %d, %d, %d)", firstTimestamp, firstMachine, firstWorker, firstSequence)
	}
	if secondTimestamp != 1000 || secondMachine != 4 || secondWorker != 3 || secondSequence != 0 {
		t.Fatalf("second parts = (%d, %d, %d, %d)", secondTimestamp, secondMachine, secondWorker, secondSequence)
	}
}

func decodeSequence(value uint64) int64 {
	return int64(value & uint64(snowMax))
}
