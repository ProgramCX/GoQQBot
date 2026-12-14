# 服务端接口

在消息处理函数中，可用 `Context` 直接回复当前会话。后台任务和独立服务可以使用 `api.Client`，无需建立事件连接。下表按 QQ 官方模块列出了对应的使用指南。

| 官方模块 | 使用指南 | SDK 支持的功能 |
| --- | --- | --- |
| 消息收发 | [消息收发概述](messages/README.md) | 构造消息，在单聊、群聊和频道中收发消息 |
| 消息类型 | [消息类型](messages/types/README.md) | 文本、Markdown、卡片、媒体及旧版 ARK |
| 消息交互 | [交互概述](messages/interactions/README.md) | 按钮、文本交互、回调路由和 ACK |
| 富媒体消息 | [上传概述](messages/rich-media/README.md) | URL 上传、本地分片上传及底层分片步骤 |
| 图片素材管理 | [Markdown 图片素材](messages/material-management.md) | 准备、传输、确认、查询、复用和删除 |
| 机器人 | [机器人接口](robot/README.md) | 资料、分享链接、全局菜单与指令面板管理 |
| 群聊管理 | [群聊管理](group-management/README.md) | 资料、成员、禁言、黑名单、申请和审批策略 |
| 频道管理 | [频道管理](channel-management/README.md) | 频道、子频道、成员、身份组、权限和内容管理 |



## 按任务选择调用方法

按处理函数或后台服务的需求选择方法。

| 需求 | 入口 |
| --- | --- |
| 回复当前消息 | `ctx.ReplyText`、`ctx.Reply`、`ctx.SendReply` |
| 在后台回复指定的消息或事件 | `client.SendReply` 与 `message.ReplyTarget` |
| 主动发送消息 | `client.SendMessage`，平台检查主动消息资格 |
| 上传文件并由应用保存结果 | `client.UploadFile`、`client.UploadMarkdownImage` |
| 调用尚未封装的接口 | [原始 API 扩展](../advanced/raw-api.md) |

## 注意事项

- 使用已封装的接口时，请先确认机器人拥有对应权限。涉及消息显示的功能可以在 QQ 客户端中测试。
- `Client.Request` 可调用原始路径。各模块提供哪些请求结构、响应结构和参数校验，请查阅对应页面。

## 另请参阅

[API 调用、超时与自定义 HTTP 客户端](../getting-started/api-calls.md) · [SDK 覆盖范围](../reference/coverage.md) · [QQ 官方服务端接口导航](https://bot.q.qq.com/wiki/develop/api-v2/)
