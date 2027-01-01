package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OpenLinker-ai/openlinker-plugin/internal/pluginhost/root"
)

func TestNextPluginNativeBindingCommand(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "worker")
	get := func(key string) string {
		switch key {
		case "OPENLINKER_AGENT_TOKEN", "OPENLINKER_AGENT_TOKEN_FILE", "OPENLINKER_USER_TOKEN", "OPENLINKER_AGENT_ID", "OPENLINKER_URL", "OPENLINKER_API_BASE":
			t.Errorf("offline command requested platform setting %s", key)
		case "OPENLINKER_AGENT_CONFIG":
			return filepath.Join(dir, "agent.json")
		case "OPENLINKER_AGENT_STATE_DIR":
			return state
		case "OPENLINKER_PROVIDER":
			return "claude"
		case "OPENLINKER_WORKSPACE":
			return dir
		}
		return ""
	}
	for _, args := range [][]string{{"--native-binding"}, {"--native-binding", "context"}, {"context", "--native-binding"}, {"--native-binding", "--native-binding"}, {"--native-binding=private-value"}, {"--native-binding", "private-value"}} {
		var out, stderr bytes.Buffer
		if root.Run(args, strings.NewReader(""), &out, &stderr, get) == 0 || out.Len() != 0 || !strings.Contains(stderr.String(), "native binding unavailable") || strings.Contains(stderr.String(), "private-value") {
			t.Error("expected unconditional, redacted native binding rejection")
		}
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Error("offline binding touched worker state")
	}
}
