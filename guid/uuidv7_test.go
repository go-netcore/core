// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package guid

import (
	"strconv"
	"testing"
	"time"
)

func TestNewGuidUsesUUIDv7Layout(t *testing.T) {
	before := time.Now().UnixMilli()
	id := NewGuid()
	after := time.Now().UnixMilli()

	value := id.ToString()
	if len(value) != 32 {
		t.Fatalf("N format length = %d, want 32", len(value))
	}
	if value[12] != '7' {
		t.Fatalf("version nibble = %c, want 7", value[12])
	}
	switch value[16] {
	case '8', '9', 'a', 'b':
	default:
		t.Fatalf("variant nibble = %c, want one of 8, 9, a, b", value[16])
	}

	timestamp, err := strconv.ParseUint(value[:12], 16, 64)
	if err != nil {
		t.Fatalf("timestamp parse failed: %v", err)
	}
	if timestamp < uint64(before) || timestamp > uint64(after) {
		t.Fatalf("timestamp = %d, want between %d and %d", timestamp, before, after)
	}
}

func TestGuidDotNetBinaryCompatibility(t *testing.T) {
	const canonical = "01923f7e-8a1b-7012-b456-789abcdef011"
	wantBytes := [16]byte{
		0x7e, 0x3f, 0x92, 0x01, 0x1b, 0x8a, 0x12, 0x70,
		0xb4, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x11,
	}

	id, ok := TryParse(canonical)
	if !ok {
		t.Fatal("TryParse rejected a valid GUID")
	}
	if got := id.ToMicrosoftString(); got != canonical {
		t.Fatalf("ToMicrosoftString() = %q, want %q", got, canonical)
	}
	if got := id.ToString(); got != "01923f7e8a1b7012b456789abcdef011" {
		t.Fatalf("ToString() = %q", got)
	}
	if got := id.Bytes(); got != wantBytes {
		t.Fatalf("Bytes() = %x, want %x", got, wantBytes)
	}
	if got := NewGuidWithArray(wantBytes).ToMicrosoftString(); got != canonical {
		t.Fatalf("NewGuidWithArray(...).ToMicrosoftString() = %q, want %q", got, canonical)
	}
}

func TestGuidByteRoundTrip(t *testing.T) {
	id := NewGuid()
	roundTrip := NewGuidWithArray(id.Bytes())
	if roundTrip.ToString() != id.ToString() {
		t.Fatalf("byte round trip = %q, want %q", roundTrip.ToString(), id.ToString())
	}
	if roundTrip.ToMicrosoftString() != id.ToMicrosoftString() {
		t.Fatalf("byte round trip = %q, want %q", roundTrip.ToMicrosoftString(), id.ToMicrosoftString())
	}
}

func TestTryParseRoundTrip(t *testing.T) {
	id := NewGuid()
	for _, value := range []string{id.ToString(), id.ToMicrosoftString()} {
		parsed, ok := TryParse(value)
		if !ok {
			t.Fatalf("TryParse(%q) failed", value)
		}
		if parsed.Bytes() != id.Bytes() {
			t.Fatalf("parsed bytes = %x, want %x", parsed.Bytes(), id.Bytes())
		}
	}
}

func TestTryParseFailureReturnsNil(t *testing.T) {
	parsed, ok := TryParse("not-a-guid")
	if ok || parsed != nil {
		t.Fatalf("TryParse returned %v, %v; want nil, false", parsed, ok)
	}
}
