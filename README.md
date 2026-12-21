# GO-NETCORE 核心运行时

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core.svg)](https://pkg.go.dev/github.com/go-netcore/core)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/core/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/core.svg?style=flat-square)](https://github.com/go-netcore/core/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

本模块是 [Go](https://go.dev/) 实现的 GO-NETCORE 框架核心运行时，为上层模块提供类型系统、集合、缓存、GUID、I/O、日志和任务调度等基础能力。模块结构如下：

```text
core/                 # 提供在运行时检索类型信息和操纵对象的支持。
  ├── caching/        # 缓存规范与内存缓存实现
  ├── collection/     # 集合相关的接口与实现
  │     ├── btree/     # 有序内存树；受控可用，尚非生产 GA
  │     └── generic/   # 通用集合数据结构
  ├── guid/           # 全局唯一识别码的生成工具（GUID, Snowflake）
  ├── IO/             # I/O 字节流抽象与文件监听
  ├── logging/        # 基础日志组件
  └── threading/      # 伪线程、异步任务与线程池
```

### 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core)
* [指南](https://doc.go-netcore.net/cn/core)

> 当前文档是 `core` 模块的简要说明，子包文档见本文档末尾。

### 使用要求
* Go 1.21 或更高版本。
* 需要通过 `core.New` 或 `core.CreateInstance` 动态构造的类型必须提供构造函数。
* 以 `Ctor` 为前缀的方法会被识别为构造函数。
* 每个可动态构造的类型至少需要一个无参数的 `Ctor` 方法作为默认构造函数。

### 安装

```bash
go get github.com/go-netcore/core@v1.0.8
```

### 快速开始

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

### 模块边界

`core` 只提供运行时基础能力和抽象，不负责应用宿主、HTTP 服务、URL 路由、配置文件加载或依赖注入容器实现。这些能力分别由 `hosting`、`http`、`routing`、`configuration` 和 `ginject` 等模块提供。

### 生命周期与并发

`MemoryCache`、`CancellationTokenSource` 等明确声明并发安全的类型可由多个 goroutine 使用。集合和树默认不提供并发写保护，可变实例必须由调用方同步。持有后台清理循环的缓存应在不再使用时调用 `Dispose`；需要由宿主或容器统一释放的类型应实现 `IDisposable`（见下文）。

### 构造函数
建议将 `Ctor` 系列方法的 receiver 定义为指针，以便初始化对象字段。示例：
```go
type Example struct {
    _name string
    _age  int
}
// 默认构造函数
func (t *Example) Ctor() {}
// 有1个参数的构造函数
func (t *Example) CtorName(name string) {
    t._name = name
}
// 有2个参数的构造函数
func (t *Example) CtorFull(name string, age int) {
    t._name = name
    t._age = age
}
// 一个对象的普通方法
func (t *Example) DisplayName() {
    fmt.Printf("%s is %d years old\n", t._name, t._age)
}

// 一个对象的自动属性，参看`自动属性`节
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
以下内容均以 `Example` 结构体作为示例。
### 构造函数的作用
构造函数用于在动态创建对象时初始化公共或私有字段，并支持构造注入。以下两种方式会匹配参数类型并调用对应构造函数：
* [CreateInstance(Type, ...any)](https://pkg.go.dev/github.com/go-netcore/core#CreateInstance)
* [New[T](...any)](https://pkg.go.dev/github.com/go-netcore/core#New)

`CreateInstance(Type, ...any)` 返回 `any`：
```go
// 获取对象的反射信息
var typ core.Type = core.TypeOf[*Example]()
// 使用Type接口实例动态创建实例，并自动调用接受1个string类型参数的构造函数
var r any = core.CreateInstance(typ, "John")
```
`New[T](...any)` 直接返回 `T` 类型实例：
```go
// 使用泛型类型参数动态创建实例，并自动调用接受1个string类型参数的构造函数
var r *Example = core.New[*Example]("John")
```
### 在运行时操纵对象
[Type](https://pkg.go.dev/github.com/go-netcore/core#Type) 接口是对象运行时信息的载体。可以通过以下方法获取实例：
* [GetType(any)](https://pkg.go.dev/github.com/go-netcore/core#GetType)
* [TypeOf[T]()](https://pkg.go.dev/github.com/go-netcore/core#TypeOf)

`GetType(any)` 根据对象实例创建 `Type`：
```go
// 实例化值类型对象
var r Example = core.New[Example]("John", 30)
// 获取反射信息
var typ core.Type = core.GetType(r)
```
或
```go
// 实例化指针类型对象
var r *Example = core.New[*Example]("John", 30)
// 获取反射信息
var typ core.Type = core.GetType(r)
```
`TypeOf[T]()` 根据泛型类型参数创建 `Type`：
```go
var typ core.Type = core.TypeOf[Example]()
```
或
```go
var typ core.Type = core.TypeOf[*Example]()
```
动态调用 `Example.DisplayName` 的示例：
```go
// 获取Type接口实例
var typ core.Type = core.TypeOf[*Example]()
// 动态创建实例
var r any = core.CreateInstance(typ, "John", 30)
// 获取名为“DisplayName”的方法信息
var method core.MethodInfo = typ.GetMethod("DisplayName")
// 动态调用方法
method.Call(r, []any{})   // output: "John is 30 years old"
```
> 其他 `Type` API 请参阅[接口文档](https://pkg.go.dev/github.com/go-netcore/core#Type)。

### 对象基类 Object[T]

[Object[T]](https://pkg.go.dev/github.com/go-netcore/core#Object) 提供与 .NET `Object` 类似的基础方法，适合嵌入具体类型：

```go
type Example struct {
    core.Object[Example]
}
```

`Object[T]` 的方法始终使用类型参数 `T` 的类型元数据（`TypeOf[T]()`），不读取接收者字段，也不执行虚函数分发，因此 `T` 应填写嵌入类型本身。其指针方法集满足 `collection.IComparer[T]`，但只提供类型级语义：

- `GetType()` 返回 `TypeOf[T]()`，不反映接收者的动态类型。
- `Equals(T)` 与 `CompareTo(T)` 比较 `T` 与 `target` 的运行时类型，不比较字段值；当 `T` 为接口类型且 `target` 为 `nil` 时会 panic。
- `GetHashCode()` 返回类型 `T` 的哈希值，同一类型的所有实例结果相同，不能代替内容哈希。
- `ToString()` 返回类型 `T` 的完整名称，不格式化字段。

需要值相等、按字段排序或内容哈希时，应在业务类型上显式实现对应方法，不要依赖 `Object[T]` 的类型级行为。

### 资源释放 IDisposable

[IDisposable](https://pkg.go.dev/github.com/go-netcore/core#IDisposable) 定义确定性资源释放契约：

```go
type IDisposable interface {
    Dispose()
}
```

持有后台 goroutine、定时器、订阅、文件、连接或缓存的类型应实现 `Dispose()` 并在其中释放资源。宿主机和依赖注入容器会在持有者释放时调用容器创建的 `core.IDisposable` 实例；外部注入实例仍由调用方负责释放。

`Dispose()` 实现应保证幂等，并在释放后避免继续使用该实例。Go 垃圾回收不保证及时执行终结逻辑，资源释放必须显式触发。`MemoryCache`、`CancellationTokenSource` 等内置组件已实现该接口。

### 依赖注入容器的抽象定义
[IServiceProvider](https://pkg.go.dev/github.com/go-netcore/core#IServiceProvider) 是依赖注入容器的核心抽象，由 [ginject](https://github.com/go-netcore/ginject) 实现。
### 自动属性
[Property[T]](https://pkg.go.dev/github.com/go-netcore/core#Property) 提供 `Get() T` 与 `Set(T)`，用于封装结构体字段的读写。对象方法以 `Property[T]` 为返回类型时，即被视为自动属性。
```go
func (t *Example) Name() core.Property[string] {
    return core.PropertyFactory(func () string {
        return t._name
    }, func(name string) {
        t._name = name
    })
}
```
> **性能提示**：典型自动属性每次访问都调用 `PropertyFactory` 创建 `Property[T]`，相比直接字段访问（`0 allocs`）会增加 `3 allocs`：getter 闭包、setter 闭包和 `Property[T]` 包装对象各 1 次。热点路径应在对象构造时预建并缓存 `Property[T]`，不要在每次 `Get()` / `Set()` 时重新创建。
> 可通过 [PropertyInfo](https://pkg.go.dev/github.com/go-netcore/core#PropertyInfo) 在运行时操作属性。

### 事件 [EVENT_A0](https://pkg.go.dev/github.com/go-netcore/core#EVENT_A0) ~ [EVENT_A9](https://pkg.go.dev/github.com/go-netcore/core#EVENT_A9)
一组可链式调用的接口。实例由 [A0](https://pkg.go.dev/github.com/go-netcore/core#A0) 至 [A9](https://pkg.go.dev/github.com/go-netcore/core#A9) 的 `Add` 方法创建；A0 至 A9 分别表示 0 至 9 个输入参数的委托。每次 `Add` 都会返回新的链尾节点，必须保存该返回值才能通过它调用完整调用链。
```go
var ent core.EVENT_A0 = core.A0(nil).Add(func() {
    fmt.Println("#1")
})

ent = ent.Add(func() {
    fmt.Println("#2")
})

ent.Invoke() // output: #1 #2
```

忽略 `Add` 的返回值时，新增回调不会进入调用方持有的调用链。当链中存在多个回调时，最新链尾节点的首次 `Invoke` 会从链头执行全部回调；再次调用该链尾节点只执行最后一个回调，需要再次执行完整调用链时应重新构建。

事件链不提供并发安全保护，调用方应自行串行化对 `Add` 和 `Invoke` 的访问。

### 委托与 IComparer

`A0` ~ `A9`、`F01` ~ `F92` 委托类型实现 `collection.IComparer[T]`，仅用于满足 `collection.List[T]` 对元素类型的 `collection.IComparer[T]` 约束，使这些委托可以作为列表元素存储。

这些委托的 `CompareTo` 和 `GetHashCode` 不提供有效的排序、比较或相等语义。`Sort`、`Contains`、`IndexOf`、`Remove`、`Distinct`、`Except`、`Intersect`、`Union` 等依赖 `CompareTo` 或 `GetHashCode` 的操作不应作用于委托类型。需要对委托排序时必须提供显式排序函数或使用携带唯一标识的包装类型；需要去重或相等判断时应使用显式 `IEqualityComparer` 或携带唯一标识的包装类型。

### 类型系统实现
类型系统为纯 Go + `reflect` 实现，可在 amd64、arm64、386 等受 Go 支持的平台上构建。类型的哈希值由稳定的类型标识字符串经 MurmurHash 计算。

### 子包参考文档
* [core/caching](caching/README.md)
* [core/collection](collection/README.md)
* [core/guid](guid/README.md)
* [core/IO](IO/README.md)
* [core/logging](logging/README.md)
* [core/threading](threading/README.md)

### 关于GO-NETCORE项目或此包的更多信息

- 前往 [go-netcore.net](https://doc.go-netcore.net) 了解更多。
