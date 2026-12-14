package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/api/group"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/interaction"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

type groupMenuTransport func(*http.Request) (*http.Response, error)

func (f groupMenuTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGroupAtEveryoneActionsSendBothMessageForms(t *testing.T) {
	for _, tc := range []struct {
		name string
		md   bool
		want int
	}{
		{"plain", false, int(message.PLAINTEXT)},
		{"markdown", true, int(message.MARKDOWN)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			suite := &groupSuite{target: checkInputs{GroupOpenID: "test-group", MemberOpenID: "tester"}}
			sent := 0
			client := api.NewClient("test", "secret", api.WithHTTPClient(&http.Client{
				Transport: groupMenuTransport(func(r *http.Request) (*http.Response, error) {
					body := `{"id":"sent-message"}`
					switch r.URL.Path {
					case "/app/getAppAccessToken":
						body = `{"access_token":"token","expires_in":7200}`
					case "/v2/groups/test-group/messages":
						sent++
						var outgoing struct {
							Type    int    `json:"msg_type"`
							EventID string `json:"event_id"`
							Content string `json:"content"`
							MD      struct {
								Content string `json:"content"`
							} `json:"markdown"`
						}
						if err := json.NewDecoder(r.Body).Decode(&outgoing); err != nil {
							t.Fatal(err)
						}
						content := outgoing.Content
						if tc.md {
							content = outgoing.MD.Content
						}
						if outgoing.Type != tc.want || outgoing.EventID != "click-source" || !strings.HasPrefix(content, "<qqbot-at-everyone />") {
							t.Fatalf("wrong mention message: %+v", outgoing)
						}
					default:
						t.Fatalf("unexpected request: %s", r.URL.Path)
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
				}),
			}))
			c := &types.Context{Context: t.Context(), Client: client, Payload: &types.Payload{
				T: message.INTERACTION_CREATE, ID: "click-source",
				D: json.RawMessage(`{"id":"click","scene":"group","group_openid":"test-group","group_member_openid":"tester"}`),
			}}
			event, err := c.Interaction()
			if err != nil {
				t.Fatal(err)
			}
			action := suite.atEveryoneText
			if tc.md {
				action = suite.atEveryoneMarkdown
			}
			if err := action(c, event); err != nil || sent != 1 {
				t.Fatalf("mention sent %d times, error %v", sent, err)
			}
		})
	}
}

func TestAnnouncementDetailsShowEveryFieldWithoutActiveMentions(t *testing.T) {
	text := announcementDetails(1, &group.AnnouncementPage{
		NextCursor: "opaque-next",
		Announces: []group.Announcement{
			{Type: group.AnnouncementInstruction, Content: "入群须知正文"},
			{Type: group.AnnouncementNotice, Content: "公告正文\n```\n<qqbot-at-everyone />", PublishTime: "2026-12-15T02:00:00+08:00",
				Pinned: true, PublisherName: "测试发布人", PublisherOpenID: "publisher", ReadCount: 17,
				Images: []string{"https://example.test/first.png", "https://example.test/second.png"}},
		},
	})
	for _, expected := range []string{
		"入群须知正文", "公告正文", "2026-12-15T02:00:00+08:00", "置顶 true", "已读 17",
		"测试发布人", openIDFingerprint("publisher"), "https://example.test/first.png",
		"https://example.test/second.png", "下一页 true",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("announcement reply missing %q", expected)
		}
	}
	if strings.Contains(text, "<qqbot-at-everyone />") || strings.Contains(text, "opaque-next") {
		t.Fatal("announcement markup or pagination cursor leaked into group output")
	}
}

func TestMuteDurationChecksExpiryAndAlwaysClearsTestMute(t *testing.T) {
	expected := time.Date(2026, 12, 14, 18, 16, 59, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		expires string
		pass    bool
	}{
		{"same instant in Beijing time", "2026-12-15T02:16:59+08:00", true},
		{"one second early as seen in QQ", "2026-12-15T02:16:58+08:00", true},
		{"one second late", "2026-12-15T02:17:00+08:00", true},
		{"two seconds early", "2026-12-15T02:16:57+08:00", false},
		{"original mute still in effect", "2026-12-15T02:15:59+08:00", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []group.MemberMuteChange
			reads := 0
			client := group.NewClient(api.NewClient("test", "secret", api.WithHTTPClient(&http.Client{
				Transport: groupMenuTransport(func(r *http.Request) (*http.Response, error) {
					body := "{}"
					switch r.URL.Path {
					case "/app/getAppAccessToken":
						body = `{"access_token":"test-token","expires_in":7200}`
					case "/v2/groups/test-group/restrict_chat_setting":
						switch r.Method {
						case http.MethodGet:
							reads++
							if reads == 2 {
								body = `{"members":[{"member_openid":"tester","mute_expire_at":"` + tc.expires + `"}]}`
							}
						case http.MethodPost:
							var request struct {
								Members []group.MemberMuteChange `json:"members"`
							}
							if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Members) != 1 || request.Members[0].MemberOpenID != "tester" {
								t.Fatalf("unexpected mute request: %+v, %v", request, err)
							}
							actions = append(actions, request.Members[0])
						default:
							t.Fatalf("unexpected method: %s", r.Method)
						}
					default:
						t.Fatalf("unexpected path: %s", r.URL.Path)
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
				}),
			})))
			err := (&groupSuite{}).checkMuteDuration(t.Context(), client, "test-group", "tester", expected)
			if (err == nil) != tc.pass {
				t.Errorf("mute duration check: %v, want pass=%t", err, tc.pass)
			}
			if reads != 2 || len(actions) != 3 || actions[0].Action != group.MuteAdd || actions[1].Action != group.MuteUpdate ||
				actions[1].ExpiresAt != expected.Format(time.RFC3339) || actions[2].Action != group.MuteDelete {
				t.Fatalf("mute sequence: %d reads, actions %+v", reads, actions)
			}
		})
	}
}

func TestGroupMenuBuildsAndRoutesButtons(t *testing.T) {
	suite := &groupSuite{}
	routes := make(map[string]bool)
	for _, entry := range suite.buttons() {
		id := "sdk-group-" + entry.id
		if routes[id] {
			t.Fatalf("duplicate route %s", id)
		}
		routes[id] = entry.run != nil
	}
	body, err := groupMenu().Build(message.SceneGroup)
	if err != nil {
		t.Fatal(err)
	}
	var keyboard interaction.Keyboard
	if err := json.Unmarshal(body["keyboard"], &keyboard); err != nil {
		t.Fatal(err)
	}
	if keyboard.Content == nil || len(keyboard.Content.Rows) != 5 {
		t.Fatalf("unexpected group menu layout: %+v", keyboard)
	}
	callbacks := 0
	for _, row := range keyboard.Content.Rows {
		for _, item := range row.Buttons {
			switch item.Action.Type {
			case interaction.ActionTypeCallback:
				callbacks++
				if !routes[item.ID] {
					t.Fatalf("menu button %s has no callback", item.ID)
				}
			default:
				t.Fatalf("unexpected button action %d", item.Action.Type)
			}
		}
	}
	if callbacks != 10 {
		t.Fatalf("unexpected button actions: %d callbacks", callbacks)
	}
}

func TestGroupMenuCountsDecodedEventsFromTestGroup(t *testing.T) {
	suite := &groupSuite{target: checkInputs{GroupOpenID: "test-group"}}
	ctx := &types.Context{Payload: &types.Payload{T: message.GROUP_BOT_PERMISSION_CHANGE}}
	suite.recordEvent(ctx, []byte(`{"group_openid":"unrelated"}`))
	suite.recordEvent(ctx, []byte(`{"group_openid":"test-group"}`))
	if got := suite.eventCounts[message.GROUP_BOT_PERMISSION_CHANGE]; got != 1 {
		t.Fatalf("counted %d events, want 1", got)
	}
}

func TestGroupMenuAcknowledgesBeforeExecutingInConfiguredGroup(t *testing.T) {
	for _, groupID := range []string{"test-group", "other-group"} {
		t.Run(groupID, func(t *testing.T) {
			suite := &groupSuite{target: checkInputs{GroupOpenID: "test-group"}}
			wantAction := groupID == "test-group"
			acked, ran := false, false
			client := api.NewClient("test", "secret", api.WithHTTPClient(&http.Client{Transport: groupMenuTransport(func(r *http.Request) (*http.Response, error) {
				body := "{}"
				switch r.URL.Path {
				case "/app/getAppAccessToken":
					body = `{"access_token":"test-token","expires_in":7200}`
				case "/interactions/click":
					var data struct {
						Code interaction.InteractionCallbackCode `json:"code"`
					}
					wantCode := interaction.InteractionCallbackCodeNoPermission
					if wantAction {
						wantCode = interaction.InteractionCallbackCodeSuccess
					}
					if err := json.NewDecoder(r.Body).Decode(&data); err != nil || data.Code != wantCode || r.Method != http.MethodPut || acked {
						t.Fatalf("unexpected ACK: %+v, %v", data, err)
					}
					acked = true
				default:
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}))
			payload := &types.Payload{T: message.INTERACTION_CREATE, D: json.RawMessage(`{"id":"click","type":11,"scene":"group","group_openid":"` + groupID + `"}`)}
			ctx := &types.Context{Context: t.Context(), Client: client, Payload: payload}
			handler := suite.wrap(func(_ *types.Context, event *interaction.InteractionCreateEvent) error {
				if !acked || event.GroupOpenID != "test-group" {
					t.Fatalf("action ran before ACK or for the wrong group")
				}
				ran = true
				return nil
			})
			if err := handler(ctx); err != nil || !acked || ran != wantAction {
				t.Fatalf("callback outcome: acked=%t ran=%t err=%v", acked, ran, err)
			}
		})
	}
}

func TestGroupBindingRequiresQQVerification(t *testing.T) {
	for _, accepted := range []bool{true, false} {
		name := "rejected"
		if accepted {
			name = "verified"
		}
		t.Run(name, func(t *testing.T) {
			suite := &groupSuite{target: checkInputs{GroupOpenID: "test-group"}}
			code, notice, err := suite.newBindCode("c2c-user", time.Now())
			if err != nil || notice != "" || code == "" {
				t.Fatalf("issue code failed: %q, %v", notice, err)
			}
			var calls []string
			client := api.NewClient("test", "secret", api.WithHTTPClient(&http.Client{Transport: groupMenuTransport(func(r *http.Request) (*http.Response, error) {
				status, body := http.StatusOK, `{"id":"sent"}`
				switch r.URL.Path {
				case "/app/getAppAccessToken":
					body = `{"access_token":"test-token","expires_in":7200}`
				case "/v2/users/c2c-user/messages", "/v2/groups/test-group/messages":
					calls = append(calls, r.URL.Path)
					var outgoing struct {
						MessageID string `json:"msg_id"`
						Sequence  int    `json:"msg_seq"`
					}
					if err := json.NewDecoder(r.Body).Decode(&outgoing); err != nil || outgoing.MessageID != "source" || outgoing.Sequence != len(calls) {
						t.Fatalf("unexpected binding reply: %+v, %v", outgoing, err)
					}
					if r.URL.Path == "/v2/users/c2c-user/messages" && !accepted {
						status, body = http.StatusBadRequest, `{"code":40184001}`
					}
				default:
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}))
			c := &types.Context{
				Context: t.Context(), Client: client, Args: []string{code},
				Payload: &types.Payload{T: message.GROUP_AT_MESSAGE_CREATE, D: json.RawMessage(`{"id":"source","group_openid":"test-group","author":{"member_openid":"member"}}`)},
			}
			if err := suite.bindFromGroup(c); err != nil {
				t.Fatal(err)
			}
			if len(calls) != 2 || calls[0] != "/v2/users/c2c-user/messages" || calls[1] != "/v2/groups/test-group/messages" {
				t.Fatalf("unexpected verification requests: %v", calls)
			}
			target, ok := suite.tester("test-group", "member")
			if ok != accepted || (ok && target.C2CUserOpenID != "c2c-user") {
				t.Fatalf("unexpected binding: %+v, %t", target, ok)
			}
			if _, ok := suite.tester("test-group", "other-member"); ok {
				t.Fatal("unrelated member inherited the binding")
			}
			if _, notice := suite.reserveBinding(code, "test-group", "member", time.Now()); notice == "" {
				t.Fatal("binding code could be reused")
			}
		})
	}
}

func TestGroupBindingRespectsConfiguredGroupAndExpiry(t *testing.T) {
	suite := &groupSuite{target: checkInputs{GroupOpenID: "test-group"}}
	now := time.Now()
	code, notice, err := suite.newBindCode("c2c-user", now)
	if err != nil || notice != "" {
		t.Fatalf("create code: %s, %v", notice, err)
	}
	if _, notice := suite.reserveBinding(code, "other-group", "member", now); notice == "" {
		t.Fatal("accepted code in a group outside the fixture")
	}
	if _, notice := suite.reserveBinding(code, "test-group", "member", now.Add(groupBindCodeTTL)); notice == "" {
		t.Fatal("accepted expired binding code")
	}
}
