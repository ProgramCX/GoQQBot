package group

import (
	"context"

	"github.com/ProgramCX/GoQQBot/internal/apiwire"
)

// AnnouncementType 区分群公告和入群须知。
type AnnouncementType string

const (
	// AnnouncementNotice 表示群公告。
	AnnouncementNotice AnnouncementType = "announcement"
	// AnnouncementInstruction 表示入群须知。
	AnnouncementInstruction AnnouncementType = "instruction"
)

// Announcement 是一条群公告或入群须知。
type Announcement struct {
	Content string `json:"content"`
	// PublishTime 保留 QQ 返回的 RFC3339 时间。
	PublishTime     string           `json:"publish_time"`
	Pinned          bool             `json:"pinned"`
	PublisherOpenID string           `json:"publisher_openid"`
	PublisherName   string           `json:"publisher_name"`
	ReadCount       int              `json:"read_count"`
	Images          []string         `json:"images"`
	Type            AnnouncementType `json:"type"`
}

// AnnouncementPage 保留 QQ 返回的顺序，入群须知仅在首页出现。NextCursor 为空时已到末页。
type AnnouncementPage struct {
	Announces  []Announcement `json:"announces"`
	NextCursor string         `json:"next_cursor"`
}

// ListAnnouncements 查询一页群公告及入群须知。Limit 为 0 时使用平台默认的 10 条，最大为 50 条。
// QQ 会检查应用的白名单权限。
func (c *Client) ListAnnouncements(ctx context.Context, groupOpenID string, page PageOptions) (*AnnouncementPage, error) {
	path, err := apiwire.Path(groupPath+"/announces", groupOpenID)
	if err != nil {
		return nil, err
	}
	return getPage[AnnouncementPage](ctx, c, path, page, 50)
}
