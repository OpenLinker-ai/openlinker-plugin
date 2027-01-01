package agent

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/providertest"
	openlinker "github.com/OpenLinker-ai/openlinker-go"
)

func TestInteractionWorkerEnrollment(t *testing.T) {
	for _, mode := range []string{"off", "enabled", "unverified", "browser", "typo"} {
		t.Run(mode, func(t *testing.T) {
			profile := ""
			if mode == "browser" {
				profile = "mcp"
			}
			get, env := authPreflightFixture(t, "codex", profile, false)
			if mode != "off" {
				env["OPENLINKER_AGENT_INTERACTIONS"] = "true"
			}
			if mode == "typo" {
				env["OPENLINKER_AGENT_INTERACTIONS"] = "not-a-bool"
			}
			if mode != "unverified" {
				path := filepath.Join(filepath.Dir(env["OPENLINKER_AGENT_CONFIG"]), "codex")
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(path, bytes.ReplaceAll(body, []byte("0.153.0"), []byte("0.180.0")), 0700); err != nil {
					t.Fatal(err)
				}
			}
			r, err := resolveRuntime(get, "codex", "test")
			if err == nil {
				defer r.workerLock.release()
			}
			if (err != nil) != (mode != "off" && mode != "enabled") {
				t.Fatalf("configuration: %v", err)
			}
			if err != nil {
				return
			}
			features := r.optionalFeatures(false, false)
			for _, wanted := range []string{openlinker.RuntimeQuestionFeature, openlinker.RuntimeInteractionFeature, openlinker.RuntimeBoundMCPInteractionFeature} {
				if slices.Contains(features, wanted) != (mode == "enabled") {
					t.Fatalf("incorrect features: %v", features)
				}
			}
			if slices.Contains(features, openlinker.RuntimeSandboxToolInteractionFeature) {
				t.Fatal("unverified capability advertised")
			}
		})
	}
}

func TestMCPProviderFixtureProcess(t *testing.T) { providertest.MCPFixtureProcess() }

func TestInteractionProductionHost(t *testing.T) {
	providertest.InteractionHost(t, func(ctx context.Context, h providertest.LiveHost, c providertest.InteractionCase) error {
		cfg := defaultConfig()
		cfg.StateDir = t.TempDir()
		cfg.Provider, cfg.ProviderBin, cfg.Model = c.Name, c.Bin, c.Model
		cfg.DelegationProxyBin, cfg.Workspace = c.Proxy, c.Workspace
		cfg.AgentID, cfg.OpenLinkerURL, cfg.Transport = h.Agent, h.Platform, h.Mode
		cfg.TimeoutSeconds = 30
		cfg.SessionReuse = true
		if c.Name == "codex" {
			cfg.CodexBaseURL = c.URL
		} else {
			proxy := filepath.Join(t.TempDir(), "claude")
			q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
			script := "#!/bin/sh\nexport ANTHROPIC_BASE_URL=" + q(c.URL) + " CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 CLAUDE_CODE_TMPDIR=" + q(os.TempDir()) + "\nexec " + q(c.Bin) + " \"$@\"\n"
			if err := os.WriteFile(proxy, []byte(script), 0700); err != nil {
				return err
			}
			cfg.ProviderBin = proxy
		}
		path := filepath.Join(t.TempDir(), "agent.json")
		if err := saveConfig(path, cfg); err != nil {
			return err
		}
		get := func(k string) string {
			switch k {
			case "OPENLINKER_AGENT_CONFIG":
				return path
			case "OPENLINKER_AGENT_TOKEN":
				return h.Token
			case "OPENLINKER_NODE_ID":
				return h.Node
			default:
				return os.Getenv(k)
			}
		}
		return NewService(get, log.New(os.Stderr, "", 0), "interaction-acceptance").Run(ctx, c.Name)
	})
}
