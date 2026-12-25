# 单聊自动建议与群事件回复实机测试

请使用获授权的测试机器人和测试群。

## 准备

在仓库根目录按 [WebSocket 配置示例](../../config.websocket.example.yaml) 准备本地 `config.yaml`，订阅 `GROUP_AND_C2C_EVENT`。使用 Webhook 时，在 QQ 开放平台选择 `C2C_MESSAGE_CREATE`。测试群事件还需选择 `GROUP_ADD_ROBOT` 和 `GROUP_BOT_RECV_SCOPE_CHANGE`。

```sh
go run ./examples/suggestions -config config.yaml
```

## 单聊

向机器人发送 `/suggest`，检查建议的数量、文字和顺序。依次点击各项建议，确认 QQ 是否发送相应命令。每轮可重新发送 `/suggest` 返回菜单。

| 命令 | QQ 客户端预期表现 | 服务端核对项 |
| --- | --- | --- |
| `/suggest` | 正文下方显示三条命令 | 依次为 `/suggest-md`、`/suggest-stream`、`/suggest-wait` |
| `/suggest-md` | Markdown 标题下方显示两条建议 | 确认测试应用具备 Markdown 权限 |
| `/suggest-stream` | 正文显示一次，结束后出现两条建议 | 日志中的状态依次为 1、20 |
| `/suggest-wait` | 正文显示一次，建议生成后出现两条建议 | 日志中的状态依次为 1、11、20 |

两种流式回复的片段序号均从 0 开始逐次递增。另按[流式消息指南](../../wiki/server-api/messages/streaming.md)回归普通回复，确认状态 10 能正常结束消息。

## 单聊实测记录（2026-12-25）

QQ 客户端显示了 Markdown 标题和两条建议。两种流式回复（1 → 20、1 → 11 → 20）均显示完整正文和两条建议，日志确认各片段发送成功。

测试状态 11 时，使用 append 追加正文末尾的文字，接口返回成功，但客户端没有显示这部分文字。改用 replace 重发完整正文后，连续三次在状态 11 报错，未发送状态 20，具体原因尚未确定。最终通过的做法是先用状态 1 发完正文，再用状态 11 追加“正在生成建议”，最后用状态 20 发送建议。

## 群事件

默认只测试单聊。要测试群事件，请从测试机器人收到的群消息中取得 `group_openid`，停止示例，替换下方参数后重新启动。

```sh
go run ./examples/suggestions -config config.yaml -test-group "测试群的 OpenID"
```

1. 请管理员更改机器人的消息接收范围，确认群内收到“已收到消息接收范围变更事件。”，随后恢复原设置。恢复时也可能触发事件。
2. 在允许重新邀请机器人的测试群中，请管理员将机器人重新加入群聊，确认群内收到“已收到机器人入群事件。”。

## 群事件实测记录（2026-12-25）

| 事件 | 操作 | 接收和回复结果 |
| --- | --- | --- |
| `GROUP_ADD_ROBOT` | 将机器人重新加入原测试群 | 机器人收到事件，QQ 群内显示“已收到机器人入群事件。” |
| `GROUP_BOT_RECV_SCOPE_CHANGE` | 更改消息接收范围，再恢复原设置 | 机器人两次都收到事件，但 QQ 两次均拒绝回复，返回 `40034027`（该事件不支持回复消息） |

随后在同一测试群再次更改并恢复接收范围。更改时，测试程序通过 Go 标准库直接向 QQ 发送 HTTP 请求，恢复时调用 `ctx.ReplyText`。两次均使用本次事件最外层的 `id`，发送相同的文本。两次事件的 ID 长度均为 64 字节，处理时的系统时间与事件时间戳之差均为 0 秒（按整秒计算）。两次请求均返回 HTTP 400 和 QQ 错误码 `40034027`。

[QQ 群消息接口文档](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)将这两类事件都列为可回复事件。本次测试中，接收范围变更事件的回复结果与文档不符。

## 记录结果

逐项记录测试时间、QQ 客户端版本、接入方式、预期与实际表现。请求失败时记录 HTTP 状态、QQ 错误码和 TraceID。分享记录前请隐去令牌、用户和群标识及私人消息。

参阅 QQ 官方文档中的[单聊消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html)、[流式消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_stream_messages.post.html)和[群消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)。
