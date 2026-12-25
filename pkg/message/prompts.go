package message

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// SuggestPrompt 表示用户点击后会作为单聊消息发送的建议。
type SuggestPrompt struct {
	Text string `json:"text"`
}

// SuggestPrompt 为单聊文本或 Markdown 消息设置一至三条建议，替换已有建议。
// 每条建议最多 20 个 Unicode 码点，不能为空或仅包含空白。
func (m Outgoing) SuggestPrompt(texts ...string) Outgoing {
	if len(texts) > 3 {
		return m.fail(fmt.Errorf("%w: at most three suggestions", ErrInvalidMessage))
	}
	prompts := make([]SuggestPrompt, len(texts))
	for i, t := range texts {
		prompts[i].Text = t
	}
	if err := validatePrompts(prompts); err != nil {
		return m.fail(err)
	}
	return m.WithField("suggest_prompt", prompts)
}

func validatePrompts(prompts []SuggestPrompt) error {
	if len(prompts) < 1 || len(prompts) > 3 {
		return fmt.Errorf("%w: expected one to three suggestions", ErrInvalidMessage)
	}
	for i, p := range prompts {
		if !utf8.ValidString(p.Text) || strings.TrimSpace(p.Text) == "" || utf8.RuneCountInString(p.Text) > 20 {
			return fmt.Errorf("%w: invalid suggestion at index %d", ErrInvalidMessage, i)
		}
	}
	return nil
}
