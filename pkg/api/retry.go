package api

import (
	"context"
	"math/rand/v2"
	"time"
)

// WithGETRetries 设置无请求体的 GET 请求最多重试几次，默认关闭，最多 5 次。
// 收到 40011027 时先刷新令牌，同一请求只重试一次此类错误。
// QQ 服务端错误采用指数退避和随机延迟。所有重试共用同一上限和请求上下文。
func WithGETRetries(maxRetries int) ClientOption {
	return func(c *Client) { c.getRetries = min(5, max(0, maxRetries)) }
}

// Retryable 表示 QQ 允许重试该错误码。令牌失效时需先刷新，写入操作还需确认幂等性。
func (e *APIError) Retryable() bool {
	return e != nil && (e.Code == codeTokenRejected || (e.Code >= 50000000 && e.Code <= 59999999))
}

func waitForRetry(ctx context.Context, attempt int) error {
	delay := time.Second << attempt
	timer := time.NewTimer(delay + rand.N(delay/2))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
