// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"errors"
	"testing"
)

func guidTimestamp(value [16]byte) uint64 {
	return uint64(value[0])<<40 |
		uint64(value[1])<<32 |
		uint64(value[2])<<24 |
		uint64(value[3])<<16 |
		uint64(value[4])<<8 |
		uint64(value[5])
}

func TestGUIDGeneratorCreatesUUIDv7(t *testing.T) {
	const timestamp int64 = 0x01923f7e8a1b
	random := [10]byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99}
	generator := &guidGenerator{
		_now: func() int64 { return timestamp },
		_random: func(buffer []byte) error {
			copy(buffer, random[:])
			return nil
		},
	}

	value := generator.next()
	want := [16]byte{
		0x01, 0x92, 0x3f, 0x7e, 0x8a, 0x1b,
		0x70, 0x11,
		0x80 | 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99,
	}
	if value != want {
		t.Fatalf("guid = %x, want %x", value, want)
	}
	if got := guidTimestamp(value); got != uint64(timestamp) {
		t.Fatalf("timestamp = %x, want %x", got, timestamp)
	}
	if got := value[6] >> 4; got != 7 {
		t.Fatalf("version = %d, want 7", got)
	}
	if got := value[8] & 0xc0; got != 0x80 {
		t.Fatalf("variant bits = %02x, want 80", got)
	}
}

func TestGUIDGeneratorPanicsWhenRandomSourceFails(t *testing.T) {
	generator := &guidGenerator{
		_now:    func() int64 { return 1000 },
		_random: func([]byte) error { return errors.New("random source failed") },
	}
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("expected panic when random source fails")
		}
	}()
	_ = generator.next()
}

func TestDotNetByteOrderRoundTrip(t *testing.T) {
	canonical := [16]byte{
		0x01, 0x92, 0x3f, 0x7e, 0x8a, 0x1b, 0x70, 0x12,
		0xb4, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x11,
	}
	wantDotNet := [16]byte{
		0x7e, 0x3f, 0x92, 0x01, 0x1b, 0x8a, 0x12, 0x70,
		0xb4, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x11,
	}

	dotNet := toDotNetBytes(canonical)
	if dotNet != wantDotNet {
		t.Fatalf(".NET bytes = %x, want %x", dotNet, wantDotNet)
	}
	if roundTrip := fromDotNetBytes(dotNet); roundTrip != canonical {
		t.Fatalf("canonical round trip = %x, want %x", roundTrip, canonical)
	}
}

func TestTryParseFormats(t *testing.T) {
	const canonical = "01923f7e-8a1b-7012-b456-789abcdef011"
	want := [16]byte{
		0x01, 0x92, 0x3f, 0x7e, 0x8a, 0x1b, 0x70, 0x12,
		0xb4, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x11,
	}
	tests := []struct {
		name  string
		value string
	}{
		{name: "N", value: "01923f7e8a1b7012b456789abcdef011"},
		{name: "D", value: canonical},
		{name: "D uppercase", value: "01923F7E-8A1B-7012-B456-789ABCDEF011"},
		{name: "B", value: "{01923f7e-8a1b-7012-b456-789abcdef011}"},
		{name: "P", value: "(01923f7e-8a1b-7012-b456-789abcdef011)"},
		{name: "X", value: "{0x01923f7e,0x8a1b,0x7012,{0xb4,0x56,0x78,0x9a,0xbc,0xde,0xf0,0x11}}"},
		{name: "X uppercase and whitespace", value: "{ 0X01923F7E , 0X8A1B , 0X7012 , { 0XB4 , 0X56 , 0X78 , 0X9A , 0XBC , 0XDE , 0XF0 , 0X11 } }"},
		{name: "outer whitespace", value: " \t01923f7e-8a1b-7012-b456-789abcdef011\r\n"},
		{name: "zero UUID", value: "00000000-0000-0000-0000-000000000000"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, ok := TryParse(test.value)
			if !ok || parsed == nil {
				t.Fatalf("TryParse(%q) failed", test.value)
			}
			if test.name == "zero UUID" {
				if parsed._value != [16]byte{} {
					t.Fatalf("zero UUID = %x", parsed._value)
				}
				return
			}
			if parsed._value != want {
				t.Fatalf("parsed = %x, want %x", parsed._value, want)
			}
		})
	}
}

func TestTryParseRejectsInvalidInput(t *testing.T) {
	tests := []string{
		"",
		"01923f7e8a1b7012b456789abcdef01",
		"01923f7e8a1b7012b456789abcdef0110",
		"01923f7e-8a1b-7012-b456-789abcdef01g",
		"01923f7e_8a1b-7012-b456-789abcdef011",
		"{01923f7e-8a1b-7012-b456-789abcdef011",
		"(01923f7e-8a1b-7012-b456-789abcdef011]",
		"{01923f7e8a1b7012b456789abcdef011}",
		"{0x100000000,0x8a1b,0x7012,{0xb4,0x56,0x78,0x9a,0xbc,0xde,0xf0,0x11}}",
		"{0x01923f7e,0x10000,0x7012,{0xb4,0x56,0x78,0x9a,0xbc,0xde,0xf0,0x11}}",
		"{0x01923f7e,0x8a1b,0x7012,{0x100,0x56,0x78,0x9a,0xbc,0xde,0xf0,0x11}}",
		"{0x01923f7e,0x8a1b,0x7012,{0xb4,0x56,0x78,0x9a,0xbc,0xde,0xf0,0x11}} trailing",
	}
	for _, value := range tests {
		if parsed, ok := TryParse(value); ok || parsed != nil {
			t.Fatalf("TryParse(%q) = %v, %v; want nil, false", value, parsed, ok)
		}
	}
}
