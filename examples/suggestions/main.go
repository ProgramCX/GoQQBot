// 单聊自动建议与指定测试群的事件回复示例。
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func main() {
	path := flag.String("config", "config.yaml", "机器人配置文件")
	group := flag.String("test-group", "", "仅向此群 OpenID 回复入群和接收范围变更事件，默认关闭")
	flag.Parse()
	bot, err := goqqrobot.NewBot(*path, nil, goqqrobot.WithLogger(slog.Default()))
	if err != nil {
		log.Fatal(err)
	}
	bot.OnCommand("suggest", message.C2C_MESSAGE_CREATE, func(ctx *types.Context) error {
		return ctx.Reply(message.Text("选择要测试的消息类型").SuggestPrompt("/suggest-md", "/suggest-stream", "/suggest-wait"))
	})
	bot.OnCommand("suggest-md", message.C2C_MESSAGE_CREATE, func(ctx *types.Context) error {
		return ctx.Reply(message.Markdown("## 单聊自动建议").SuggestPrompt("/suggest", "/suggest-stream"))
	})
	bot.OnCommand("suggest-stream", message.C2C_MESSAGE_CREATE, func(ctx *types.Context) error { return stream(ctx, false) })
	bot.OnCommand("suggest-wait", message.C2C_MESSAGE_CREATE, func(ctx *types.Context) error { return stream(ctx, true) })
	if *group != "" {
		bot.OnEvent(message.GROUP_ADD_ROBOT, func(ctx *types.Context) error {
			e, err := ctx.GroupRobotChange()
			if err != nil || e.GroupOpenID != *group {
				return err
			}
			return ctx.ReplyText("已收到机器人入群事件。")
		})
		bot.OnEvent(message.GROUP_BOT_RECV_SCOPE_CHANGE, func(ctx *types.Context) error {
			e, err := ctx.GroupBotRecvScopeChange()
			if err != nil || e.GroupOpenID != *group {
				return err
			}
			return ctx.ReplyText("已收到消息接收范围变更事件。")
		})
	}
	if err := bot.StartWithGracefulShutdown(); err != nil {
		log.Fatal(err)
	}
}

func stream(ctx *types.Context, wait bool) error {
	states := []int{message.StreamStateGenerating}
	if wait {
		states = append(states, message.StreamStateGeneratingPrompts)
	}
	states = append(states, message.StreamStateCompleted)
	var id string
	for i, state := range states {
		chunk := message.StreamChunk{InputMode: "append", ContentType: "text", InputState: state, Index: i, StreamMessageID: id}
		switch state {
		case message.StreamStateGenerating:
			chunk.Content = "流式回复的正文。"
		case message.StreamStateGeneratingPrompts:
			// 实测 QQ 未显示状态 11 追加的文字，正文应在状态 1 发完。
			chunk.Content = "正在生成建议"
		case message.StreamStateCompleted:
			chunk.SuggestPrompts = []message.SuggestPrompt{{Text: "/suggest"}, {Text: "/suggest-md"}}
		}
		result, err := ctx.SendStreamChunk(ctx.RequestContext(), chunk)
		if err != nil {
			var failure *api.APIError
			if errors.As(err, &failure) {
				slog.Error("流式片段发送失败", "input_state", state, "status", failure.StatusCode, "code", failure.Code)
			} else {
				cause := err
				for errors.Unwrap(cause) != nil {
					cause = errors.Unwrap(cause)
				}
				slog.Error("流式片段发送失败", "input_state", state, "type", fmt.Sprintf("%T", cause),
					"invalid", errors.Is(err, message.ErrInvalidMessage), "response", result != nil)
			}
			return fmt.Errorf("发送流式片段（状态 %d）: %w", state, err)
		}
		id = result.ID
		slog.Info("流式片段已发送", "index", i, "input_state", state)
	}
	return nil
}
