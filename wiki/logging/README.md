# 日志与错误处理

为 Bot 配置日志器后，可以选择日志的输出位置、格式和级别。日志文件由应用创建和关闭。

| 要完成的操作 | 参考文档 |
| --- | --- |
| 将日志写入文件或同时写入控制台 | [写入日志文件](write-log.md) |
| 输出结构化 JSON 日志，动态调整日志级别 | [写入日志文件：格式与级别](write-log.md#格式与级别) |
| 捕获处理函数返回的错误及 panic | [错误处理](errors.md) |
| 检查平台错误码及 TraceID | [错误处理：平台错误](errors.md#平台错误) |

需要在事件处理失败时更新指标或发送告警，可通过 `WithErrorHandler` 注册回调。是否输出日志不影响该回调。

## 注意事项

- SDK 默认不输出日志，不创建日志文件，也不修改 `slog.Default()`。
- `WithLogger` 只影响当前 Bot。其他机器人实例和独立的 `api.Client` 不受影响。
- 启用 SDK 日志后，故障日志默认只记录元数据。字段包括事件类型、处理阶段、是否 panic、API 状态、错误码和 TraceID。
- 业务文本、原始载荷、panic 值和堆栈可能含有敏感信息。请根据应用需要决定是否记录这些内容。

## 另请参阅

[快速开始](../getting-started/quick-start.md) · [运行与关闭](../getting-started/lifecycle.md) · [官方 API 错误及全链路追踪](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html)
