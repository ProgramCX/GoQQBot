package message

import "fmt"

// 流式消息状态。发送建议时跳过 StreamStateFinished，最后使用 StreamStateCompleted。
const (
	StreamStateGenerating        = 1
	StreamStateFinished          = 10
	StreamStateGeneratingPrompts = 11
	StreamStateCompleted         = 20
)

// StreamChunk describes one C2C streaming update. Send updates sequentially and carry the preceding
// StreamChunk 描述一次单聊流式更新，需顺序发送，并将上次
// response ID in StreamMessageID. The caller owns ordering, persistence and recovery after uncertain failures.
// 响应 ID 放入 StreamMessageID；调用方负责顺序、持久化及不确定失败后的恢复。
type StreamChunk struct {
	InputMode string `json:"input_mode,omitempty"` // append (default) or replace; replace must preserve the already-sent prefix.
	// append 为默认追加模式，replace 为替换模式；替换必须保留已发送前缀。
	// InputState 使用 StreamState 系列常量，普通回复以 10 结束，带建议的回复以 20 结束。
	InputState int `json:"input_state"`
	Index      int `json:"index"` // Starts at zero; increase for subsequent updates.
	// 从零开始，后续更新递增。
	ContentType string `json:"content_type"` // text or markdown.
	// 文本或 Markdown。
	Content         string `json:"content_raw"`
	StreamMessageID string `json:"stream_msg_id,omitempty"`
	Sequence        int    `json:"msg_seq,omitempty"`
	// Wakeup explicitly requests a streaming wakeup message, subject to platform eligibility and quota.
	// Wakeup 显式请求流式唤醒消息，受平台资格及配额约束。
	Wakeup bool `json:"is_wakeup,omitempty"`
	// SuggestPrompts 仅在状态 20 的结束片段中发送。
	SuggestPrompts []SuggestPrompt `json:"suggest_prompt,omitempty"`
}

// StreamResult contains the current streaming ID and remaining character budget.
// StreamResult 包含当前流式 ID 及剩余字符预算。
// Raw and send-response decode error semantics are the same as ReplyResult.
// Raw 及发送响应解码错误的语义与 ReplyResult 相同。
type StreamResult struct {
	ReplyResult
	RemainingLength int `json:"remain_msg_len"`
}

// Validate 检查单个片段的字段。调用方负责维护跨片段的状态顺序。
func (c StreamChunk) Validate() error {
	if (c.InputMode != "" && c.InputMode != "append" && c.InputMode != "replace") || c.Index < 0 || c.Sequence < 0 || (c.ContentType != "text" && c.ContentType != "markdown") || (c.Index > 0) != (c.StreamMessageID != "") {
		return fmt.Errorf("%w: invalid stream chunk", ErrInvalidMessage)
	}
	switch c.InputState {
	case StreamStateGenerating, StreamStateFinished, StreamStateGeneratingPrompts:
		if c.SuggestPrompts != nil {
			return fmt.Errorf("%w: suggestions require input_state 20", ErrInvalidMessage)
		}
	case StreamStateCompleted:
		if c.SuggestPrompts != nil {
			return validatePrompts(c.SuggestPrompts)
		}
	default:
		return fmt.Errorf("%w: invalid input_state", ErrInvalidMessage)
	}
	return nil
}
