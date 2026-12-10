# GO-NETCORE 缓存组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/caching.svg)](https://pkg.go.dev/github.com/go-netcore/core/caching)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/caching)

## 设计

* [ICache](https://pkg.go.dev/github.com/go-netcore/core/caching#ICache) 定义同步与异步缓存操作。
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
