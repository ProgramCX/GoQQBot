# 运行示例程序

在 SDK 仓库根目录运行示例，可以用 QQ 客户端验证消息和按钮的效果。请在示例配置中填入自己的机器人凭证。若要在独立项目中接入 SDK，请参考[快速开始](../getting-started/quick-start.md)。

## 选择示例

根据要测试的功能选择示例。

| 示例 | 启动命令 | 如何触发 |
| --- | --- | --- |
| 单聊自动建议与群事件回复 | `go run ./examples/suggestions -config config.yaml` | 单聊 `/suggest`，群事件回复需[指定测试群](../../examples/suggestions/README.md) |
| 基础单聊回复 | `go run ./examples/echo -config config.yaml` | 单聊 `/hello` |
| Markdown 菜单 | `go run ./examples/menu -config config.yaml` | `/menu` |
| 消息交互 | `go run ./examples/interactions -config config.yaml` | `/interact`，按钮见示例菜单 |
| 测试群聊和单聊功能 | `go run ./examples/management -write -image-file ./test/image.jpg` | 群内 @机器人发送 `/sdk-test` |
| 富媒体 | `go run ./examples/media -config config.yaml` | `/media` |
| 图片素材 | `go run ./examples/materials -config config.yaml -image-file ./test/image.jpg` | `/materials` |

测试群聊基础回复可用[快速开始中的完整程序](../getting-started/quick-start.md)或 `menu` 示例。

运行 `go run ./examples/interactions -help` 可查看当前启动参数。

## 在 QQ 群运行验收菜单

从仓库根目录启动群聊测试程序。程序默认读取 `config.yaml`，可通过 `-Config` 指定配置。

```powershell
.\examples\management\run.ps1 -Write -ImageFile .\test\image.jpg
```

WebSocket 配置启用 `GROUP_AND_C2C_EVENT` 和 `INTERACTION`。需要核对群成员加入或退出时，再添加 `GROUP_MEMBER_EVENT`。使用 Webhook 时，在 QQ 平台选择相应事件。[事件与 Intent 对照](../getting-started/events/intents.md)

在测试群中 @机器人并发送 `/sdk-test`。接着用同一账号私聊机器人，发送 `/sdk-bind`，再回到测试群 @机器人并发送 `/sdk-bind 绑定码`。绑定成功后，可以查看公告详情，也可以测试需要确认成员身份的消息发送和群管理操作。

| 菜单 | 要检查的内容 |
| --- | --- |
| 群公告分页 → 查看公告内容 | 正文、类型、发布时间、置顶、发布人、已读数、图片地址和下一页 |
| 群资料、机器人权限、群事件步骤 | 群主及关联标识、管理员授权，以及主动消息开关、接收范围、角色和权限事件 |
| 机器人权限 → 全体文本 / 全体Markdown | 实际发送 @全体成员，检查 QQ 客户端是否收到群提醒 |
| 撤回测试 | 检查能否区分机器人自己撤回和其他成员撤回的消息 |
| 回复边界 | 能否私聊回复群消息，以及群聊和私聊如何共用 5 次、50 次的回复额度和 60 分钟的回复时限 |
| 单聊用户资料 | 先单聊发送 `/sdk-user-fields`，再对照用户资料与单聊消息中的昵称、头像 |
| 图片与卡片 | 同一素材的两种 Markdown 尺寸写法，以及图文卡片的封面和跳转 |

按钮操作步骤、所需测试资源和检查结果见[群按钮用法](../../examples/management/README.md)及[实机验收记录](../../examples/management/RELEASE-CHECK.md)。

## 设置本地富媒体示例的启动参数

用下面的 PowerShell 命令启动示例。文件名替换成实际素材路径。

```powershell
go run ./examples/media -config config.yaml -debug-events `
  -image-file "./test/image.jpg" `
  -video-file "./test/video.mp4" `
  -voice-file "./test/voice.silk" `
  -file-file "./test/document.pdf" `
  -card-url "https://example.com/page" `
  -card-image "https://example.com/image.jpg"
```



| 参数 | 用途 |
| --- | --- |
| `-config` | 指定机器人的 YAML 配置文件 |
| `-debug-events` | 输出事件类型和路由诊断信息，省略完整消息内容 |
| `-image-file`、`-video-file`、`-voice-file`、`-file-file` | 测试分片上传本地文件 |
| `-image-url`、`-video-url`、`-voice-url`、`-file-url` | 测试 QQ 从公网 URL 下载并上传素材 |
| `-card-url`、`-card-image` | 指定图文卡片的目标页面和图片的 HTTPS 地址 |

启动后在 QQ 发送 `/media`，再选择操作。

- “图片 URL”使用 `-image-url`。
- “图片分片”使用 `-image-file`。
- 缺少启动参数时，示例会提示需要补充哪一项。

## 记录结果

分别记录单聊、群聊、电脑端和手机端的表现。



## 注意事项

- 把真实配置提交到版本库会泄露凭证。
- `echo` 注册群事件的方式与快速开始中的程序不同。测试群里的 @命令时，请使用上文列出的示例，并在 QQ 中实际选中机器人。仅输入 `@机器人` 这几个字符不会触发提及事件。
- 未知命令和图片等消息需注册[普通消息处理函数](../getting-started/events/routing.md)。
- 运行交互示例需要订阅 `INTERACTION` intent 并获得平台授权。菜单命令在 QQ 中发送，启动参数在运行程序时传入。
- PowerShell 续行反引号后出现空格时，续行会失败。
- `example.com` 仅用于说明网址格式，测试卡片时请换成可访问的网址。上传语音前，请按 QQ 的最新要求检查文件格式、编码和大小。仅将扩展名改为 `.silk` 无法转换音频格式。
- `-image-url` 与 `-image-file` 需要分别配置。
- 模拟 HTTP 请求可以检查请求逻辑。要检查显示效果，请在 QQ 客户端测试。通过 URL 上传时，QQ 会下载文件。如果下载失败，可以改用本地分片上传，由 SDK 发送文件。
- 消息交互示例撤回刚发送的机器人回复。删除素材会影响后续使用，请使用专门的测试素材。图片素材示例在当前进程保存素材引用。
- 在群聊测试菜单中选择「撤回我的样本」后，机器人会撤回测试成员刚发出的这条命令。监听程序只在内存中保存临时绑定关系和用于测试回复限制的消息，重启后需要重新绑定并准备测试消息。

## 另请参阅

[富媒体上传](../server-api/messages/rich-media/README.md) · [素材管理](../server-api/messages/material-management.md) · [消息交互测试明细](../../docs/interactions-acceptance.md) · [测试消息发送](../advanced/testing.md)
