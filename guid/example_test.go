package guid

import (
	"fmt"
)

func ExampleNewGuid() {
	id := NewGuid()
	// normal, eg: 663a6a4a95008780c79c48786ff3bf5a
	fmt.Println(id.ToString())
	// microsoft style, eg: 663a6a4a-9500-8780-c79c-48786ff3bf5a
	fmt.Println(id.ToMicrosoftString())
}

func ExampleNewGuidWithArray() {
	arr := [16]byte{}
	id := NewGuidWithArray(arr)
	// normal, eg: 663a6a4a95008780c79c48786ff3bf5a
	fmt.Println(id.ToString())
	// microsoft style, eg: 663a6a4a-9500-8780-c79c-48786ff3bf5a
	fmt.Println(id.ToMicrosoftString())
}

func ExampleNewSnowFlake() {
	id := NewSnowFlake(10, 1)
	// output uint64, eg: 7366309637194424320
	fmt.Println(id.ToUint64())
	// output string, eg: "7366309637194424320"
	fmt.Println(id.ToString())
}
