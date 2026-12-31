package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appversion"
	"SambaClient/internal/mcpipc"
)

type toolHandler func(ctx context.Context, raw json.RawMessage) (any, string, error)
type previewBuilder func(raw json.RawMessage) ConfirmRequest

type toolEntry struct {
	spec        Tool
	tier        Tier
	notifyScope string
	preview     previewBuilder
	handler     toolHandler
}

// ServerOptions configures an embedded MCP stdio server instance.
type ServerOptions struct {
	App          *appcore.App
	Config       Config
	Confirmer    Confirmer
	ConfirmStore *ConfirmationStore
	Notifier     mcpipc.Notifier
	SendToast    func(title, body string)
	Getenv       func(string) (string, bool)
	Now          func() time.Time
	In           io.Reader
	Out          io.Writer
}

// Server processes MCP JSON-RPC 2.0 requests over stdio.
type Server struct {
	app          *appcore.App
	cfg          Config
	confirmer    Confirmer
	confirmStore *ConfirmationStore
	notifier     mcpipc.Notifier
	sendToast    func(title, body string)
	getenv       func(string) (string, bool)
	now          func() time.Time
	activityMu   sync.Mutex
	lastActivity time.Time
	in           io.Reader
	out          io.Writer
	outMu        sync.Mutex
	tools        map[string]toolEntry
	toolOrder    []string
}

// NewServer constructs a ready-to-run MCP server with all tools registered.
func NewServer(opts ServerOptions) *Server {
	confirmer := opts.Confirmer
	if confirmer == nil {
		confirmer = NewPlatformConfirmer()
	}
	confirmStore := opts.ConfirmStore
	if confirmStore == nil {
		confirmStore = NewConfirmationStore()
	}
	notifier := opts.Notifier
	if notifier == nil {
		notifier = mcpipc.NewNotifier("")
	}
	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.LookupEnv
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	in := opts.In
	if in == nil {
		in = os.Stdin
	}
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	s := &Server{
		app:          opts.App,
		cfg:          opts.Config,
		confirmer:    confirmer,
		confirmStore: confirmStore,
		notifier:     notifier,
		sendToast:    opts.SendToast,
		getenv:       getenv,
		now:          nowFn,
		lastActivity: nowFn(),
		in:           in,
		out:          out,
		tools:        make(map[string]toolEntry),
	}
	s.registerAllTools()
	return s
}

func (s *Server) registerTool(entry toolEntry) {
	if entry.tier == TierCritical {
		if props, ok := entry.spec.InputSchema["properties"].(map[string]any); ok {
			props["confirmToken"] = map[string]any{
				"type":        "string",
				"description": "Single-use confirmation token returned by a prior preview call when running with --confirm=chat.",
			}
		}
	}
	s.tools[entry.spec.Name] = entry
	s.toolOrder = append(s.toolOrder, entry.spec.Name)
}

// Run reads newline-delimited JSON-RPC 2.0 messages from stdin until EOF or ctx cancel.
func (s *Server) Run(ctx context.Context) error {
	reader := bufio.NewReaderSize(s.in, 64*1024)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := strings.TrimSpace(string(line))
			if trimmed != "" {
				s.processLine(ctx, []byte(trimmed))
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func (s *Server) processLine(ctx context.Context, raw []byte) {
	var req RPCRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		s.writeError(json.RawMessage("null"), errCodeParse, "parse error: "+err.Error())
		return
	}
	if req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
		if len(req.ID) == 0 {
			return
		}
		s.writeError(req.ID, errCodeInvalidRequest, "invalid JSON-RPC 2.0 request")
		return
	}
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"

	switch req.Method {
	case "initialize":
		s.writeResult(req.ID, s.handleInitialize(req.Params))
	case "notifications/initialized", "notifications/cancelled":
		return
	case "ping":
		if !isNotification {
			s.writeResult(req.ID, map[string]any{})
		}
	case "tools/list":
		s.writeResult(req.ID, map[string]any{"tools": s.listTools()})
	case "tools/call":
		res, rpcErr := s.handleToolCall(ctx, req.Params)
		if rpcErr != nil {
			s.writeError(req.ID, rpcErr.Code, rpcErr.Message)
			return
		}
		s.writeResult(req.ID, res)
	case "resources/list":
		s.writeResult(req.ID, map[string]any{"resources": s.listResources()})
	case "resources/read":
		res, rpcErr := s.readResource(req.Params)
		if rpcErr != nil {
			s.writeError(req.ID, rpcErr.Code, rpcErr.Message)
			return
		}
		s.writeResult(req.ID, res)
	case "prompts/list":
		s.writeResult(req.ID, map[string]any{"prompts": s.listPrompts()})
	case "prompts/get":
		res, rpcErr := s.getPrompt(req.Params)
		if rpcErr != nil {
			s.writeError(req.ID, rpcErr.Code, rpcErr.Message)
			return
		}
		s.writeResult(req.ID, res)
	default:
		if isNotification {
			return
		}
		s.writeError(req.ID, errCodeMethodNotFound, fmt.Sprintf("method not found: %s", req.Method))
	}
}

func (s *Server) handleInitialize(raw json.RawMessage) InitializeResult {
	var params InitializeParams
	_ = json.Unmarshal(raw, &params)
	version := ProtocolVersionLatest
	if strings.TrimSpace(params.ProtocolVersion) == ProtocolVersionCompat {
		version = ProtocolVersionCompat
	}
	return InitializeResult{
		ProtocolVersion: version,
		Capabilities: ServerCapabilities{
			Tools:     &ToolsCapability{ListChanged: false},
			Resources: &ResourcesCapability{Subscribe: false, ListChanged: false},
			Prompts:   &PromptsCapability{ListChanged: false},
		},
		ServerInfo: ServerInfo{
			Name:    "Samba Control",
			Version: appversion.Version,
		},
		Instructions: serverInstructions,
	}
}

func (s *Server) listTools() []Tool {
	out := make([]Tool, 0, len(s.toolOrder))
	for _, name := range s.toolOrder {
		out = append(out, s.tools[name].spec)
	}
	return out
}

const mcpDisabledMessage = "MCP access is disabled in Samba Control App Settings. Enable MCP in App Settings to allow agent access."

func (s *Server) mcpAllowed() bool {
	return s.app != nil && s.app.IsMCPEnabled()
}

func (s *Server) handleToolCall(ctx context.Context, raw json.RawMessage) (CallToolResult, *RPCError) {
	var params CallToolParams
	if err := json.Unmarshal(raw, &params); err != nil || strings.TrimSpace(params.Name) == "" {
		return CallToolResult{}, &RPCError{Code: errCodeInvalidParams, Message: "invalid tools/call parameters"}
	}
	if !s.mcpAllowed() {
		s.disconnectOnDisable()
		s.audit("info", "log.mcpDisabledDenied", map[string]string{"tool": params.Name}, "")
		return errorToolResult(mcpDisabledMessage), nil
	}
	s.touchActivity()
	entry, ok := s.tools[params.Name]
	if !ok {
		return CallToolResult{}, &RPCError{Code: errCodeInvalidParams, Message: fmt.Sprintf("unknown tool: %s", params.Name)}
	}
	args := params.Arguments
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}

	if entry.tier > TierReadOnly && !s.cfg.AllowWrite {
		s.audit("info", "log.mcpToolDenied", map[string]string{"tool": params.Name}, "")
		return errorToolResult(fmt.Sprintf(
			"tool %q requires --allow-write (server is currently running in read-only Tier 0 mode)",
			params.Name,
		)), nil
	}

	if entry.tier == TierCritical {
		handled, res := s.authorizeCritical(ctx, params.Name, entry, args)
		if !handled {
			return res, nil
		}
	}

	result, profileID, err := entry.handler(ctx, args)
	if err != nil {
		s.audit("error", "log.mcpToolFailed", map[string]string{"tool": params.Name}, err.Error())
		return errorToolResult(err.Error()), nil
	}
	if entry.tier > TierReadOnly {
		s.audit("info", "log.mcpToolCalled", map[string]string{"tool": params.Name}, profileID)
	}
	if entry.notifyScope != "" && s.notifier != nil {
		_ = s.notifier.Notify(mcpipc.Event{
			Scope:     entry.notifyScope,
			ProfileID: profileID,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}
	return jsonToolResult(result)
}

func (s *Server) authorizeCritical(ctx context.Context, name string, entry toolEntry, args json.RawMessage) (bool, CallToolResult) {
	fallbackTitle := name
	if entry.preview != nil {
		if previewReq := entry.preview(args); previewReq.ActionTitle != "" {
			fallbackTitle = previewReq.ActionTitle
		}
	}
	req := s.buildConfirmRequest(name, fallbackTitle, args)
	if s.cfg.ConfirmMode == ConfirmChat {
		var tokenCarrier struct {
			ConfirmToken string `json:"confirmToken"`
		}
		_ = json.Unmarshal(args, &tokenCarrier)
		argsHash := CanonicalArgsHash(args)
		if strings.TrimSpace(tokenCarrier.ConfirmToken) == "" {
			token, expiresAt, err := s.confirmStore.Issue(name, argsHash)
			if err != nil {
				return false, errorToolResult("failed to issue confirmation token: " + err.Error())
			}
			res, _ := jsonToolResult(map[string]any{
				"confirmationRequired": true,
				"confirmToken":         token,
				"expiresAt":            expiresAt.UTC().Format(time.RFC3339),
				"tool":                 name,
				"action":               req.ActionTitle,
				"target":               req.Target,
				"summary":              req.Summary,
				"instructions":         "Present this summary to the user. Only re-invoke this tool with the exact same arguments plus confirmToken after explicit user approval.",
			})
			return false, res
		}
		if err := s.confirmStore.Consume(tokenCarrier.ConfirmToken, name, argsHash); err != nil {
			s.audit("error", "log.mcpConfirmDenied", map[string]string{"tool": name}, err.Error())
			return false, errorToolResult(err.Error())
		}
		s.audit("info", "log.mcpConfirmApproved", map[string]string{"tool": name}, req.Target)
		return true, CallToolResult{}
	}

	approved, err := s.confirmer.Confirm(ctx, req)
	if err != nil {
		s.audit("error", "log.mcpConfirmDenied", map[string]string{"tool": name}, err.Error())
		return false, errorToolResult(err.Error())
	}
	if !approved {
		s.audit("info", "log.mcpConfirmDenied", map[string]string{"tool": name}, req.Target)
		return false, errorToolResult(fmt.Sprintf("user denied confirmation for %s (%s)", name, req.Target))
	}
	s.audit("info", "log.mcpConfirmApproved", map[string]string{"tool": name}, req.Target)
	return true, CallToolResult{}
}

func (s *Server) audit(level, message string, params map[string]string, detail string) {
	if s.app != nil {
		s.app.RecordMCPEvent(level, message, params, detail)
	}
}

func (s *Server) writeResult(id json.RawMessage, result any) {
	s.writeJSON(RPCResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func (s *Server) writeError(id json.RawMessage, code int, message string) {
	s.writeJSON(RPCResponse{JSONRPC: "2.0", ID: id, Error: &RPCError{Code: code, Message: message}})
}

func (s *Server) writeJSON(resp RPCResponse) {
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	data = append(data, '\n')
	s.outMu.Lock()
	_, _ = s.out.Write(data)
	s.outMu.Unlock()
}

func jsonToolResult(v any) (CallToolResult, *RPCError) {
	encoded, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return errorToolResult(err.Error()), nil
	}
	return CallToolResult{
		Content: []ContentItem{{Type: "text", Text: string(encoded)}},
	}, nil
}

func errorToolResult(message string) CallToolResult {
	return CallToolResult{
		Content: []ContentItem{{Type: "text", Text: message}},
		IsError: true,
	}
}
