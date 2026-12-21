// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type guidGenerator struct {
	_now    func() int64
	_random func([]byte) error
}

var defaultGUIDGenerator = newGUIDGenerator()

type GUID struct {
	_value [16]byte
}

func newGUIDGenerator() *guidGenerator {
	return &guidGenerator{
		_now:    func() int64 { return time.Now().UnixMilli() },
		_random: fillRandom,
	}
}

// NewGuid returns a new immutable GUID snapshot.
func NewGuid() *GUID {
	return &GUID{_value: defaultGUIDGenerator.next()}
}

// NewGuidWithArray creates an immutable GUID from bytes in .NET
// Guid.ToByteArray() layout.
func NewGuidWithArray(arr [16]byte) *GUID {
	return &GUID{_value: fromDotNetBytes(arr)}
}

func (t *guidGenerator) next() [16]byte {
	timestamp := uint64(t._now()) & uuidTimestampMask
	value := [16]byte{
		byte(timestamp >> 40),
		byte(timestamp >> 32),
		byte(timestamp >> 24),
		byte(timestamp >> 16),
		byte(timestamp >> 8),
		byte(timestamp),
	}
	if err := t._random(value[6:]); err != nil {
		panic(fmt.Errorf("cannot generate guid random bytes: %w", err))
	}
	value[6] = (value[6] & 0x0f) | uuidVersion7
	value[8] = (value[8] & 0x3f) | uuidVariantRFC
	return value
}

// ToString outputs the GUID in .NET N format.
func (t *GUID) ToString() string {
	return hex.EncodeToString(t._value[:])
}

// ToMicrosoftString outputs the GUID in .NET D format.
func (t *GUID) ToMicrosoftString() string {
	value := t.ToString()
	return strings.Join([]string{value[:8], value[8:12], value[12:16], value[16:20], value[20:]}, "-")
}

// Bytes returns a copy of the GUID bytes in .NET Guid.ToByteArray() layout.
func (t *GUID) Bytes() [16]byte {
	return toDotNetBytes(t._value)
}

// TryParse parses a GUID in N, D, B, P, or X format. Parsing is
// case-insensitive and ignores leading and trailing whitespace.
func TryParse(value string) (*GUID, bool) {
	value = strings.TrimSpace(value)
	if len(value) < 32 {
		return nil, false
	}

	var parsed [16]byte
	var ok bool
	switch value[0] {
	case '(':
		parsed, ok = parseParenthesizedGUID(value)
	case '{':
		if len(value) > 9 && value[9] == '-' {
			parsed, ok = parseBracedGUID(value)
		} else {
			parsed, ok = parseHexGUID(value)
		}
	default:
		if value[8] == '-' {
			parsed, ok = parseDashedGUID(value)
		} else {
			parsed, ok = parseCompactGUID(value)
		}
	}
	if !ok {
		return nil, false
	}
	return &GUID{_value: parsed}, true
}

func toDotNetBytes(value [16]byte) [16]byte {
	var result [16]byte
	result[0] = value[3]
	result[1] = value[2]
	result[2] = value[1]
	result[3] = value[0]
	result[4] = value[5]
	result[5] = value[4]
	result[6] = value[7]
	result[7] = value[6]
	copy(result[8:], value[8:])
	return result
}

func fromDotNetBytes(value [16]byte) [16]byte {
	var result [16]byte
	result[0] = value[3]
	result[1] = value[2]
	result[2] = value[1]
	result[3] = value[0]
	result[4] = value[5]
	result[5] = value[4]
	result[6] = value[7]
	result[7] = value[6]
	copy(result[8:], value[8:])
	return result
}

func parseCompactGUID(value string) ([16]byte, bool) {
	var result [16]byte
	if len(value) != 32 || !decodeHexString(value, result[:]) {
		return [16]byte{}, false
	}
	return result, true
}

func parseDashedGUID(value string) ([16]byte, bool) {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return [16]byte{}, false
	}
	var result [16]byte
	if !decodeHexString(value[0:8], result[0:4]) ||
		!decodeHexString(value[9:13], result[4:6]) ||
		!decodeHexString(value[14:18], result[6:8]) ||
		!decodeHexString(value[19:23], result[8:10]) ||
		!decodeHexString(value[24:36], result[10:16]) {
		return [16]byte{}, false
	}
	return result, true
}

func parseBracedGUID(value string) ([16]byte, bool) {
	if len(value) != 38 || value[0] != '{' || value[37] != '}' {
		return [16]byte{}, false
	}
	return parseDashedGUID(value[1:37])
}

func parseParenthesizedGUID(value string) ([16]byte, bool) {
	if len(value) != 38 || value[0] != '(' || value[37] != ')' {
		return [16]byte{}, false
	}
	return parseDashedGUID(value[1:37])
}

func decodeHexString(source string, destination []byte) bool {
	if len(source) != len(destination)*2 {
		return false
	}
	for i := range destination {
		high, ok := decodeHexNibble(source[i*2])
		if !ok {
			return false
		}
		low, ok := decodeHexNibble(source[i*2+1])
		if !ok {
			return false
		}
		destination[i] = high<<4 | low
	}
	return true
}

func decodeHexNibble(value byte) (byte, bool) {
	switch {
	case value >= '0' && value <= '9':
		return value - '0', true
	case value >= 'a' && value <= 'f':
		return value - 'a' + 10, true
	case value >= 'A' && value <= 'F':
		return value - 'A' + 10, true
	default:
		return 0, false
	}
}

type hexGUIDParser struct {
	_value string
	_index int
}

func parseHexGUID(value string) ([16]byte, bool) {
	parser := &hexGUIDParser{_value: value}
	if !parser.expect('{') {
		return [16]byte{}, false
	}
	first, ok := parser.hexValue(0xffffffff)
	if !ok || !parser.expect(',') {
		return [16]byte{}, false
	}
	second, ok := parser.hexValue(0xffff)
	if !ok || !parser.expect(',') {
		return [16]byte{}, false
	}
	third, ok := parser.hexValue(0xffff)
	if !ok || !parser.expect(',') || !parser.expect('{') {
		return [16]byte{}, false
	}

	var tail [8]byte
	for i := range tail {
		if i > 0 && !parser.expect(',') {
			return [16]byte{}, false
		}
		component, ok := parser.hexValue(0xff)
		if !ok {
			return [16]byte{}, false
		}
		tail[i] = byte(component)
	}
	// X 格式以两个右花括号结尾（{...,{...}}）：第一个关闭内部字节数组，第二个关闭整个 GUID。
	// expect 每次会消费一个字符，因此这里连续调用两次是有意为之。
	if !parser.expect('}') || !parser.expect('}') {
		return [16]byte{}, false
	}
	parser.skipWhitespace()
	if parser._index != len(parser._value) {
		return [16]byte{}, false
	}

	var result [16]byte
	binary.BigEndian.PutUint32(result[0:4], uint32(first))
	binary.BigEndian.PutUint16(result[4:6], uint16(second))
	binary.BigEndian.PutUint16(result[6:8], uint16(third))
	copy(result[8:], tail[:])
	return result, true
}

func (t *hexGUIDParser) hexValue(max uint64) (uint64, bool) {
	t.skipWhitespace()
	if t._index+2 > len(t._value) || t._value[t._index] != '0' || (t._value[t._index+1] != 'x' && t._value[t._index+1] != 'X') {
		return 0, false
	}
	t._index += 2

	var value uint64
	digits := 0
	for {
		t.skipWhitespace()
		if t._index >= len(t._value) {
			break
		}
		nibble, ok := decodeHexNibble(t._value[t._index])
		if !ok {
			break
		}
		value = value<<4 | uint64(nibble)
		if value > max {
			return 0, false
		}
		digits++
		t._index++
	}
	if digits == 0 {
		return 0, false
	}
	return value, true
}

func (t *hexGUIDParser) expect(value byte) bool {
	t.skipWhitespace()
	if t._index >= len(t._value) || t._value[t._index] != value {
		return false
	}
	t._index++
	return true
}

func (t *hexGUIDParser) skipWhitespace() {
	for t._index < len(t._value) {
		switch t._value[t._index] {
		case ' ', '\t', '\n', '\r', '\v', '\f':
			t._index++
		default:
			return
		}
	}
}
