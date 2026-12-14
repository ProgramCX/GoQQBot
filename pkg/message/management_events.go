package message

// 群成员管理事件使用 GROUP_MEMBER_EVENT 订阅。
const (
	GROUP_JOIN_REQUEST  EventId = "GROUP_JOIN_REQUEST"
	GROUP_MEMBER_ADD    EventId = "GROUP_MEMBER_ADD"
	GROUP_MEMBER_REMOVE EventId = "GROUP_MEMBER_REMOVE"
)

// 频道审核和表态事件分别使用 MESSAGE_AUDIT 和 GUILD_MESSAGE_REACTIONS 订阅。
const (
	MESSAGE_AUDIT_PASS      EventId = "MESSAGE_AUDIT_PASS"
	MESSAGE_AUDIT_REJECT    EventId = "MESSAGE_AUDIT_REJECT"
	MESSAGE_REACTION_ADD    EventId = "MESSAGE_REACTION_ADD"
	MESSAGE_REACTION_REMOVE EventId = "MESSAGE_REACTION_REMOVE"
)

// GroupMemberEvent 表示加入或退出群聊的成员。
type GroupMemberEvent struct {
	GroupOpenID      string `json:"group_openid"`
	UnionGroupOpenID string `json:"union_group_openid,omitempty"`
	MemberOpenID     string `json:"member_openid"`
	// UserOpenID 仅在部分退出事件中提供。
	UserOpenID string `json:"user_openid"`
	// Timestamp 是 Unix 秒。
	Timestamp int64 `json:"timestamp"`
}

// 以下群状态事件使用 GROUP_AND_C2C_EVENT 订阅。
const (
	// GROUP_BOT_PROACTIVE_MSG_CHANGE 表示机器人在群里的主动消息开关变更。
	GROUP_BOT_PROACTIVE_MSG_CHANGE EventId = "GROUP_BOT_PROACTIVE_MSG_CHANGE"
	// GROUP_BOT_RECV_SCOPE_CHANGE 表示机器人的群消息接收范围变更。
	GROUP_BOT_RECV_SCOPE_CHANGE EventId = "GROUP_BOT_RECV_SCOPE_CHANGE"
	// GROUP_MEMBER_ROLE_CHANGE 表示机器人在群里的成员角色变更。
	GROUP_MEMBER_ROLE_CHANGE EventId = "GROUP_MEMBER_ROLE_CHANGE"
	// GROUP_BOT_PERMISSION_CHANGE 表示机器人在群里的管理员权限变更。
	GROUP_BOT_PERMISSION_CHANGE EventId = "GROUP_BOT_PERMISSION_CHANGE"
)

// GroupRobotEvent 表示机器人进群或退群，Timestamp 为 Unix 秒。
type GroupRobotEvent struct {
	Timestamp        int64  `json:"timestamp"`
	GroupOpenID      string `json:"group_openid"`
	OperatorOpenID   string `json:"op_member_openid"`
	UnionGroupOpenID string `json:"union_group_openid,omitempty"`
}

// GroupBotProactiveMsgChangeEvent 记录群主动消息开关变更前后的状态，Timestamp 为 Unix 秒。
type GroupBotProactiveMsgChangeEvent struct {
	Timestamp                 int64  `json:"timestamp"`
	GroupOpenID               string `json:"group_openid"`
	BotOpenID                 string `json:"bot_openid"`
	OperatorOpenID            string `json:"op_member_openid"`
	AllowProactiveMsg         bool   `json:"allow_proactive_msg"`
	PreviousAllowProactiveMsg bool   `json:"previous_allow_proactive_msg"`
}

// GroupBotRecvScopeChangeEvent 记录群消息接收范围变更前后的设置，Timestamp 为 Unix 秒。
type GroupBotRecvScopeChangeEvent struct {
	Timestamp                     int64  `json:"timestamp"`
	GroupOpenID                   string `json:"group_openid"`
	BotOpenID                     string `json:"bot_openid"`
	OperatorOpenID                string `json:"op_member_openid"`
	ReceiveMessageSetting         string `json:"recv_msg_setting"`
	PreviousReceiveMessageSetting string `json:"previous_recv_msg_setting"`
}

// BotPermission 是 QQ 定义的群管理员权限标识。
type BotPermission string

const (
	// BotPermissionRemoveMember 允许移除群成员。
	BotPermissionRemoveMember BotPermission = "remove_member"
	// BotPermissionRecallOthersMessage 允许撤回其他成员的消息。
	BotPermissionRecallOthersMessage BotPermission = "recall_others_message"
	// BotPermissionAtAllMembers 允许发送 @全体成员 消息。
	BotPermissionAtAllMembers BotPermission = "at_all_members"
)

// BotPermissionItem 记录某项管理员权限是否已获群主授权。
type BotPermissionItem struct {
	Permission      BotPermission `json:"permission"`
	GroupAuthorized bool          `json:"group_authorized"`
}

// GroupMemberRoleChangeEvent 记录机器人在群里的角色变更，Timestamp 为 Unix 秒。
type GroupMemberRoleChangeEvent struct {
	Timestamp          int64  `json:"timestamp"`
	GroupOpenID        string `json:"group_openid"`
	MemberOpenID       string `json:"member_openid"`
	OperatorOpenID     string `json:"op_member_openid"`
	MemberRole         string `json:"member_role"`
	PreviousMemberRole string `json:"previous_member_role"`
	// AdminPermissions 是 QQ 随事件提供的管理员权限快照，可能为空。
	AdminPermissions []BotPermissionItem `json:"admin_permissions"`
}

// BotPermissionChangeItem 记录发生变更的权限及其新状态。
type BotPermissionChangeItem struct {
	Permission BotPermission `json:"permission"`
	Enabled    bool          `json:"enabled"`
}

// GroupBotPermissionChangeEvent 记录本次变更的管理员权限，Timestamp 为 Unix 秒。
type GroupBotPermissionChangeEvent struct {
	Timestamp      int64                     `json:"timestamp"`
	GroupOpenID    string                    `json:"group_openid"`
	BotOpenID      string                    `json:"bot_openid"`
	OperatorOpenID string                    `json:"op_member_openid"`
	Changes        []BotPermissionChangeItem `json:"changes"`
}
