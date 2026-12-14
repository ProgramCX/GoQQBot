# 本轮 SDK 发版验收

群聊项目可以在 QQ 群发送 `@机器人 /sdk-test` 后点击[群验收按钮](README.md#在-qq-群点按钮验收)。以下命令也可用于单独复测或保存结果。

## API 更新验收对照

2026-12-15 QQ 实机复测反馈显示，本次新增的已执行用例通过。群成员列表、成员详情和群黑名单查询均返回 HTTP 400、QQ 错误码 `40012010`，归为当前应用权限受限。表中「通过」采用这次实机反馈，未单独收到每个样本的原始响应。[QQ 官方变更记录](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html)

| 官方更新或相关动作 | 验收入口及应观察到的结果 | 实机状态 |
| --- | --- | --- |
| 12/11 公告、入群须知的返回字段 | 「群公告分页 → 查看公告内容」逐页核对类型、正文、发布时间、置顶、发布人昵称、OpenID 短指纹、已读人数和每个图片 URL。CLI 可查看完整发布人 OpenID。 | 通过。 |
| 12/11 公告查询的默认条数、上限和游标 | 准备带置顶、已读、图片的公告及一条入群须知。检查须知在首页第一条、公告时间倒序、下一页及末页。CLI 复测省略 `limit`、`limit=50` 和本地拒绝 51。 | 公告分页通过。CLI 边界没有单独的实机记录。 |
| 12/11 `GROUP_BOT_PROACTIVE_MSG_CHANGE` | 开启再关闭主动消息，群事件页核对两个方向的前后值。 | 通过。 |
| 12/11 `GROUP_BOT_RECV_SCOPE_CHANGE` | 切换 QQ 实际可选的接收范围，核对每次前后值。 | 通过。 |
| 12/11 `GROUP_MEMBER_ROLE_CHANGE` | 提升和取消机器人管理员，核对前后角色以及管理员权限快照。 | 通过。 |
| 12/11 `GROUP_BOT_PERMISSION_CHANGE` | 三项权限分别开启、关闭，逐项核对 `changes`，同时检查状态接口的新值。 | 通过。 |
| 12/11 `owner_openid`、`owner_union_openid` | 「群资料」核对群主标识。用绑定第三方应用的样本核对关联标识。 | 群资料用例通过。可选关联标识的样本值未单独记录。 |
| 12/11 每应用 30 次/秒 | 「验证限频变化」分散发送 31 次，核对是否超过旧的每分钟 30 次。精确的秒级边界及应用间隔离另测。 | 按钮用例通过。精确的秒级边界及应用间隔离未测量。 |
| 12/11 `admin_permissions` | 「机器人权限」检查固定三项齐全，每项各测授权开、关。实际动作分别用群成员移除 CLI、撤回我的样本和全体文本 / Markdown。 | 本次权限用例通过。 |
| 11/27 已撤回 `40064010` | 「重复撤回」先成功撤回，下一次返回 `40064010`。 | 通过。 |
| 11/27 被其他成员撤回 `40064009` | 发管理员样本，由另一位管理员手动撤回再核验。 | 通过。 |
| 11/17 群消息私聊回复及好友限制 | 好友收到私聊，使用同一群消息 ID 另收群内回复。解除好友后用新消息重试，再恢复好友。 | 通过。 |
| 11/17 普通群 5 次及共享上限 | 同一消息群内、私聊交替成功 5 次，第 6 次验证拒绝。 | 通过。 |
| 11/17 管理员开发者群 50 次及共享上限 | 另建样本交替成功 50 次，第 51 次验证拒绝。 | 通过。 |
| 11/17 60 分钟窗口 | 使用独立样本记录群内和私聊两路到期前成功、到期后拒绝。 | 通过。 |
| 11/16 用户资料 | 核对 `username`、`avatar`、主动消息开关及可选的关联用户标识，另查非好友拒绝。 | 通过。 |
| 11/16 单聊事件昵称、头像 | 先单聊发 `/sdk-user-fields`，然后与群里用户资料按钮的对照结果比较。 | 通过。 |
| 11/16 群消息昵称、头像 | 群按钮检查 `member_nickname`、头像。获准全量订阅时另查 `GROUP_MESSAGE_CREATE`。 | 通过。群 @ 消息已收到两个字段。 |
| 11/16 `union_group_openid` | 用绑定第三方应用的群分别核对群资料、群 @ 消息、全量群消息、机器人进群、机器人退群、成员加入、成员退出。各处对照相同短指纹。 | 本次字段用例通过。早先的群 @ 样本未下发此可选字段。 |
| 10/28 图文卡片 | 群「图片与卡片」和单聊 `/sdk-card` 分别核对标题、说明、封面和点击跳转。 | 通过。 |
| 10/26 @全体成员 | 「机器人权限」点「全体文本」「全体Markdown」实际发送。用两个授权群或分两天分别观察提醒，另测未授权拒绝与同日第二次限额。 | 本次发送用例通过。 |
| 10/21 Markdown 图片素材 | 复用已有上传、列表、删除及群内图片尺寸对照。 | 本次尺寸对照通过。 |
| 09/16 分享链接修订、`ark_type: picture` | 分享链接测请求和回传 `callback_data`，图片卡片在群 @、全量群消息及单聊分别采集。 | 链接已成功生成，好友添加后的参数回传和三种事件的图片卡片待实机。 |
| 09/03 群成员及黑名单 | 验证列表、详情、批量移除、黑名单查询和增删。 | 三项查询已实测被 `40012010` 拒绝，成功路径及移除、黑名单写入仍待验证。 |
| 08/12 全局菜单、指令面板 | 菜单查询和写入、面板增删改查和对象关联。 | 菜单读和空菜单写回、测试群面板管理有记录，非空菜单的客户端显示和点击待实机。 |
| 08/10 域名及 Markdown 图片校验 | 使用统一域名，向群与单聊各发一组图片转存成功与失败的 Markdown，比较默认行为和 `VerifyImages()`。 | 统一域名有本地请求检查，图片转存失败的真实双场景对照待实机。 |
| 08/10 禁言、申请审批、策略及入群申请事件 | CLI 核对禁言查询与写入、申请列表与审批、策略查询及增删改、白名单、执行和事件。 | 禁言新增、延长、解除，申请同意、拒绝，停用策略的创建、修改、删除有实机记录。策略白名单、执行结果及申请事件投递待逐项留证。 |

## 当前实机进度

机器人管理新增接口已向 QQ 发起实测。资料、分享链接、菜单读取和空菜单写回均成功。面板列表在四个场景返回成功。指定测试群的临时面板完成创建、详情读取、修改、关联对象增删和删除。空菜单写回只验证写入接口，菜单展示和点击仍需客户端测试。

测试群的停用自动审批策略已完成创建、修改和删除。测试频道的临时身份组已完成创建、改名和删除。以普通成员复测后，设置禁言和解除禁言均成功，查询也确认了状态变化。早期的到期时间差异见下方群按钮复测记录。原管理员测试对象返回 `50105002`。

本轮已通过 20 项查询、群入群审批的同意和拒绝，以及频道私信图片发送。群成员列表、详情、黑名单、频道成员列表和频道私信撤回返回 `40012010`，成功路径待有权限的应用复测。

2026-12-15 使用[群按钮验收](README.md#在-qq-群点按钮验收)复测时，`ListMembers`、`GetMember`、`ListBlacklist` 均收到 HTTP 400 和 `40012010`。当前测试应用尚未获准访问这三条群接口。使用相同应用的禁言操作已在 QQ 客户端成功执行。

后续群按钮复测中，QQ 客户端显示禁言、延长禁言和解除均已执行。查询返回的到期时间比请求值早 1 秒，旧验收按精确相等误报失败。验收现允许 ±1 秒偏差。

本轮跳过子频道实机测试。依赖子频道的发送、撤回、表态、日程、论坛写入和音频操作均按跳过记录。已取得的子频道相关查询结果仍有效。

历史验收中没有单独留证的项目包括群成员批量移除和黑名单写入的各个分支、自动审批策略执行，以及频道身份组和成员管理的各类写入。涉及对象权限、发帖或收发消息的事件，应另记事件是否实际投递，HTTP 成功不能代替事件验收。

先运行只读检查。管理写入和 QQ 客户端动作按下面的流程逐项核对。每项记录为通过、权限受限、缺少测试资源或失败。测试群和频道应由你管理。禁言、移除和审批使用专门的测试账号。

## 一次跑完只读接口

保持原来的验收监听窗口。另开 PowerShell，在仓库根目录运行以下命令，把事件日志或查询结果中的 ID 填进去。未知值可留空，之后补填再执行。

```powershell
$run = '.\examples\management\run.ps1'
& $run -Operation guilds

$ids = @{
    group_openid = $group
    member_openid = $member
    guild_id = ''
    channel_id = ''
    user_id = ''
    c2c_user_openid = ''
    role_id = ''
    message_id = ''
    schedule_channel_id = ''
    schedule_id = ''
    forum_channel_id = ''
    thread_id = ''
    audio_channel_id = ''
}

$report = & $run -Check -Body $ids | ConvertFrom-Json
$report | Where-Object status -ne 'manual' | Format-Table -AutoSize
$report | Group-Object status | Select-Object Name, Count
```

- `pass` 表示 QQ 返回成功，SDK 成功解析。
- `permission_blocked` 表示 QQ 拒绝接口或对象权限，或待查用户尚未与机器人建立好友关系。保留错误码和 TraceID。
- `missing_fixture` 表示缺少该操作所需的 ID。填写后重跑。
- `fail` 表示需要检查请求、平台状态或响应解析。
- `manual` 表示写入操作，执行时要单独加 `-Write`。

取 ID 的顺序如下：

1. 在 QQ 群 @机器人发一句话。监听日志给出 `group_openid` 和 `member_openid`。
2. `guilds` 给出 `guild_id`。运行 `channels`，传入频道 ID，按名称区分文字、日程、论坛和音视频子频道。
3. 在文字子频道 @机器人发普通消息。监听日志给出 `channel_id`、`user_id` 和 `message_id`。
4. `guild-roles` 给出 `role_id`。日程和帖子 ID 可从 `channel-schedules`、`channel-threads` 取得。
5. 让同一个测试账号在 QQ 单聊发一句话。监听日志中的 `c2c_user_openid` 用于 `c2c-user-info` 和群消息私聊回复。

频道私信的 `guild_id` 是私信会话 ID，单独用于 `dm-send` 和 `dm-recall`。

## 新增群聊与单聊用例

用有白名单权限的机器人查询测试群和好友资料。QQ群已有入群须知和多条公告时，指定 `limit = 1` 并使用响应的 `next_cursor` 查询下一页，核对须知只出现在首页。

```powershell
& $run -Operation group-info -Ids @($ids.group_openid)
& $run -Operation group-bot-state-details -Ids @($ids.group_openid)
$page = & $run -Operation group-announcements -Ids @($ids.group_openid) -Body @{limit = 1} | ConvertFrom-Json
$page
if ($LASTEXITCODE -eq 0 -and $page.next_cursor) {
    & $run -Operation group-announcements -Ids @($ids.group_openid) -Body @{limit = 1; cursor = $page.next_cursor}
}
& $run -Operation c2c-user-info -Ids @($ids.c2c_user_openid)
```

- `group-info` 核对群主 OpenID。机器人绑定第三方应用且 QQ 提供关联标识时，同时核对 `owner_union_openid` 和 `union_group_openid`。
- `group-bot-state-details` 对照群设置中的三项管理员授权。用一次开启和一次关闭验证 `group_authorized` 的值。
- `c2c-user-info` 核对好友昵称、头像和主动消息开关。单聊监听另外记录昵称和头像是否随事件下发。群消息监听记录 `member_nickname`、头像是否下发及 `union_group_openid`。

开启只读监听，在 QQ 测试群逐项改变设置。记录终端的事件名和解码字段，并将测试设置恢复到原值。

| QQ 中的操作 | 预期事件和字段 |
| --- | --- |
| 切换群机器人主动消息开关 | `GROUP_BOT_PROACTIVE_MSG_CHANGE` 的 `previous_allow_proactive_msg` 和 `allow_proactive_msg` |
| 修改机器人的消息接收范围 | `GROUP_BOT_RECV_SCOPE_CHANGE` 的 `previous_recv_msg_setting` 和 `recv_msg_setting` |
| 将机器人设为管理员，再取消管理员 | `GROUP_MEMBER_ROLE_CHANGE` 的前后角色。设为管理员时核对 QQ 随事件返回的权限快照 |
| 切换机器人的某项管理员授权 | `GROUP_BOT_PERMISSION_CHANGE` 的 `changes` 中包含该权限及新状态 |
| 测试账号及机器人分别进退测试群 | 分别看到成员增减事件和机器人进退群事件。绑定第三方应用的测试群还需核对 `union_group_openid` |

### 验证群消息私聊回复

停止原监听并用以下命令启动。三个 ID 必须来自同一个测试群和同一个测试账号，测试账号已与机器人建立好友关系。

```powershell
& $run -Write -Body @{
    group_openid = $ids.group_openid
    member_openid = $ids.member_openid
    c2c_user_openid = $ids.c2c_user_openid
}
```

在该群用测试账号 @机器人并发送 `/sdk-private-reply`。核对单聊和群聊各收到一条回复，终端两条记录的 `source` 相同。全量群消息获授权时，可另发一条不带 @ 的命令验证 `GROUP_MESSAGE_CREATE`。若同时收到两种事件，以终端实际收到的事件类型记录结果。此用例验证两种回复共用同一来源。平台的 60 分钟窗口及 5/50 次边界需要用配置相符的专用群单独测量。

### 验证两种群撤回结果

保持带 `-Write` 的监听。从测试群 @机器人发送 `/sdk-group-recall-seed`，复制终端打印的新消息 ID。在 QQ 的撤回时限内依次运行前两条命令。再生成一条新消息，由另一位有权限的测试管理员从 QQ 客户端撤回，然后运行第三条。

```powershell
& $run -Operation group-recall -Ids @($ids.group_openid, $botMessage) -Write
& $run -Operation group-recall -Ids @($ids.group_openid, $botMessage) -Write -Body @{expect = 'already_recalled'}
& $run -Operation group-recall -Ids @($ids.group_openid, $otherRecalledMessage) -Write -Body @{expect = 'other_member'}
```

第一条应成功且客户端显示消息已撤回。后两条分别应输出 `40064010` 和 `40064009`。脚本核对 SDK 的 `errors.Is` 分类，结果和预期不符时返回失败。

## 群聊管理写入

先看对应查询能否通过。群成员详情已实测返回 `40012010`，记为权限受限。其他接口分别记录结果。

| 测试顺序 | 操作 | QQ 或响应核对 |
| --- | --- | --- |
| 1 | `group-set-mutes` 提交 `add` → `group-mutes` → `group-set-mutes` 提交 `update`、`del` | 测试账号发言受限，解除后恢复。查询可看到到期时间。 |
| 2 | 测试账号申请入群 → `group-join-requests` → `group-decide-join` | 列表的 `join_request_id` 与收到的申请一致。用两次申请分别验证 `approve` 和 `decline`。 |
| 3 | `group-remove-members` → `group-update-blacklist` 的 `add` → `group-blacklist` → 黑名单 `del` | 用专门账号核对移除和黑名单。检查批量结果中的失败项。 |
| 4 | `group-create-strategy` → `group-strategies` → `group-update-strategy` → `group-strategy-whitelist` → `group-execute-strategy` → `group-delete-strategy` | 只关联测试群。白名单加删均要验证。执行成功表示 QQ 已受理，最终审批需查看群内状态及事件。 |

```powershell
$g = $ids.group_openid
$m = $ids.member_openid

# 只在专用测试群和测试账号执行
& $run -Operation group-remove-members -Ids @($g) -Write -Body @{member_openids = @($m)}
& $run -Operation group-update-blacklist -Ids @($g) -Write -Body @{op = 'add'; member_openids = @($m)}
& $run -Operation group-blacklist -Ids @($g)
& $run -Operation group-update-blacklist -Ids @($g) -Write -Body @{op = 'del'; member_openids = @($m)}
```

禁言和审批的完整命令见 [基础验收命令](README.md#单次调用管理与消息-api)。审批策略使用 `group_openids`、`strategy_id` 和白名单测试账号的 QQ 号。参数可用 `go doc ./pkg/api/group CreateStrategyRequest` 等命令查看。

### 复测禁言到期时间

选择当前未被禁言的普通测试成员。用 RFC3339 UTC 时间先设 60 秒禁言，再改为从当前时间起 120 秒。更新后按实际时刻比较服务端时间，允许 ±1 秒偏差，最后解除禁言。

```powershell
$now = [DateTimeOffset]::UtcNow
$initial = $now.AddSeconds(60).ToString('yyyy-MM-ddTHH:mm:ssZ')
$expected = $now.AddSeconds(120).ToString('yyyy-MM-ddTHH:mm:ssZ')
try {
    & $run -Operation group-set-mutes -Ids @($g) -Write -Body @(@{op='add'; member_openid=$m; mute_expire_at=$initial})
    if ($LASTEXITCODE -ne 0) { throw '设置禁言失败' }
    & $run -Operation group-set-mutes -Ids @($g) -Write -Body @(@{op='update'; member_openid=$m; mute_expire_at=$expected})
    if ($LASTEXITCODE -ne 0) { throw '更新禁言失败' }
    $state = & $run -Operation group-mutes -Ids @($g) | ConvertFrom-Json
    if ($LASTEXITCODE -ne 0) { throw '查询禁言失败' }
    $entry = $state.members | Where-Object member_openid -eq $m
    if (-not $entry.mute_expire_at) { throw '查询结果缺少该成员的禁言到期时间' }
    $delta = ([DateTimeOffset]$entry.mute_expire_at - [DateTimeOffset]$expected).TotalSeconds
    if ([Math]::Abs($delta) -gt 1) {
        throw "禁言到期时间超出容差，预期 $expected，实际 $($entry.mute_expire_at)，偏差 $delta 秒"
    }
} finally {
    & $run -Operation group-set-mutes -Ids @($g) -Write -Body @(@{op='del'; member_openid=$m})
    if ($LASTEXITCODE -ne 0) { Write-Warning '自动解除失败，请在测试群解除禁言' }
}
```

解除后运行 `group-mutes` 确认该测试成员已从结果中移除，并验证成员恢复发言。

创建策略时先设为停用。用返回的策略 ID 验证修改和白名单。只有准备好一条允许自动通过的测试申请后，才启用并执行策略。

```powershell
$strategy = & $run -Operation group-create-strategy -Write -Body @{
    group_openids = @($g)
    is_enable = 'off'
    remark = 'GoQQBot release test'
} | ConvertFrom-Json
$strategyId = $strategy.strategy_id
if ($strategyId) {
    & $run -Operation group-update-strategy -Ids @($strategyId) -Write -Body @{remark = 'GoQQBot release test updated'}
    & $run -Operation group-strategies
}

# 将 $testQQ 设置为测试账号的 QQ 号（字符串）
& $run -Operation group-strategy-whitelist -Ids @($strategyId) -Write -Body @{op = 'add'; whitelist_users = @($testQQ)}
# 准备好对应申请后再运行以下两条
& $run -Operation group-update-strategy -Ids @($strategyId) -Write -Body @{is_enable = 'on'}
& $run -Operation group-execute-strategy -Ids @($strategyId) -Write
# 在 QQ 核对审批后清理
& $run -Operation group-strategy-whitelist -Ids @($strategyId) -Write -Body @{op = 'del'; whitelist_users = @($testQQ)}
& $run -Operation group-delete-strategy -Ids @($strategyId) -Write
```

## 频道管理和消息写入

| 测试顺序 | 操作 | QQ 或响应核对 |
| --- | --- | --- |
| 1 | `channel-create` → `channel-update` → `channel` → `channel-delete` | 使用新建的测试子频道。观察创建、修改和删除事件。 |
| 2 | `guild-create-role` → `guild-update-role` → `guild-add-member-role` → `guild-role-members` → `guild-remove-member-role` → `guild-delete-role` | 仅操作新身份组。确认成员列表和客户端显示。 |
| 3 | `channel-update-member-permissions`、`channel-update-role-permissions` | 写入前保存测试对象的权限。写入后查询验证，再恢复原值。 |
| 4 | `guild-api-permissions` → `guild-request-api-permission` | 使用列表中可申请的接口，核对授权消息与后续授权状态。 |
| 5 | `guild-member-mute`、`guild-members-mute`、`guild-mute` | 只在测试频道禁言。先测试短时禁言，再传 `mute_seconds = '0'` 解除。批量禁言核对成功用户列表。 |
| 6 | `channel-send` → `channel-add-pin` → `channel-pins` → `channel-delete-pin`，以及 `guild-create-announcement` → `guild-delete-announcement` | 使用刚发送的测试消息，记录其 ID 并核对客户端展示。 |
| 7 | `channel-create-schedule` → `channel-schedule` → `channel-update-schedule` → `channel-delete-schedule` | 在日程子频道核对名称、时间和清理结果。 |
| 8 | `channel-create-thread` → `channel-threads` → `channel-thread` → `channel-delete-thread` | 发帖返回任务 ID。列表或事件返回的帖子 ID 用于查询和删除。 |
| 9 | `channel-join-mic` → `channel-audio` → `channel-leave-mic` | 在音视频子频道验证播放、暂停、继续、停止和上下麦事件。 |
| 10 | `guild-remove-member` | 使用专门的频道测试成员，核对成员移除事件。 |
| 11 | `channel-send`、`dm-create`、`dm-send`、表态添加/查询/删除、`channel-recall`、`dm-recall` | 核对返回的消息 ID、客户端内容、表态、审核和撤回状态。频道私信图片已实测成功，当前机器人的频道私信撤回已确认权限受限。 |

另外在 QQ 里验证普通消息、`/sdk-ping`、`/sdk-image`、`/sdk-legacy` 和 `/sdk-recall`。论坛及音频事件需要对应的子频道和订阅权限，具体订阅见 [基础验收说明](README.md#配置事件订阅)。

## 验证客户端显示和点击

### 非空全局菜单

使用专用测试机器人，以 `-Write` 启动管理监听。备份菜单后写入一个发送消息型菜单项，在 QQ 单聊打开菜单并实际点击。应看到客户端发送 `/sdk-menu-check` 并收到机器人回复。单独手输命令只能验证处理器。

```powershell
$saved = & $run -Operation robot-menu | ConvertFrom-Json
if ($LASTEXITCODE -ne 0 -or -not $saved) { throw '读取菜单备份失败' }
$restore = $saved.menu
if ($null -eq $restore) { $restore = @{items = @()} }
try {
    & $run -Operation robot-menu-update -Write -Body @{
        items = @(@{name='验收菜单'; type='send_message'; send_message='/sdk-menu-check'})
    }
    if ($LASTEXITCODE -ne 0) { throw '测试菜单写入失败' }
    & $run -Operation robot-menu
    Read-Host '请在 QQ 单聊检查菜单并点击，完成后按回车恢复原菜单'
} finally {
    & $run -Operation robot-menu-update -Write -Body $restore
    if ($LASTEXITCODE -ne 0) { Write-Warning '菜单恢复失败，请用当前终端的 $restore 重试' }
}
```

### 手机端 Markdown 图片和交互

在管理监听之外启动对应的验收程序。同一个机器人使用 WebSocket 时，可先停掉管理监听再切换。

```powershell
go run ./examples/materials -config config.yaml -image-file ./test/image.jpg
```

发送 `/material-upload` 后再发 `/material-compare`。同一条 Markdown 使用同一个素材 URL 展示 A 带尺寸和 B 无尺寸，在手机 QQ 和桌面 QQ 分别记录两个位置显示图片还是替代文字，并记录客户端版本。完成对照后可运行 `/material-delete` 清理。按钮样式、点击、原生事件和文本交互使用已有的[交互逐项验收代码与步骤](../../docs/interactions-acceptance.md)。

## 发版前核对

```powershell
go test ./...
go test -race ./...
go vet ./...
python wiki/_tools/check_docs.py
npm run docs:build
```

将权限受限和缺少测试资源的条目单独记录。需要对外声称实机通过的功能，应有真实 QQ 通过记录。未解决的 SDK 失败应先修复，再确定版本和发布。
