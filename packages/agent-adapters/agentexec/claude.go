package agentexec

import (
	"context"
	"errors"
	"fmt"
	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/claudepolicy"
	"os"
	"os/exec"
	"strings"
	"time"

	openlinker "github.com/OpenLinker-ai/openlinker-go"
)

type ClaudeProvider struct{ Config ProviderConfig }

type claudeResponse struct {
	Type      string   `json:"type"`
	Subtype   string   `json:"subtype"`
	IsError   bool     `json:"is_error"`
	Result    string   `json:"result"`
	Errors    []string `json:"errors"`
	SessionID string   `json:"session_id"`
}

func (provider ClaudeProvider) Run(ctx context.Context, run RunContext) (openlinker.RuntimeResult, error) {
	if run.Emit != nil {
		_ = run.Emit("run.message.delta", map[string]any{"text": "Claude Code is processing the task."})
	}
	config := provider.Config
	config = providerConfigForBrowserRun(config, run.Browser)
	config = providerConfigForDelegationRun(config, run)
	config, run = providerConfigForSkillFiles(config, run)
	bin := strings.TrimSpace(config.Bin)
	if bin == "" {
		bin = "claude"
	}
	workspace := strings.TrimSpace(config.Workspace)
	if workspace == "" {
		workspace, _ = os.Getwd()
	}
	permission := strings.TrimSpace(config.Permission)
	if permission == "" {
		permission = "dontAsk"
	}
	timeout := config.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Minute
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	sessionNamespace, sessionKey := providerSessionScope("claude", config, run)
	sessionPath := sessionStorePath(config.SessionStore, "claude", workspace)
	sessionID := ""
	clientMode := providerSessionClientMode(config) + skillPackageSessionMode(run)
	clientModeGeneration := uint64(1)
	if config.SessionReuse && sessionKey != "" {
		unlock := lockSession(sessionNamespace, workspace, sessionKey)
		defer unlock()
		var modeChanged bool
		sessionID, clientModeGeneration, modeChanged = loadSessionForClientMode(
			sessionPath,
			sessionNamespace,
			workspace,
			sessionKey,
			clientMode,
		)
		if modeChanged && run.Browser != nil && run.Browser.Rotate != nil {
			if rotateErr := run.Browser.Rotate(); rotateErr != nil {
				return openlinker.RuntimeResult{}, fmt.Errorf(
					"rotate Browser attachment after Claude client-mode change: %w",
					rotateErr,
				)
			}
		}
	}
	resumed := sessionID != ""
	recovered := false
	var response claudeResponse
	for attempt := 0; attempt < 2; attempt++ {
		args := claudeArguments(config, permission, sessionID)
		if config.Original != nil {
			if err := config.Original.Verify(); err != nil {
				return openlinker.RuntimeResult{}, err
			}
			args = append(args, config.Original.Claude()...)
		}
		if config.SkillPackageCache.Directory != "" && len(run.LoadedSkillPackages) > 0 {
			for _, bundle := range run.LoadedSkillPackages {
				args = append(args, "--add-dir", bundle.Directory)
			}
		}
		command := exec.CommandContext(requestCtx, bin, args...) // #nosec G204 -- operator-configured official provider binary, no shell.
		configureProviderProcess(command)
		command.Dir = workspace
		environment := config.Env
		if environment == nil {
			environment = os.Environ()
		}
		allowlist := append([]string{"ANTHROPIC_API_KEY", "CLAUDE_CONFIG_DIR", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE"}, config.EnvAllowlist...)
		command.Env = append(sanitizedEnvironment(environment, allowlist), "LC_ALL=C", "LANG=C")
		if config.Original != nil && config.ClaudeBaseURL != "" {
			command.Env = append(command.Env, "ANTHROPIC_BASE_URL="+config.ClaudeBaseURL)
		}
		command.Stdin = strings.NewReader(
			buildPrompt(
				"Claude Code",
				runWithSessionHistory(run, sessionPath, sessionNamespace, workspace, sessionKey, sessionID),
				browserProfileEnabled(config),
			),
		)
		observer := newClaudeJSONLObserver(run.Emit, browserProfileEnabled(config))
		stdout := newClaudeResultStream(cancel, observer)
		stderr := &outputTail{}
		command.Stdout, command.Stderr = stdout, stderr
		err := command.Run()
		var parseErr error
		response, parseErr = stdout.Result()
		if parseErr != nil && stdout.err != nil {
			return openlinker.RuntimeResult{}, parseErr
		}
		if ctxErr := requestCtx.Err(); ctxErr != nil {
			if errors.Is(ctxErr, context.DeadlineExceeded) {
				return openlinker.RuntimeResult{}, fmt.Errorf("Claude timed out after %s", timeout)
			}
			return openlinker.RuntimeResult{}, ctxErr
		}
		if err == nil {
			err = parseErr
			if response.IsError || strings.HasPrefix(response.Subtype, "error") {
				err = errors.New("Claude returned an unsuccessful result")
			}
		}
		if err != nil {
			if sessionID != "" && attempt == 0 && missingProviderSession(response.failureMessage()+"\n"+stderr.String()) {
				if deleteErr := deleteSessionID(sessionPath, sessionNamespace, workspace, sessionKey); deleteErr != nil {
					return openlinker.RuntimeResult{}, fmt.Errorf("Claude session recovery failed: %w", deleteErr)
				}
				if run.Browser != nil && run.Browser.Rotate != nil {
					if rotateErr := run.Browser.Rotate(); rotateErr != nil {
						return openlinker.RuntimeResult{}, fmt.Errorf("rotate Browser attachment after Claude session recovery: %w", rotateErr)
					}
				}
				sessionID = ""
				recovered = true
				continue
			}
			return openlinker.RuntimeResult{}, fmt.Errorf("Claude failed: %w: %s", err, boundedText(stderr.String(), 500, "no diagnostic output"))
		}
		break
	}
	summary := strings.TrimSpace(response.Result)
	if summary == "" {
		return openlinker.RuntimeResult{}, errors.New("Claude completed without a final result")
	}
	if config.SessionReuse && sessionKey != "" && strings.TrimSpace(response.SessionID) != "" {
		if err := saveSessionForClientMode(
			sessionPath,
			sessionNamespace,
			workspace,
			sessionKey,
			response.SessionID,
			clientMode,
			clientModeGeneration,
			run,
		); err != nil {
			return openlinker.RuntimeResult{}, sessionPersistenceError("Claude", err)
		}
	}
	result := map[string]any{
		"handled_by": "claude", "claude_permission": permission,
		"claude_model": modelLabel(config.Model), "summary": summary,
	}
	if config.SessionReuse && sessionKey != "" {
		result["claude_session_reuse"] = true
		result["claude_session_key_hash"] = sessionKeyHash(sessionNamespace, workspace, sessionKey)
		result["claude_session_resumed"] = resumed
		result["claude_session_recovered"] = recovered
	}
	if browserProfileEnabled(config) {
		result["browser_client_mode_generation"] = clientModeGeneration
	}
	return openlinker.RuntimeResult{
		Status: "success", Output: result,
		Events: []openlinker.RuntimeEvent{{EventType: "run.message.delta", Payload: map[string]any{"text": summary}}},
	}, nil
}

func claudeArguments(config ProviderConfig, permission, sessionID string) []string {
	args := []string{"--safe-mode", "--no-chrome", "--disable-slash-commands"}
	if config.Original != nil {
		args[0] = "--bare"
	}
	if nativeBrowserClientEnabled(config) {
		args = []string{"--bare", "--no-chrome", "--plugin-dir", config.BrowserNativePlugin}
		if len(config.skillFileRoots) > 0 || config.DelegationSocket != "" {
			args = append(args, "--mcp-config", claudeRunMCPConfig(config))
		}
	} else if !browserProfileEnabled(config) && (len(config.boundMCPTools) > 0 || config.interactions.OffersQuestion()) && len(config.DelegationTargets) == 0 {
		args = claudepolicy.MCPArgs(claudeRunMCPConfig(config), "", claudepolicy.BuiltinTools(config.AllowedTools, config.WebSearch))
	} else if directMCPBrowserClientEnabled(config) || config.DelegationSocket != "" {
		args = []string{"--bare", "--no-chrome", "--disable-slash-commands", "--strict-mcp-config", "--mcp-config", claudeRunMCPConfig(config)}
	}

	args = append(args, "-p", "--output-format", "stream-json", "--verbose", "--include-partial-messages", "--permission-mode", permission)
	if config.Model != "" {
		args = append(args, "--model", config.Model)
	}
	allowed := append([]string(nil), config.AllowedTools...)
	if config.DelegationSocket != "" {
		for _, tool := range config.interactions.ProviderToolNames(config.DelegationTargets, config.boundMCPTools, config.DelegationBatch) {
			allowed = appendUniqueString(allowed, "mcp__openlinker_delegation__"+tool)
		}
	}
	if browserProfileEnabled(config) {
		allowed = appendUniqueString(allowed, "mcp__openlinker_browser__browser_session")
	}
	if len(config.skillFileRoots) > 0 {
		allowed = appendUniqueString(allowed, claudeSkillFilesTool())
	}
	if config.WebSearch {
		// dontAsk refuses every tool that is not allowed, so lifting the deny alone
		// would leave search unusable. Enabling search grants exactly these two.
		for _, tool := range []string{"WebSearch", "WebFetch"} {
			allowed = appendUniqueString(allowed, tool)
		}
	}
	if len(allowed) > 0 {
		args = append(args, "--allowedTools", strings.Join(allowed, ","))
	}
	if !config.WebSearch {
		args = append(args, "--disallowedTools", "WebSearch,WebFetch")
	}
	if sessionID != "" {
		args = append(args, "--resume", sessionID)
	}
	return args
}

func (response claudeResponse) failureMessage() string {
	if !response.IsError && !strings.HasPrefix(response.Subtype, "error") {
		return ""
	}
	return response.Result + "\n" + strings.Join(response.Errors, "\n")
}
