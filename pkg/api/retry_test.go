package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func TestQQRetryCodes(t *testing.T) {
	for _, code := range []int{0, 40011027, 40011028, 49999999, 50000000, 59999999, 60000000} {
		e := &APIError{Code: code}
		if e.Retryable() != (code == 40011027 || code == 50000000 || code == 59999999) {
			t.Fatal(code)
		}
	}
	for code, target := range map[int]error{40011027: ErrTokenRejected, 40011028: ErrRelationshipInvalid, 40054004: ErrRelationshipInvalid, 40034101: ErrRelationshipInvalid, 40011036: ErrRelationshipInvalid, 40034145: ErrProactiveQuotaExceeded, 40034146: ErrProactiveQuotaExceeded, 40054013: ErrProactiveDisabled, 40034105: ErrProactiveDisabled} {
		if !errors.Is(&APIError{Code: code}, target) {
			t.Fatal(code)
		}
	}
}

func TestRequestRetryLimits(t *testing.T) {
	for _, tc := range []struct {
		method            string
		body              any
		limit, code, want int
	}{
		{"GET", nil, 0, 50000000, 1},
		{"GET", nil, 1, 50000000, 2},
		{"GET", nil, 3, 40011027, 2},
		{"GET", nil, 2, 40054013, 1},
		{"POST", nil, 3, 40011027, 1},
		{"POST", nil, 3, 50000001, 1},
		{"DELETE", nil, 3, 50000000, 1},
		{"GET", "body", 3, 50000000, 1},
	} {
		calls := 0
		tokens := 0
		c := NewClient("test", "test", WithGETRetries(tc.limit), WithHTTPClient(&http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/app/getAppAccessToken" {
				tokens++
				return response(`{"access_token":"test","expires_in":7200}`), nil
			}
			calls++
			return response(fmt.Sprintf(`{"err_code":%d}`, tc.code)), nil
		})}))
		_, err := c.Request(context.Background(), tc.method, "/check", tc.body)
		var failure *APIError
		if !errors.As(err, &failure) || failure.Code != tc.code || calls != tc.want {
			t.Fatal(tc, err, calls)
		}
		if tc.code == 40011027 && tokens != tc.want {
			t.Fatal(tokens)
		}
	}
}

func TestConcurrentTokenRejection(t *testing.T) {
	var tokens atomic.Int32
	c := NewClient("test", "test", WithGETRetries(1), WithHTTPClient(&http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/app/getAppAccessToken" {
			return response(fmt.Sprintf(`{"access_token":"test%d","expires_in":7200}`, tokens.Add(1))), nil
		}
		if r.Header.Get("Authorization") == "QQBot test1" {
			return response(`{"err_code":40011027}`), nil
		}
		return response("{}"), nil
	})}))
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Get(context.Background(), "/check"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if tokens.Load() != 2 {
		t.Fatal(tokens.Load())
	}
}

func TestCancelGETRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := NewClient("test", "test", WithGETRetries(2), WithHTTPClient(&http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/app/getAppAccessToken" {
			return response(`{"access_token":"test","expires_in":7200}`), nil
		}
		cancel()
		return response(`{"err_code":50000000}`), nil
	})}))
	start := time.Now()
	_, err := c.Get(ctx, "/check")
	if !errors.Is(err, context.Canceled) || time.Since(start) >= time.Second {
		t.Fatal(err)
	}
}

func TestStreamSuggestionRequest(t *testing.T) {
	calls := 0
	c := NewClient("test", "test", WithHTTPClient(&http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/app/getAppAccessToken" {
			return response(`{"access_token":"test","expires_in":7200}`), nil
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if r.URL.Path != "/v2/users/user/stream_messages" || string(body["input_state"]) != "20" || string(body["suggest_prompt"]) != `[{"text":"A"}]` || string(body["content_raw"]) != `""` {
			t.Fatal(body)
		}
		calls++
		return response(`{"id":"done"}`), nil
	})}))
	target := message.ReplyTarget{Scene: message.SceneC2C, ID: "user", MessageID: "source"}
	chunk := message.StreamChunk{ContentType: "text", InputState: 11, Index: 1, StreamMessageID: "prev", SuggestPrompts: []message.SuggestPrompt{{Text: "A"}}}
	if _, err := c.SendStreamChunk(context.Background(), target, chunk); !errors.Is(err, message.ErrInvalidMessage) {
		t.Fatal(err)
	}
	chunk.InputState = 20
	result, err := c.SendStreamChunk(context.Background(), target, chunk)
	if err != nil || calls != 1 || result.ID != "done" {
		t.Fatal(err)
	}
}
