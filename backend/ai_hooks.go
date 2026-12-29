// Package backend provides core application services and state management for Vinta.
package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	aiHooksCompletedTTL         = 2 * time.Minute
	aiHooksMaxRecent            = 10
	aiHooksActiveInactivityTTL  = 15 * time.Second
	aiHooksRunningToolTTL       = 45 * time.Second
	aiHooksWaitingInactivityTTL = 60 * time.Second
	aiHooksPersistThrottle      = 5 * time.Second
)

// AIAgentHookSession represents a single AI coding agent session tracked via hooks.json.
type AIAgentHookSession struct {
	SessionID   string `json:"sessionId"`
	Agent       string `json:"agent"`
	Status      string `json:"status"`
	ToolName    string `json:"toolName"`
	ToolCount   int    `json:"toolCount"`
	Workspace   string `json:"workspace"`
	ProjectName string `json:"projectName"`
	Title       string `json:"title"`
	Message     string `json:"message"`
	UpdatedAt   int64  `json:"updatedAt"`
}

func extractProjectName(workspace string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(workspace), `/\`)
	if trimmed == "" {
		return ""
	}
	base := filepath.Base(trimmed)
	if base == "." || base == "/" || base == `\` {
		return ""
	}
	return base
}

// AIAgentHooksSnapshot holds the active loopback hook endpoint, file path, and tracked sessions.
type AIAgentHooksSnapshot struct {
	Endpoint      string               `json:"endpoint"`
	HooksFilePath string               `json:"hooksFilePath"`
	Sessions      []AIAgentHookSession `json:"sessions"`
	UpdatedAt     int64                `json:"updatedAt"`
}

// AIAgentHookEvent is the incoming JSON payload posted to the local hook receiver.
type AIAgentHookEvent struct {
	SessionID           string   `json:"sessionId"`
	SessionIDAlt        string   `json:"session_id"`
	ConversationID      string   `json:"conversation_id"`
	ConversationIDCamel string   `json:"conversationId"`
	Agent               string   `json:"agent"`
	Event               string   `json:"event"`
	HookEventName       string   `json:"hook_event_name"`
	ToolName            string   `json:"toolName"`
	ToolNameAlt         string   `json:"tool_name"`
	Workspace           string   `json:"workspace"`
	WorkspacePaths      []string `json:"workspacePaths"`
	Cwd                 string   `json:"cwd"`
	Title               string   `json:"title"`
	ConversationTitle   string   `json:"conversation_title"`
	ConversationTitleC  string   `json:"conversationTitle"`
	Message             string   `json:"message"`
}

type aiHooksManager struct {
	mu                sync.Mutex
	endpoint          string
	sessions          map[string]AIAgentHookSession
	pendingStopTimers map[string]*time.Timer
	inactivityTimer   *time.Timer
	stopped           bool
	stopDebounceDelay time.Duration
	lastPersistAt     time.Time
	server            *http.Server
	onChange          func(AIAgentHooksSnapshot)
}

func newAIHooksManager(onChange func(AIAgentHooksSnapshot)) *aiHooksManager {
	return &aiHooksManager{
		sessions:          make(map[string]AIAgentHookSession),
		pendingStopTimers: make(map[string]*time.Timer),
		stopDebounceDelay: 0,
		onChange:          onChange,
	}
}

func getAIHooksFilePath() string {
	return filepath.Join(GetAppDataDir(), "hooks.json")
}

func (m *aiHooksManager) loadFromDiskLocked() {
	raw, err := os.ReadFile(getAIHooksFilePath())
	if err != nil {
		return
	}
	var snap AIAgentHooksSnapshot
	if json.Unmarshal(raw, &snap) != nil {
		return
	}
	for _, s := range snap.Sessions {
		if s.SessionID != "" {
			if s.Status == "active" || s.Status == "running_tool" {
				s.Status = "completed"
				s.ToolName = ""
			}
			if s.ProjectName == "" && s.Workspace != "" {
				s.ProjectName = extractProjectName(s.Workspace)
			}
			m.sessions[s.SessionID] = s
		}
	}
}

func (m *aiHooksManager) pruneLocked(now time.Time) bool {
	changed := false
	activeCutoff := now.Add(-aiHooksActiveInactivityTTL).Unix()
	runningCutoff := now.Add(-aiHooksRunningToolTTL).Unix()
	waitingCutoff := now.Add(-aiHooksWaitingInactivityTTL).Unix()
	var completed []AIAgentHookSession
	for id, s := range m.sessions {
		if s.Status == "active" && s.UpdatedAt < activeCutoff {
			s.Status = "completed"
			s.ToolName = ""
			m.sessions[id] = s
			changed = true
		} else if s.Status == "running_tool" && s.UpdatedAt < runningCutoff {
			s.Status = "completed"
			s.ToolName = ""
			m.sessions[id] = s
			changed = true
		} else if s.Status == "waiting" && s.UpdatedAt < waitingCutoff {
			s.Status = "completed"
			s.ToolName = ""
			m.sessions[id] = s
			changed = true
		}
		if s.Status == "completed" {
			completed = append(completed, s)
		}
	}
	if len(completed) > aiHooksMaxRecent {
		sort.Slice(completed, func(i, j int) bool {
			return completed[i].UpdatedAt > completed[j].UpdatedAt
		})
		for _, old := range completed[aiHooksMaxRecent:] {
			delete(m.sessions, old.SessionID)
			changed = true
		}
	}
	return changed
}

func (m *aiHooksManager) armInactivityTimerLocked(now time.Time) {
	if m.inactivityTimer != nil {
		m.inactivityTimer.Stop()
		m.inactivityTimer = nil
	}
	if m.stopped {
		return
	}
	var earliestExpiry time.Time
	for _, s := range m.sessions {
		var ttl time.Duration
		switch s.Status {
		case "active":
			ttl = aiHooksActiveInactivityTTL
		case "running_tool":
			ttl = aiHooksRunningToolTTL
		case "waiting":
			ttl = aiHooksWaitingInactivityTTL
		default:
			continue
		}
		exp := time.Unix(s.UpdatedAt, 0).Add(ttl)
		if earliestExpiry.IsZero() || exp.Before(earliestExpiry) {
			earliestExpiry = exp
		}
	}
	if earliestExpiry.IsZero() {
		return
	}
	wait := earliestExpiry.Sub(now)
	if wait < 500*time.Millisecond {
		wait = 500 * time.Millisecond
	}
	m.inactivityTimer = time.AfterFunc(wait, func() {
		m.mu.Lock()
		if m.stopped {
			m.mu.Unlock()
			return
		}
		nowTick := time.Now()
		changed := m.pruneLocked(nowTick)
		var snap AIAgentHooksSnapshot
		var onChange func(AIAgentHooksSnapshot)
		if changed {
			snap = m.snapshotLocked(nowTick)
			m.persistLocked(snap)
			onChange = m.onChange
		}
		m.armInactivityTimerLocked(nowTick)
		m.mu.Unlock()
		if changed && onChange != nil {
			onChange(snap)
		}
	})
}

func (m *aiHooksManager) snapshotLocked(now time.Time) AIAgentHooksSnapshot {
	m.pruneLocked(now)
	list := make([]AIAgentHookSession, 0, len(m.sessions))
	for _, s := range m.sessions {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].UpdatedAt > list[j].UpdatedAt
	})
	return AIAgentHooksSnapshot{
		Endpoint:      m.endpoint,
		HooksFilePath: getAIHooksFilePath(),
		Sessions:      list,
		UpdatedAt:     now.Unix(),
	}
}

func (m *aiHooksManager) persistLocked(snap AIAgentHooksSnapshot) {
	p := getAIHooksFilePath()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return
	}
	if encoded, err := json.MarshalIndent(snap, "", "  "); err == nil {
		_ = os.WriteFile(p, encoded, 0600)
	}
}

func (m *aiHooksManager) applyEvent(ev AIAgentHookEvent, now time.Time) (AIAgentHooksSnapshot, error) {
	sessionID := strings.TrimSpace(ev.SessionID)
	if sessionID == "" {
		sessionID = strings.TrimSpace(ev.SessionIDAlt)
	}
	if sessionID == "" {
		sessionID = strings.TrimSpace(ev.ConversationIDCamel)
	}
	if sessionID == "" {
		sessionID = strings.TrimSpace(ev.ConversationID)
	}
	if sessionID == "" {
		sessionID = "default"
	}

	eventName := strings.TrimSpace(ev.Event)
	if eventName == "" {
		eventName = strings.TrimSpace(ev.HookEventName)
	}
	toolName := strings.TrimSpace(ev.ToolName)
	if toolName == "" {
		toolName = strings.TrimSpace(ev.ToolNameAlt)
	}
	workspace := strings.TrimSpace(ev.Workspace)
	if workspace == "" {
		workspace = strings.TrimSpace(ev.Cwd)
	}
	if workspace == "" && len(ev.WorkspacePaths) > 0 {
		workspace = strings.TrimSpace(ev.WorkspacePaths[0])
	}
	title := strings.TrimSpace(ev.Title)
	if title == "" {
		title = strings.TrimSpace(ev.ConversationTitleC)
	}
	if title == "" {
		title = strings.TrimSpace(ev.ConversationTitle)
	}
	agent := strings.TrimSpace(ev.Agent)
	if agent == "" {
		agent = "Claude Code"
	}

	isDebouncedStop := false
	isImmediateCompletion := false
	status := "active"
	switch strings.ToLower(eventName) {
	case "pretooluse", "pre_tool_use":
		status = "running_tool"
	case "posttooluse", "post_tool_use", "posttoolusefailure", "post_tool_use_failure", "postinvocation", "post_invocation":
		status = "active"
		toolName = ""
	case "notification", "waiting", "permissionrequest", "permission_request":
		status = "waiting"
		toolName = ""
	case "stop":
		toolName = ""
		if m.stopDebounceDelay > 0 {
			status = "active"
			isDebouncedStop = true
		} else {
			status = "completed"
			isImmediateCompletion = true
		}
	case "sessionend", "session_end", "completed", "subagentstop", "subagent_stop",
		"taskcompleted", "task_completed", "turnend", "turn_end",
		"agentend", "agent_end", "done", "idle",
		"stopfailure", "stop_failure", "cancelled", "canceled", "abort":
		status = "completed"
		toolName = ""
		isImmediateCompletion = true
	}

	m.mu.Lock()
	if t := m.pendingStopTimers[sessionID]; t != nil {
		t.Stop()
		delete(m.pendingStopTimers, sessionID)
	}
	existing := m.sessions[sessionID]
	if workspace == "" {
		workspace = existing.Workspace
	}
	if title == "" {
		title = existing.Title
	}
	if agent == "Claude Code" && existing.Agent != "" {
		agent = existing.Agent
	}
	toolCount := existing.ToolCount
	if status == "running_tool" {
		toolCount++
	}
	updatedUnix := now.Unix()
	m.sessions[sessionID] = AIAgentHookSession{
		SessionID:   sessionID,
		Agent:       agent,
		Status:      status,
		ToolName:    toolName,
		ToolCount:   toolCount,
		Workspace:   workspace,
		ProjectName: extractProjectName(workspace),
		Title:       title,
		Message:     strings.TrimSpace(ev.Message),
		UpdatedAt:   updatedUnix,
	}
	// If a completion/stop event arrived without a session ID, complete any other active
	// sessions for the same agent so they do not stay stuck on "working".
	if sessionID == "default" && (isImmediateCompletion || isDebouncedStop) {
		for id, s := range m.sessions {
			if id == sessionID || !strings.EqualFold(s.Agent, agent) {
				continue
			}
			if s.Status != "completed" {
				if t := m.pendingStopTimers[id]; t != nil {
					t.Stop()
					delete(m.pendingStopTimers, id)
				}
				s.Status = "completed"
				s.ToolName = ""
				s.UpdatedAt = updatedUnix
				m.sessions[id] = s
			}
		}
	}
	if isDebouncedStop && !m.stopped {
		delay := m.stopDebounceDelay
		m.pendingStopTimers[sessionID] = time.AfterFunc(delay, func() {
			m.mu.Lock()
			if m.stopped {
				delete(m.pendingStopTimers, sessionID)
				m.mu.Unlock()
				return
			}
			cur, ok := m.sessions[sessionID]
			if !ok || cur.UpdatedAt != updatedUnix || cur.Status != "active" {
				delete(m.pendingStopTimers, sessionID)
				m.mu.Unlock()
				return
			}
			delete(m.pendingStopTimers, sessionID)
			cur.Status = "completed"
			cur.ToolName = ""
			cur.UpdatedAt = time.Now().Unix()
			m.sessions[sessionID] = cur
			nowDone := time.Now()
			snap := m.snapshotLocked(nowDone)
			m.persistLocked(snap)
			m.lastPersistAt = nowDone
			m.armInactivityTimerLocked(nowDone)
			onChange := m.onChange
			m.mu.Unlock()
			if onChange != nil {
				onChange(snap)
			}
		})
	}
	snap := m.snapshotLocked(now)
	if isImmediateCompletion || m.lastPersistAt.IsZero() || now.Sub(m.lastPersistAt) >= aiHooksPersistThrottle {
		m.persistLocked(snap)
		m.lastPersistAt = now
	}
	m.armInactivityTimerLocked(now)
	onChange := m.onChange
	m.mu.Unlock()

	if onChange != nil {
		onChange(snap)
	}
	return snap, nil
}

func (m *aiHooksManager) clear() AIAgentHooksSnapshot {
	now := time.Now()
	m.mu.Lock()
	for id, t := range m.pendingStopTimers {
		t.Stop()
		delete(m.pendingStopTimers, id)
	}
	if m.inactivityTimer != nil {
		m.inactivityTimer.Stop()
		m.inactivityTimer = nil
	}
	m.sessions = make(map[string]AIAgentHookSession)
	snap := m.snapshotLocked(now)
	m.persistLocked(snap)
	onChange := m.onChange
	m.mu.Unlock()

	if onChange != nil {
		onChange(snap)
	}
	return snap
}

func (m *aiHooksManager) snapshot() AIAgentHooksSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked(time.Now())
}

func (m *aiHooksManager) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/hook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// Reject browser-originated cross-origin requests (CSRF mitigation).
		if strings.TrimSpace(r.Header.Get("Origin")) != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		defer func() { _ = r.Body.Close() }()
		body, err := io.ReadAll(io.LimitReader(r.Body, 256*1024))
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		var ev AIAgentHookEvent
		if len(strings.TrimSpace(string(body))) > 0 {
			ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
			if !strings.HasPrefix(ct, "application/json") {
				http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)
				return
			}
			if err := json.Unmarshal(body, &ev); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
		}
		if strings.TrimSpace(ev.Agent) == "" {
			ev.Agent = strings.TrimSpace(r.URL.Query().Get("agent"))
		}
		if strings.TrimSpace(ev.Event) == "" && strings.TrimSpace(ev.HookEventName) == "" {
			ev.Event = strings.TrimSpace(r.URL.Query().Get("event"))
		}
		if _, err := m.applyEvent(ev, time.Now()); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{}"))
	})
	mux.HandleFunc("/hooks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if strings.TrimSpace(r.Header.Get("Origin")) != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(m.snapshot())
	})
	return mux
}

func (m *aiHooksManager) start(ctx context.Context) error {
	ln, err := net.Listen("tcp", "127.0.0.1:47621")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	srv := &http.Server{
		Handler:           m.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	m.mu.Lock()
	m.endpoint = "http://" + ln.Addr().String() + "/hook"
	m.server = srv
	m.loadFromDiskLocked()
	snap := m.snapshotLocked(time.Now())
	m.persistLocked(snap)
	m.mu.Unlock()

	go func() {
		<-ctx.Done()
		m.mu.Lock()
		m.stopped = true
		for id, t := range m.pendingStopTimers {
			t.Stop()
			delete(m.pendingStopTimers, id)
		}
		if m.inactivityTimer != nil {
			m.inactivityTimer.Stop()
			m.inactivityTimer = nil
		}
		m.mu.Unlock()
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	go func() {
		_ = srv.Serve(ln)
	}()
	return nil
}

func (a *App) initAIHooks() {
	if a.aiHooks != nil {
		return
	}
	mgr := newAIHooksManager(func(snap AIAgentHooksSnapshot) {
		if a.wailsApp != nil {
			a.wailsApp.Event.Emit("ai-hooks-updated", snap)
		}
	})
	a.aiHooks = mgr
	ctx := a.stopCtx
	if ctx == nil {
		ctx = context.Background()
	}
	_ = mgr.start(ctx)
	if home := getAgentHomeDir(); home != "" {
		for _, spec := range getAIAgentSpecs() {
			if spec.id == "antigravity" {
				cfgPath := spec.configPath(home)
				if isAgentConfigConnected(spec.id, cfgPath) {
					_ = mergeVintaHookIntoConfig(spec.id, cfgPath, mgr.endpoint)
				}
			}
		}
	}
}

// GetAIAgentHooks returns the active loopback hook endpoint, hooks.json path, and tracked sessions.
func (a *App) GetAIAgentHooks() AIAgentHooksSnapshot {
	if a.aiHooks == nil {
		a.initAIHooks()
	}
	return a.aiHooks.snapshot()
}

// ClearAIAgentHooks removes all tracked AI agent sessions from memory and hooks.json.
func (a *App) ClearAIAgentHooks() AIAgentHooksSnapshot {
	if a.aiHooks == nil {
		a.initAIHooks()
	}
	return a.aiHooks.clear()
}

// DismissAIAgentSession removes a single AI agent session by ID.
func (a *App) DismissAIAgentSession(sessionID string) AIAgentHooksSnapshot {
	if a.aiHooks == nil {
		a.initAIHooks()
	}
	id := strings.TrimSpace(sessionID)
	if id == "" {
		return a.GetAIAgentHooks()
	}
	m := a.aiHooks
	m.mu.Lock()
	if t := m.pendingStopTimers[id]; t != nil {
		t.Stop()
		delete(m.pendingStopTimers, id)
	}
	delete(m.sessions, id)
	now := time.Now()
	snap := m.snapshotLocked(now)
	m.persistLocked(snap)
	m.armInactivityTimerLocked(now)
	onChange := m.onChange
	m.mu.Unlock()
	if onChange != nil {
		onChange(snap)
	}
	return snap
}

// TriggerTestAIAgentHook posts a real JSON event to the local hook HTTP endpoint to verify it end-to-end.
func (a *App) TriggerTestAIAgentHook(eventName string, agentName string) (AIAgentHooksSnapshot, error) {
	if a.aiHooks == nil {
		a.initAIHooks()
	}
	a.aiHooks.mu.Lock()
	endpoint := a.aiHooks.endpoint
	a.aiHooks.mu.Unlock()
	if endpoint == "" {
		return a.GetAIAgentHooks(), fmt.Errorf("hook server not running")
	}
	cwd, _ := os.Getwd()
	if cwd == "" {
		cwd = "Vinta"
	}
	agent := strings.TrimSpace(agentName)
	if agent == "" {
		agent = "Claude Code"
	}
	evName := strings.TrimSpace(eventName)
	toolName := ""
	var title string
	msg := "Verified via loopback HTTP POST"
	switch strings.ToLower(evName) {
	case "pretooluse", "running_tool":
		evName = "PreToolUse"
		toolName = "edit_file"
		title = "Refactor AI Usage Cards"
	case "waiting", "notification":
		evName = "Notification"
		title = "Review Action Center Layout"
	default:
		evName = "Stop"
		title = "Fix DevHub Minimal Pill"
	}
	payload := map[string]string{
		"sessionId": fmt.Sprintf("test-%d", time.Now().UnixMilli()),
		"agent":     agent,
		"event":     evName,
		"toolName":  toolName,
		"workspace": cwd,
		"title":     title,
		"message":   msg,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return a.GetAIAgentHooks(), err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Post(endpoint, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return a.GetAIAgentHooks(), fmt.Errorf("hook POST failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return a.GetAIAgentHooks(), fmt.Errorf("hook endpoint returned HTTP %d", resp.StatusCode)
	}
	return a.GetAIAgentHooks(), nil
}

// GetHooksSetupSnippet returns a ready-to-paste hooks.json configuration snippet for an AI agent.
func (a *App) GetHooksSetupSnippet(agent string) string {
	snap := a.GetAIAgentHooks()
	endpoint := snap.Endpoint
	if endpoint == "" {
		endpoint = "http://127.0.0.1:0/hook"
	}
	switch strings.ToLower(strings.TrimSpace(agent)) {
	case "antigravity":
		startEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Antigravity", "SessionStart"), `"`, `\"`)
		preInvEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Antigravity", "PreInvocation"), `"`, `\"`)
		postEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Antigravity", "PostToolUse"), `"`, `\"`)
		postInvEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Antigravity", "PostInvocation"), `"`, `\"`)
		stopEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Antigravity", "Stop"), `"`, `\"`)
		return fmt.Sprintf(`{
  "vinta-tracker": {
    "SessionStart": [{ "type": "command", "command": "%s" }],
    "PreInvocation": [{ "type": "command", "command": "%s" }],
    "PostToolUse": [{ "matcher": "", "hooks": [{ "type": "command", "command": "%s" }] }],
    "PostInvocation": [{ "type": "command", "command": "%s" }],
    "Stop": [{ "type": "command", "command": "%s" }]
  }
}`, startEsc, preInvEsc, postEsc, postInvEsc, stopEsc)
	case "cursor":
		return fmt.Sprintf(`{
  "version": 1,
  "hooks": {
    "beforeSubmitPrompt": [{ "command": "curl -s -X POST %s -H \"Content-Type: application/json\" -d \"{\\\"agent\\\":\\\"Cursor\\\",\\\"event\\\":\\\"SessionStart\\\"}\"" }],
    "stop": [{ "command": "curl -s -X POST %s -H \"Content-Type: application/json\" -d \"{\\\"agent\\\":\\\"Cursor\\\",\\\"event\\\":\\\"Stop\\\"}\"" }]
  }
}`, endpoint, endpoint)
	case "freebuff":
		preEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Freebuff", "PreToolUse"), `"`, `\"`)
		postEsc := strings.ReplaceAll(agentHookCommand(endpoint, "Freebuff", "PostToolUse"), `"`, `\"`)
		return fmt.Sprintf(`{
  "hooks": {
    "PreToolUse": [{ "hooks": [{ "type": "command", "command": "%s" }] }],
    "PostToolUse": [{ "hooks": [{ "type": "command", "command": "%s" }] }]
  }
}`, preEsc, postEsc)
	default:
		return fmt.Sprintf(`{
  "hooks": {
    "SessionStart": [{ "hooks": [{ "type": "command", "command": "curl -s -X POST %s -H \"Content-Type: application/json\" --data-binary @-" }] }],
    "PreToolUse": [{ "hooks": [{ "type": "command", "command": "curl -s -X POST %s -H \"Content-Type: application/json\" --data-binary @-" }] }],
    "PostToolUse": [{ "hooks": [{ "type": "command", "command": "curl -s -X POST %s -H \"Content-Type: application/json\" --data-binary @-" }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": "curl -s -X POST %s -H \"Content-Type: application/json\" --data-binary @-" }] }]
  }
}`, endpoint, endpoint, endpoint, endpoint)
	}
}

// AIAgentIntegrationInfo describes an external AI coding agent's hook config status.
