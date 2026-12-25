# SDK 覆盖范围

下表列出了 SDK 支持的功能和适用范围。本页已对照[QQ 官方变更记录](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html)中标注为 2026-12-18 的条目更新。单聊 Markdown 自动建议、两种流式回复和机器人入群事件回复均已通过实测。机器人能收到群消息接收范围变更事件，但回复时 QQ 返回 `40034027`。详见[实机测试指南](../../examples/suggestions/README.md)。

## 按官方模块查找

按官方分类查看实现情况和使用方法。

| 官方分类 | 实现情况 | 使用文档 |
| --- | --- | --- |
| 访问凭证与调用 | 客户端会缓存令牌，多个并发请求只需刷新一次。支持自定义 HTTP 客户端和可选的 GET 重试。 | [凭证](../getting-started/credentials.md)、[API 调用](../getting-started/api-calls.md) |
| 事件订阅与通知 | WebSocket 和 Webhook 共用事件路由和生命周期管理机制 | [事件接入](../getting-started/events/README.md) |
| 单聊、群聊消息 | 接收、回复、私聊回复群消息、显式调用接口主动发送消息、撤回、引用、媒体及单聊用户资料查询 | [消息收发](../server-api/messages/README.md) |
| 单聊流式消息 | 支持正文和自动建议。应用逐次发送片段，控制顺序并在中断后恢复 | [流式消息](../server-api/messages/streaming.md) |
| 消息类型和交互 | 消息构造、按钮、文本标签、回调和 ACK | [类型](../server-api/messages/types/README.md)、[交互](../server-api/messages/interactions/README.md) |
| 富媒体与图片素材 | 可通过 URL 上传，也可分片上传本地文件。Markdown 素材需单独上传。 | [富媒体](../server-api/messages/rich-media/README.md)、[素材](../server-api/messages/material-management.md) |
| 机器人资料、分享、菜单/面板管理 | 机器人详情、分享链接、全局菜单查询与更新、指令面板管理 | [机器人](../server-api/robot/README.md) |
| 群聊管理 | 资料、群公告、机器人状态与管理员权限、群状态事件、成员、禁言、黑名单、申请和审批策略 | [群聊管理](../server-api/group-management/README.md) |
| 频道消息和表态 | 接收、发送、撤回、私信会话、表态及审核 | [频道消息](../server-api/messages/channel/README.md) |
| 频道管理和内容管理 | 频道、子频道、成员、身份组、权限、日程、论坛和音频 | [频道管理](../server-api/channel-management/README.md) |

## 查看 QQ 客户端测试结果

2026-12-15 的 QQ 客户端测试反馈显示，本次新增且已执行的测试用例均已通过。由于当前应用缺少接口权限，查询群成员列表、成员详情和群黑名单时，QQ 返回了 `40012010`。公告、群状态事件、私聊回复限制、不同撤回结果和 @全体成员的测试步骤见[实机验收记录](../../examples/management/RELEASE-CHECK.md#api-更新验收对照)。

## 注意事项

- 上表对应当前仓库的源码。其他版本的可用方法见相应版本的 Go API。
- `GROUP_MEMBER_EVENT` 订阅群成员和入群申请事件。注册 `OnEvent` 后，仍需在接入配置中订阅相应事件。
- 部分生命周期事件不支持 `Context.Reply` 自动路由。此时按官方允许的来源填写 `ReplyTarget`。
- 频道发送兼容入口将 RFC3339 时间转换为 Unix 秒。[表态列表](../server-api/messages/channel/reactions.md)可直接使用平台返回的分页 cookie。
- 多层引用中，QQ 可能返回以 `TMP_` 开头的临时索引或文字摘要。SDK 原样保留这些数据，引用链可能不完整。
- QQ 有时会省略内置表情的图片 URL 或小程序的访问 URL。
- SDK 提供了设置 Markdown 图片尺寸的方法。示例可对照同一素材有尺寸与无尺寸的显示，具体表现随 QQ 客户端版本和素材而异。
- WebSocket 进度保存在内存中，恢复时可能重复投递。SDK 不提供持久化队列或跨进程去重，也不自动重试业务 POST。

- `WithField`、自定义事件名和 `Client.Request` 提供扩展入口。各模块是否提供专用方法与数据结构，见上表。

## 另请参阅

[详细接口核对表](../../docs/api-coverage.md) · [官方 API v2](https://bot.q.qq.com/wiki/develop/api-v2/) · [常见问题](../faq/README.md)
