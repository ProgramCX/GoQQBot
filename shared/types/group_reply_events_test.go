package types_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func TestReplyToGroupLifecycleEvent(t *testing.T) {
	for _, event := range []message.EventId{message.GROUP_ADD_ROBOT, message.GROUP_BOT_RECV_SCOPE_CHANGE} {
		ctx := groupEvent(event, `{"group_openid":"group","id":"inner"}`)
		ctx.Client = client(func(r *http.Request) (*http.Response, error) {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if r.URL.Path != "/v2/groups/group/messages" || body["event_id"] != "outer" || body["msg_id"] != nil || body["msg_seq"] != nil {
				t.Fatal(r.URL.Path, body)
			}
			return response(200, sent), nil
		})
		if err := ctx.ReplyText("hello"); !errors.Is(err, types.ErrInvalidReplyContext) {
			t.Fatal(err)
		}
		ctx.Payload.ID = "outer"
		if err := ctx.ReplyText("hello"); err != nil {
			t.Fatal(err)
		}
		ctx.Payload.T = message.GROUP_DEL_ROBOT
		if err := ctx.ReplyText("hello"); !errors.Is(err, types.ErrUnsupportedReply) {
			t.Fatal(err)
		}
	}
}

// 从完整事件构造请求，核对发送字段，并验证平台拒绝回复时不会重发或改发主动消息。
func TestGroupEventReplyWire(t *testing.T) {
	for _, tc := range []struct {
		name, frame string
		reject      bool
	}{
		{"join", `{"op":0,"s":7,"t":"GROUP_ADD_ROBOT","id":"event/A+1=","d":{"timestamp":1796119332,"group_openid":"group","op_member_openid":"member","union_group_openid":"union"}}`, false},
		{"scope", `{"op":0,"s":8,"t":"GROUP_BOT_RECV_SCOPE_CHANGE","id":"event/A+1=","d":{"timestamp":1796119332,"group_openid":"group","bot_openid":"bot","op_member_openid":"member","recv_msg_setting":"all","previous_recv_msg_setting":"only_mention"}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var payload types.Payload
			if err := json.Unmarshal([]byte(tc.frame), &payload); err != nil {
				t.Fatal(err)
			}
			ctx := &types.Context{Payload: &payload}
			switch payload.T {
			case message.GROUP_ADD_ROBOT:
				if _, err := ctx.GroupRobotChange(); err != nil {
					t.Fatal(err)
				}
			case message.GROUP_BOT_RECV_SCOPE_CHANGE:
				if _, err := ctx.GroupBotRecvScopeChange(); err != nil {
					t.Fatal(err)
				}
			default:
				t.Fatal(payload.T)
			}
			calls := 0
			ctx.Client = client(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodPost || r.URL.String() != "https://api.bot.qq.com/v2/groups/group/messages" || r.Header.Get("Content-Type") != "application/json" {
					t.Fatal(r.Method, r.URL)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if len(body) != 3 || body["event_id"] != "event/A+1=" || body["msg_type"] != float64(0) || body["content"] != "A" {
					t.Fatal(body)
				}
				if tc.reject {
					return response(400, `{"code":40034027,"trace_id":"trace"}`), nil
				}
				return response(200, sent), nil
			})
			err := ctx.ReplyText("A")
			if calls != 1 {
				t.Fatalf("requests = %d", calls)
			}
			if tc.reject {
				var failure *api.APIError
				if !errors.As(err, &failure) || failure.Code != 40034027 || failure.TraceID != "trace" || failure.Retryable() {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}
