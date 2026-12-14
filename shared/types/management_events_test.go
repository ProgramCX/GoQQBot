package types_test

import (
	"encoding/json"
	"testing"

	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func groupEvent(event message.EventId, body string) *types.Context {
	return &types.Context{Payload: &types.Payload{T: event, D: json.RawMessage(body)}}
}

func TestGroupBotChangeEvents(t *testing.T) {
	t.Run("proactive", func(t *testing.T) {
		ctx := groupEvent(message.GROUP_BOT_PROACTIVE_MSG_CHANGE, `{"bot_openid":"bot","allow_proactive_msg":false,"previous_allow_proactive_msg":true}`)
		event, err := ctx.GroupBotProactiveMsgChange()
		if err != nil || event.BotOpenID != "bot" || event.AllowProactiveMsg || !event.PreviousAllowProactiveMsg {
			t.Fatalf("unexpected proactive change: %+v, %v", event, err)
		}
		if _, err := ctx.GroupBotPermissionChange(); err == nil {
			t.Fatal("permission decoder accepted a proactive change")
		}
	})
	t.Run("scope", func(t *testing.T) {
		ctx := groupEvent(message.GROUP_BOT_RECV_SCOPE_CHANGE, `{"recv_msg_setting":"only_mention","previous_recv_msg_setting":"all","op_member_openid":"operator"}`)
		event, err := ctx.GroupBotRecvScopeChange()
		if err != nil || event.ReceiveMessageSetting != "only_mention" || event.PreviousReceiveMessageSetting != "all" || event.OperatorOpenID != "operator" {
			t.Fatalf("unexpected receive scope change: %+v, %v", event, err)
		}
	})
	t.Run("role", func(t *testing.T) {
		ctx := groupEvent(message.GROUP_MEMBER_ROLE_CHANGE, `{"member_role":"admin","previous_member_role":"member","admin_permissions":[{"permission":"remove_member","group_authorized":true}]}`)
		event, err := ctx.GroupMemberRoleChange()
		if err != nil || event.MemberRole != "admin" || event.PreviousMemberRole != "member" || len(event.AdminPermissions) != 1 ||
			event.AdminPermissions[0].Permission != message.BotPermissionRemoveMember || !event.AdminPermissions[0].GroupAuthorized {
			t.Fatalf("unexpected role change: %+v, %v", event, err)
		}
	})
	t.Run("permissions", func(t *testing.T) {
		ctx := groupEvent(message.GROUP_BOT_PERMISSION_CHANGE, `{"changes":[{"permission":"at_all_members","enabled":true},{"permission":"future_permission","enabled":false}]}`)
		event, err := ctx.GroupBotPermissionChange()
		if err != nil || len(event.Changes) != 2 || event.Changes[0].Permission != message.BotPermissionAtAllMembers ||
			!event.Changes[0].Enabled || event.Changes[1].Permission != "future_permission" {
			t.Fatalf("unexpected permission change: %+v, %v", event, err)
		}
	})
}

func TestGroupUnionOpenID(t *testing.T) {
	const body = `{"group_openid":"group","union_group_openid":"linked","author":{"member_nickname":"群昵称"},"mentions":[{"member_nickname":"被提及"}]}`
	for _, event := range []message.EventId{message.GROUP_ADD_ROBOT, message.GROUP_DEL_ROBOT} {
		got, err := groupEvent(event, body).GroupRobotChange()
		if err != nil || got.UnionGroupOpenID != "linked" {
			t.Fatalf("unexpected robot event: %+v, %v", got, err)
		}
	}
	for _, event := range []message.EventId{message.GROUP_MEMBER_ADD, message.GROUP_MEMBER_REMOVE} {
		got, err := groupEvent(event, body).GroupMemberChange()
		if err != nil || got.UnionGroupOpenID != "linked" {
			t.Fatalf("unexpected member event: %+v, %v", got, err)
		}
	}
	got, err := groupEvent(message.GROUP_MESSAGE_CREATE, body).Message()
	if err != nil || got.ConversationID() != "group" || got.UnionGroupOpenID != "linked" ||
		got.Author.MemberNickname != "群昵称" || len(got.Mentions) != 1 || got.Mentions[0].MemberNickname != "被提及" {
		t.Fatalf("unexpected group message: %v", err)
	}
}
