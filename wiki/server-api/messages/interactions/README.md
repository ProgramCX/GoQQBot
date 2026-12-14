# 使用消息交互

按钮和可点击指令都能触发业务操作。要用哪个处理函数，取决于用户点击之后会发生什么。

| 用户点击后的效果 | 如何配置 | 如何接收 |
| --- | --- | --- |
| 将命令填入输入框 | `button.Command` | 用户发送命令后，调用通过 `OnCommand` 注册的处理函数 |
| 在单聊中直接发送命令 | `Command(...).AutoSend()` | `OnCommand` 注册的处理函数 |
| 点击后通知服务端 | `button.Callback` | `OnButton` 或 `OnInteraction` |
| 打开网页或平台支持的应用链接 | `button.Link` | 客户端跳转，不产生按钮回调 |
| 正文内可点击命令 | `text.Input`、`text.Enter` | 用户发送命令后，调用通过 `OnCommand` 注册的处理函数 |
| 快捷菜单操作 | 在 QQ 平台配置菜单 | `OnMenu` |

## 配置事件订阅

### 使用 WebSocket

将需要的订阅项添加到 `config.yaml` 现有的 `connection.websocket.intents` 列表中，保留已有的其他订阅。保存配置后重启机器人。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - GROUP_AND_C2C_EVENT
      - INTERACTION
```

[各 Intent 对应的事件](../../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 `INTERACTION_CREATE`（互动事件），然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../../getting-started/events/webhook.md)

## 按任务阅读

- [发送按钮、布局和权限](buttons.md)
- [处理按钮回调与确认事件](button-callbacks.md)
- [艾特用户、可点击文字和系统表情](text.md)
- [接收快捷菜单回调，了解指令面板的适用范围](menus-and-panels.md)

## 交互与消息的区别

消息回复发给用户，ACK 发给 QQ。对于需要确认的交互，请先检查用户权限，再根据处理结果选择响应码并及时发送 ACK。耗时的工作可以随后处理。

每个互动事件只选择一个处理函数。

- 先找匹配具体按钮或菜单 ID 的处理函数。
- 再找匹配事件类型的处理函数。
- 最后使用 `OnEvent(message.INTERACTION_CREATE, ...)`。

在仓库根目录运行下面的示例，就可以在 QQ 里试用这些互动功能。

```sh
go run ./examples/interactions -config config.yaml
```

在单聊发送 `/interact`。群聊按平台要求艾特机器人后发送同一命令。

## 注意事项

- 请在 QQ 平台申请权限、配置菜单并订阅所需事件。
- 请在 QQ 客户端检查按钮显示效果、平台权限和不同版本的兼容性。

## 另请参阅

[消息收发](../README.md) · [QQ 官方：消息交互概述](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/overview.html) · [QQ 官方：互动事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html)
