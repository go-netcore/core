# GO-NETCORE 唯一标识组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/guid.svg)](https://pkg.go.dev/github.com/go-netcore/core/guid)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/guid)

## GUID

`NewGuid()` 生成基于时间、机器标识、进程 ID 和递增序列的 16 字节标识。`NewGuidWithArray` 可将外部提供的 16 字节数组包装为不可变 GUID。

```go
id := guid.NewGuid()
plain := id.ToString()              // 32 位十六进制字符串
microsoft := id.ToMicrosoftString() // 36 位微软风格字符串
```

示例：

* 普通格式：`66603ea538408780c79c47ddc57f548b`
* 微软风格：`66603ea5-3840-8780-c79c-47ddc57f548b`

## Snowflake

`NewSnowFlake(workerId, machineId)` 生成不可变 Snowflake 标识。`workerId` 与 `machineId` 必须在 `0` 到 `31` 之间；相同参数组合的生成过程并发安全且保持单调递增。

```go
id := guid.NewSnowFlake(1, 1)
value := id.ToUint64()
text := id.ToString()
```

> GUID 与 Snowflake 都用于标识生成，不是密码学安全随机数，不应直接用作访问令牌、密码或密钥。
