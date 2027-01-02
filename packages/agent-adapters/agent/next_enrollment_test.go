package agent

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNextPluginEnrollment(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		for _, mode := range []string{"off", "dual", "parent", "child", "files", "session", "no-store", "missing-target", "browser", "old", "unknown", "artifact", "wrong-model"} {
			t.Run(provider+"-"+mode, func(t *testing.T) {
				profile := ""
				if mode == "browser" {
					profile = "mcp"
				}
				get, env := authPreflightFixture(t, provider, profile, false)
				dir := filepath.Dir(env["OPENLINKER_AGENT_CONFIG"])
				path := filepath.Join(dir, provider)
				if mode != "old" {
					raw, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					raw = bytes.ReplaceAll(raw, []byte("0.153.0"), []byte("0.180.0"))
					raw = bytes.ReplaceAll(raw, []byte("2.1.259"), []byte("2.1.358"))
					if err := os.WriteFile(path, raw, 0700); err != nil {
						t.Fatal(err)
					}
				}
				var probes atomic.Int32
				model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != "GET" || r.URL.Path != "/v1/models/isolated-test" {
						t.Error("preflight triggered inference")
					}
					probes.Add(1)
					w.Header().Set("Content-Type", "application/json")
					if mode == "wrong-model" {
						fmt.Fprint(w, `{"id":"other"}`)
						return
					}
					fmt.Fprint(w, `{"id":"isolated-test"}`)
				}))
				defer model.Close()
				env["ANTHROPIC_API_KEY"] = "fixture"
				env["OPENLINKER_AGENT_READONLY_BASE_URL"] = model.URL + "/v1"
				env["OPENLINKER_AGENT_READONLY_MODEL"] = "isolated-test"
				env["OPENLINKER_AGENT_READONLY_ROOT"] = filepath.Join(dir, "private-readonly")
				switch mode {
				case "dual":
					env["OPENLINKER_AGENT_DELEGATION_BATCH"] = "true"
					env["OPENLINKER_AGENT_DELEGATION_READONLY"] = "true"
					env["OPENLINKER_AGENT_DELEGATION_TARGETS"] = "22222222-2222-4222-8222-222222222222,33333333-3333-4333-8333-333333333333"
				case "parent", "browser", "old", "missing-target", "unknown":
					env["OPENLINKER_AGENT_DELEGATION_BATCH"] = "true"
					env["OPENLINKER_AGENT_DELEGATION_TARGETS"] = "22222222-2222-4222-8222-222222222222,33333333-3333-4333-8333-333333333333"
					if mode == "missing-target" {
						delete(env, "OPENLINKER_AGENT_DELEGATION_TARGETS")
					}
					if mode == "unknown" {
						env["OPENLINKER_AGENT_DELEGATION_BATCH"] = "do-not-print"
					}
				case "session", "files", "no-store", "wrong-model":
					env["OPENLINKER_AGENT_FRESH_SESSIONS"] = "true"
					if mode == "files" {
						env["OPENLINKER_AGENT_PROPOSAL_FILES"] = "true"
					}
					if mode == "no-store" {
						delete(env, "OPENLINKER_AGENT_READONLY_ROOT")
					}
				case "child":
					env["OPENLINKER_AGENT_DELEGATION_READONLY"] = "true"
				case "artifact":
					env["OPENLINKER_AGENT_ARTIFACT_TEXT_SOURCE"] = "final_only"
				}
				if mode == "old" || mode == "unknown" || mode == "no-store" || mode == "missing-target" || mode == "browser" || mode == "artifact" {
					diagnostic := Diagnose(get, provider)
					if diagnostic.OK || diagnostic.Checks["protected_execution"] != "unsupported" {
						t.Error("diagnostic missed invalid execution policy")
					}
				}
				resolved, err := resolveRuntime(get, provider, "next-test")
				if err == nil {
					defer resolved.workerLock.release()
				}
				if probes.Load() != 0 {
					t.Error("unverified command contacted the standalone model")
				}
				if (err == nil) != (mode == "off" || mode == "parent") {
					t.Fatalf("incorrect readiness: %v", err)
				}
				if err != nil {
					if strings.Contains(err.Error(), "do-not-print") {
						t.Fatal("raw input leaked")
					}
					return
				}
				features := resolved.optionalFeatures(false, false)
				for feature, want := range map[string]bool{"delegation_parent.v1": mode == "dual", "delegation_batch.v1": mode == "parent" || mode == "child" || mode == "dual", "delegation_join_pending.v1": mode == "parent" || mode == "child" || mode == "dual", "delegation_readonly.v1": mode == "child" || mode == "dual", "fresh_session.v1": mode == "session" || mode == "files", "readonly_input.v1": mode == "files", "delegated_run_read.v1": true} {
					if slices.Contains(features, feature) != want {
						t.Errorf("%s support %v", feature, features)
					}
				}
			})
		}
	}
}
