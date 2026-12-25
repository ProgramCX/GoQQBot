# 管理群聊

通过 `group.NewClient` 查询群资料、管理成员、设置禁言和审批入群申请。群聊管理客户端复用已有 `api.Client` 的认证和 HTTP 配置，可用于事件处理函数和后台服务。收发消息请看[群聊消息收发](../messages/group/README.md)。

## 配置事件订阅

### 使用 WebSocket

将需要的订阅项添加到 `config.yaml` 现有的 `connection.websocket.intents` 列表中，保留已有的其他订阅。保存配置后重启机器人。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - GROUP_MEMBER_EVENT
      - GROUP_AND_C2C_EVENT
```

[各 Intent 对应的事件](../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 `GROUP_JOIN_REQUEST`，以及「群事件」里的 **群用户添加**（`GROUP_MEMBER_ADD`）和 **群用户移除**（`GROUP_MEMBER_REMOVE`），然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../getting-started/events/webhook.md)

## 按操作查找 SDK 方法

| 任务 | SDK 方法 |
| --- | --- |
| [获取群基本信息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_info.get.html) | `GetInfo` |
| [获取机器人群内状态](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_bot_state.get.html) | `GetBotState`，若还要查询管理员权限，请用 `GetBotStateDetails` |
| [查询群公告列表](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_announces.get.html) | `ListAnnouncements` |
| [查询禁言状态](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.get.html) | `GetMuteSettings` |
| [设置成员禁言](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.post.html) | `SetMemberMutes` |
| 查询或移除成员、管理黑名单 | [群成员管理](members.md) |
| 入群申请和自动审批 | [入群审批](join-requests.md) |

## 获取当前群标识

在群消息处理函数中，可从 `ctx.Message()` 的结果读取 `GroupOpenID`，也可调用消息的 `ConversationID()`。将群 OpenID 传给管理方法即可。后台服务也可以从业务记录读取群 OpenID。

`GetInfo` 返回群主的 `OwnerOpenID`，并在 QQ 提供时返回 `OwnerUnionOpenID` 和 `UnionGroupOpenID`。每个应用 ID 每秒最多查询 30 次群资料。[官方群基本信息接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_info.get.html)

## 查询公告和管理员权限

用 `PageOptions.Cursor` 传入上一页的 `NextCursor`。首次查询传空字符串，返回的 `NextCursor` 为空时已到末页。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/api/group"
)

func ReadAnnouncements(ctx context.Context, client *api.Client, groupOpenID, cursor string) (*group.AnnouncementPage, error) {
	return group.NewClient(client).ListAnnouncements(ctx, groupOpenID, group.PageOptions{Cursor: cursor})
}

func ReadBotPermissions(ctx context.Context, client *api.Client, groupOpenID string) (*group.BotStateDetails, error) {
	return group.NewClient(client).GetBotStateDetails(ctx, groupOpenID)
}
```

从结果的 `Announces` 逐条读取公告内容。QQ 按发布时间倒序返回公告，并把入群须知放在首页最前面。

| 字段 | 用途 |
| --- | --- |
| `Type` | `group.AnnouncementNotice` 表示群公告，`group.AnnouncementInstruction` 表示入群须知 |
| `Content` | 公告或入群须知的正文 |
| `PublishTime` | QQ 返回的公告发布时间，采用 RFC3339 格式 |
| `Pinned`、`ReadCount` | 是否置顶及已读人数。入群须知对应 `false` 和 `0` |
| `PublisherOpenID`、`PublisherName` | 发布人的群成员标识及昵称 |
| `Images` | QQ 返回的图片 URL 列表 |
| `NextCursor` | 查询下一页时传入的游标。空字符串表示已到最后一页 |

`ReadBotPermissions` 返回的 `BotStateDetails` 包含机器人角色、主动消息开关和接收范围。逐项读取 `AdminPermissions` 的 `Permission` 和 `GroupAuthorized`，即可判断群主是否授权对应操作。

| SDK 权限常量 | QQ 返回的权限值 | 获得权限后可以执行的操作 |
| --- | --- | --- |
| `message.BotPermissionRemoveMember` | `remove_member` | 调用 `group.Client.RemoveMembers` 将成员移出群聊 |
| `message.BotPermissionRecallOthersMessage` | `recall_others_message` | 调用 `Context.Recall` 或 `Client.RecallMessage` 撤回其他成员发送的消息 |
| `message.BotPermissionAtAllMembers` | `at_all_members` | 用 `text.AtEveryone()` 在群消息中提及所有成员（[@全体成员](../messages/interactions/text.md#艾特群内全体成员)） |

如果只需查询机器人的基本状态，仍可使用原有的 `GetBotState`。

## 接收群状态与权限变更

使用 `OnEvent` 注册下表的事件。WebSocket 使用 `GROUP_AND_C2C_EVENT`，Webhook 按事件名勾选所需事件。

| 事件 | 解析事件的方法 | 要检查的字段 |
| --- | --- | --- |
| `GROUP_BOT_PROACTIVE_MSG_CHANGE` | `ctx.GroupBotProactiveMsgChange()` | `PreviousAllowProactiveMsg` 和 `AllowProactiveMsg` [官方事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_proactive_msg_change.html) |
| `GROUP_BOT_RECV_SCOPE_CHANGE` | `ctx.GroupBotRecvScopeChange()` | `PreviousReceiveMessageSetting` 和 `ReceiveMessageSetting` [官方事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_recv_scope_change.html) |
| `GROUP_MEMBER_ROLE_CHANGE` | `ctx.GroupMemberRoleChange()` | `PreviousMemberRole`、`MemberRole` 和 QQ 随事件提供的 `AdminPermissions` [官方事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_role_change.html) |
| `GROUP_BOT_PERMISSION_CHANGE` | `ctx.GroupBotPermissionChange()` | `Changes` 中各项权限和变更后的 `Enabled` [官方事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_permission_change.html) |

`ctx.GroupRobotChange()` 解析 `GROUP_ADD_ROBOT` 和 `GROUP_DEL_ROBOT`。如果 QQ 下发了跨应用群标识，机器人加入或退出群聊的事件以及 `ctx.GroupMemberChange()` 的成员加入或退出事件都可读取 `UnionGroupOpenID`。

## 回复机器人入群和接收范围变更事件

根据[QQ 群消息接口文档](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)，`GROUP_ADD_ROBOT` 和 `GROUP_BOT_RECV_SCOPE_CHANGE` 均支持事件回复。收到事件后，可以调用 `ctx.ReplyText` 或 `ctx.Reply`。SDK 用事件数据中的 `group_openid` 确定目标群，并将事件最外层的 `id` 填入 `event_id`。缺少群标识或事件 ID 时，SDK 返回 `types.ErrInvalidReplyContext`。

2026-12-25 实测中，机器人重新加入测试群后收到了 `GROUP_ADD_ROBOT` 事件，群内也显示了 `ctx.ReplyText` 发送的回复。

测试群管理员先后两轮更改并恢复消息接收范围，机器人收到了全部四次 `GROUP_BOT_RECV_SCOPE_CHANGE` 事件。三次通过 `ctx.ReplyText` 回复，一次通过 Go 标准库直接调用群消息接口，QQ 均返回 `40034027`（该事件不支持回复消息）。详见[群事件实测记录](../../../examples/suggestions/README.md)。

[群消息发送接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)还允许回复群内的 `INTERACTION_CREATE` 事件。回复交互消息和发送 ACK 的用法见[按钮回调](../messages/interactions/button-callbacks.md)。

## 注意事项

- QQ 平台检查管理员身份、接口白名单、操作次数和业务资格。
- 只有已加入白名单的机器人才能查询群公告。QQ 默认每页 10 条，最多 50 条。[官方群公告列表接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_announces.get.html)
- 群 OpenID、QQ 群号和频道 `guild_id` 分别标记不同对象。调用时按接口选择标识。
- 普通群消息使用 `GROUP_AND_C2C_EVENT`。频道成员事件使用 `GUILD_MEMBERS`。两项订阅都无法代替群成员事件订阅。
- `GetMuteSettings` 可读取全员禁言配置。`SetMemberMutes` 每次最多提交 20 项成员禁言操作。QQ 要求机器人具有群管理员身份，且单次禁言时长不超过 30 天。

## 另请参阅

[官方入群申请事件及 intent](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_join_request.html) · [原始 API 扩展](../../advanced/raw-api.md) · [SDK 覆盖范围](../../reference/coverage.md) · [运行群聊验收示例](../../examples/README.md#在-qq-群运行验收菜单)
