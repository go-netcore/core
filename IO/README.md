# GO-NETCORE I/O 组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/IO.svg)](https://pkg.go.dev/github.com/go-netcore/core/IO)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/IO)

## 概述

本包定义 GO-NETCORE 使用的 I/O 流抽象，并在标准库 `io` 的基础上补充异步、超时和文件监听能力，主要包含：

* `Stream`、`StreamBase`：流接口与默认实现。
* `FileWatcher`：按轮询间隔检测文件变更，支持 `Watch`、`Unwatch`、`Stop`。
* `SignalMonitor`：将可捕获的进程信号投递给回调，可通过取消令牌停止。

> 本包主要供框架内部使用，不属于稳定的终端用户 API。业务代码若只需要标准 I/O，应优先使用 Go 标准库。
