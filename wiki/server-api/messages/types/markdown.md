# 发送 Markdown

Markdown 适合排版菜单、查询结果和图文说明。在 QQ 单聊和群聊中使用自定义 Markdown 无需申请模板。在频道中使用前，仍需向 QQ 申请开通权限。客户端支持哪些排版格式，请查阅 QQ 文档。

## 回复正文与按钮

下面函数可注册到单聊或群聊命令。构造器默认每行两列，最多五行。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func MarkdownMenu(ctx *types.Context) error {
	return ctx.Reply(message.Markdown("## 服务中心\n请选择操作。").Buttons(
		button.Command("帮助", "/help"),
		button.Link("官方网站", "https://example.com"),
	))
}
```

点击普通命令按钮后，客户端默认把命令填入输入框。使用 `AutoSend()` 时，SDK 会在单聊中请求自动发送，群聊中仍只填入命令。使用 `.Strict()` 时，如果当前会话不支持某项操作，SDK 会返回错误。两种方式都保留原有的权限限制。

## 使用已配置的模板

下面的函数从应用配置中读取模板 ID。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	markdownTypes "github.com/ProgramCX/GoQQBot/pkg/message/types"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyMarkdownTemplate(ctx *types.Context, templateID string) error {
	return ctx.Reply(message.MarkdownTemplate(templateID,
		markdownTypes.MarkdownParams{Key: "title", Values: []string{"业务通知"}},
	))
}
```

自定义正文和模板 ID 只能选一种。使用模板时，变量名要与 QQ 平台上的配置一致。使用自定义正文时，不能同时传入模板参数。

## 图片和布局

QQ 会下载并转存公网图片。请使用 QQ 能访问的地址，并在 Markdown 图片的替代文本中填写合适的显示尺寸。如果图片没有公网地址，可以先上传为 Markdown 图片素材，再调用素材的 `Markdown` 或 `MarkdownText` 方法。普通富媒体的 `file_info` 不能用作 Markdown 图片 URL。

`.VerifyImages()` 会要求 QQ 在图片转存失败时停止发送消息。转存成功后，不同客户端的显示效果仍可能有差异。两列布局最多容纳十个按钮。如果有十四个按钮，需要手动设置 `Columns(3)`。SDK 不会自动增加列数、丢弃按钮或拆分消息。

## 另请参阅

[消息类型](README.md) · [读取图片与表情](../rich-content.md) · [官方 Markdown](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/markdown.html) · [官方素材管理](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/material-management.html)
