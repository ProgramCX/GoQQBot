package api

import (
	"context"
	"net/http"

	"github.com/ProgramCX/GoQQBot/internal/apiwire"
)

// UserInfo 是与机器人建立好友关系的 QQ 用户的基本资料。
type UserInfo struct {
	// UnionOpenID 仅在绑定第三方应用时由 QQ 提供。
	UnionOpenID       string `json:"union_openid,omitempty"`
	Username          string `json:"username"`
	Avatar            string `json:"avatar"`
	AllowProactiveMsg bool   `json:"allow_proactive_msg"`
}

// GetUserInfo 按单聊用户 OpenID 查询基本资料。QQ 会检查好友关系。
func (c *Client) GetUserInfo(ctx context.Context, userOpenID string) (*UserInfo, error) {
	path, err := apiwire.Path("/v2/users/%s/info", userOpenID)
	if err != nil {
		return nil, err
	}
	return apiwire.Do[UserInfo](ctx, c, http.MethodGet, path, nil)
}
