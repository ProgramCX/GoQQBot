# 发送按钮

用 `message.Markdown(...).Buttons(...)` 就能在消息下方加按钮。下面的 `menu` 处理函数可以同时注册给群聊和单聊命令。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func menu(ctx *types.Context) error {
	return ctx.Reply(message.Markdown("## 操作菜单").Buttons(
		button.Command("帮助", "/help").AutoSend(),
		button.Callback("刷新", "refresh-data").ID("refresh").Primary(),
		button.Link("官网", "https://example.com"),
	))
}
```

点击命令按钮后，客户端默认将命令填入输入框。回调按钮需要注册 [按钮处理函数](button-callbacks.md)。链接按钮只在客户端跳转。

## 布局与标识

使用自动布局，或用 `Row` 自定义每行。

| 配置 | 含义 |
| --- | --- |
| `Buttons(...)` | 默认两列，按从左到右、从上到下排列 |
| `Columns(n)` | 设置自动布局的列数，可选 1 至 5 列 |
| `Row(...)` | 手动添加一行，适合每行按钮数量不同的布局 |
| `Keyboard(raw)` | 传入现有的 `interaction.Keyboard`，SDK 会复制一份 |
| `KeyboardTemplate(id)` | 使用已在 QQ 平台配置的键盘模板 |
| `ID(id)` | 指定固定的按钮 ID，方便 SDK 匹配回调 |

省略 ID 时，SDK 会给同一组按钮生成各不相同的 ID。需要用固定 ID 识别某个动作时，可显式设置。

在上面的处理函数中，可用以下表达式替换消息构造部分。

```text
message.Markdown("选择操作").
    Row(button.Command("帮助", "/help"), button.Command("绑定", "/bind ")).
    Row(button.Link("官网", "https://example.com"))
```

构造表达式不发送消息。将表达式传给 `ctx.Reply` 即可发送。`/bind ` 的末尾空格会保留。

## 样式、权限和二次确认

按操作用途选择样式、适用用户和确认方式。

| 方法 | 用途 |
| --- | --- |
| `Primary()`、`Style(style)` | 设置按钮样式 |
| `Visited(label)` | 设置点击按钮后显示的文字 |
| `Users(ids...)` | 允许指定平台用户使用 |
| `AdminOnly()`、`All()` | 管理员可用或所有人可用 |
| `Roles(ids...)` | 指定频道身份组 |
| `Group(id)` | 将回调按钮放进互斥分组 |
| `Confirm(text)` | 显示确认弹窗，沿用 QQ 默认的按钮文字 |
| `Confirmation(modal)` | 自定义 `interaction.ButtonModal` 的确认及取消标题 |
| `UnsupportedTips(text)` | 设置客户端无法展示按钮时的提示 |
| `ClickLimit(n)` | 设置旧平台字段 |

## 跨场景使用

为命令按钮选择操作方式。

- `AutoSend()` 请求客户端在用户点击后自动发送命令。
- `Prefill()` 请求客户端将命令填入输入框。
- `Reply()` 让发送的命令带原消息引用。
- `PickImage()` 请求客户端在单聊中打开图片选择器。
- `ChooseChannel()` 请求客户端在频道中打开频道选择器。

如果希望在当前会话不支持某个操作时让发送方法返回错误，可以加上 `Outgoing.Strict()`。

```text
message.Markdown("选择图片").Strict().Buttons(
    button.Command("选择图片", "/upload ").PickImage(),
)
```

链式方法每次返回一份新的配置。可以从同一份菜单模板改出多个版本，原模板不会变。高级字段可通过 `button.Raw`、`Keyboard` 或 [`WithField("keyboard", value)`](../../../advanced/raw-api.md) 传入。

## 注意事项

- 键盘最多五行，每行最多五个按钮。默认两列最多十个（5 行 × 2 列）。十四个按钮需要 `Columns(3)`（5 行 × 3 列最多十五个）。
- 布局超限时，`Build` 或发送方法会返回错误。SDK 不自动加列、丢弃按钮或拆成多条消息。
- `Buttons`、`Row`、原始键盘和模板键盘只能选一种。按钮显示文字最多十个字符。
- 客户端决定实际显示颜色。`Users` 接收平台用户标识，QQ 号码不适用。
- `Roles` 仅支持频道和频道私信。在群聊中发送限制频道身份组的按钮会返回错误。
- `Group` 仅适用于回调按钮。
- 确认正文最多四十个字符，不支持 HTTP(S) URL。确认和取消标题分别最多四个字符。
- 显示权限只决定谁能看到按钮。服务端仍需确认操作者的身份和访问目标资源的权限。
- `ClickLimit` 已弃用。需要防止同一操作重复执行时，由应用自行处理。
- 上述五种操作只适用于命令按钮。使用 `AutoSend` 时，单聊支持点击后自动发送命令，群聊和频道则只将命令填入输入框。
- 如果当前会话不支持自动发送、选择图片或选择频道，SDK 会移除相应的提示，保留填入输入框的命令。
- 原始键盘中的已知提示字段也受场景规则约束。SDK 保留未知扩展字段，并校验已知的不合法组合。

## 另请参阅

[按钮回调与 ACK](button-callbacks.md) · [文本交互](text.md) · [QQ 官方：单聊发送 keyboard 字段](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html) · [QQ 官方：群聊发送 keyboard 字段](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)
