package executor

import (
	"context"
	"strings"
	"testing"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestClaude56ModelPredicates(t *testing.T) {
	for _, tt := range []struct {
		model    string
		opus56   bool
		sonnet56 bool
		sonnet5  bool
	}{
		{model: "claude-opus-5-6", opus56: true},
		{model: "claude-opus-5-6[1m]", opus56: true},
		{model: "anthropic/claude-opus-5-6", opus56: true},
		{model: "claude-sonnet-5-6", sonnet56: true},
		{model: "claude-sonnet-5-6-20261221", sonnet56: true},
		{model: "claude-sonnet-5-6[1m]", sonnet56: true},
		{model: "claude-opus-5-5"},
		{model: "claude-opus-5-60"},
		{model: "claude-sonnet-5-5"},
		{model: "claude-sonnet-5", sonnet5: true},
		{model: "claude-sonnet-5-20260401", sonnet5: true},
	} {
		t.Run(tt.model, func(t *testing.T) {
			if got := isClaudeOpus56Model(tt.model); got != tt.opus56 {
				t.Fatalf("isClaudeOpus56Model = %v, want %v", got, tt.opus56)
			}
			if got := isClaudeSonnet56Model(tt.model); got != tt.sonnet56 {
				t.Fatalf("isClaudeSonnet56Model = %v, want %v", got, tt.sonnet56)
			}
			if got := isClaudeSonnet5Model(tt.model); got != tt.sonnet5 {
				t.Fatalf("isClaudeSonnet5Model = %v, want %v", got, tt.sonnet5)
			}
		})
	}
}

func TestClaude56SharesOpus55RequestShape(t *testing.T) {
	for _, model := range []string{"claude-opus-5-6", "claude-sonnet-5-6", "claude-sonnet-5-6[1m]"} {
		t.Run(model, func(t *testing.T) {
			if !isClaudePreservedThinkingModel(model) {
				t.Fatal("isClaudePreservedThinkingModel = false, want true")
			}
			if !claudeModelUsesProgressDisplay(model) {
				t.Fatal("claudeModelUsesProgressDisplay = false, want true")
			}
			if !claudeModelHasPerTurnEffort(model) {
				t.Fatal("claudeModelHasPerTurnEffort = false, want true")
			}
			betas := claudeCodeCLIBetas([]byte(`{"model":"`+model+`"}`), nil, false)
			for _, want := range []string{claudeMidConvToolChangesBeta, claudePerTurnControlBeta} {
				if !strings.Contains(betas, want) {
					t.Fatalf("claudeCodeCLIBetas missing %s, got %s", want, betas)
				}
			}
		})
	}
}

func TestApplyCloaking_Claude56ServerSideFallback(t *testing.T) {
	const apiKey = "sk-ant-api03-claude56-fallback-test"
	cfg := &config.Config{
		Claude:    config.ClaudeConfig{ServerSideFallback: true},
		ClaudeKey: []config.ClaudeKey{{APIKey: apiKey, Cloak: &config.CloakConfig{}}},
	}
	auth := &cliproxyauth.Auth{Attributes: map[string]string{"api_key": apiKey}}
	for _, tt := range []struct {
		model     string
		wantModel string
	}{
		{model: "claude-opus-5-6", wantModel: "claude-opus-5-5"},
		{model: "claude-sonnet-5-6", wantModel: "claude-sonnet-5-5"},
		{model: "claude-opus-5-5", wantModel: "claude-opus-4-8"},
		{model: "claude-sonnet-5-5"},
	} {
		t.Run(tt.model, func(t *testing.T) {
			payload := []byte(`{"model":"` + tt.model + `","messages":[{"role":"user","content":"test"}]}`)
			body, _, err := applyCloaking(context.Background(), cfg, auth, payload, apiKey, false, true)
			if err != nil {
				t.Fatal(err)
			}
			fallbacks := ojson.GetBytes(body, "fallbacks").Array()
			if tt.wantModel == "" {
				if len(fallbacks) != 0 {
					t.Fatalf("unexpected fallbacks: %s", ojson.GetBytes(body, "fallbacks").Raw)
				}
				return
			}
			if len(fallbacks) != 1 || fallbacks[0].Get("model").String() != tt.wantModel {
				t.Fatalf("fallbacks = %s, want %s", ojson.GetBytes(body, "fallbacks").Raw, tt.wantModel)
			}
		})
	}
}
