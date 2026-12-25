package message

import (
	"errors"
	"strings"
	"testing"
)

func TestSuggestPrompt(t *testing.T) {
	for _, base := range []Outgoing{Text("test"), Markdown("test")} {
		m := base.SuggestPrompt("A", "B", strings.Repeat("中", 20))
		fields, err := m.Build(SceneC2C)
		if err != nil || string(fields["suggest_prompt"]) != `[{"text":"A"},{"text":"B"},{"text":"`+strings.Repeat("中", 20)+`"}]` {
			t.Fatalf("%s %v", fields["suggest_prompt"], err)
		}
		original, err := base.Build(SceneC2C)
		if err != nil || original["suggest_prompt"] != nil {
			t.Fatal("original modified")
		}
		for _, scene := range []Scene{SceneChannel, SceneGroup, SceneDirectMessage} {
			if _, err := m.Build(scene); !errors.Is(err, ErrInvalidMessage) {
				t.Fatal(scene, err)
			}
		}
	}
	for _, m := range []Outgoing{
		Text("x").SuggestPrompt(),
		Text("x").SuggestPrompt("   "),
		Text("x").SuggestPrompt(strings.Repeat("中", 21)),
		Text("x").SuggestPrompt("A", "B", "A", "B"),
		Text("x").WithField("suggest_prompt", []string{"x"}),
		New(MEDIA).WithField("media", MediaInfo{FileInfo: "file"}).SuggestPrompt("A"),
	} {
		if _, err := m.Build(SceneC2C); !errors.Is(err, ErrInvalidMessage) {
			t.Fatal(err)
		}
	}
}

func TestStreamSuggestions(t *testing.T) {
	for _, state := range []int{1, 10, 11, 20, 99} {
		for _, prompts := range [][]SuggestPrompt{nil, {}, {{Text: "A"}}, {{Text: " "}}} {
			chunk := StreamChunk{InputState: state, ContentType: "text", Index: 1, StreamMessageID: "prev", SuggestPrompts: prompts}
			valid := (state != 99 && prompts == nil) || (state == 20 && len(prompts) == 1 && prompts[0].Text == "A")
			if (chunk.Validate() == nil) != valid {
				t.Fatal(chunk)
			}
		}
	}
}
