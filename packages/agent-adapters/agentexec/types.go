package agentexec

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/agentdelegation"
	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/agentprompt"
	"strings"
	"time"

	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/readonly"
	"github.com/OpenLinker-ai/openlinker-agent-node/pkg/adapters/skillpackages"
	openlinker "github.com/OpenLinker-ai/openlinker-go"
)

type ProviderConfig struct {
	Original       *agentprompt.Source `json:"-"`
	ClaudeBaseURL  string
	ReadOnly       *readonly.Client `json:"-"`
	interactions   agentdelegation.Interactions
	boundMCPTools  []agentdelegation.BoundTool
	boundMCPDigest string
	// DisableSkillPackages is set by hosts whose provider process cannot read the private cache.
	DisableSkillPackages bool
	SkillPackageCache    skillpackages.Cache
	DelegationBatch      bool
	DelegationTargets    []string
	DelegationProxyBin   string
	DelegationBrokerRoot string
	DelegationSocket     string
	// Version is supplied by the embedding executable for Browser MCP metadata.
	Version                      string
	Provider                     string
	Bin                          string
	Workspace                    string
	Model                        string
	Sandbox                      string
	Permission                   string
	AllowedTools                 []string
	Timeout                      time.Duration
	SessionReuse                 bool
	SessionStore                 string
	WebSearch                    bool
	CodexApproval                string
	CodexBaseURL                 string
	Env                          []string
	EnvAllowlist                 []string
	ExecutionProfile             string
	BrowserInteractionPolicy     string
	BrowserClientModeRequested   string
	BrowserClientMode            string
	BrowserClientFallbackReason  string
	BrowserBackendModeRequested  string
	BrowserBackendSelected       string
	BrowserBackendFallbackReason string
	BrowserSelectionGeneration   uint64
	BrowserProfileGeneration     uint64
	BrowserSessionRecovered      bool
	BrowserAssetManifestSHA256   string
	BrowserExtensionID           string
	BrowserExtensionVersion      string
	BrowserNativeHostProtocol    string
	BrowserPluginBin             string
	BrowserNativePlugin          string
	BrowserSocket                string
	BrowserCredentialFile        string
	BrowserLeaseRoot             string
	BrowserBrokerRoot            string
	// skillFileRoots are the pinned package directories served read-only to
	// entries without a local file tool. Set per Run, never from assignment data.
	skillFileRoots []string
	// skillFiles is the verified manifest inside skillFileRoots.
	skillFiles []string
}

type ConversationContext struct {
	ID                   string                `json:"id"`
	SessionKey           string                `json:"session_key"`
	ProtocolContextID    string                `json:"protocol_context_id,omitempty"`
	RootContextID        string                `json:"root_context_id,omitempty"`
	CurrentRunID         string                `json:"current_run_id"`
	CurrentProtocolTask  string                `json:"current_protocol_task_id,omitempty"`
	HistoryBeforeCurrent []ConversationMessage `json:"history_before_current,omitempty"`
	Truncated            bool                  `json:"truncated"`
	Source               string                `json:"source"`
}

type ConversationMessage struct {
	RunID         string         `json:"run_id"`
	EventSequence *int32         `json:"event_sequence,omitempty"`
	Role          string         `json:"role"`
	Content       string         `json:"content"`
	Payload       map[string]any `json:"payload,omitempty"`
	CreatedAt     string         `json:"created_at,omitempty"`
}

type RunContext struct {
	Batches                    agentdelegation.Batches
	Interactions               agentdelegation.Interactions
	MCPSnapshot                any
	BoundMCPTools              []agentdelegation.BoundTool
	BoundMCPDigest             string
	PackageSnapshot            any
	SkillPackagesAlreadyLoaded bool
	SkillPackagesDigest        string
	LoadedSkillPackages        []loadedSkillPackage
	SkillFilesTool             bool
	ReadDelegatedRun           func(context.Context, string) (*openlinker.RuntimeDelegatedRun, error)
	DelegationSocket           string
	DelegationProxyBin         string
	RunID                      string
	AgentID                    string
	AttemptDeadlineAt          time.Time
	RunDeadlineAt              time.Time
	Authority                  *openlinker.RuntimeAuthorityContext
	Input                      any
	Metadata                   map[string]any
	A2A                        map[string]any
	Conversation               *ConversationContext
	Browser                    *BrowserRunContext
	RuntimeExtensions          *openlinker.RuntimeExtensions
	Emit                       func(string, any) error
	CallAgent                  func(context.Context, string, any, openlinker.RuntimeCallOptions) (any, error)
}

type BrowserRunContext struct {
	PluginBin             string
	ToolSocket            string
	BackendSelected       string
	BackendFallbackReason string
	SelectionGeneration   uint64
	ProfileGeneration     uint64
	SessionRecovered      bool
	AssetManifestSHA256   string
	ExtensionID           string
	ExtensionVersion      string
	NativeHostProtocol    string
	Rotate                func() error
}

type Provider interface {
	Run(context.Context, RunContext) (openlinker.RuntimeResult, error)
}

type Handler struct{ Provider Provider }

func NewHandler(config ProviderConfig) (Handler, error) {
	client := config.ReadOnly
	config.ReadOnly = nil
	if client != nil && browserProfileEnabled(config) {
		return Handler{}, openlinker.ErrRuntimeFeatureUnavailable
	}
	provider, err := NewProvider(config)
	if err != nil {
		return Handler{}, err
	}
	if client != nil {
		wrapper, ok := provider.(skillPackageProvider)
		if !ok {
			return Handler{}, openlinker.ErrRuntimeFeatureUnavailable
		}
		wrapper.readOnly = client
		provider = wrapper
	}
	return Handler{Provider: provider}, nil
}

func NewProvider(config ProviderConfig) (Provider, error) {
	config.Provider = strings.ToLower(strings.TrimSpace(config.Provider))
	var provider Provider
	switch strings.ToLower(strings.TrimSpace(config.Provider)) {
	case "codex":
		provider = CodexProvider{Config: config}
	case "claude":
		provider = ClaudeProvider{Config: config}
	default:
		return nil, fmt.Errorf("provider must be codex or claude")
	}
	switch strings.ToLower(strings.TrimSpace(config.ExecutionProfile)) {
	case "", "standard":
		delegated, err := withDelegation(provider, config)
		return withSkillPackages(delegated, err, config)
	case "browser":
		if err := validateBrowserClientConfig(config); err != nil {
			return nil, err
		}
		browser, err := newBrowserExecutionProvider(provider, config)
		if err != nil {
			return nil, err
		}
		delegated, err := withDelegation(browser, config)
		return withSkillPackages(delegated, err, config)
	default:
		return nil, fmt.Errorf("execution profile must be standard or browser")
	}
}

func (handler Handler) Handle(ctx context.Context, assignment openlinker.RuntimeContext) (result openlinker.RuntimeResult, resultErr error) {
	if handler.Provider == nil {
		return failedResult("PROVIDER_NOT_CONFIGURED", "provider is not configured"), nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			result = failedResult("PROVIDER_PANIC", "provider execution panicked")
			resultErr = nil
		}
	}()
	if readonly.Protected(assignment) {
		wrapper, ok := handler.Provider.(skillPackageProvider)
		if !ok || wrapper.readOnly == nil {
			return openlinker.RuntimeResult{}, openlinker.ErrRuntimeFeatureUnavailable
		}
		return wrapper.readOnly.Handle(ctx, assignment)
	}
	if assignment.CanDelegateBatch() {
		wrapper, ok := handler.Provider.(skillPackageProvider)
		if !ok || !wrapper.config.DelegationBatch || browserProfileEnabled(wrapper.config) {
			return openlinker.RuntimeResult{}, openlinker.ErrRuntimeDelegationUnsupported
		}
	}
	assignmentMetadata := map[string]any(assignment.Metadata)
	metadata := make(map[string]any, len(assignmentMetadata))
	for key, value := range assignmentMetadata {
		if key != "a2a" && key != "conversation" && key != skillPackagesMetadataKey && key != agentdelegation.MetadataKey && key != agentdelegation.CallMetadataKey {
			metadata[key] = value
		}
	}
	run := RunContext{
		Batches:           agentdelegation.BatchesForAssignment(assignment),
		Interactions:      agentdelegation.ForAssignment(assignment),
		PackageSnapshot:   assignmentMetadata[skillPackagesMetadataKey],
		MCPSnapshot:       assignmentMetadata[agentdelegation.MetadataKey],
		RunID:             assignment.RunID,
		AgentID:           assignment.AgentID,
		AttemptDeadlineAt: assignment.AttemptDeadlineAt,
		RunDeadlineAt:     assignment.RunDeadlineAt,
		Authority:         assignment.Authority,
		Input:             assignment.Input,
		Metadata:          metadata,
		A2A:               mapValue(assignmentMetadata["a2a"]),
		Emit:              assignment.Emit,
		RuntimeExtensions: assignment.Extensions,
		CallAgent: func(callCtx context.Context, target string, input any, options openlinker.RuntimeCallOptions) (any, error) {
			return assignment.CallAgent(callCtx, target, input, options)
		},
	}
	if assignment.CanReadDelegatedRuns() {
		run.ReadDelegatedRun = assignment.ReadDelegatedRun
	}
	if conversation := conversationValue(assignmentMetadata["conversation"]); conversation != nil && conversation.Source == "core" {
		run.Conversation = conversation
	}
	result, err := handler.Provider.Run(ctx, run)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return failedResult("PROVIDER_CANCELED", "provider execution was canceled"), nil
		}
		return failedResult("PROVIDER_ERROR", boundedText(err.Error(), 500, "provider failed")), nil
	}
	return normalizeResult(result), nil
}

func conversationValue(value any) *ConversationContext {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var conversation ConversationContext
	if err := json.Unmarshal(raw, &conversation); err != nil {
		return nil
	}
	if strings.TrimSpace(conversation.SessionKey) == "" || strings.TrimSpace(conversation.CurrentRunID) == "" {
		return nil
	}
	return &conversation
}

func mapValue(value any) map[string]any {
	switch typed := value.(type) {
	case map[string]any:
		return typed
	case openlinker.RuntimeJSONMap:
		return map[string]any(typed)
	default:
		return map[string]any{}
	}
}

func normalizeResult(result openlinker.RuntimeResult) openlinker.RuntimeResult {
	if result.Error != nil {
		result.Status = "failed"
		return result
	}
	if result.Status == "" {
		result.Status = "success"
	}
	if result.Status != "success" {
		return failedResult("PROVIDER_INVALID_RESULT", "provider returned an invalid result")
	}
	return result
}

func failedResult(code, message string) openlinker.RuntimeResult {
	return openlinker.RuntimeResult{
		Status: "failed",
		Error:  &openlinker.RuntimeHandlerError{Code: code, Message: message},
	}
}
