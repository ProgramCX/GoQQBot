# 常见问题

机器人没回复、文件传不上去，或消息在手机和电脑上显示不一样时，可以按下面的问题逐项排查。

## 群里 @机器人后没有回复

确认平台已开放群聊权限，并[订阅对应事件](../getting-started/events/README.md)。实际 @ 机器人，再发送 `/hello` 或示例支持的命令。

- `OnCommand` 依次接收命令、事件类型和处理函数。
- `OnMessage` 依次接收事件类型和处理函数。
- 普通群 @ 命令使用 `GROUP_AT_MESSAGE_CREATE`。

SDK 默认不输出日志。请先按[日志指南](../logging/README.md)配置日志。运行 `media` 示例时，还可以启用 `-debug-events`，根据下列日志判断问题发生在哪个阶段：

- 是否收到事件。
- 事件有没有交给对应的处理函数。
- 失败发生在上传还是发送。

## 为什么会提示“没有默认消息处理函数”，或收不到命令以外的消息

只注册 `/hello` 时，图片、普通文字和其他命令不会交给它处理。要接收这些消息，可以注册 `OnMessage` 或 `OnAnyMessage`。同时注册多个处理函数时，先查[事件路由](../getting-started/events/routing.md)里的匹配顺序和旧版默认处理规则。

## 菜单提示缺少 `-image-file`

`-image-file` 是启动参数。添加该参数并重新启动示例，再点击本地图片上传按钮。测试 URL 上传时，使用启动参数 `-image-url`。完整命令见[示例启动参数](../examples/README.md)。

## URL 上传超时，本地文件上传却成功

通过 URL 上传时，QQ 服务器会先下载文件。请查看 `APIError` 中的状态、错误码和诊断信息，再决定是否改用[本地分片上传](../server-api/messages/rich-media/multipart-upload.md)。

测试中遇到过以下两种错误。排查时，请对照[官方错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)和 QQ 本次返回的诊断信息。

- `40034003` 表示富媒体文件上传超时。
- `40093007` 表示富媒体文件下载失败。



## 按钮布局超限或群聊不能自动发送

默认两列最多 10 个按钮（5 行 × 2 列）。放 14 个按钮可设 `Columns(3)`（5 行 × 3 列），也可分页。

在支持自动发送的单聊中，使用 `AutoSend()` 后，点击按钮即可发送命令。在群聊中，点击按钮默认只会把命令填入输入框。更多用法见[按钮指南](../server-api/messages/interactions/buttons.md)。

## 图片在电脑显示，在手机只看到替代文字

先检查图片来源和消息类型，再确认 Markdown 中填写的图片宽高是否正确。SDK 可以读取图片尺寸，也提供了 `WithDimensions`。删除素材前，请在各个客户端上检查显示效果。

操作步骤见[素材管理](../server-api/messages/material-management.md)。

## `msg_id`、`event_id`、`REFIDX`、交互 ID 怎么选

按操作选择来源、引用索引或发送结果 ID。

| 标识 | 用法 |
| --- | --- |
| 当前消息 `d.id` | 普通消息被动回复的 `msg_id` |
| 外层事件 `id` | 允许事件回复的 `event_id` |
| 交互事件中的 `d.id` | 调用 `AckInteraction` 时传入这个 ID，确认收到交互事件 |
| `msg_idx` 或发送结果中的 `ext_info.ref_idx` | 在回复中引用消息时，将索引作为参数传给 `Reference` |
| 机器人发送结果 `ID` | 撤回刚发送的机器人消息 |

字段对应关系见[引用与撤回](../server-api/messages/reference-and-recall.md)。

## 可以给所有 API 自动加重试吗

SDK 默认关闭重试。可以通过 [`api.WithGETRetries`](../getting-started/api-calls.md) 为无请求体的 GET 查询设置重试次数。QQ 只允许在令牌失效后刷新重试，或对指定范围的服务端错误进行有限次数的退避重试。

写入结果不明确时，请先查询操作状态。重试被动消息时，复用原来的 `msg_id` 和 `msg_seq`。错误分支见[错误处理](../logging/errors.md)。

## 注意事项

- 普通 `@机器人` 文本不会触发 QQ 的真实艾特。`GROUP_MESSAGE_CREATE` 仅用于已获批且实际下发的全量事件。
- 日志记录完整载荷或凭证会泄露敏感信息。
- QQ 能否及时下载文件，取决于源站能否访问、网络状况、源站的响应方式和文件处理耗时。延长本机的 HTTP 超时时间未必能解决 QQ 下载超时的问题。URL 上传失败后，SDK 不会自动下载文件再上传。如果应用自行下载，请明确允许访问的地址、文件大小上限、超时时间、重试条件和次数。
- QQ 的键盘最多有 5 行，每行最多放 5 个按钮。SDK 不会丢弃按钮或自动增加列数。如果当前会话不支持指定的操作提示，使用 `.Strict()` 会返回错误。即使按钮改为只把命令填入输入框，原有权限限制也不变。
- `file_info` 与 Markdown 素材引用不可互换。HTTP 请求成功后，仍需在不同版本的手机 QQ 上检查显示效果。
- 撤回消息时请使用消息 ID。引用索引可能变化，不适合长期追踪原消息。
- 请求超时时，QQ 可能已经完成发送、上传或审批。SDK 不会自动重试发送消息或上传文件的 POST 请求。如果函数同时返回了结果和错误（err 不为 nil），可能是请求已成功，但 SDK 未能解析响应。直接重试可能导致同一操作执行两次。

## 另请参阅

[事件路由](../getting-started/events/routing.md) · [错误处理](../logging/errors.md)
