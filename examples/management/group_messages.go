package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func privateReplyCheck(c *types.Context, target checkInputs) error {
	m, err := c.Message()
	if err != nil {
		return err
	}
	if m.GroupOpenID != target.GroupOpenID || m.Author.MemberOpenID != target.MemberOpenID || m.Author.Bot {
		return nil
	}
	ctx := c.RequestContext()
	private, err := c.SendPrivateReply(ctx, target.C2CUserOpenID, message.Text("群消息私聊回复验收。"))
	if err != nil {
		return fmt.Errorf("发送群消息私聊回复: %w", err)
	}
	if private.ID == "" {
		return errors.New("私聊回复响应缺少消息 ID")
	}
	log.Printf("私聊回复已发送 source=%q message_id=%q", m.ID, private.ID)
	group, err := c.SendReply(ctx, message.Text("同一来源的群内回复验收。"))
	if err != nil {
		return fmt.Errorf("私聊已发送，群内回复失败: %w", err)
	}
	if group.ID == "" {
		return errors.New("群内回复响应缺少消息 ID")
	}
	log.Printf("群内回复已发送 source=%q message_id=%q", m.ID, group.ID)
	return nil
}

func recallSeed(c *types.Context) error {
	m, err := c.Message()
	if err != nil {
		return err
	}
	if m.Author.Bot {
		return nil
	}
	result, err := c.SendReply(c.RequestContext(), message.Text("群撤回验收用消息。"))
	if err != nil {
		return err
	}
	if result.ID == "" {
		return errors.New("群回复响应缺少消息 ID")
	}
	log.Printf("群撤回测试样本 group_openid=%q message_id=%q", m.GroupOpenID, result.ID)
	return nil
}

type recallCheckInput struct {
	Expect string `json:"expect"`
}

type recallCheckResult struct {
	Status  string `json:"status"`
	Code    int    `json:"code,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
}

func checkGroupRecall(ctx context.Context, client *api.Client, groupID, messageID string, input recallCheckInput) (*recallCheckResult, error) {
	var expectedError error
	switch input.Expect {
	case "", "success":
		input.Expect = "success"
	case "other_member":
		expectedError = api.ErrRecalledByOtherMember
	case "already_recalled":
		expectedError = api.ErrAlreadyRecalled
	default:
		return nil, fmt.Errorf("未知的撤回预期 %q", input.Expect)
	}
	err := client.RecallMessage(ctx, message.Target{Scene: message.SceneGroup, ID: groupID}, messageID)
	if !errors.Is(err, expectedError) {
		if err == nil {
			return nil, fmt.Errorf("预期撤回返回 %s，QQ 实际完成了撤回", input.Expect)
		}
		return nil, fmt.Errorf("撤回结果与预期 %s 不符: %w", input.Expect, err)
	}
	result := &recallCheckResult{Status: input.Expect}
	var failure *api.APIError
	if errors.As(err, &failure) {
		result.Code, result.TraceID = failure.Code, failure.TraceID
	}
	return result, nil
}
