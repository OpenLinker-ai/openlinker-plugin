package agent

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/providertest"
	openlinker "github.com/OpenLinker-ai/openlinker-go"
)

func TestNextProductionHost(t *testing.T) {
	providertest.NextHost(t, func(ctx context.Context, h providertest.NextHostConfig, env map[string]string) error {
		cfg := defaultConfig()
		cfg.StateDir = t.TempDir()
		cfg.Provider, cfg.ProviderBin, cfg.Model = h.Provider, h.Bin, h.Model
		cfg.DelegationProxyBin, cfg.Workspace = h.Proxy, h.Workspace
		cfg.DelegationTargets = h.Targets
		cfg.AgentID, cfg.OpenLinkerURL, cfg.Transport = h.Agent, h.Platform, h.Mode
		cfg.TimeoutSeconds = 80
		cfg.WebSearch = false
		if h.Role == "session" || h.Role == "child" {
			cfg.SessionReuse = false
		}
		if h.Provider == "codex" {
			cfg.CodexBaseURL = h.ModelBase
		}
		path := filepath.Join(t.TempDir(), "agent.json")
		if err := saveConfig(path, cfg); err != nil {
			return err
		}
		env["OPENLINKER_AGENT_CONFIG"] = path
		service := NewService(func(k string) string { return env[k] }, log.New(io.Discard, "", 0), "next-acceptance")
		err := service.Run(ctx, h.Provider)
		if os.Getenv("OPENLINKER_TEST_PENDING_DRAIN") != "1" {
			return err
		}
		var timeout *openlinker.RuntimeDrainTimeoutError
		if (h.Role != "parent" && h.Role != "child") || !errors.Is(ctx.Err(), context.Canceled) || !errors.As(err, &timeout) || timeout.Timeout != 15*time.Second {
			t.Fatalf("expected a bounded drain timeout after cancellation of unresolved work, got %T (%v)", err, err)
		}
		service.mu.Lock()
		done := service.done
		service.mu.Unlock()
		if done != nil {
			select {
			case <-done:
			case <-time.After(6 * time.Second):
				t.Fatal("worker did not terminate after drain timeout")
			}
		}
		t.Logf("acknowledged RuntimeDrainTimeoutError after %s", timeout.Timeout)
		return nil
	})
}
