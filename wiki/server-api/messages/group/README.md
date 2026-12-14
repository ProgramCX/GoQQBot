# 收发群聊消息

QQ 分别推送群里 @机器人的消息和群全量消息。请按已有权限订阅相应事件。收到这两类消息后，可以用同一个方法回复。

## 事件与用途

| 事件 | 用途 |
| --- | --- |
| `GROUP_AT_MESSAGE_CREATE` | 接收群成员 @机器人时发送的消息 |
| `GROUP_MESSAGE_CREATE` | 获准后接收群内的全部消息 |

## 共用业务函数

将下面的函数同时注册到单聊与群聊消息类型。

```go
package guide

import "github.com/ProgramCX/GoQQBot/shared/types"

func ReplyShared(ctx *types.Context) error {
	return ctx.ReplyText("当前会话的业务处理已完成。")
}
```

SDK 根据上下文选择群消息的请求路径并填写 `group_openid`。从后台发送群消息时，请用 `message.Target{Scene: message.SceneGroup, ID: groupOpenID}` 指定目标群聊。

## 群消息权限和标识的使用限制

这两个 OpenID 的用途不同。`group_openid` 标识群会话，`member_openid` 标识当前场景的用户。

## 注意事项

- 如需接收群内的全部消息，请先向 QQ 申请权限，再订阅相应事件。
- 群会话和成员的 OpenID 分别不同于普通群号和 QQ 号。
- [群管理](../../group-management/README.md)和发送群消息分别使用不同的接口。群管理客户端提供禁言和成员移除等专用方法。

## 另请参阅

[接收群聊消息](receive.md) · [发送群聊消息](send.md) · [官方群 @消息事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html) · [官方群全量消息事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_message_create.html)
