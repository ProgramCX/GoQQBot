# 群聊与频道实机验收

要把新增接口按顺序验收并准备发版，见[发版验收清单](RELEASE-CHECK.md)。

从仓库根目录执行以下 PowerShell 命令。脚本默认读取仓库根目录的 `config.yaml`，也可通过 `-Config` 指定另一份配置。

```powershell
.\examples\management\run.ps1 -List
.\examples\management\run.ps1 -Write -ImageFile .\test\image.jpg
```

第一条列出所有单次操作、位置参数及 JSON 类型。第二条启动监听并开放下列 QQ 测试命令。省略 `-Write` 时只记录接收的事件。执行需要机器人在线的单次操作时，保留监听终端，在第二个终端运行命令。2026-12-15 的 QQ 复测反馈及权限受限接口见[逐项验收记录](RELEASE-CHECK.md#api-更新验收对照)。

## 在 QQ 群点按钮验收

启动后在测试群发送 **@机器人 /sdk-test**。菜单包括群资料、机器人权限、群公告分页、群成员与黑名单、单聊用户资料、群事件、撤回、禁言、图片与卡片，以及群内和私聊回复边界。

```powershell
.\examples\management\run.ps1 -Write -ImageFile .\test\image.jpg
```

要测试单聊资料、私聊回复、禁言或管理员撤回，用同一个测试账号在 QQ 单聊发送 `/sdk-bind`，然后回测试群 @机器人发送 `/sdk-bind 绑定码`。绑定码 5 分钟内有效且只能用一次。机器人会用当前群消息 ID 向该账号私聊验证，QQ 确认通过后即可点击测试按钮。绑定在本次监听进程内有效，重启后可重新绑定。

也可在启动时直接指定测试群和测试成员。

```powershell
.\examples\management\run.ps1 -Write -ImageFile .\test\image.jpg -Body @{
    group_openid    = '测试群的 OpenID'
    member_openid   = '测试成员的群内 OpenID'
    c2c_user_openid = '同一测试成员的单聊 OpenID'
}
```

只传 `group_openid` 可以限定测试群并立即开始统计群事件，再在 QQ 内绑定账号。使用禁言测试时，选择允许短时禁言的普通测试账号。

| 按钮 | 群内操作及预期 |
| --- | --- |
| 群资料 | 核对群主标识、群主关联标识和跨应用群标识。点「验证限频变化」会分散发送 31 次只读查询，核对能否超过旧的每分钟 30 次门槛。 |
| 机器人权限 | 用群主分别切换移除成员、撤回他人消息和 @全体成员授权，再查三项布尔值。绑定测试账号后，可点「撤回我的样本」并发送预填命令，核对机器人能否撤回该成员的测试消息。 |
| 全体文本 / 全体Markdown | 从「机器人权限」进入，确认后分别实际发送文本或 Markdown @全体成员。QQ 检查机器人管理员权限，两个入口共用每群每日一次配额。用不同测试群或分两天验证两个成功路径，由群成员账号核对提醒。 |
| 群公告分页 | 在 QQ 设置入群须知并发多条公告。汇总按钮每页请求两条，最多翻五页，检查须知位置、公告时间倒序、置顶、图片数和游标。绑定测试账号后点「查看公告内容」，在群里逐页核对正文、发布时间、置顶、发布人昵称、发布人 OpenID 短指纹、已读人数和图片 URL。CLI 的 `group-announcements` 输出完整发布人 OpenID 和游标。 |
| 群事件步骤 | 一次修改一项 QQ 设置并刷新。菜单分别显示主动消息、接收范围、角色和权限事件的计数与最新值。点「检查消息字段」可核对当前群消息的昵称、头像和跨应用群标识。 |
| 撤回测试 | 「重复撤回」自动发送样本、撤回并复查 `40064010`。「发管理员样本」需另一位管理员手动撤回该样本，再点「核验管理员撤回」检查 `40064009`。 |
| 禁言时长 | 指定普通测试成员点击确认后，程序短暂禁言该账号、更新并查询到期时间，最后尝试解除。回读时间按同一时刻比较，容许 ±1 秒偏差。 |
| 图片与卡片 | 「图片尺寸对照」在一条 Markdown 中显示同素材的带尺寸与无尺寸版本。查看后可清理素材。「发图文卡片」预填命令，补上跳转与封面的 HTTPS 地址并发送，核对标题、说明、图片和跳转。单聊用同样的 `/sdk-card 跳转HTTPS地址 封面HTTPS地址` 命令。 |
| 单聊用户资料 | 单聊先发 `/sdk-user-fields`，再点群里的资料按钮。机器人会分别显示事件是否下发昵称和头像，以及与资料接口原始值是否一致。 |
| 回复边界 | 「私聊回复演示」使用新群消息作被动来源。配额和时效按下方步骤使用独立样本。 |

### 核对群内与私聊共用回复配额

1. 在「回复边界」选择「新建5次样本」或「新建50次样本」，保持 @机器人并发送预填命令。普通群选择 5 次。机器人开发者为该群群主或管理员时选择 50 次。
2. 点击「刷新样本」。样本命令本身保持零回复。状态菜单通过按钮事件回复，群内和私聊计数只统计样本消息 ID 的请求。
3. 在专用测试群交替点「发一次群回复」和「发一次私聊」，每次点击只发送一条。确认两个目标都成功收到消息。累计到 5 或 50 次后再点一次，记录 QQ 是否返回 `40034128`。下一次仍成功或过早失败会标记为预期不符。
4. 验证好友限制时，可在「私聊回复演示」成功后解除测试账号与机器人的好友关系。用新群消息重跑同一演示，记录 QQ 返回的错误码。完成后恢复好友关系。[官方单聊发送规则](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html)

### 核对群消息 60 分钟有效期

选择「新建60分样本」并发送预填命令，保留同一个样本和运行中的进程。在发送后 55 分钟至 59 分 45 秒分别点一次群内和私聊按钮，应仍可回复。在 60 分 15 秒至 65 分钟再各点一次，应因消息过期或被动回复限制被 QQ 拒绝。菜单分四格保留结果，终端记录实际消息年龄、序号、目标和 QQ 错误码。等待期间可用新的 `@机器人 /sdk-test` 打开菜单，避免重新新建样本。[官方群聊发送规则](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)

### 对照跨应用群标识

用绑定第三方应用的机器人收集群资料、群消息、机器人进退群和成员增减事件。菜单为同一个跨应用群标识显示相同的短指纹，日志保留实际值。群资料或事件未下发时记录对应结果，等具备第三方应用绑定和事件订阅的测试群再核对。集成测试期间若移出机器人，保留监听并让测试管理员重新添加后查看计数。

全局单聊菜单和频道消息用例分别在 QQ 单聊和频道执行。对应步骤仍在[实机验收清单](RELEASE-CHECK.md)。

## 配置事件订阅

WebSocket 模式下，在现有配置的 `connection.websocket.intents` 中按实际测试项目添加下列名称。只配置机器人已获准订阅的事件。Webhook 模式使用 QQ 开放平台的事件订阅配置。

| 验收项目 | 订阅 |
| --- | --- |
| QQ 单聊、群里 @机器人、机器人进退群、四类群状态与权限变更 | `GROUP_AND_C2C_EVENT` |
| 群验收菜单回调按钮 | `INTERACTION` |
| 群成员加入、退出、申请入群 | `GROUP_MEMBER_EVENT` |
| 频道、子频道变更 | `GUILDS` |
| 频道成员变更 | `GUILD_MEMBERS` |
| 子频道 @机器人、频道私信 | `PUBLIC_GUILD_MESSAGES`、`DIRECT_MESSAGE` |
| 频道表态、消息审核 | `GUILD_MESSAGE_REACTIONS`、`MESSAGE_AUDIT` |
| 论坛、开放论坛 | `FORUMS_EVENT`、`OPEN_FORUM_EVENT` |
| 音频及音视频成员进出 | `AUDIO_ACTION`、`AUDIO_OR_LIVE_CHANNEL_MEMBER` |

## 在 QQ 中测试频道消息

先在子频道发送一条普通的 @机器人 消息。终端应显示 `AT_MESSAGE_CREATE`，并打印 `guild_id`、`channel_id`、`user_id`、`message_id`。在频道私信中发送普通消息时，终端应显示 `DIRECT_MESSAGE_CREATE`。私信日志中的 `guild_id` 是私信会话 ID。

| 命令 | 预期结果 |
| --- | --- |
| `/sdk-ping` | 返回文本 |
| `/sdk-legacy` | 使用兼容入口回复，终端打印 Unix 秒时间戳 |
| `/sdk-image` | 使用本地文件发送图片，确认 QQ 客户端能显示 |
| `/sdk-recall` | 发送一条机器人测试回复，3 秒后尝试撤回，并回复成功或已识别的失败原因 |

子频道中发送命令时先通过 QQ 客户端 @机器人。频道私信中可直接发命令。用测试成员给一条频道消息添加或移除表情，终端应分别显示 `MESSAGE_REACTION_ADD` 或 `MESSAGE_REACTION_REMOVE`。

## 单次调用管理与消息 API

用实际收到的字符串 ID 替换下列占位值。群 OpenID、频道 ID、子频道 ID 和频道私信会话 ID 分别使用对应的值。

```powershell
$run = '.\examples\management\run.ps1'
$group = '替换为 group_openid'
$member = '替换为 member_openid'
$guild = '替换为频道 guild_id'
$channel = '替换为子频道 channel_id'
$user = '替换为频道成员 user_id'

# 群聊资料、成员和待审批列表
& $run -Operation group-info -Ids @($group)
& $run -Operation group-member -Ids @($group, $member)
& $run -Operation group-join-requests -Ids @($group) -Body @{limit = 10}

# 频道列表、子频道和权限
& $run -Operation guilds -Body @{Limit = 10}
& $run -Operation channels -Ids @($guild)
& $run -Operation channel-member-permissions -Ids @($channel, $user)

# 发送一条子频道测试消息，并测试消息表态
$sent = & $run -Operation channel-send -Ids @($channel) -Write -Body @{content = '频道测试消息'} | ConvertFrom-Json
if ($LASTEXITCODE -eq 0 -and $sent.id) {
    & $run -Operation channel-reaction-add -Ids @($channel, $sent.id, '203') -Write
    & $run -Operation channel-reaction-users -Ids @($channel, $sent.id, '203')
    & $run -Operation channel-reaction-remove -Ids @($channel, $sent.id, '203') -Write
}

# 创建频道私信会话，再主动发一条测试消息
$dm = & $run -Operation dm-create -Ids @($guild, $user) -Write | ConvertFrom-Json
if ($LASTEXITCODE -eq 0 -and $dm.guild_id) {
    & $run -Operation dm-send -Ids @($dm.guild_id) -Write -Body @{content = '频道私信测试'}
}
```

频道资料或内容写入可以按创建、更新、删除的顺序验收。每次只操作专用的测试资源，并用上一步响应中的 ID。

```powershell
$created = & $run -Operation channel-create -Ids @($guild) -Write -Body @{
    name = 'GoQQBot 验收子频道'
    type = 0
} | ConvertFrom-Json
if ($LASTEXITCODE -eq 0 -and $created.id) {
    & $run -Operation channel-update -Ids @($created.id) -Write -Body @{name = 'GoQQBot 验收改名'}
    & $run -Operation channel -Ids @($created.id)
    & $run -Operation channel-delete -Ids @($created.id) -Write
}
```

群管理写入示例。请使用专用测试群和测试成员。

```powershell
# 对测试成员禁言一分钟，再解除禁言
$until = [DateTimeOffset]::UtcNow.AddMinutes(1).ToString('yyyy-MM-ddTHH:mm:ssZ')
& $run -Operation group-set-mutes -Ids @($group) -Write -Body @(
    @{op = 'add'; member_openid = $member; mute_expire_at = $until}
)
& $run -Operation group-set-mutes -Ids @($group) -Write -Body @(
    @{op = 'del'; member_openid = $member}
)

# 使用监听或申请列表返回的申请 ID 审批一条测试申请
$request = '替换为 join_request_id'
& $run -Operation group-decide-join -Ids @($group, $member) -Write -Body @{
    op = 'approve'
    join_request_id = $request
}
```

## 其他操作与参数

`-Body` 接受 PowerShell 哈希表、数组或标量。`-JsonFile` 可以传入现成的 JSON 文件。两种输入使用 `-List` 所列 Go 类型的 JSON 字段。带 `json:` 标签的字段使用标签名，其余使用 Go 字段名。在仓库根目录可用 `go doc ./pkg/api/group CreateStrategyRequest` 或 `go doc ./pkg/api/channel ScheduleInput` 查看参数。日程的起止时间使用字符串形式的 Unix 毫秒。

| 要测的项目 | 对应操作 |
| --- | --- |
| 群禁言、黑名单、审批策略 | `group-mutes`、`group-blacklist`、`group-strategies`，以及相应写入操作 |
| 频道身份组和禁言 | `guild-roles`、`guild-role-members`、`guild-member-mute`、`guild-members-mute` |
| 频道公告和精华消息 | `guild-create-announcement`、`channel-add-pin`、`channel-pins`，以及相应删除操作 |
| 日程、论坛及音频 | `channel-schedules`、`channel-threads`、`channel-audio`，以及相应创建、修改和删除操作 |
| 图片 URL 或本地图片 | `channel-send` 或 `dm-send`，在参数中填 `image` 或 `image_file` |
| 撤回指定测试消息 | `channel-recall` 或 `dm-recall`，可传 `@{HideTip = $true}` |

也可以直接调用 Go 程序。`--` 后的位置参数按 `-List` 显示的顺序填写。

```powershell
go run ./examples/management -list
go run ./examples/management -config config.yaml -op group-info -- $group
```

## 注意事项

- 群管理和频道管理能力由 QQ 平台授权。遇到拒绝时记录操作名、HTTP 状态、平台错误码及 TraceID。审核响应还可能带有审核 ID。
- 群成员列表、成员详情、黑名单查询返回 `40012010` 时，记录为权限受限。换用已取得对应 API 白名单的机器人后可复测成功路径。
- 频道撤回返回 `40012010` 时，测试会回复应用缺少接口权限。SDK 可通过 `errors.Is(err, api.ErrAPIAccessDenied)` 识别，原始错误码和 TraceID 仍可通过 `errors.As` 读取。
- 查询结果及事件日志会包含测试成员和会话标识。对外分享前先隐去这些信息。
- 批量操作可能部分成功。检查返回值中的成功或失败列表，再到 QQ 客户端核对。写入或发送结果不明确时先确认平台状态，再决定是否重试。
- 本地图片测试工具限制为 10 MiB。图片格式、权限和展示效果仍以 QQ 客户端实际结果为准。
