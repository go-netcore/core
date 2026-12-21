// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package guid

import (
	"fmt"
)

func ExampleNewGuid() {
	id := NewGuid()
	// N format, eg: 01923f7e8a1b7012b456789abcdef011
	fmt.Println(id.ToString())
	// D format, eg: 01923f7e-8a1b-7012-b456-789abcdef011
	fmt.Println(id.ToMicrosoftString())
}

func ExampleNewGuidWithArray() {
	arr := [16]byte{}
	id := NewGuidWithArray(arr)
	// normal, eg: 00000000000000000000000000000000
	fmt.Println(id.ToString())
	// microsoft style, eg: 00000000-0000-0000-0000-000000000000
	fmt.Println(id.ToMicrosoftString())
}

func ExampleTryParse() {
	id, ok := TryParse("01923f7e-8a1b-7012-b456-789abcdef011")
	fmt.Println(ok)
	fmt.Println(id.ToString())
	fmt.Println(id.ToMicrosoftString())
	// Output:
	// true
	// 01923f7e8a1b7012b456789abcdef011
	// 01923f7e-8a1b-7012-b456-789abcdef011
}

func ExampleNewSnowFlake() {
	id := NewSnowFlake(10, 1)
	// output uint64, eg: 7366309637194424320
	fmt.Println(id.ToUint64())
	// output string, eg: "7366309637194424320"
	fmt.Println(id.ToString())
}
