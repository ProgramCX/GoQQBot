package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func TestCheckSeparatesWriteMissingFixtureAndPermission(t *testing.T) {
	op := operation{write: true, run: func(context.Context, []string, []byte) (any, error) {
		t.Fatal("batch check attempted a write")
		return nil, nil
	}}
	if got := checkOperation(t.Context(), "channel-delete", op, checkInputs{}); got.Status != "manual" {
		t.Fatalf("write result = %+v", got)
	}
	op.write = false
	op.ids = "channel-id"
	if got := checkOperation(t.Context(), "channel-online", op, checkInputs{ChannelID: "text"}); got.Status != "missing_fixture" {
		t.Fatalf("missing audio fixture result = %+v", got)
	}
	op.run = func(_ context.Context, ids []string, _ []byte) (any, error) {
		if len(ids) != 1 || ids[0] != "audio" {
			t.Fatalf("unexpected channel IDs: %v", ids)
		}
		return nil, &api.APIError{StatusCode: 400, Code: 11253, TraceID: "trace"}
	}
	if got := checkOperation(t.Context(), "channel-online", op, checkInputs{AudioChannelID: "audio"}); got.Status != "permission_blocked" || got.Code != 11253 || got.TraceID != "trace" {
		t.Fatalf("permission result = %+v", got)
	}
}

func TestReadOnlyCheckUsesC2COpenID(t *testing.T) {
	input := checkInputs{UserID: "channeluser", MemberOpenID: "groupmember"}
	op := operations(nil)["c2c-user-info"]
	result := checkOperation(t.Context(), "c2c-user-info", op, input)
	if result.Status != "missing_fixture" || result.Reason != "缺少 c2c_user_openid" {
		t.Fatalf("unexpected status: %+v", result)
	}
	input.C2CUserOpenID = "friend"
	op.run = func(_ context.Context, ids []string, _ []byte) (any, error) {
		if len(ids) != 1 || ids[0] != "friend" {
			t.Fatalf("unexpected C2C ID: %v", ids)
		}
		return nil, &api.APIError{Code: 40184001}
	}
	if got := checkOperation(t.Context(), "c2c-user-info", op, input); got.Status != "permission_blocked" {
		t.Fatalf("unexpected friendship status: %+v", got)
	}
}

func TestPrivateReplyIgnoresOtherGroupOrSender(t *testing.T) {
	for _, body := range []string{
		`{"group_openid":"other","author":{"member_openid":"tester"}}`,
		`{"group_openid":"group","author":{"member_openid":"other"}}`,
		`{"group_openid":"group","author":{"member_openid":"tester","bot":true}}`,
	} {
		ctx := &types.Context{Payload: &types.Payload{T: message.GROUP_AT_MESSAGE_CREATE, D: json.RawMessage(body)}}
		if err := privateReplyCheck(ctx, checkInputs{GroupOpenID: "group", MemberOpenID: "tester", C2CUserOpenID: "friend"}); err != nil {
			t.Fatalf("unexpected reply attempt: %v", err)
		}
	}
}
