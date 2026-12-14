package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

type groupBindCode struct {
	userOpenID string
	expires    time.Time
}

const groupBindCodeTTL = 5 * time.Minute

func (s *groupSuite) bindingHelp(c *types.Context) error {
	s.bindMu.Lock()
	locked := s.target.C2CUserOpenID != "" || s.bound.C2CUserOpenID != ""
	s.bindMu.Unlock()
	if locked {
		return groupResult(c, "本次验收已绑定测试成员，请由该成员在对应的测试群操作。")
	}
	return groupResult(c, "用测试账号单聊机器人发送 /sdk-bind 获取一次性绑定码。然后回测试群 @机器人，发送 /sdk-bind 绑定码。收到绑定成功提示后再点本项。")
}

func (s *groupSuite) tester(groupID, memberID string) (checkInputs, bool) {
	s.bindMu.Lock()
	defer s.bindMu.Unlock()
	target := s.target
	if s.bound.C2CUserOpenID != "" {
		target = s.bound
	}
	return target, memberID != "" && memberID == target.MemberOpenID && groupID == target.GroupOpenID
}

func (s *groupSuite) testGroup() string {
	s.bindMu.Lock()
	defer s.bindMu.Unlock()
	if s.target.GroupOpenID != "" {
		return s.target.GroupOpenID
	}
	return s.bound.GroupOpenID
}

func (s *groupSuite) issueBindCode(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	if m.Author.UserOpenID == "" {
		return c.ReplyText("QQ 没有下发这条单聊消息的用户标识，无法发放绑定码。")
	}
	code, notice, err := s.newBindCode(m.Author.UserOpenID, time.Now())
	if err != nil {
		return err
	}
	if notice != "" {
		return c.ReplyText(notice)
	}
	if err := c.ReplyText("回测试群 @机器人并发送：/sdk-bind " + code + "\n绑定码 5 分钟内可使用一次。"); err != nil {
		s.bindMu.Lock()
		delete(s.bindCodes, code)
		s.bindMu.Unlock()
		return err
	}
	return nil
}

func (s *groupSuite) newBindCode(userOpenID string, now time.Time) (code, notice string, err error) {
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", "", fmt.Errorf("生成绑定码: %w", err)
	}
	code = hex.EncodeToString(nonce[:])
	s.bindMu.Lock()
	defer s.bindMu.Unlock()
	if s.target.C2CUserOpenID != "" || s.bound.C2CUserOpenID != "" {
		return "", "本次验收已有绑定。请使用已绑定的测试账号。", nil
	}
	for key, entry := range s.bindCodes {
		if !now.Before(entry.expires) || entry.userOpenID == userOpenID {
			delete(s.bindCodes, key)
		}
	}
	const maxPending = 32
	if len(s.bindCodes) >= maxPending {
		return "", "当前有较多未使用的绑定码，等旧码过期后再申请。", nil
	}
	if s.bindCodes == nil {
		s.bindCodes = make(map[string]groupBindCode)
	}
	s.bindCodes[code] = groupBindCode{userOpenID: userOpenID, expires: now.Add(groupBindCodeTTL)}
	return code, "", nil
}

func (s *groupSuite) reserveBinding(code, groupID, memberID string, now time.Time) (checkInputs, string) {
	s.bindMu.Lock()
	defer s.bindMu.Unlock()
	if groupID == "" || memberID == "" {
		return checkInputs{}, "QQ 未下发群或群成员标识。请在测试群 @机器人发送绑定命令。"
	}
	if (s.target.GroupOpenID != "" && s.target.GroupOpenID != groupID) ||
		(s.target.MemberOpenID != "" && s.target.MemberOpenID != memberID) {
		return checkInputs{}, "请使用启动时指定的测试群和测试成员。"
	}
	if s.target.C2CUserOpenID != "" || s.bound.C2CUserOpenID != "" {
		return checkInputs{}, "本次验收已有绑定。请使用已绑定的测试账号。"
	}
	if s.binding {
		return checkInputs{}, "正在验证另一条绑定请求，请稍后重试。"
	}
	entry, ok := s.bindCodes[code]
	if !ok || !now.Before(entry.expires) {
		delete(s.bindCodes, code)
		return checkInputs{}, "绑定码无效、已使用或已过期。请单聊机器人重新发送 /sdk-bind。"
	}
	delete(s.bindCodes, code)
	s.binding = true
	return checkInputs{GroupOpenID: groupID, MemberOpenID: memberID, C2CUserOpenID: entry.userOpenID}, ""
}

func (s *groupSuite) bindFromGroup(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	if len(c.Args) != 1 {
		return s.bindingHelp(c)
	}
	target, notice := s.reserveBinding(strings.ToLower(c.Args[0]), m.GroupOpenID, m.Author.MemberOpenID, time.Now())
	if notice != "" {
		return groupResult(c, notice)
	}
	// 通过 QQ 的群消息私聊回复校验，确认单聊账号就是群消息发送者。
	result, err := c.SendPrivateReply(c.RequestContext(), target.C2CUserOpenID, message.Text("群测试账号验证成功。请回测试群继续验收。"))
	verified := err == nil && result != nil && result.ID != ""
	s.bindMu.Lock()
	s.binding = false
	if verified {
		s.bound = target
		clear(s.bindCodes)
	}
	s.bindMu.Unlock()
	if err != nil {
		logEventError(c, err)
		return groupResult(c, "绑定验证失败："+testFailure(err)+" 请使用同一 QQ 账号获取新绑定码。")
	}
	if !verified {
		return groupResult(c, "QQ 响应缺少私聊消息 ID。请重新申请绑定码。")
	}
	return groupResult(c, "测试账号绑定成功。现在可以点击单聊用户资料、私聊回复或禁言时长。")
}

func (s *groupSuite) privateReplyTest(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	target, ok := s.tester(m.GroupOpenID, m.Author.MemberOpenID)
	if !ok || target.C2CUserOpenID == "" {
		return s.bindingHelp(c)
	}
	if err := privateReplyCheck(c, target); err != nil {
		logEventError(c, err)
		return groupResult(c, "本项未通过："+testFailure(err))
	}
	return nil
}
