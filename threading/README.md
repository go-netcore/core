# GO-NETCORE 伪线程与异步任务

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/threading.svg)](https://pkg.go.dev/github.com/go-netcore/core/threading)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/threading)

## 模型

`threading` 在 goroutine 上封装状态、等待、延续和取消能力：

* `Thread` 是显式创建的执行体，不自动进入线程池。
* `Task` 与 `TaskAny[T]` 是异步任务，用户委托进入全局伪线程池执行。
* 全局池不限制活跃并发，只复用空闲执行器；默认最多缓存 `4096` 个空闲 worker，空闲回收默认 `3600` 秒。
* `NewThreadQueueLocal` 只提供区域并发配额；正数上限不得小于 `8`，队列容量默认 `0`（额度用尽立即拒绝）。
* `SetWorkPoolReleaseInterval` 会把小于 `300` 秒的值提升为 `300` 秒。

## 伪线程

```go
var thread threading.Thread = threading.NewThreadParameterizedA2(func(num int, text string) {
    for i := 0; i < num; i++ {
        fmt.Printf("%s %d\n", text, i)
        time.Sleep(time.Second)
    }
})

thread.StartParameterized(func(err error) {
    if err != nil {
        fmt.Printf("thread failed: %v\n", err)
    }
}, 5, "work")

thread.Join(-1) // 负数表示无限等待
```

## 异步任务

```go
task := threading.RunTaskA1(func(message string) {
    fmt.Println(message)
}, nil, "hello")
task.Wait()

result := threading.RunTaskF11(func(n int) int {
    return n * 2
}, nil, 21).Result()
fmt.Println(result) // 42
```

`NewTask*` 创建但暂不启动任务，`RunTask*` 创建后立即启动。取消令牌可以为 `nil`。任务状态可通过 `TaskStateOf` 和 `TaskErrorOf` 读取。

## 取消令牌

```go
source1 := threading.NewCancellationTokenSource()
source1.Token().Register(func(states []any) {
    fmt.Printf("%v canceled\n", states[0])
}, "source1")

source2 := threading.CreateLinkedTokenSource(source1.Token())
source2.Token().Register(func(states []any) {
    fmt.Printf("%v canceled\n", states[0])
}, "source2")

source1.Cancel()
```

取消回调按注册顺序执行；链接令牌会接收父令牌的取消信号。长时间存活的回调应使用 `RegisterDisposable` 并显式反注册。

取消回调不进行 panic 隔离。在已取消 token 上再次调用 `Register` 或 `RegisterDisposable` 时，回调会立即同步执行；若回调发生 panic 且调用方未捕获，进程会崩溃。

## 信号量

```go
var signal threading.EventWaitHandle = threading.CreateEventWaitHandle(threading.Auto)
signal.Set()

if <-signal.WaitOne(1000) {
    fmt.Println("signaled")
}
```

自动模式在成功等待后复位；手动模式保持信号状态。必须接收 `WaitOne` 返回的 channel，以释放等待者。

## 局部并发限制

```go
local := threading.NewThreadQueueLocal(256, 0)
local.SetQueueCapacity(1024)
defer local.Close()

if !local.QueueWorkItem(work, catch, states...) {
    // 活动额度与队列均已满，由调用方执行降级或拒绝策略
}
```

`Close` 只拒绝新的本地任务，已运行和已排队的任务继续完成，不会停止共享全局池。`Stats` 返回活跃额度、排队数、拒绝数等一致性快照。
