// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package guid

import (
	"fmt"
	"testing"
)

func TestGuid(t *testing.T) {
	r := make(map[string]struct{})
	for i := 0; i < 1000000; i++ {
		id := NewGuid().ToMicrosoftString()
		if k, ok := r[id]; ok {
			fmt.Println(k)
			t.Fail()
			return
		}
		r[id] = struct{}{}
	}
	t.Logf("%d", len(r))
}

func TestNewSnowFlake(t *testing.T) {
	r := make(map[string]struct{})
	for i := 0; i < 1000000; i++ {
		id := NewSnowFlake(10, 1).ToString()
		if k, ok := r[id]; ok {
			fmt.Println(k)
			t.Fail()
			return
		}
		r[id] = struct{}{}
	}
	t.Logf("%d", len(r))
}
