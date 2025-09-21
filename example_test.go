package core

import (
	"fmt"
	"github.com/go-netcore/ginject"
)

type IExample interface {
	Name() string
}

type Example struct {
	_name string
}

func (t *Example) Ctor() {
	t._name = "default"
}

func (t *Example) CtorName(name string) {
	t._name = name
}

func (t *Example) Name() string {
	return t._name
}

var provider IServiceProvider

func ExampleTypeOf() {
	// using pointer type as generic parameter
	var typ1 Type = TypeOf[*Example]()
	typ1.Name()      // 'Example'
	typ1.IsPointer() // true
	typ1.IsStruct()  // true
	typ1.IsFunc()    // false
	// ...

	// using value type as generic parameter
	var typ2 Type = TypeOf[Example]()
	typ2.Name()      // 'Example'
	typ2.IsPointer() // false
	typ2.IsStruct()  // true
	typ2.IsFunc()    // false
	// ...

	// using built-in type as generic parameter
	var typ3 Type = TypeOf[[]int]()
	typ3.Name()      // '[]int'
	typ3.IsSlice()   // true
	typ3.IsPointer() // false
	typ3.IsStruct()  // false
	// ...
}

func ExampleGetType() {
	// using pointer type instance
	var obj1 *Example = &Example{}
	var typ1 Type = GetType(obj1)
	typ1.Name()      // 'Example'
	typ1.IsPointer() // true
	typ1.IsStruct()  // true
	typ1.IsFunc()    // false
	// ...other properties are false

	// using value type instance
	obj2 := Example{}
	var typ2 Type = GetType(obj2)
	typ2.Name()      // 'Example'
	typ2.IsPointer() // false
	typ2.IsStruct()  // true
	typ2.IsFunc()    // false
	// ...other properties are false

	// using built-in type instance
	var obj3 []int
	var typ3 Type = GetType(obj3)
	typ3.Name()      // '[]int'
	typ3.IsSlice()   // true
	typ3.IsPointer() // false
	typ3.IsStruct()  // false
	// ...other properties are false
}

func ExampleCreateInstance() {
	// using the pointer type of the 'Example'
	var aType Type = TypeOf[*Example]()
	// call the method without parameters, return a pointer
	var a1 any = CreateInstance(aType)
	if exp, ok := a1.(*Example); ok {
		fmt.Println(exp.Name())
	}
	// call the method with parameters, return a pointer
	var a2 any = CreateInstance(TypeOf[*Example](), "John", 36)
	if exp, ok := a2.(*Example); ok {
		fmt.Println(exp.Name())
	}

	// using the value type of the 'Example'
	var bType Type = TypeOf[Example]()
	// call the method without parameters, return a value
	var b1 any = CreateInstance(aType)
	if exp, ok := b1.(Example); ok {
		fmt.Println(exp.Name())
	}
	// call the method with parameters, return a value
	var b2 any = CreateInstance(bType, "John", 36)
	if exp, ok := b2.(Example); ok {
		fmt.Println(exp.Name())
	}
}

func ExampleNew() {
	// using the pointer type of the 'Example',
	// call the method without parameters, return a pointer
	var a1 *Example = New[*Example]()
	fmt.Println(a1.Name())

	// using the pointer type of the 'Example',
	// call the method with parameters, the method returns a pointer
	var a2 *Example = New[*Example]("John", 36)
	fmt.Println(a2.Name())

	// using the value type of the 'Example'
	// call the method without parameters, return a value
	var b1 Example = New[Example]()
	fmt.Println(b1.Name())

	// using the value type of the 'Example'
	// call the method with parameters, return a value
	var b2 Example = New[Example]("John", 36)
	fmt.Println(b2.Name())
}

func ExampleMurmurHash() {
	hc := MurmurHash([]byte("your_string"))
	fmt.Println(hc)
	var a2 A2[int, string] = func(i int, s string) {
		fmt.Printf("Print '%s' %d times...", s, i)
	}
	var e2 EVENT_A2[int, string] = a2.Add(func(i int, s string) {
		for index := 0; index < i; index++ {
			fmt.Println(s)
		}
		fmt.Println("completed")
	})
	e2.Invoke(2, "hello world")
	// the output printed 'hello world' 2 times:
	//
	// hello world
	// hello world
	// completed
}

var p string = ""

func ExamplePropertyFactory() {
	PropertyFactory(func() string {
		return p
	}, func(t string) {
		p = t
	})
}
func ExampleGetService() {
	// 'provider' is instance of IServiceProvider
	exp, ok := ginject.GetService[IExample](provider)
	if ok {
		fmt.Println(exp.Name())
	}
}

func ExampleGetRequiredService() {
	// 'provider' is instance of IServiceProvider
	//
	// If there is no registered service of IExample type in the
	// container, throw an exception
	exp := ginject.GetRequiredService[IExample](provider)
	fmt.Println(exp.Name())
}

func ExampleGetServices() {
	// 'provider' is instance of IServiceProvider
	exps := ginject.GetServices[IExample](provider)
	for _, exp := range exps {
		fmt.Println(exp.Name())
	}
}
