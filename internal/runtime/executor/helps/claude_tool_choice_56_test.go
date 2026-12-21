package helps

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
)

func TestNormalizeClaudeToolChoiceClaude56(t *testing.T) {
	const payload = `{"tool_choice":{"type":"tool","name":"lookup"},"messages":[]}`
	for _, tt := range []struct {
		model     string
		downgrade bool
	}{
		{model: "claude-opus-5-6", downgrade: true},
		{model: "claude-sonnet-5-6", downgrade: true},
		{model: "claude-sonnet-5-6[1m]", downgrade: true},
		{model: "claude-opus-5-6-20261221", downgrade: true},
		{model: "claude-opus-5-5", downgrade: true},
		{model: "claude-opus-5"},
		{model: "claude-opus-5-60"},
		{model: "claude-haiku-5-6"},
	} {
		t.Run(tt.model, func(t *testing.T) {
			out := NormalizeClaudeToolChoice("claude", tt.model, []byte(payload))
			gotType := ojson.GetBytes(out, "tool_choice.type").String()
			if tt.downgrade {
				if gotType != "auto" || ojson.GetBytes(out, "tool_choice.name").Exists() {
					t.Fatalf("tool_choice = %s, want auto without name", ojson.GetBytes(out, "tool_choice").Raw)
				}
				return
			}
			if gotType != "tool" {
				t.Fatalf("tool_choice.type = %q, want tool", gotType)
			}
		})
	}
}
