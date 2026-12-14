# 业务接入与扩展

回复当前事件、在后台调用 QQ API 和单独构造消息各有对应的用法。

- 常规回复使用 `Context`。
- 独立后台服务使用 `api.Client`。
- 只构造消息时使用 `message`。

SDK 的公开包提供了以上方法，可以搭配使用。

- [将机器人接入业务服务](business-integration.md)。处理函数负责收发消息，你的服务负责处理业务规则和保存数据。
- [调用未封装的官方接口](raw-api.md)。配置认证、URL 编码、自定义响应模型和消息字段。
- [测试消息发送](testing.md)。用测试客户端模拟 QQ 的响应，让单元测试在本地运行。
- [运行示例程序](../examples/README.md)。用真实机器人验证客户端行为。

## 注意事项

遇到 SDK 还没封装的接口时，你可以在程序中按需直接调用。现成的方法见[覆盖范围](../reference/coverage.md)。

## 另请参阅

[API 调用指南](../getting-started/api-calls.md)
