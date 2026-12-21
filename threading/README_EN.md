# GO-NETCORE pseudo-threads and asynchronous tasks

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/threading.svg)](https://pkg.go.dev/github.com/go-netcore/core/threading)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/threading)

## Execution model

`threading` adds state, waiting, continuation, and cancellation to goroutines:

* `Thread` is an explicitly created execution body and is not automatically placed in a pool.
* `Task` and `TaskAny[T]` are asynchronous tasks. Their delegates execute in the global pseudo-thread pool.
* The global pool does not cap active concurrency. It only reuses idle executors: up to `4096` idle workers are cached by default, and idle workers are reclaimed after `3600` seconds by default.
* `NewThreadQueueLocal` applies a regional concurrency quota. Positive limits must be at least `8`; queue capacity defaults to `0`, which rejects work immediately when no local lease is available.
* `SetWorkPoolReleaseInterval` raises values below `300` seconds to `300` seconds.

## Pseudo-thread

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

thread.Join(-1) // a negative timeout waits indefinitely
```

## Asynchronous tasks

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

`NewTask*` creates a task without starting it; `RunTask*` starts immediately. Cancellation tokens may be `nil`. Use `TaskStateOf` and `TaskErrorOf` to inspect terminal state and errors.

## Cancellation token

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

Cancellation callbacks run in registration order, and linked tokens receive cancellation from their parents. Long-lived callbacks should use `RegisterDisposable` and unregister explicitly.

Cancellation callbacks are not panic-isolated. Calling `Register` or `RegisterDisposable` on an already-cancelled token invokes the callback synchronously and immediately; if the callback panics and the caller does not recover it, the process terminates.

## Semaphore

```go
var signal threading.EventWaitHandle = threading.CreateEventWaitHandle(threading.Auto)
signal.Set()

if <-signal.WaitOne(1000) {
    fmt.Println("signaled")
}
```

Auto mode resets after a successful wait; manual mode remains signaled. Callers must receive from the channel returned by `WaitOne` so the waiter is released.

## Local concurrency limit

```go
local := threading.NewThreadQueueLocal(256, 0)
local.SetQueueCapacity(1024)
defer local.Close()

if !local.QueueWorkItem(work, catch, states...) {
    // Both the active quota and the queue are full; apply the caller's fallback policy.
}
```

`Close` rejects new local work while active and queued work continues to drain. It never stops the shared global pool. `Stats` returns a consistent snapshot of active leases, queued work, and rejection counters.
