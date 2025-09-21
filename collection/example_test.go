package collection

import (
	"fmt"
	"github.com/go-netcore/core/collection/generic"
)

func ExampleList_CtorRANGE() {

}
func ExampleList_CtorSLICE() {

}

func ExampleList_Add() {

}

func ExampleList_AddRange() {

}

func ExampleList_Insert() {

}

func ExampleList_Remove() {

}

func ExampleList_RemoveAt() {

}

func ExampleList_First() {
	var list List[generic.StringValue]
	list.Add("John")
	list.Add("Michael")

	// not found, throw the panic
	var str generic.StringValue = list.First(func(value generic.StringValue) bool {
		return value == "Amy"
	})

	// because panic, not run this code
	fmt.Println(str)
}

func ExampleList_FirstOrDefault() {
	var list List[generic.StringValue]
	list.Add("John")
	list.Add("Michael")
	var str generic.StringValue = list.FirstOrDefault(func(value generic.StringValue) bool {
		return value == "Amy"
	})
	// not found, the 'str' is default value of T
	fmt.Println(str) // output: ''
}

func ExampleList_Last() {
}

func ExampleList_LastOrDefault() {

}

func ExampleList_IndexOf() {

}

func ExampleList_All() {

}

func ExampleList_Any() {

}

func ExampleList_Contains() {

}

func ExampleList_CountBy() {

}

func ExampleList_Where() {

}

func ExampleList_Skip() {

}

func ExampleList_Take() {

}

func ExampleList_ForEach() {

}

func ExampleList_Reverse() {

}
