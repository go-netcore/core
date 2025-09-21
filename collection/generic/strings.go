// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package generic

import (
	"errors"
	"github.com/go-netcore/core"
	"strings"
	"unicode/utf8"
)
import (
	"github.com/go-netcore/core/collection"
)

// StringValue is a string wrapper that implements a strict comparator.
type StringValue string

func (t StringValue) CompareTo(target StringValue) int {
	cpr := int32(core.MurmurHash([]byte(t)) - core.MurmurHash([]byte(target)))
	if cpr == 0 {
		return 0
	}
	return int((^((cpr ^ -0x80000000) >> 30)) | 1)
}

func (t StringValue) GetHashCode() uint32 { return core.MurmurHash([]byte(t)) }

func (t StringValue) ToString() string { return string(t) }

func (t StringValue) Empty() StringValue { return "" }
func (t StringValue) Equal(target StringValue) bool {
	return string(t) == string(target)
}
func (t StringValue) Count() int { return len(t) }

var (
	errInvalidByte = errors.New("invalid byte")
	errTooLarge    = errors.New("too large")
	errNon         = errors.New("empty")
)

func (t StringValue) HexUnit() (n uint64, err error) {
	for i, b := range t {
		switch {
		case '0' <= b && b <= '9':
			b = b - '0'
		case 'a' <= b && b <= 'f':
			b = b - 'a' + 10
		case 'A' <= b && b <= 'F':
			b = b - 'A' + 10
		default:
			return 0, errInvalidByte
		}
		if i == 16 {
			return 0, errTooLarge
		}
		n <<= 4
		n |= uint64(b)
	}
	return
}

func (t StringValue) SkipSpace() StringValue {
	i := 0
	for ; i < len(t); i++ {
		if b := t[i]; b != ' ' && b != '\t' {
			break
		}
	}
	return t[i:]
}

func (t StringValue) NextToken() (token, rest StringValue) {
	i := 0
	for ; i < len(t); i++ {
		if !StringValue(t[i]).IsToken() {
			break
		}
	}
	return t[:i], t[i:]
}

func (t StringValue) NextTokenOrQuoted() (value, rest StringValue) {
	if !strings.HasPrefix(string(t), "\"") {
		return t.NextToken()
	}
	s := t[1:]
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			return s[:i], s[i+1:]
		case '\\':
			p := make([]byte, len(s)-1)
			j := copy(p, s[:i])
			escape := true
			for i = i + 1; i < len(s); i++ {
				b := s[i]
				switch {
				case escape:
					escape = false
					p[j] = b
					j++
				case b == '\\':
					escape = true
				case b == '"':
					return StringValue(p[:j]), s[i+1:]
				default:
					p[j] = b
					j++
				}
			}
			return "", ""
		}
	}
	return "", ""
}

func (t StringValue) EqualASCIIDisregardCase(target StringValue) bool {
	s := t
	for s != "" && target != "" {
		sr, size := utf8.DecodeRuneInString(string(s))
		s = s[size:]
		tr, size := utf8.DecodeRuneInString(string(target))
		target = target[size:]
		if sr == tr {
			continue
		}
		if 'A' <= sr && sr <= 'Z' {
			sr = sr + 'a' - 'A'
		}
		if 'A' <= tr && tr <= 'Z' {
			tr = tr + 'a' - 'A'
		}
		if sr != tr {
			return false
		}
	}
	return s == target
}
func (t StringValue) IsToken() bool {
	if len(t) == 0 {
		return false
	}
	for _, r := range t {
		i := int(r)
		if !(i < len(_tokens) && _tokens[i]) {
			return false
		}
	}
	return true
}

func (t StringValue) GetEnumerator() collection.IEnumerator[int32] {
	return &stringValueEnumerator{0, -1, len(t), []rune(t)}
}

type stringValueEnumerator struct {
	o int32
	i int
	l int
	r []rune
}

func (t *stringValueEnumerator) Current() int32 {
	if t.i == -1 {
		panic("invoke 'MoveNext' method before take current element")
	}
	return t.o
}

func (t *stringValueEnumerator) MoveNext() bool {
	t.i++
	next := t.i < t.l
	if next {
		t.o = t.r[t.i]
	}
	return next
}

func (t *stringValueEnumerator) Reset() {
	t.i = -1
	t.o = 0
}

// StringValueEqualityComparer implements the IEqualityComparer interface
// and is used for string equality comparisons.
type StringValueEqualityComparer struct{}

func (t *StringValueEqualityComparer) Equals(source StringValue, target StringValue) bool {
	if len(source) != len(target) {
		return false
	}
	for i := 0; i < len(source); i++ {
		if source[i] != target[i] {
			return false
		}
	}
	return true
}

func (t *StringValueEqualityComparer) GetHashCode(str StringValue) uint32 {
	return core.MurmurHash([]byte(str))
}

var _tokens = [127]bool{
	'!': true, '#': true, '$': true, '%': true, '&': true, '\'': true, '*': true, '+': true,
	'-': true, '.': true, '0': true, '1': true, '2': true, '3': true, '4': true, '5': true,
	'6': true, '7': true, '8': true, '9': true, 'A': true, 'B': true, 'C': true, 'D': true,
	'E': true, 'F': true, 'G': true, 'H': true, 'I': true, 'J': true, 'K': true, 'L': true,
	'M': true, 'N': true, 'O': true, 'P': true, 'Q': true, 'R': true, 'S': true, 'T': true,
	'U': true, 'W': true, 'V': true, 'X': true, 'Y': true, 'Z': true, '^': true, '_': true,
	'`': true, 'a': true, 'b': true, 'c': true, 'd': true, 'e': true, 'f': true, 'g': true,
	'h': true, 'i': true, 'j': true, 'k': true, 'l': true, 'm': true, 'n': true, 'o': true,
	'p': true, 'q': true, 'r': true, 's': true, 't': true, 'u': true, 'v': true, 'w': true,
	'x': true, 'y': true, 'z': true, '|': true, '~': true,
}
