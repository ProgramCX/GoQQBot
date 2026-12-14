package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/api/group"
	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/pkg/message/interaction"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

type groupSuite struct {
	target    checkInputs
	imagePath string
	muteBusy  atomic.Bool
	imageBusy atomic.Bool

	recallMu    sync.Mutex
	recallID    string
	recallUntil time.Time
	eventMu     sync.Mutex
	eventCounts map[message.EventId]int
	eventLatest map[message.EventId]string
	probeMu     sync.Mutex
	replyProbe  replyProbe
	rateBusy    atomic.Bool
	userMu      sync.Mutex
	userEvent   observedC2CUser
	announceMu  sync.Mutex
	announce    announcementReview
	bindMu      sync.Mutex
	bindCodes   map[string]groupBindCode
	bound       checkInputs
	binding     bool
	// imageBusy 保护本次对照素材及其所属会话。
	material      *message.ImageMaterial
	materialGroup string
	materialOwner string
}

type groupTestButton struct {
	id  string
	run func(*types.Context, *interaction.InteractionCreateEvent) error
}

func groupButton(id, label string) button.Button {
	return button.Callback(label, id).ID("sdk-group-" + id)
}

func groupMenu() message.Outgoing {
	return message.Markdown("## 群实机验收\n点按钮运行测试。首次测试单聊资料、私聊回复或禁言时，可用 /sdk-bind 绑定测试账号。").Columns(2).Buttons(
		groupButton("info", "群资料"), groupButton("bot-state", "机器人权限"),
		groupButton("announces", "群公告分页"), groupButton("members", "群成员与黑名单"),
		groupButton("user", "单聊用户资料"), groupButton("events", "群事件步骤"),
		groupButton("recall", "撤回测试"), groupButton("mute", "禁言时长"),
		groupButton("material", "图片与卡片"),
		groupButton("reply", "回复边界"),
	)
}

func groupResult(c *types.Context, content string) error {
	return c.Reply(message.Markdown(content).Buttons(groupButton("home", "返回验收菜单")))
}

func (s *groupSuite) register(bot *goqqrobot.Bot) {
	bot.OnCommand("sdk-bind", message.C2C_MESSAGE_CREATE, s.issueBindCode)
	bot.OnCommand("sdk-user-fields", message.C2C_MESSAGE_CREATE, s.userFieldsTest)
	bot.OnCommand("sdk-card", message.C2C_MESSAGE_CREATE, s.cardTest)
	for _, event := range []message.EventId{message.GROUP_AT_MESSAGE_CREATE, message.GROUP_MESSAGE_CREATE} {
		bot.OnCommand("sdk-test", event, func(c *types.Context) error {
			m, err := c.Message()
			if err != nil || m.Author.Bot || (s.target.GroupOpenID != "" && s.target.GroupOpenID != m.GroupOpenID) {
				return err
			}
			return c.Reply(groupMenu())
		})
		bot.OnCommand("sdk-bind", event, s.bindFromGroup)
		bot.OnCommand("sdk-message-fields", event, groupMessageFields)
		bot.OnCommand("sdk-private-reply", event, s.privateReplyTest)
		bot.OnCommand("sdk-reply-source", event, s.captureReplyProbe)
		bot.OnCommand("sdk-card", event, s.cardTest)
		bot.OnCommand("sdk-recall-my-test", event, s.recallMemberSample)
	}
	for _, test := range s.buttons() {
		bot.OnButton("sdk-group-"+test.id, s.wrap(test.run))
	}
}

func (s *groupSuite) buttons() []groupTestButton {
	return []groupTestButton{
		{"home", func(c *types.Context, _ *interaction.InteractionCreateEvent) error { return c.Reply(groupMenu()) }},
		{"info", groupInfoTest},
		{"info-rate", s.groupInfoRate},
		{"bot-state", botStateTest},
		{"announces", announcementsTest},
		{"announce-details", s.firstAnnouncementDetails},
		{"announce-next", s.nextAnnouncementDetails},
		{"at-text", s.atEveryoneText},
		{"at-markdown", s.atEveryoneMarkdown},
		{"members", memberTests},
		{"user", s.userInfoTest},
		{"reply", s.replyProbePage},
		{"reply-group", s.sendGroupProbe},
		{"reply-c2c", s.sendC2CProbe},
		{"events", s.groupEventsTest},
		{"recall", s.recallMenu},
		{"recall-self", s.selfRecallTest},
		{"recall-sample", s.otherRecallSample},
		{"recall-other", s.otherRecallTest},
		{"mute", s.muteMenu},
		{"mute-run", s.muteTest},
		{"material", materialMenu},
		{"material-compare", s.materialTest},
		{"material-delete", s.deleteMaterial},
	}
}

func (s *groupSuite) wrap(run func(*types.Context, *interaction.InteractionCreateEvent) error) goqqrobot.Handler {
	return func(c *types.Context) error {
		event, err := c.Interaction()
		if err != nil {
			return err
		}
		if event.Scene != interaction.InteractionSceneGroup || event.GroupOpenID == "" ||
			(s.target.GroupOpenID != "" && event.GroupOpenID != s.target.GroupOpenID) {
			return c.AckInteraction(interaction.InteractionCallbackCodeNoPermission)
		}
		if err := c.AckInteraction(interaction.InteractionCallbackCodeSuccess); err != nil {
			return err
		}
		if err := run(c, event); err != nil {
			logEventError(c, err)
			return groupResult(c, "本项未通过："+testFailure(err))
		}
		return nil
	}
}

func testFailure(err error) string {
	var failure *api.APIError
	if errors.As(err, &failure) {
		if errors.Is(err, api.ErrAPIAccessDenied) {
			return fmt.Sprintf("权限受限。QQ HTTP %d，错误码 %d，当前机器人应用未获该接口权限。", failure.StatusCode, failure.Code)
		}
		if failure.Code == 40184001 {
			return "QQ 返回 40184001。请先用测试账号添加机器人为好友，再复测。"
		}
		if failure.Code == 40054004 {
			return "QQ 返回 40054004，私聊回复因无好友关系被拒绝。"
		}
		return fmt.Sprintf("QQ HTTP %d，错误码 %d。请检查权限、测试资源或请求。", failure.StatusCode, failure.Code)
	}
	return "请查看监听终端的诊断。"
}

func (s *groupSuite) isTester(event *interaction.InteractionCreateEvent) bool {
	_, ok := s.tester(event.GroupOpenID, event.GroupMemberOpenID)
	return ok
}

func groupInfoTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	result, err := group.NewClient(c.Client).GetInfo(c.RequestContext(), event.GroupOpenID)
	if err != nil {
		return err
	}
	return c.Reply(message.Markdown(fmt.Sprintf("群资料读取成功。成员数 %d。\n- 群主标识 %s\n- 群主关联标识 %s\n- 跨应用群标识 %s\n\n跨应用标识的短指纹可与群事件和群消息对照。限频复测会分散发出 31 次只读查询。",
		result.MemberCount, openIDFingerprint(result.OwnerOpenID), openIDFingerprint(result.OwnerUnionOpenID),
		openIDFingerprint(result.UnionGroupOpenID))).Buttons(groupButton("info-rate", "验证限频变化"), groupButton("home", "返回验收菜单")))
}

func botStateTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	result, err := group.NewClient(c.Client).GetBotStateDetails(c.RequestContext(), event.GroupOpenID)
	var content string
	if err != nil {
		logEventError(c, err)
		content = "读取机器人权限失败。" + testFailure(err)
	} else {
		content = fmt.Sprintf("状态读取成功。角色 %s，主动消息 %t，接收范围 %s，授权项 %d 条。",
			result.Role, result.AllowProactiveMsg, result.ReceiveMessageSetting, len(result.AdminPermissions))
		content += "\n" + checkPermissionSnapshot(result.AdminPermissions)
	}
	content += "\n\n文本与 Markdown 按钮会分别实际发送 @全体成员。请在专用测试群执行，两个按钮共用每天一次配额。"
	confirm := interaction.ButtonModal{Content: "在当前群发送 @全体成员？", ConfirmText: "发送", CancelText: "取消"}
	return c.Reply(message.Markdown(content).Columns(2).Buttons(
		groupButton("at-text", "全体文本").Confirmation(confirm),
		groupButton("at-markdown", "全体Markdown").Confirmation(confirm),
		button.Command("撤回我的样本", "/sdk-recall-my-test").ID("sdk-recall-my-test"),
		groupButton("home", "返回验收菜单"),
	))
}

func memberTests(c *types.Context, event *interaction.InteractionCreateEvent) error {
	client := group.NewClient(c.Client)
	ctx := c.RequestContext()
	list, listErr := client.ListMembers(ctx, event.GroupOpenID, "")
	member, memberErr := client.GetMember(ctx, event.GroupOpenID, event.GroupMemberOpenID)
	blacklist, blacklistErr := client.ListBlacklist(ctx, event.GroupOpenID, group.PageOptions{})
	text := "## 群成员与黑名单"
	if listErr == nil {
		text += fmt.Sprintf("\n- 成员列表读取成功，首页 %d 人。", len(list.Members))
	} else {
		text += "\n- 成员列表：" + testFailure(listErr)
	}
	if memberErr == nil {
		text += "\n- 点击者详情读取成功，成员标识" + presence(member.MemberOpenID) + "。"
	} else {
		text += "\n- 点击者详情：" + testFailure(memberErr)
	}
	if blacklistErr == nil {
		text += fmt.Sprintf("\n- 黑名单读取成功，首页 %d 人。", len(blacklist.Users))
	} else {
		text += "\n- 黑名单：" + testFailure(blacklistErr)
	}
	return groupResult(c, text)
}

func (s *groupSuite) userInfoTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	target, ok := s.tester(event.GroupOpenID, event.GroupMemberOpenID)
	if !ok || target.C2CUserOpenID == "" {
		return s.bindingHelp(c)
	}
	info, err := c.Client.GetUserInfo(c.RequestContext(), target.C2CUserOpenID)
	if err != nil {
		return err
	}
	s.userMu.Lock()
	eventUser := s.userEvent
	s.userMu.Unlock()
	text := fmt.Sprintf("单聊资料读取成功。昵称 %s，头像 %s，允许主动消息 %t，关联用户标识 %s。",
		presence(info.Username), presence(info.Avatar), info.AllowProactiveMsg, openIDFingerprint(info.UnionOpenID))
	if eventUser.id == target.C2CUserOpenID {
		text += fmt.Sprintf("\n单聊消息字段对照：昵称 %s，头像 %s。", compareUserField(info.Username, eventUser.username), compareUserField(info.Avatar, eventUser.avatar))
	} else {
		text += "\n先在机器人单聊发送 /sdk-user-fields，再回来点本项对照消息字段。"
	}
	return groupResult(c, text)
}

func (s *groupSuite) recordEvent(c *types.Context, data []byte) {
	groupID := s.testGroup()
	if groupID == "" {
		return
	}
	var event struct {
		GroupOpenID string `json:"group_openid"`
	}
	if err := json.Unmarshal(data, &event); err != nil || event.GroupOpenID != groupID {
		return
	}
	s.eventMu.Lock()
	defer s.eventMu.Unlock()
	if s.eventCounts == nil {
		s.eventCounts = make(map[message.EventId]int)
		s.eventLatest = make(map[message.EventId]string)
	}
	s.eventCounts[c.Payload.T]++
	s.eventLatest[c.Payload.T] = summarizeGroupEvent(c.Payload.T, data)
}

func (s *groupSuite) groupEventsTest(c *types.Context, _ *interaction.InteractionCreateEvent) error {
	text := "## 群事件验收\n在 QQ 群设置中切换机器人主动消息、接收范围、管理员角色和一项管理员权限，随后重新打开本页查看计数。具体前后值和关联群标识见监听终端。测试后恢复设置。"
	if s.testGroup() == "" {
		text += "\n\n绑定测试账号或启动时指定测试群，即可在本页查看计数。"
	} else {
		s.eventMu.Lock()
		for _, kind := range groupEventTests {
			latest := s.eventLatest[kind]
			if latest == "" {
				latest = "尚未收到可核对的变更"
			}
			text += fmt.Sprintf("\n- `%s` %d 次。%s", kind, s.eventCounts[kind], latest)
		}
		s.eventMu.Unlock()
	}
	return c.Reply(message.Markdown(text).Buttons(
		button.Command("检查消息字段", "/sdk-message-fields").ID("sdk-message-fields").AutoSend(),
		groupButton("home", "返回验收菜单"),
	))
}

func groupMessageFields(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	return groupResult(c, fmt.Sprintf("事件 `%s`。群内昵称 %s，头像 %s，跨应用群标识 %s。",
		m.EventType, presence(m.Author.MemberNickname), presence(m.Author.Avatar), openIDFingerprint(m.UnionGroupOpenID)))
}

func presence(value string) string {
	if value == "" {
		return "未下发"
	}
	return "已下发"
}
