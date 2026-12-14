package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api/group"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/pkg/message/interaction"
	"github.com/ProgramCX/GoQQBot/pkg/message/text"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func (s *groupSuite) atEveryoneText(c *types.Context, event *interaction.InteractionCreateEvent) error {
	return s.sendAtEveryone(c, event, false)
}

func (s *groupSuite) atEveryoneMarkdown(c *types.Context, event *interaction.InteractionCreateEvent) error {
	return s.sendAtEveryone(c, event, true)
}

func (s *groupSuite) sendAtEveryone(c *types.Context, event *interaction.InteractionCreateEvent, markdown bool) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	kind := "普通文本"
	fragments := []text.Fragment{text.AtEveryone(), text.Plain(" 群验收测试，请核对客户端提醒。")}
	outgoing := message.TextParts(fragments...)
	if markdown {
		kind = "Markdown"
		outgoing = message.MarkdownParts(fragments...)
	}
	result, err := c.SendReply(c.RequestContext(), outgoing)
	if err != nil {
		return err
	}
	if result.ID == "" {
		return errors.New("@全体成员发送响应缺少消息 ID")
	}
	log.Printf("@全体成员请求成功 format=%s message_id=%q，请核对客户端提醒", kind, result.ID)
	return nil
}

func (s *groupSuite) recallMemberSample(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	if _, ok := s.tester(m.GroupOpenID, m.Author.MemberOpenID); !ok {
		return s.bindingHelp(c)
	}
	target := message.Target{Scene: message.SceneGroup, ID: m.GroupOpenID}
	if err := c.Client.RecallMessage(c.RequestContext(), target, m.ID); err != nil {
		return groupResult(c, "机器人撤回成员测试消息失败。"+testFailure(err))
	}
	log.Printf("机器人撤回成员测试消息成功 message_id=%q", m.ID)
	// 撤回后，QQ 可能不再接受以这条消息为来源的回复。结果在监听终端和撤回提示中核对。
	return nil
}

func (s *groupSuite) recallMenu(c *types.Context, _ *interaction.InteractionCreateEvent) error {
	return c.Reply(message.Markdown("## 撤回测试\n「重复撤回」会发送并撤回一条机器人测试消息，再核对第二次撤回。\n\n测试管理员撤回时，先由指定测试成员点「发管理员样本」。另一位管理员手动撤回样本后，再由测试成员点「核验管理员撤回」。").Columns(2).Buttons(
		groupButton("recall-self", "重复撤回"),
		groupButton("recall-sample", "发管理员样本"),
		groupButton("recall-other", "核验管理员撤回"),
		groupButton("home", "返回验收菜单"),
	))
}

func (s *groupSuite) selfRecallTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	ctx := c.RequestContext()
	result, err := c.SendReply(ctx, message.Text("机器人重复撤回测试样本。"))
	if err != nil {
		return err
	}
	if result.ID == "" {
		return errors.New("群撤回样本缺少消息 ID")
	}
	if _, err := checkGroupRecall(ctx, c.Client, event.GroupOpenID, result.ID, recallCheckInput{}); err != nil {
		return err
	}
	check, err := checkGroupRecall(ctx, c.Client, event.GroupOpenID, result.ID, recallCheckInput{Expect: "already_recalled"})
	if err != nil {
		return err
	}
	return groupResult(c, fmt.Sprintf("首次撤回成功，重复撤回返回 %d。请核对样本是否已消失。", check.Code))
}

func (s *groupSuite) otherRecallSample(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	result, err := c.SendReply(c.RequestContext(), message.Text("管理员手动撤回测试样本。请撤回这条消息，然后从上一页点「核验管理员撤回」。"))
	if err != nil {
		return err
	}
	if result.ID == "" {
		return errors.New("群撤回样本缺少消息 ID")
	}
	s.recallMu.Lock()
	s.recallID, s.recallUntil = result.ID, time.Now().Add(2*time.Minute)
	s.recallMu.Unlock()
	return nil
}

func (s *groupSuite) otherRecallTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	s.recallMu.Lock()
	id, until := s.recallID, s.recallUntil
	s.recallMu.Unlock()
	if id == "" || time.Now().After(until) {
		return groupResult(c, "没有有效样本。请返回撤回测试，先发送新样本。")
	}
	check, err := checkGroupRecall(c.RequestContext(), c.Client, event.GroupOpenID, id, recallCheckInput{Expect: "other_member"})
	if err != nil {
		return err
	}
	return groupResult(c, fmt.Sprintf("已确认样本由其他成员撤回，QQ 返回 %d。", check.Code))
}

func (s *groupSuite) muteMenu(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	return c.Reply(message.Markdown("## 禁言时长测试\n此测试会对你设置短时禁言，更新到期时间并查询核对，最后尝试解除。").Buttons(
		groupButton("mute-run", "开始禁言测试").Visited("已点击"), groupButton("home", "返回验收菜单"),
	))
}

func (s *groupSuite) muteTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	if !s.muteBusy.CompareAndSwap(false, true) {
		return groupResult(c, "已有禁言测试在执行。")
	}
	ctx := c.RequestContext()
	expected := time.Now().UTC().Truncate(time.Second).Add(2 * time.Minute)
	err := s.checkMuteDuration(ctx, group.NewClient(c.Client), event.GroupOpenID, event.GroupMemberOpenID, expected)
	s.muteBusy.Store(false)
	if err != nil {
		return err
	}
	return groupResult(c, "禁言到期时间核对通过（允许 ±1 秒），已解除测试禁言。")
}

// 实机回读的到期时间可能与请求相差一秒。
const muteExpiryTolerance = time.Second

func (s *groupSuite) checkMuteDuration(ctx context.Context, client *group.Client, groupID, memberID string, expected time.Time) (err error) {
	state, err := client.GetMuteSettings(ctx, groupID)
	if err != nil {
		return err
	}
	for _, member := range state.Members {
		if member.MemberOpenID == memberID {
			return errors.New("测试成员已有禁言，保留其现有状态")
		}
	}
	set := func(ctx context.Context, action group.MuteAction, expires string) error {
		return client.SetMemberMutes(ctx, groupID, []group.MemberMuteChange{{Action: action, MemberOpenID: memberID, ExpiresAt: expires}})
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if cleanupErr := set(cleanup, group.MuteDelete, ""); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("解除测试禁言: %w", cleanupErr))
		}
	}()
	if err := set(ctx, group.MuteAdd, expected.Add(-time.Minute).Format(time.RFC3339)); err != nil {
		return err
	}
	if err := set(ctx, group.MuteUpdate, expected.Format(time.RFC3339)); err != nil {
		return err
	}
	state, err = client.GetMuteSettings(ctx, groupID)
	if err != nil {
		return err
	}
	for _, member := range state.Members {
		if member.MemberOpenID == memberID {
			actual, err := time.Parse(time.RFC3339, member.ExpiresAt)
			if err != nil {
				return fmt.Errorf("解析实际禁言到期时间: %w", err)
			}
			delta := actual.Sub(expected)
			if delta.Abs() <= muteExpiryTolerance {
				log.Printf("禁言到期时间核对通过，预期 %s，实际 %s，偏差 %s", expected.Format(time.RFC3339), member.ExpiresAt, delta)
				return nil
			}
			return fmt.Errorf("禁言到期时间超出容差，预期 %s，实际 %s，偏差 %s（允许 ±%s）", expected.Format(time.RFC3339), member.ExpiresAt, delta, muteExpiryTolerance)
		}
	}
	return errors.New("禁言更新后查不到测试成员的记录")
}

func materialMenu(c *types.Context, _ *interaction.InteractionCreateEvent) error {
	return c.Reply(message.Markdown("## 图片与图文卡片\n图片对照比较同一个素材的两种 Markdown 写法。图文卡片请补充跳转和封面两个可公开访问的 HTTPS 地址，再 @机器人发送命令。").Buttons(
		groupButton("material-compare", "图片尺寸对照"),
		button.Command("发图文卡片", "/sdk-card ").ID("sdk-card"),
		groupButton("home", "返回验收菜单"),
	))
}

func (s *groupSuite) cardTest(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	scene := m.Scene()
	if scene == message.SceneC2C {
		if m.Author.UserOpenID == "" || m.Author.UserOpenID != s.boundPrivateUser() {
			return c.ReplyText("请先绑定测试账号，再在单聊用 /sdk-card 跳转HTTPS地址 封面HTTPS地址。")
		}
	} else if _, ok := s.tester(m.GroupOpenID, m.Author.MemberOpenID); !ok {
		return s.bindingHelp(c)
	}
	if len(c.Args) != 2 {
		return c.ReplyText("请发送 /sdk-card 跳转HTTPS地址 封面HTTPS地址。")
	}
	outgoing := message.Card(message.ImageTextCard{
		Title: "图文卡片验收", Description: "核对标题、说明、封面及点击跳转。",
		URL: c.Args[0], PictureURL: c.Args[1],
	})
	if _, err := outgoing.Build(scene); err != nil {
		return c.ReplyText("图文卡片需要两个有效的 HTTPS 地址。")
	}
	return c.Reply(outgoing)
}

func (s *groupSuite) materialTest(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if s.imagePath == "" {
		return groupResult(c, "启动时用 -ImageFile 指定可读取尺寸的本地 JPEG、PNG 或 GIF，再点击。")
	}
	if event.GroupMemberOpenID == "" {
		return groupResult(c, "QQ 本次未下发点击者标识，无法关联对照素材。")
	}
	if !s.imageBusy.CompareAndSwap(false, true) {
		return groupResult(c, "正在处理对照素材，请稍后再点。")
	}
	defer s.imageBusy.Store(false)
	if s.material != nil && (s.materialGroup != event.GroupOpenID || s.materialOwner != event.GroupMemberOpenID) {
		return groupResult(c, "已有对照素材，请由发起测试的成员先清理。")
	}
	if s.material == nil {
		image, err := c.UploadMarkdownImageFile(c.RequestContext(), s.imagePath)
		if err != nil {
			return err
		}
		log.Printf("群图片尺寸对照 image_id=%q", image.ID)
		s.material, s.materialGroup, s.materialOwner = image, event.GroupOpenID, event.GroupMemberOpenID
	}
	image := s.material
	actions := []button.Button{
		button.Callback("清理对照素材", image.ID).ID("sdk-group-material-delete"),
		groupButton("home", "返回验收菜单"),
	}
	if image.Width <= 0 || image.Height <= 0 {
		return c.Reply(message.Markdown("素材已上传，但未读到尺寸。请先清理，再换成 JPEG、PNG 或 GIF 重试。").Buttons(actions...))
	}
	sized, err := image.MarkdownText("A 带尺寸")
	if err != nil {
		return err
	}
	imageWithoutDimensions := *image
	imageWithoutDimensions.Width, imageWithoutDimensions.Height = 0, 0
	unsized, err := imageWithoutDimensions.MarkdownText("B 无尺寸")
	if err != nil {
		return err
	}
	return c.Reply(message.Markdown(fmt.Sprintf("## A 带尺寸（%d × %d）\n\n%s\n\n## B 无尺寸\n\n%s", image.Width, image.Height, sized, unsized)).Buttons(actions...))
}

func (s *groupSuite) deleteMaterial(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.imageBusy.CompareAndSwap(false, true) {
		return groupResult(c, "正在处理对照素材，请稍后再点。")
	}
	defer s.imageBusy.Store(false)
	if s.material == nil || event.GroupOpenID != s.materialGroup || event.GroupMemberOpenID != s.materialOwner ||
		event.Data.Resolved.ButtonData != s.material.ID {
		return groupResult(c, "请由上传这份对照素材的成员在原群清理。")
	}
	if err := c.Client.DeleteMarkdownImage(c.RequestContext(), s.material.ID); err != nil {
		return err
	}
	s.material, s.materialGroup, s.materialOwner = nil, "", ""
	return groupResult(c, "对照素材已清理。")
}
