// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package core provides underlying support for GO-NETCORE framework.
//
// This package serves as the underlying kernel of the GO-NETCORE,
// encapsulating the native reflection package 'reflect' and defining
// the fundamental interfaces Type to dynamically create instances
// at runtime. It reduces reflection complexity while providing foundational
// support for dependency injection, making the implementation of the
// IoC possible.
//
// # Structure:
//
//	core/                 # underlying implementation
//	  ├── caching/        # abstract definition of cache
//	  ├── collection/     # definition and implementation of collection related interfaces
//	  │     ├── btree/    # ordered in-memory tree (controlled use; not yet production GA)
//	  │     └── generic/  # the implementation of a universal collection data structure.
//	  ├── guid/           # generate globally unique identifiers
//	  ├── IO/             # wrapper of I/O stream
//	  ├── logging/        # implementation of log basic components
//	  └── threading/      # thread-safe pseudo-multithreading implementation
//
// The current document is a brief description of the core package. Please refer to
// the corresponding document for details of the sub package。
//
// # Requirement
//
// Go 1.21 or later is required. The module has no external module dependencies.
//
//  1. The object must have a constructor.
//  2. In the methods of an object, any method named with the 'Ctor' prefix is considered a constructor.
//  3. Any object must implement at least one parameterless constructor method prefixed with 'Ctor' as its default constructor.
//
// # The Type interface and implementation
//
// An instance of the Type interface can only be obtained via TypeOf<T>
// or GetType():
//
//	// instantiate object
//	var obj_instance *SomeObject = &SomeObject{}
//
//	// get an instance of Type interface by an object type
//	var typ Type = TypeOf[*SomeObject]()
//
//	// get an instance of Type interface by an object instance
//	var typ Type = GetType(obj_instance)
//
// Operate object fields in a reflective manner by the FieldInfo interface:
//
//	// get the field information by a specified name
//	var field FieldInfo = typ.GetField(<field_name>)
//
//	// get the field value from a specified instance of the type represented by variable 'typ'
//	var v any = field.GetValue(obj_instance)
//
//	// set the field value to a specified instance of the type represented by variable 'typ'
//	field.SetValue(obj_instance, <some_value>)
//
//	// get the tag of the field represents by variable 'field'
//	var tag reflect.StructTag = field.Tag()
//
// Operate object methods in a reflective manner by the MethodInfo interface:
//
//	// get the method information by the specified name
//	mth, ok := typ.GetMethod(<method_name>)
//
//	// call method of the specified instance of the type represented by variable 'typ'
//	var results []any = mth.Call(obj_instance, []any{<matching_arguments>})
//
// Other operations are similar, see the comments of Type interface.
//
// # Overview of 'Constructor'
//
// The constructors in this project are a set of methods belong to objects,
// they have special name prefixes.
//
// Any object must implement at least one parameterless constructor method
// prefixed with 'Ctor' as its default constructor. Failure to comply with
// regulations will result in failure when creating instances by New[T]() or
// CreateInstance(), as constructor dependencies are fundamental throughout
// the project. Constructor dependencies are non-negotiable in this project.
//
// Define the constructor like this:
//
//	// declare struct
//	type SomeObject struct {
//	    id    int
//	    name  string
//	}
//
//	// default constructor, cannot have any parameter
//	func(t *SomeObject) Ctor() {
//	    // You can initialize public/private fields here, but the receiver must be a pointer
//	    t.id = 1
//	    t.name = "example"
//	}
//
//	// constructor with parameter
//	func(t *SomeObject) CtorName(name string) {
//	    // initialize the corresponding fields
//	    t.name = name
//	}
//
// # Dynamically create instances
//
// Create the 'SomeObject' instance by New[T]()
//
//	// using pointer type
//	var instance *SomeObject = New[*SomeObject]("test")
//	// automatically called the constructor with parameter list (string)
//	fmt.Printf("id is %d; name is %s", instance.id, instance.name)// "id is 1; name is test"
//
//	// using value type
//	var instance SomeObject = New[SomeObject]("test1")
//	// automatically called the constructor with parameter list (string)
//	fmt.Printf("id is %d; name is %s", instance.id, instance.name)// "id is 1; name is test1"
//
// Create the 'SomeObject' instance by CreateInstance()
//
//	// using pointer type
//	var instance any = CreateInstance(TypeOf[*SomeObject](), "other")
//	// automatically called the constructor with parameter list (string)
//	fmt.Printf("id is %d; name is %s", instance.id, instance.name)// "id is 1; name is other"
//
//	// using value type
//	var instance any = CreateInstance(TypeOf[SomeObject](), "other")
//	// automatically called the constructor with parameter list (string)
//	fmt.Printf("id is %d; name is %s", instance.id, instance.name)// "id is 1; name is other"
//
// When an object does not have a default constructor or provided parameters
// don't match the constructor parameter list, an exception will be thrown.
//
// # Caution!!!
//
// CreateInstance and New[T] are implemented based on reflection, which
// introduce performance overhead. So, extra caution should be taken when
// using them at runtime.
//
// # The core specifications for dependency injection
//
// Considering the intrinsic relationship between dependency injection and
// reflection, a formal definition of dependency injection container is
// provided through the API IServiceProvider, which will be implemented
// by external extensions.
//
//	var services IServiceProvider
//
//	// get a service from container
//	obj, ok := services.GetService(TypeOf[<some_object_pointer_or_value>]())
//
// # Definition and implementation of property
//
// Used to simulate automatic property, talking Property[T] as an example only:
//
//	// simulate automatic property using method of object
//	func (t *SomeObject) Name() Property[string] {
//	    // using PropertyFactory(getter, setter) to create instance of Property[string]
//	    return PropertyFactory(func() string {
//	        // getter
//	        return t.name
//	    }, func(s string) {
//	        // setter
//	        t.name = s
//	    })
//	}
//
//	obj := &SomeObject{}
//
//	// set value by setter
//	obj.Name.Set("my_name")
//
//	// get value by getter
//	name := obj.Name.Get()
//
//	fmt.Println(name) // "my_name"
//
// # Expression A0 ~ A9
//
// A0 ~ A9 is the delegation of 1 to 9 input parameters, and it can be converted
// to EVENT_AX using the Add method:
//
//	var a1 A1[string] = func(str string) {
//		fmt.Println(str)
//	}
//	a1("some_string") // output: "some_string"
//
// # Expression F01 ~ F91 and F02 ~ F92
//
// F01 ~ F91 and F02 ~ F92 is the delegation of 1 to 9 input parameters, 1 to 2
// output parameter:
//
//	var f22 F22 = func(p1, p2 int) (string, bool) {
//	    r := p1 + p2
//	    return fmt.Sprintf("%d + %d = %d", p1, p2, r), true
//	}
//
//	str, ok := f22(1, 2)
//
//	if ok {
//	    fmt.Printf(str) // output: "1 + 2 = 3"
//	}
//
// A0 ~ A9 and F01 ~ F92 implement collection.IComparer[T] only to satisfy
// the collection.IComparer[T] element constraint of collection.List[T] so
// delegates can be stored as list elements. Their CompareTo and GetHashCode
// methods do not provide valid ordering, comparison, or equality semantics.
// Do not use Sort, Contains, IndexOf, Remove, Distinct, Except, Intersect,
// Union, or other operations that depend on CompareTo or GetHashCode with
// delegate elements. Provide an explicit ordering function or use a wrapper
// carrying a unique identifier when sorting delegates; use an explicit
// IEqualityComparer or such a wrapper for deduplication or equality checks.
//
// # Event EVENT_A0 ~ EVENT_A9
//
// The EVENT_A<x> interface is created by calling Add on A0 ~ A9. Each Add
// returns the new chain tail and appends the callback to the chain. Callers
// must retain the latest returned EVENT_A<x> value for invocation; ignoring
// the return value leaves the new callback unreachable from the original
// delegate.
//
// Callbacks are executed sequentially in registration order:
//
//	var a2 A2[int, string] = func(i int, s string) {
//	    fmt.Printf("Print '%s' %d times...", s, i)
//	}
//	var e2 EVENT_A2[int, string] = a2.Add(func(i int, s string) {
//	    for index := 0; index < i; index++ {
//		    fmt.Println(s)
//	    }
//	    fmt.Println("completed")
//	})
//	e2.Invoke(2, "hello world")
//	// the output prints 'hello world' 2 times:
//	//
//	// hello world
//	// hello world
//	// completed
//
// For a chain with multiple callbacks, the first Invoke on the latest tail
// node dispatches the complete chain from its head. Later Invoke calls on
// that tail node run only the last callback; rebuild the chain to dispatch
// the full sequence again. Event chains are not concurrency-safe; callers
// must serialize concurrent Add and Invoke calls.
//
// # Concurrency and lifecycle
//
// Types explicitly documented as concurrency-safe, such as MemoryCache and
// CancellationTokenSource, may be shared by goroutines. Collection and tree
// values do not generally provide concurrent-write protection unless their
// package documentation states otherwise. Callers must synchronize access to
// mutable state. Types that own resources requiring deterministic cleanup,
// including goroutines, timers, subscriptions, files, connections, or caches,
// should implement IDisposable and release their resources in Dispose. Hosts
// and dependency-injection containers invoke Dispose on container-created
// instances; externally supplied instances remain the caller's responsibility.
// Go's garbage collector does not guarantee timely finalization, so disposal
// must be triggered explicitly.
//
// This package does not host applications, serve HTTP requests, route URLs,
// load configuration files, or implement a dependency-injection container.
// Those responsibilities belong to separate GO-NETCORE modules.
//
// # Core Object
//
// Type,
// FieldInfo,
// MethodInfo,
// CtorInfo,
// PropertyInfo,
// IServiceProvider,
// Property[T],
// PropertyFactory[T],
// IDisposable,
// A0 ~ A9,
// F01 ~ F91,
// F02 ~ F92,
// EVENT_A0 ~ EVENT_A9,
// Object[T]
package core
