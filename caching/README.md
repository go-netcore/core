# GO-NETCORE 缓存组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/caching.svg)](https://pkg.go.dev/github.com/go-netcore/core/caching)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/caching)

## 设计

`core/caching` 提供最薄的字节缓存抽象，只负责基础存取、过期和淘汰，不承担业务语义：

* [ICache](https://pkg.go.dev/github.com/go-netcore/core/caching#ICache) 只操作 `[]byte`，不负责对象序列化、反序列化或业务数据格式。
* 不替业务决定“未命中是否异常”，也不负责回源、日志或告警策略。
* 缓存是 best-effort 能力：未命中、键不存在、空值或底层存储异常在接口层都表现为“没有可用值”或“无操作”，不打扰调用方。
* 不提供分布式锁、事务、强一致性或跨实例协调，不能作为唯一可靠存储。

## 接口约定

* `Get` 返回 `nil` 表示没有可用值。未命中、条目过期、空值和后端异常在接口层不做区分；调用方应显式判断 `nil` 或 `len(value) == 0`。
* `Set`、`Refresh`、`Remove` 是 best-effort 的无返回值操作，调用方不能据此确认数据已经持久化、刷新成功或删除成功。
* 接口不提供“命中状态”标志；空数组是否按未命中处理由调用方或包装层决定。
* `ICache` 不接收 context 或 deadline。异步方法的 `CancellationToken` 只控制任务调度和开始前取消，不能保证中断已经开始执行的缓存调用。
* 具体缓存实现必须自行负责连接池、读写超时、重连和并发安全；调用方不能依赖 `ICache` 传播超时，也不能假设阻塞调用会被取消。

## 调用方包装层职责

业务代码通常应在 `ICache` 之上再包一层，集中处理：

* 显式判空：读取后检查 `nil` 或空数组，再决定回源数据库、返回默认值或记录日志。
* 统一封装：把序列化、过期策略、空值兜底、异常降级、重试或熔断收拢在包装层。
* 监控：命中率、延迟和异常次数由包装层或具体实现自行埋点，`ICache` 不统计。
* Key 规范：环境、租户、业务域和版本号应编码进 key，避免多环境混用而不报错。

需要区分空数组和未命中的业务，应把该判断放在包装层；不要把缓存内容当作权威数据源。

## 实现者职责

* 后端故障（连接失败、网络错误、存储超时等）应在实现内部处理，例如记录日志或指标后返回 `nil`/执行无操作，不应向调用方返回错误或把可恢复故障作为 panic 抛出。
* 参数和配置错误仍应在配置阶段或调用前校验；例如 `MemoryCache` 对同时设置绝对过期和滑动过期会 panic。
* 实现内部若使用 goroutine，应确保异常不会从内部 goroutine 逃逸并导致进程崩溃。
* 实现只按传入 key 存取，不解析或拼接业务 key；key 规范由上层包装负责。
* 有状态消费者（例如 `session`）需要明确：缓存不可用时会被视为未命中，可能重建或轮换会话；缓存写入静默失败也无法在接口层确认。这类消费者依赖具体实现的可靠性和超时配置。

## MemoryCache

* [MemoryCache](https://pkg.go.dev/github.com/go-netcore/core/caching#MemoryCache) 是并发安全的内存实现，按条目数限容并使用 LRU 淘汰。
* 默认最大条目数为 `10000`；后台清理默认每分钟执行一次。清理间隔为 `0` 时使用默认值，为负数时关闭后台清理。
* `Get` 和 `Set` 会复制 `[]byte`，调用方修改返回切片或输入切片不会污染缓存内部数据。
* 过期策略支持绝对时间、相对当前时间和滑动过期；绝对过期与滑动过期不能同时设置。
* 当前只限制条目数量，不限制值占用的总字节数；大对象缓存应由调用方另行限制。

## 示例

```go
cache := core.New[*caching.MemoryCache](10_000)
defer cache.Dispose()

cache.Set("key", []byte("value"), caching.Options{
    SlidingExpiration: time.Minute,
})

value := cache.Get("key")
```

异步方法把操作提交到 `core/threading` 的全局任务池执行；调用方仍需根据业务负载配置超时、取消和上游限流。
