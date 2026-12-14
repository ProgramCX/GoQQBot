# GoQQBot 使用文档

用 GoQQBot 可以接收 QQ 机器人事件、回复消息，也可以在应用中使用按钮和富媒体。本文档对应当前仓库的源码，阅读时可对照查看。根据 `go.mod` 的要求，项目需要 **Go 1.24.4** 或更高版本。

目录按 [QQ 官方 API v2](https://bot.q.qq.com/wiki/develop/api-v2/) 划分，参考 [Gin 的使用文档](https://gin-gonic.com/zh-cn/docs/logging/write-log/)，每页讲清一项任务。各页通过示例说明 SDK 的用法，完整字段表见官方文档。

## 开始使用

1. [安装 SDK](getting-started/installation.md)，或通过 `replace` 引用本地 SDK 源码。
2. [运行第一个机器人](getting-started/quick-start.md)，选择 WebSocket 或 Webhook。
3. [注册命令与普通消息](getting-started/events/routing.md)，让不同类型的事件共用一个处理函数。
4. [发送 Markdown 和按钮](server-api/messages/interactions/buttons.md)，再接入自己的业务服务。

## 起步指南

按接入阶段查找配置和运行方法。

| 主题 | 页面 |
| --- | --- |
| 安装并启动机器人 | [安装](getting-started/installation.md)、[快速开始](getting-started/quick-start.md) |
| 获取访问凭证 | [Access Token 与凭证](getting-started/credentials.md) |
| API 调用指南 | [客户端、超时与错误](getting-started/api-calls.md) |
| 事件订阅与通知 | [概述](getting-started/events/README.md)、[WebSocket](getting-started/events/websocket.md)、[Webhook](getting-started/events/webhook.md) |
| SDK 配置与生命周期 | [配置参考](getting-started/configuration.md)、[运行与关闭](getting-started/lifecycle.md) |

## 服务端接口

根据会话类型、消息格式或管理任务查找接口。

| 官方模块 | 文档 |
| --- | --- |
| 消息收发 | [概述](server-api/messages/README.md)、[单聊](server-api/messages/c2c/README.md)、[群聊](server-api/messages/group/README.md)、[频道](server-api/messages/channel/README.md) |
| 消息类型 | [纯文本](server-api/messages/types/text.md)、[Markdown](server-api/messages/types/markdown.md)、[图文卡片](server-api/messages/types/cards.md)、[ARK](server-api/messages/types/ark.md) |
| 引用和撤回 | [消息索引、回复来源和撤回 ID](server-api/messages/reference-and-recall.md) |
| 接收富文本消息 | [图片、表情、ARKData、MsgElement 和 MessageScene](server-api/messages/rich-content.md) |
| 流式消息 | [按顺序更新单聊消息](server-api/messages/streaming.md) |
| 消息交互 | [概述](server-api/messages/interactions/README.md)、[按钮](server-api/messages/interactions/buttons.md)、[回调](server-api/messages/interactions/button-callbacks.md)、[文本交互](server-api/messages/interactions/text.md) |
| 富媒体消息 | [概述](server-api/messages/rich-media/README.md)、[单聊](server-api/messages/rich-media/c2c-upload.md)、[群聊](server-api/messages/rich-media/group-upload.md)、[分片步骤](server-api/messages/rich-media/multipart-upload.md) |
| 素材管理 | [Markdown 图片上传、复用、查询和删除](server-api/messages/material-management.md) |
| 机器人 | [资料与频道列表](server-api/robot/README.md)、[分享和事件](server-api/robot/sharing-and-events.md)、[菜单及指令面板](server-api/messages/interactions/menus-and-panels.md) |
| 群聊管理 | [概述](server-api/group-management/README.md)、[成员](server-api/group-management/members.md)、[入群审批](server-api/group-management/join-requests.md) |
| 频道管理 | [概述](server-api/channel-management/README.md)、[资料及子频道](server-api/channel-management/guilds-and-channels.md)、[成员与权限](server-api/channel-management/members-and-permissions.md)、[内容](server-api/channel-management/content.md) |

## 日志、业务接入和测试

完成接入后，可按业务需要查看以下页面。

- [日志概述](logging/README.md)、[写入日志文件](logging/write-log.md)、[错误与 panic](logging/errors.md)。
- [业务服务接入](advanced/business-integration.md)、[原始 API 与字段扩展](advanced/raw-api.md)、[测试消息发送](advanced/testing.md)。
- [运行示例并测试](examples/README.md)、[常见问题](faq/README.md)、[SDK 覆盖范围](reference/coverage.md)。

如果某个管理接口还没有现成的 SDK 方法，对应条目会给出官方文档或直接调用的示例。

## 文档维护

左侧导航来自 [_Sidebar.md](_Sidebar.md)。文档里的 Go 示例均可独立编译：

- `package guide` 示例可放入业务包。
- 标注完整程序的 `package main` 示例可单独运行。
- 示例从函数参数或本地配置中读取所需的值。

在仓库根目录运行下面的命令，检查链接和代码块。脚本会在临时模块中通过本地 `replace` 引用当前 SDK，再编译 Go 示例。

```sh
python wiki/_tools/check_docs.py
```

修改 SDK 前，请阅读 [Go SDK 开发规范](../.agents/rules/go-sdk.md)。使用 AI 辅助开发时，另请参阅 [AGENTS.md](../AGENTS.md)。历史核对记录见[接口覆盖记录](../docs/api-coverage.md)。

核对接口参数、事件字段和权限要求时，请查阅 [QQ 机器人官方文档（API v2）](https://bot.q.qq.com/wiki/develop/api-v2/)。平台近期的接口调整见[官方变更记录](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html)。

## 注意事项

- 测试前，请确认机器人已获授权且接口配额充足。消息通过 QQ 审核后，再检查客户端的显示效果。
- 运行检查脚本不会连接机器人或发送消息。要测试实际收发效果，请连接 QQ 机器人运行示例。

## 另请参阅

[文档风格指南](STYLE.md)
