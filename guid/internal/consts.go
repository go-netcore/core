// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"crypto/rand"
	"io"
)

const (
	uuidTimestampMask uint64 = 1<<48 - 1
	uuidVersion7      byte   = 0x70
	uuidVariantRFC    byte   = 0x80
)

func fillRandom(buffer []byte) error {
	_, err := io.ReadFull(rand.Reader, buffer)
	return err
}
