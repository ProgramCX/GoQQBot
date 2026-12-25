# 查找事件对应的 Intent

在 `connection.websocket.intents` 中填写订阅组名，注册处理函数时填写事件名。QQ 会在事件外层的 `t` 字段中给出具体的事件名。下表列出了 SDK 目前支持的全部 14 个订阅组。

| Intent 配置值 | 事件名 | 相关文档 |
| --- | --- | --- |
| `GUILDS` | `GUILD_CREATE`、`GUILD_UPDATE`、`GUILD_DELETE`、`CHANNEL_CREATE`、`CHANNEL_UPDATE`、`CHANNEL_DELETE` | [频道与子频道](../../server-api/channel-management/guilds-and-channels.md) |
| `GUILD_MEMBERS` | `GUILD_MEMBER_ADD`、`GUILD_MEMBER_UPDATE`、`GUILD_MEMBER_REMOVE` | [频道成员](../../server-api/channel-management/members-and-permissions.md) |
| `GUILD_MESSAGES` | `MESSAGE_CREATE`、`MESSAGE_DELETE` | [频道消息](../../server-api/messages/channel/README.md) |
| `GUILD_MESSAGE_REACTIONS` | `MESSAGE_REACTION_ADD`、`MESSAGE_REACTION_REMOVE` | [表态事件](../../server-api/messages/channel/reactions.md) |
| `DIRECT_MESSAGE` | `DIRECT_MESSAGE_CREATE`、`DIRECT_MESSAGE_DELETE` | [频道私信](../../server-api/messages/channel/messages.md) |
| `OPEN_FORUM_EVENT` | `OPEN_FORUM_THREAD_CREATE`、`OPEN_FORUM_THREAD_UPDATE`、`OPEN_FORUM_THREAD_DELETE`、`OPEN_FORUM_POST_CREATE`、`OPEN_FORUM_POST_DELETE`、`OPEN_FORUM_REPLY_CREATE`、`OPEN_FORUM_REPLY_DELETE` | [频道论坛事件](../../server-api/channel-management/content.md) |
| `AUDIO_OR_LIVE_CHANNEL_MEMBER` | `AUDIO_OR_LIVE_CHANNEL_MEMBER_ENTER`、`AUDIO_OR_LIVE_CHANNEL_MEMBER_EXIT` | [音视频成员事件](../../server-api/channel-management/content.md) |
| `GROUP_MEMBER_EVENT` | `GROUP_JOIN_REQUEST`、`GROUP_MEMBER_ADD`、`GROUP_MEMBER_REMOVE` | [官方入群申请](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_join_request.html) · [成员加入](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_add.html) · [成员退出](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_remove.html) |
| `GROUP_AND_C2C_EVENT` | `C2C_MESSAGE_CREATE`、`FRIEND_ADD`、`FRIEND_DEL`、`C2C_MSG_REJECT`、`C2C_MSG_RECEIVE`、`GROUP_AT_MESSAGE_CREATE`、`GROUP_ADD_ROBOT`、`GROUP_DEL_ROBOT`、`GROUP_BOT_PROACTIVE_MSG_CHANGE`、`GROUP_BOT_RECV_SCOPE_CHANGE`、`GROUP_MEMBER_ROLE_CHANGE`、`GROUP_BOT_PERMISSION_CHANGE` | [QQ 单聊](../../server-api/messages/c2c/receive.md) · [QQ群聊](../../server-api/messages/group/receive.md) · [群状态与权限](../../server-api/group-management/README.md#接收群状态与权限变更) |
| `INTERACTION` | `INTERACTION_CREATE` | [按钮与菜单回调](../../server-api/messages/interactions/button-callbacks.md) |
| `MESSAGE_AUDIT` | `MESSAGE_AUDIT_PASS`、`MESSAGE_AUDIT_REJECT` | [频道发送与审核](../../server-api/messages/channel/messages.md) |
| `FORUMS_EVENT` | `FORUM_THREAD_CREATE`、`FORUM_THREAD_UPDATE`、`FORUM_THREAD_DELETE`、`FORUM_POST_CREATE`、`FORUM_POST_DELETE`、`FORUM_REPLY_CREATE`、`FORUM_REPLY_DELETE`、`FORUM_PUBLISH_AUDIT_RESULT` | [论坛事件](../../server-api/channel-management/content.md) |
| `AUDIO_ACTION` | `AUDIO_START`、`AUDIO_FINISH`、`AUDIO_ON_MIC`、`AUDIO_OFF_MIC` | [音频事件](../../server-api/channel-management/content.md) |
| `PUBLIC_GUILD_MESSAGES` | `AT_MESSAGE_CREATE`、`PUBLIC_MESSAGE_DELETE` | [频道 @ 消息](../../server-api/messages/channel/README.md) |

要接收普通 QQ 单聊消息、群里 @机器人的消息和入群审批事件，可以使用以下配置。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - GROUP_AND_C2C_EVENT
      - GROUP_MEMBER_EVENT
```

## 迁移群消息接收开关事件

QQ 已将 `GROUP_MSG_RECEIVE` 和 `GROUP_MSG_REJECT` 合并为 `GROUP_BOT_RECV_SCOPE_CHANGE`。旧常量仅用于兼容已有代码。WebSocket 继续订阅 `GROUP_AND_C2C_EVENT`，Webhook 在平台勾选新的接收范围变更事件。处理函数的写法见[群状态与权限变更](../../server-api/group-management/README.md#接收群状态与权限变更)。

## 注意事项

- 请优先订阅当前需要且已获授权的事件，修改后重新连接。订阅未经授权的事件可能导致 WebSocket 鉴权失败。
- 上表按 WebSocket 协议的 Intent 总表区分频道全量消息和频道中 @机器人的消息。QQ 群全量消息事件 `GROUP_MESSAGE_CREATE` 也使用 `GROUP_AND_C2C_EVENT`，但需要另行向 QQ 申请权限。[官方QQ群全量事件说明](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_message_create.html)
- 配置 Intent 后还需注册处理函数。如果 SDK 只提供原始事件结构，可以通过 `OnEvent` 读取 `ctx.Payload.D`。Webhook 在 QQ 开放平台选择事件。

## 另请参阅

[官方 Intent 与下属事件完整表](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html#事件订阅intents) · [选择 WebSocket 或 Webhook](connection.md) · [注册处理函数](routing.md)
