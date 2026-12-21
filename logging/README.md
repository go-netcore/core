# GO-NETCORE 基础日志组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/logging.svg)](https://pkg.go.dev/github.com/go-netcore/core/logging)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/logging)

## 行为与默认值

* 提供 `DEBUG`、`INFO`、`WARNING`、`ERROR` 四个级别，默认全部启用。
* `IsEnabled`、`Log`、`LogPrefixedf`、`LogRecord` 对未知级别统一 panic。
* 默认输出到 `os.Stdout`，启用颜色，格式化缓冲区默认 `32 KiB`。
* `Logger` 并发安全；同一实例的写入通过互斥锁串行化。它是同步日志组件，写入较慢时会阻塞调用方。
* 格式化缓冲区通过 `sync.Pool` 复用，但不会把日志写入改造成异步队列。
* 无参数且不含 `%` 的纯文本 format 使用有界模板缓存（最多 256 条）跳过 `fmt` 解析。
* 首次配置或首次日志调用后配置不可变；之后的 `Ctor`、`CtorOptions` 不会覆盖已有配置。
* `LastError()` 返回最近一次写入失败的错误，便于监控日志后端异常。

## 配置示例

```go
options := logging.Options{}
options.Ctor()
options.SetLevel(logging.INFORMATION)
options.SetWriter(os.Stdout)
options.SetColor(false)

logger := &logging.Logger{}
logger.CtorOptions(options)
logger.Information("server started")
```

## 日志格式

`yyyy-MM-dd HH:mm:ss [LEVEL] message`

`LogCore(core.Type, LogLevel, format, args...)` 会在级别后附加调用类型信息，用于框架内部定位日志来源。示例：

```text
2025-07-24 16:38:01 [INFO] github.com/go-netcore/example - this is example log
```

`LogPrefixedf(LogLevel, prefix, format, args...)` 接受预计算前缀，并将前缀和消息一次写入复用缓冲区。空前缀不会输出分隔符。

`LogRecord(LogLevel, prefix, message []byte)` 用于已编码消息，跳过 `fmt` 解析并直接复制到复用缓冲区。适用于预先序列化的结构化日志或高频固定文本。

> 该组件优先保证简单、可预测和线程安全，不是高吞吐日志后端。高并发或强审计场景应接入专用日志系统。
