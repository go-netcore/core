# GO-NETCORE core runtime

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core.svg)](https://pkg.go.dev/github.com/go-netcore/core)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/core/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/core.svg?style=flat-square)](https://github.com/go-netcore/core/tags)

This module is the core runtime of the GO-NETCORE framework, implemented in [Go](https://go.dev/). It provides the type system, collections, caching, GUID generation, I/O, logging, and task scheduling used by higher-level modules. The module structure is:

```text
core/                 # provides support for retrieving type information and manipulating objects at run time
  ├── caching/        # cache contract and in-memory implementation
  ├── collection/     # definition and implementation of collection related interfaces
  │     ├── btree/    # ordered in-memory tree; controlled use, not yet production GA
  │     └── generic/  # generic collection data structures
  ├── guid/           # generate globally unique identifiers
  ├── IO/             # I/O stream abstractions and file watching
  ├── logging/        # implementation of log basic components
  └── threading/      # pseudo-threads, asynchronous tasks, and work pools
```
### Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core)
* [Guides](https://doc.go-netcore.net/en/core)

> This document is a brief guide to the `core` module. Links to subpackage documentation appear at the end.

### Requirements
* Go 1.21 or later.
* The object must have a constructor.
* Any method whose name starts with `Ctor` is treated as a constructor.
* Every type created through `core.New` or `core.CreateInstance` must provide a parameterless `Ctor` method as its default constructor.

### Install

```bash
go get github.com/go-netcore/core@v1.0.3
```

### Quick start

```go
package main

import (
    "fmt"

    "github.com/go-netcore/core"
)

type Greeter struct {
    _name string
}

func (t *Greeter) Ctor() {}

func (t *Greeter) CtorName(name string) {
    t._name = name
}

func (t *Greeter) Greeting() string {
    return "hello, " + t._name
}

func main() {
    greeter := core.New[*Greeter]("GO-NETCORE")
    fmt.Println(greeter.Greeting())
    fmt.Println(core.TypeOf[*Greeter]().FullName())
}
```

### Module boundaries

`core` provides runtime primitives and abstractions only. It does not host applications, serve HTTP requests, route URLs, load configuration files, or implement a dependency-injection container. Those responsibilities belong to `hosting`, `http`, `routing`, `configuration`, and `ginject`.

### Lifecycle and concurrency

Types explicitly documented as concurrency-safe, such as `MemoryCache` and `CancellationTokenSource`, may be shared by goroutines. Collections and trees do not generally guard concurrent writes; callers must synchronize mutable instances. Cache owners must call `Dispose` when the background cleanup loop is no longer needed.

### Constructor
Pointer receivers are recommended for `Ctor` methods so they can initialize object fields:
```go
type Example struct {
    _name string
    _age  int
}
// default constructor
func (t *Example) Ctor() {}
// a constructor with 1 parameter
func (t *Example) CtorName(name string) {
    t._name = name
}
// a constructor with 2 parameters
func (t *Example) CtorFull(name string, age int) {
    t._name = name
	t._age = age
}
// a normal method
func (t *Example) DisplayName() {
    fmt.Printf("%s is %d years old\n", t._name, t._age)
}
// The automatic properties of an object, refer to the 'Automatic Property' section
func (t *Example) Name() Property[string] {
    return PropertyFactory(func() string {
        // do something...
        return t._name
	}, func(name string) {
        // do something...
        t._name = name
    })
}
```
> The `Example` type is used throughout the following examples.
### Purpose of constructors
Constructors initialize public or private fields when an object is created dynamically and enable construction injection. The following methods select a constructor by argument types and invoke it:
* [CreateInstance(Type, ...any)](https://pkg.go.dev/github.com/go-netcore/core#CreateInstance)
* [New[T](...any)](https://pkg.go.dev/github.com/go-netcore/core#New)

`CreateInstance(Type, ...any)` returns `any`:
```go
// get the type information
var typ Type = TypeOf[*Example]()
// dynamically create instances of the specified type
var r any = core.CreateInstance(typ, "John")
```
`New[T](...any)` returns a value of type `T`:
```go
// dynamically create instances of the specified type
var r *Example = core.New[*Example]("John")
```
### Manipulate objects at runtime
The [Type](https://pkg.go.dev/github.com/go-netcore/core#Type) interface carries runtime type information. Use either of the following methods to obtain a `Type`:
* [GetType(any)](https://pkg.go.dev/github.com/go-netcore/core#GetType)
* [TypeOf[T]()](https://pkg.go.dev/github.com/go-netcore/core#TypeOf)

`GetType(any)` creates a `Type` from an object instance:
```go
// instantiate some object, value type
var r Example = core.New[Example]("John", 30)
// get the reflection information
var typ core.Type = core.GetType(r)
```
or
```go
// instantiate some object, pointer type
var r *Example = core.New[*Example]("John", 30)
// get the reflection information
var typ core.Type = core.GetType(r)
```
`TypeOf[T]()` creates a `Type` from a generic type parameter:
```go
var typ core.Type = core.TypeOf[Example]()
```
or
```go
var typ core.Type = core.TypeOf[*Example]()
```
The following example invokes `Example.DisplayName` dynamically:
```go
// get the Type instance
var typ core.Type = core.TypeOf[*Example]()
// dynamically create a target instance
var r any = core.CreateInstance(typ, "John", 30)
// get the method information that named 'DisplayName'
var method core.MethodInfo = typ.GetMethod("DisplayName")
// invoke the method
method.Call(r, []any{})   // output: "John is 30 years old"
```
> See the [Type API reference](https://pkg.go.dev/github.com/go-netcore/core#Type) for the remaining methods.

### Abstract Definition of Dependency Injection Container

[IServiceProvider](https://pkg.go.dev/github.com/go-netcore/core#IServiceProvider) is the core dependency-injection abstraction. It is implemented by [ginject](https://github.com/go-netcore/ginject).
### Automatic property
[Property[T]](https://pkg.go.dev/github.com/go-netcore/core#Property) exposes `Get() T` and `Set(T)` to wrap field access. A method returning `Property[T]` is treated as an automatic property.
```go
func (t *Example) Name() Property[string] {
    return PropertyFactory(func () string {
        return t._name
    }, func(name string) {
        t._name = name
    })
}
```
### Event [EVENT_A0](https://pkg.go.dev/github.com/go-netcore/core#EVENT_A0) ~ [EVENT_A9](https://pkg.go.dev/github.com/go-netcore/core#EVENT_A9)
A set of chainable event interfaces. Instances are created by `Add` on [A0](https://pkg.go.dev/github.com/go-netcore/core#A0) through [A9](https://pkg.go.dev/github.com/go-netcore/core#A9); A0 through A9 represent delegates with 0 through 9 input parameters.

```go
var ent core.EVENT_A0 = core.A0(nil).Add(func() {
    fmt.Println("#1")
})

ent.Add(func() {
    fmt.Println("#2")
})

ent.Invoke() // output: #1 #2
```
### Type system implementation
The type system is implemented in pure Go with `reflect`. It no longer depends on `asm_amd64.s` or private Go runtime memory layout, so it can be built on amd64, arm64, 386, and other Go-supported platforms. Type hashes are derived from a stable type identity string using MurmurHash.

### Reference document for sub package
* [core/caching](caching/README_EN.md)
* [core/collection](collection/README_EN.md)
* [core/guid](guid/README_EN.md)
* [core/IO](IO/README_EN.md)
* [core/logging](logging/README_EN.md)
* [core/threading](threading/README_EN.md)

### More information about the GO-NETCORE project or this package

- Visit [doc.go-netcore.net](https://doc.go-netcore.net) for more information.
