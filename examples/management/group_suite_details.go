package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api/group"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/pkg/message/interaction"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

var groupEventTests = [...]message.EventId{
	message.GROUP_BOT_PROACTIVE_MSG_CHANGE, message.GROUP_BOT_RECV_SCOPE_CHANGE,
	message.GROUP_MEMBER_ROLE_CHANGE, message.GROUP_BOT_PERMISSION_CHANGE,
	message.GROUP_ADD_ROBOT, message.GROUP_DEL_ROBOT, message.GROUP_MEMBER_ADD, message.GROUP_MEMBER_REMOVE,
}

func openIDFingerprint(id string) string {
	if id == "" {
		return "QQ 未下发"
	}
	sum := sha256.Sum256([]byte(id))
	return fmt.Sprintf("%x", sum[:6])
}

func summarizeGroupEvent(kind message.EventId, data []byte) string {
	switch kind {
	case message.GROUP_BOT_PROACTIVE_MSG_CHANGE:
		var event message.GroupBotProactiveMsgChangeEvent
		if json.Unmarshal(data, &event) == nil {
			return fmt.Sprintf("主动消息 %t → %t。", event.PreviousAllowProactiveMsg, event.AllowProactiveMsg)
		}
	case message.GROUP_BOT_RECV_SCOPE_CHANGE:
		var event message.GroupBotRecvScopeChangeEvent
		if json.Unmarshal(data, &event) == nil {
			return fmt.Sprintf("接收范围 %s → %s。", event.PreviousReceiveMessageSetting, event.ReceiveMessageSetting)
		}
	case message.GROUP_MEMBER_ROLE_CHANGE:
		var event message.GroupMemberRoleChangeEvent
		if json.Unmarshal(data, &event) == nil {
			return fmt.Sprintf("角色 %s → %s。%s", event.PreviousMemberRole, event.MemberRole, checkPermissionSnapshot(event.AdminPermissions))
		}
	case message.GROUP_BOT_PERMISSION_CHANGE:
		var event message.GroupBotPermissionChangeEvent
		if json.Unmarshal(data, &event) == nil {
			var changes []string
			for _, change := range event.Changes {
				changes = append(changes, fmt.Sprintf("%s=%t", change.Permission, change.Enabled))
			}
			if len(changes) > 0 {
				return strings.Join(changes, "，")
			}
			return "未返回变更项。"
		}
	case message.GROUP_ADD_ROBOT, message.GROUP_DEL_ROBOT, message.GROUP_MEMBER_ADD, message.GROUP_MEMBER_REMOVE:
		var event message.GroupRobotEvent
		if json.Unmarshal(data, &event) == nil {
			return "跨应用群标识：" + openIDFingerprint(event.UnionGroupOpenID)
		}
	}
	return "无可显示的变更数据。"
}

func checkPermissionSnapshot(items []message.BotPermissionItem) string {
	if len(items) == 0 {
		return "QQ 返回空的权限快照，未核对固定三项。"
	}
	expected := map[message.BotPermission]bool{
		message.BotPermissionRemoveMember: false, message.BotPermissionRecallOthersMessage: false,
		message.BotPermissionAtAllMembers: false,
	}
	values := make([]string, 0, len(items))
	for _, item := range items {
		present, known := expected[item.Permission]
		if !known || present {
			return fmt.Sprintf("权限快照有未知或重复的项 %s。", item.Permission)
		}
		expected[item.Permission] = true
		values = append(values, fmt.Sprintf("%s=%t", item.Permission, item.GroupAuthorized))
	}
	if len(values) != len(expected) {
		return fmt.Sprintf("权限快照仅返回 %d 项，固定三项未核对完整。%s", len(values), strings.Join(values, "，"))
	}
	return "固定三项均已返回。" + strings.Join(values, "，")
}

func announcementsTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	client := group.NewClient(c.Client)
	ctx := c.RequestContext()
	text, err := checkAnnouncementPages(func(cursor string) (*group.AnnouncementPage, error) {
		return client.ListAnnouncements(ctx, event.GroupOpenID, group.PageOptions{Limit: 2, Cursor: cursor})
	})
	if err != nil {
		return err
	}
	return c.Reply(message.Markdown(text).Buttons(groupButton("announce-details", "查看公告内容"), groupButton("home", "返回验收菜单")))
}

type announcementReview struct {
	page int
	next string
	busy bool
}

func (s *groupSuite) firstAnnouncementDetails(c *types.Context, event *interaction.InteractionCreateEvent) error {
	return s.showAnnouncementDetails(c, event, false)
}

func (s *groupSuite) nextAnnouncementDetails(c *types.Context, event *interaction.InteractionCreateEvent) error {
	return s.showAnnouncementDetails(c, event, true)
}

func (s *groupSuite) showAnnouncementDetails(c *types.Context, event *interaction.InteractionCreateEvent, next bool) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	s.announceMu.Lock()
	state := s.announce
	if state.busy {
		s.announceMu.Unlock()
		return groupResult(c, "公告详情正在读取，请稍后再点。")
	}
	cursor, page := "", 1
	if next {
		if state.next == "" || event.Data.Resolved.ButtonData != openIDFingerprint(state.next) {
			s.announceMu.Unlock()
			return groupResult(c, "该页游标已失效，请重新从「查看公告内容」进入。")
		}
		cursor, page = state.next, state.page+1
	}
	s.announce.busy = true
	s.announceMu.Unlock()
	result, err := group.NewClient(c.Client).ListAnnouncements(c.RequestContext(), event.GroupOpenID, group.PageOptions{Cursor: cursor, Limit: 1})
	s.announceMu.Lock()
	s.announce.busy = false
	if err == nil {
		s.announce = announcementReview{page: page, next: result.NextCursor}
	}
	s.announceMu.Unlock()
	if err != nil {
		return err
	}
	actions := []button.Button{groupButton("announce-details", "回公告首页"), groupButton("home", "返回验收菜单")}
	if result.NextCursor != "" && result.NextCursor != cursor {
		actions = append([]button.Button{button.Callback("下一条", openIDFingerprint(result.NextCursor)).ID("sdk-group-announce-next")}, actions...)
	}
	return c.Reply(message.Markdown(announcementDetails(page, result)).Columns(2).Buttons(actions...))
}

func announcementDetails(page int, result *group.AnnouncementPage) string {
	var text strings.Builder
	fmt.Fprintf(&text, "## 公告详情 · 第 %d 页\n本页 %d 条，下一页 %t。", page, len(result.Announces), result.NextCursor != "")
	for i, item := range result.Announces {
		kind := "未知类型"
		switch item.Type {
		case group.AnnouncementNotice:
			kind = "公告"
		case group.AnnouncementInstruction:
			kind = "入群须知"
		}
		fmt.Fprintf(&text, "\n\n### 第 %d 条 · %s\n置顶 %t，已读 %d。发布人标识 %s。\n\n发布时间\n%s\n\n发布人昵称\n%s\n\n正文\n%s", i+1, kind,
			item.Pinned, item.ReadCount, openIDFingerprint(item.PublisherOpenID),
			announcementLiteral(item.PublishTime), announcementLiteral(item.PublisherName), announcementLiteral(item.Content))
		fmt.Fprintf(&text, "\n\n图片地址 %d 个。", len(item.Images))
		for _, url := range item.Images {
			text.WriteString("\n" + announcementLiteral(url))
		}
	}
	return text.String()
}

func announcementLiteral(value string) string {
	if value == "" {
		return "空"
	}
	// 公告正文可能包含 Markdown 或 QQ 交互标签。将其作为验收数据展示。
	clean := strings.NewReplacer("`", "｀", "<", "＜", ">", "＞").Replace(value)
	return "```\n" + clean + "\n```"
}

func checkAnnouncementPages(fetch func(string) (*group.AnnouncementPage, error)) (string, error) {
	var text strings.Builder
	text.WriteString("## 公告分页验收")
	var cursor string
	var previous time.Time
	var notices, instructions, pinned, images int
	seen := make(map[string]bool)
	const maxPages = 5
	for page := 1; page <= maxPages; page++ {
		result, err := fetch(cursor)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&text, "\n- 第 %d 页 %d 条，下一页 %t。", page, len(result.Announces), result.NextCursor != "")
		for index, item := range result.Announces {
			switch item.Type {
			case group.AnnouncementInstruction:
				if page != 1 || index != 0 {
					return text.String() + "\n入群须知的位置异常，应只在首页第一条。", nil
				}
				instructions++
				if item.Pinned || item.ReadCount != 0 {
					return text.String() + "\n入群须知的置顶或已读人数与文档约定不符。", nil
				}
			case group.AnnouncementNotice:
				notices++
				if item.Pinned {
					pinned++
				}
				published, err := time.Parse(time.RFC3339, item.PublishTime)
				if err != nil || (!previous.IsZero() && published.After(previous)) {
					return text.String() + "\n公告时间无法解析或未按时间倒序返回。", nil
				}
				previous = published
			default:
				return text.String() + "\nQQ 返回了未识别的公告类型，请查看实机响应。", nil
			}
			images += len(item.Images)
		}
		cursor = result.NextCursor
		if cursor == "" {
			break
		}
		if seen[cursor] {
			return text.String() + "\nQQ 返回了重复游标，已停止翻页。", nil
		}
		seen[cursor] = true
	}
	fmt.Fprintf(&text, "\n\n核对到 %d 条公告、%d 条入群须知。", notices, instructions)
	fmt.Fprintf(&text, "其中公告置顶 %d 条，本次返回图片 URL %d 个。", pinned, images)
	if instructions == 0 {
		text.WriteString("本次未返回须知；添加须知后可核对首页位置。")
	}
	if len(seen) == 0 {
		text.WriteString("未取得下一页游标；添加超过一页的公告后复测。")
	} else if cursor != "" {
		text.WriteString("已核对前五页，末页尚未核对。")
	} else {
		text.WriteString("已用真实游标翻到末页。")
	}
	return text.String(), nil
}

func (s *groupSuite) groupInfoRate(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	if !s.rateBusy.CompareAndSwap(false, true) {
		return groupResult(c, "已有群资料限频测试在执行。")
	}
	defer s.rateBusy.Store(false)
	ctx, cancel := context.WithTimeout(c.RequestContext(), 20*time.Second)
	defer cancel()
	client := group.NewClient(c.Client)
	started := time.Now()
	const count = 31
	for i := 0; i < count; i++ {
		if i != 0 {
			timer := time.NewTimer(250 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return groupResult(c, fmt.Sprintf("完成 %d 次调用后停止，未确认限频变化。", i))
			case <-timer.C:
			}
		}
		if _, err := client.GetInfo(ctx, event.GroupOpenID); err != nil {
			logEventError(c, err)
			return groupResult(c, fmt.Sprintf("成功 %d 次，第 %d 次未通过。%s", i, i+1, testFailure(err)))
		}
	}
	return groupResult(c, fmt.Sprintf("同一应用在 %s 内成功查询群资料 %d 次，已验证能超过旧的每分钟 30 次门槛。这里分散发送，每秒 30 次的精确边界仍待单独测量。", time.Since(started).Round(time.Millisecond), count))
}

type observedC2CUser struct {
	id, username, avatar string
}

func (s *groupSuite) userFieldsTest(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	id := s.boundPrivateUser()
	if id == "" || id != m.Author.UserOpenID {
		return c.ReplyText("请先将本测试账号与群验收绑定，再发送 /sdk-user-fields。")
	}
	s.userMu.Lock()
	s.userEvent = observedC2CUser{id: id, username: m.Author.Username, avatar: m.Author.Avatar}
	s.userMu.Unlock()
	return c.ReplyText(fmt.Sprintf("单聊消息昵称%s，头像%s。返回测试群点击「单聊用户资料」对照。", presence(m.Author.Username), presence(m.Author.Avatar)))
}

func (s *groupSuite) boundPrivateUser() string {
	s.bindMu.Lock()
	defer s.bindMu.Unlock()
	if s.bound.C2CUserOpenID != "" {
		return s.bound.C2CUserOpenID
	}
	return s.target.C2CUserOpenID
}

func compareUserField(info, event string) string {
	switch {
	case event == "":
		return "单聊消息未下发"
	case info == "":
		return "资料接口未下发"
	case event == info:
		return "原始值一致"
	default:
		return "原始值不同，请核对客户端资料"
	}
}
