// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import (
	"crypto/md5"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	_ "unsafe"
)

var machineId []byte = createMachineId()

func createMachineId() []byte {
	var sum [4]byte
	id := sum[:]
	hn, he := os.Hostname()
	if he != nil {
		_, re := io.ReadFull(rand.Reader, id)
		if re != nil {
			panic(fmt.Errorf("cannot get hostname: %v; %v", he, re))
		}
		return id
	}
	hw := md5.New()
	hw.Write([]byte(hn))
	copy(id, hw.Sum(nil))
	return id
}
