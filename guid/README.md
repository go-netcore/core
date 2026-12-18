# GO-NETCORE 唯一标识组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/guid.svg)](https://pkg.go.dev/github.com/go-netcore/core/guid)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/guid)

## GUID

`NewGuid()` 生成 RFC 9562 UUID v7：前 48 位为 Unix 毫秒时间戳，随后包含版本位（7）、RFC 变体位及 74 位密码学安全随机数。

内部按 RFC 规范字节序保存；`Bytes()` 与 `NewGuidWithArray` 使用 `.NET Guid.ToByteArray()` 的二进制布局，可与 .NET 双向互通。

```go
id := guid.NewGuid()
plain := id.ToString()              // N 格式，32 位小写十六进制字符串
microsoft := id.ToMicrosoftString() // D 格式，36 位 .NET 默认字符串

parsed, ok := guid.TryParse(microsoft)
```

示例：

* N 格式：`01923f7e8a1b7012b456789abcdef011`
* D 格式：`01923f7e-8a1b-7012-b456-789abcdef011`

`TryParse` 支持 `N`、`D`、`B`、`P`、`X` 五种格式，忽略大小写及首尾空白；解析失败返回 `nil, false`。任意合法的 128 位值均可解析，不强制校验 UUID 版本与变体位。

## Snowflake

`NewSnowFlake(workerId, machineId)` 生成不可变 Snowflake 标识。`workerId` 与 `machineId` 必须在 `0` 到 `31` 之间；相同参数组合的生成过程并发安全且保持单调递增。

```go
id := guid.NewSnowFlake(1, 1)
value := id.ToUint64()
text := id.ToString()
```

> GUID 与 Snowflake 均用于标识生成，不应直接用作访问令牌、密码或密钥。UUID v7 的文本和二进制形式均暴露其 48 位时间戳。
