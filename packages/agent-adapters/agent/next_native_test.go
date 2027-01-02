package agent

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/providertest"
	openlinker "github.com/OpenLinker-ai/openlinker-go"
	"github.com/OpenLinker-ai/openlinker-plugin/packages/agent-adapters/agentexec"
)

func nextBoundConfig(t *testing.T, h providertest.OriginalProfile) (func(string) string, Config) {
	t.Helper()
	get, env := authPreflightFixture(t, h.Provider, "", false)
	for k, v := range h.Env {
		env[k] = v
	}
	env["OPENLINKER_"+strings.ToUpper(h.Provider)+"_BIN"] = h.Bin
	env["ANTHROPIC_API_KEY"] = "local-synthetic"
	env["CODEX_API_KEY"] = "local-synthetic"
	cfg, path, err := loadConfig(get)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Workspace, cfg.Model, cfg.ProviderBin = h.Workspace, h.Model, h.Bin
	cfg.WebSearch, cfg.SessionReuse = false, false
	if h.Provider == "codex" {
		cfg.CodexBaseURL = h.Base + "/v1"
	}
	if h.Mode == "dual" {
		cfg.DelegationTargets = []string{"22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"}
	}
	if err := saveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	return get, cfg
}

func TestNextPluginNativeOriginalProvider(t *testing.T) {
	providertest.OriginalProvider(t, func(t *testing.T, h providertest.OriginalProfile, ctx context.Context) (openlinker.RuntimeResult, error) {
		get, cfg := nextBoundConfig(t, h)
		policy, err := protectedProfile(get, cfg, h.Bin)
		if err != nil {
			return openlinker.RuntimeResult{}, err
		}
		p, err := agentexec.NewProvider(agentexec.ProviderConfig{Provider: cfg.Provider, Bin: h.Bin, Workspace: cfg.Workspace, Model: cfg.Model,
			Original: policy.Source, DisableSkillPackages: true, CodexBaseURL: cfg.CodexBaseURL, ClaudeBaseURL: policy.ClaudeBaseURL, Permission: cfg.ClaudePermission})
		if err != nil {
			return openlinker.RuntimeResult{}, err
		}
		return p.Run(ctx, agentexec.RunContext{RunID: "local-original", Input: "fixture work", PackageSnapshot: map[string]any{"schema_version": 1, "bundles": []any{}}})
	})
}

func TestNextPluginNativeEnrollment(t *testing.T) {
	providertest.OriginalEnrollment(t, func(t *testing.T, h providertest.OriginalProfile) ([]string, error) {
		get, _ := nextBoundConfig(t, h)
		report := Diagnose(get, h.Provider)
		if (report.Checks["protected_execution"] == "configured") != (h.Mode != "wrong-model") {
			t.Error("diagnostic disagrees with requested model")
		}
		r, err := resolveRuntime(get, h.Provider, "native-fixture")
		if err != nil {
			return nil, err
		}
		defer r.workerLock.release()
		features := r.optionalFeatures(false, false)
		if err := os.WriteFile(h.Env["OPENLINKER_AGENT_INSTRUCTION_FILE"], []byte("edited"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := r.handler.Provider.Run(t.Context(), agentexec.RunContext{RunID: "local-original", Input: "fixture work"}); err == nil {
			t.Error("edited source still in use")
		}
		return features, nil
	})
}
