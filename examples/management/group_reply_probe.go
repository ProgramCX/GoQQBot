package main

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/pkg/message/interaction"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

type replyProbe struct {
	id         string
	created    time.Time
	quota      int
	attempts   int
	accepted   [2]int
	windowUsed [2][2]bool
	windowNote [2][2]string
	busy       bool
	stopped    bool
	last       string
	handled    map[string]bool
}

func (s *groupSuite) captureReplyProbe(c *types.Context) error {
	m, err := c.Message()
	if err != nil || m.Author.Bot {
		return err
	}
	target, ok := s.tester(m.GroupOpenID, m.Author.MemberOpenID)
	if !ok || target.C2CUserOpenID == "" {
		return s.bindingHelp(c)
	}
	if len(c.Args) != 1 || (c.Args[0] != "5" && c.Args[0] != "50" && c.Args[0] != "60m") {
		return groupResult(c, "请从「回复边界」选择 5 次、50 次或 60 分钟样本。")
	}
	created, err := time.Parse(time.RFC3339, m.Timestamp)
	if err != nil || m.ID == "" {
		return groupResult(c, "QQ 未提供有效的样本消息 ID 或发送时间，请重新发送样本命令。")
	}
	s.probeMu.Lock()
	if s.replyProbe.busy {
		s.probeMu.Unlock()
		return groupResult(c, "已有回复请求在执行，请稍后重建样本。")
	}
	if s.replyProbe.id == m.ID {
		s.probeMu.Unlock()
		return nil
	}
	quota := 0
	if c.Args[0] != "60m" {
		quota, _ = strconv.Atoi(c.Args[0])
	}
	s.replyProbe = replyProbe{id: m.ID, created: created, quota: quota}
	s.probeMu.Unlock()
	log.Printf("已保存群回复样本 fingerprint=%s mode=%s created=%s", openIDFingerprint(m.ID), c.Args[0], created.Format(time.RFC3339))
	// 样本命令本身保持零回复。状态菜单使用互动事件来源，不占用此样本的次数。
	return nil
}

func (s *groupSuite) replyProbePage(c *types.Context, event *interaction.InteractionCreateEvent) error {
	if !s.isTester(event) {
		return s.bindingHelp(c)
	}
	s.probeMu.Lock()
	probe := s.replyProbe
	s.probeMu.Unlock()
	text := "## 回复边界\n用普通群选择 5 次，开发者为该群群主或管理员时选择 50 次。按钮预填命令后请 @机器人发送，随后刷新本页确认样本。每次点击只发一条，交替走群内与私聊。"
	actions := []button.Button{
		button.Command("新建5次样本", "/sdk-reply-source 5").ID("sdk-probe-5"),
		button.Command("新建50次样本", "/sdk-reply-source 50").ID("sdk-probe-50"),
		button.Command("新建60分样本", "/sdk-reply-source 60m").ID("sdk-probe-60m"),
		groupButton("reply", "刷新样本"),
		button.Command("私聊回复演示", "/sdk-private-reply").ID("sdk-private-reply"),
		groupButton("home", "返回验收菜单"),
	}
	if probe.id != "" {
		fingerprint := openIDFingerprint(probe.id)
		text += fmt.Sprintf("\n\n当前样本 %s，已过 %s。群内成功 %d，私聊成功 %d。",
			fingerprint, time.Since(probe.created).Round(time.Second), probe.accepted[0], probe.accepted[1])
		if probe.quota == 0 {
			text += " 在 55 分钟至 59 分 45 秒、60 分 15 秒至 65 分钟各点击两条路径一次。"
			for phase, name := range []string{"到期前", "到期后"} {
				for scene, path := range []string{"群内", "私聊"} {
					note := probe.windowNote[phase][scene]
					if note == "" {
						note = "待测"
					}
					text += fmt.Sprintf("\n- %s · %s：%s", name, path, note)
				}
			}
		} else {
			text += fmt.Sprintf(" 预期在第 %d 次成功后遇到次数上限。", probe.quota)
		}
		if probe.last != "" {
			text += "\n\n最近一次：" + probe.last
		}
		if !probe.stopped {
			actions = append(actions,
				button.Callback("发一次群回复", fingerprint).ID("sdk-group-reply-group"),
				button.Callback("发一次私聊", fingerprint).ID("sdk-group-reply-c2c"),
			)
		}
	}
	return c.Reply(message.Markdown(text).Columns(2).Buttons(actions...))
}

func (s *groupSuite) sendGroupProbe(c *types.Context, event *interaction.InteractionCreateEvent) error {
	return s.sendReplyProbe(c, event, 0)
}

func (s *groupSuite) sendC2CProbe(c *types.Context, event *interaction.InteractionCreateEvent) error {
	return s.sendReplyProbe(c, event, 1)
}

func (p *replyProbe) reserve(fingerprint, interactionID string, age time.Duration, scene int) (phase int, notice string) {
	if p.id == "" || fingerprint != openIDFingerprint(p.id) {
		return 0, "当前按钮对应的样本已更换，请刷新回复边界页。"
	}
	if p.busy || p.stopped {
		return 0, "样本正在发送或已结束，请刷新查看结果。"
	}
	if p.handled[interactionID] {
		return 0, "这个按钮事件已处理，请刷新查看结果。"
	}
	if p.quota != 0 {
		if age < 0 || age >= 10*time.Minute {
			return 0, "次数测试请使用 10 分钟内的新样本。"
		}
	} else {
		switch {
		case age >= 55*time.Minute && age < 60*time.Minute-15*time.Second:
		case age >= 60*time.Minute+15*time.Second && age < 65*time.Minute:
			phase = 1
		default:
			return 0, "当前不在期限测试时段。请在 55 分至 59 分 45 秒或 60 分 15 秒至 65 分点按。"
		}
		if p.windowUsed[phase][scene] {
			return 0, "该路径在本时段已经试过，请查看结果。"
		}
		p.windowUsed[phase][scene] = true
	}
	p.attempts++
	p.busy = true
	if p.handled == nil {
		p.handled = make(map[string]bool)
	}
	p.handled[interactionID] = true
	return phase, ""
}

func (s *groupSuite) sendReplyProbe(c *types.Context, event *interaction.InteractionCreateEvent, scene int) error {
	fixture, ok := s.tester(event.GroupOpenID, event.GroupMemberOpenID)
	if !ok || fixture.C2CUserOpenID == "" {
		return s.bindingHelp(c)
	}
	s.probeMu.Lock()
	age := time.Since(s.replyProbe.created)
	phase, notice := s.replyProbe.reserve(event.Data.Resolved.ButtonData, event.ID, age, scene)
	sample := s.replyProbe
	s.probeMu.Unlock()
	if notice != "" {
		return groupResult(c, notice)
	}
	label := "群内"
	target := message.ReplyTarget{Scene: message.SceneGroup, ID: event.GroupOpenID, MessageID: sample.id}
	if scene == 1 {
		label = "私聊"
		target.Scene, target.ID = message.SceneC2C, fixture.C2CUserOpenID
	}
	result, err := c.Client.SendReply(c.RequestContext(), target,
		message.Text(fmt.Sprintf("回复验收 %s #%d（%s）", openIDFingerprint(sample.id), sample.attempts, label)).Sequence(sample.attempts))
	if err == nil && (result == nil || result.ID == "") {
		err = errors.New("发送响应缺少消息 ID")
	}
	if err != nil {
		logEventError(c, err)
	}
	s.probeMu.Lock()
	last := s.replyProbe.finish(scene, phase, err)
	s.probeMu.Unlock()
	log.Printf("回复边界 fingerprint=%s msg_seq=%d scene=%s age=%s %s", openIDFingerprint(sample.id), sample.attempts, target.Scene, age, last)
	return s.replyProbePage(c, event)
}

func (p *replyProbe) finish(scene, phase int, err error) string {
	p.busy = false
	var failure *api.APIError
	errors.As(err, &failure)
	if err == nil {
		p.accepted[scene]++
	}
	total := p.accepted[0] + p.accepted[1]
	if p.quota != 0 {
		if err == nil && total <= p.quota {
			p.last = fmt.Sprintf("成功，群内和私聊累计 %d 条。", total)
			return p.last
		}
		p.stopped = true
		switch {
		case err == nil:
			p.last = fmt.Sprintf("第 %d 条仍成功，超出所选 %d 次预期。", total, p.quota)
		case failure != nil && failure.Code == 40034128 && total == p.quota && p.accepted[0] > 0 && p.accepted[1] > 0:
			p.last = fmt.Sprintf("通过：两路共成功 %d 条，下一条被 QQ 拒绝（40034128）。", total)
		case failure != nil && failure.Code == 40034128 && total == p.quota:
			p.last = "遇到次数上限；此样本仅有一路成功，无法确认群内与私聊共用配额。"
		default:
			p.last = fmt.Sprintf("未确认所选配额，成功 %d 条后发送失败。%s", total, testFailure(err))
		}
		return p.last
	}
	if phase == 0 && err == nil {
		p.last = "到期前发送成功。"
	} else if phase == 1 && failure != nil && (failure.Code == 304103 || failure.Code == 40034005 || failure.Code == 40034128) {
		p.last = fmt.Sprintf("到期后被 QQ 拒绝，错误码 %d。", failure.Code)
	} else if err == nil {
		p.last = "超过 60 分钟后仍发送成功，请核对 QQ 下发的样本时间。"
	} else {
		p.last = "期限结果未确认。" + testFailure(err)
	}
	p.windowNote[phase][scene] = p.last
	return p.last
}
