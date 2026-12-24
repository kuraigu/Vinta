package backend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAIHooksLifecycleAndPruning(t *testing.T) {
	tempDir := t.TempDir()
	origAppData := os.Getenv("APPDATA")
	_ = os.Setenv("APPDATA", tempDir)
	defer func() { _ = os.Setenv("APPDATA", origAppData) }()

	var lastSnap AIAgentHooksSnapshot
	mgr := newAIHooksManager(func(snap AIAgentHooksSnapshot) {
		lastSnap = snap
	})
	mgr.stopDebounceDelay = 0
	mgr.endpoint = "http://127.0.0.1:9999/hook"

	t0 := time.Date(2026, 12, 2, 4, 0, 0, 0, time.UTC)

	// 1. SessionStart
	_, err := mgr.applyEvent(AIAgentHookEvent{
		SessionIDAlt:  "sess-1",
		HookEventName: "SessionStart",
		Cwd:           `A:\Development\Vinta`,
	}, t0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lastSnap.Sessions) != 1 || lastSnap.Sessions[0].Status != "active" {
		t.Fatalf("expected active session, got %+v", lastSnap.Sessions)
	}

	// 2. PreToolUse
	_, err = mgr.applyEvent(AIAgentHookEvent{
		SessionIDAlt:  "sess-1",
		HookEventName: "PreToolUse",
		ToolNameAlt:   "edit_file",
	}, t0.Add(10*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lastSnap.Sessions[0].Status != "running_tool" || lastSnap.Sessions[0].ToolName != "edit_file" {
		t.Fatalf("expected running_tool edit_file, got %+v", lastSnap.Sessions[0])
	}

	// 3. Stop -> completed (turn done)
	_, err = mgr.applyEvent(AIAgentHookEvent{
		SessionIDAlt:  "sess-1",
		HookEventName: "Stop",
	}, t0.Add(20*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lastSnap.Sessions[0].Status != "completed" || lastSnap.Sessions[0].ToolName != "" {
		t.Fatalf("expected completed session with empty tool, got %+v", lastSnap.Sessions[0])
	}

	// 4. Completed sessions are retained up to aiHooksMaxRecent
	_, err = mgr.applyEvent(AIAgentHookEvent{
		SessionID: "sess-2",
		Agent:     "Cursor",
		Event:     "SessionStart",
	}, t0.Add(3*time.Hour))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lastSnap.Sessions) != 2 || lastSnap.Sessions[0].SessionID != "sess-2" || lastSnap.Sessions[1].SessionID != "sess-1" {
		t.Fatalf("expected sess-2 active and completed sess-1 retained, got %+v", lastSnap.Sessions)
	}

	// 5. Completion without session_id ("default") completes same-agent active sessions
	_, err = mgr.applyEvent(AIAgentHookEvent{
		SessionID: "cursor-1",
		Agent:     "Cursor",
		Event:     "PreToolUse",
		ToolName:  "read_file",
	}, t0.Add(3*time.Hour+5*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = mgr.applyEvent(AIAgentHookEvent{
		Agent: "Cursor",
		Event: "StopFailure",
	}, t0.Add(3*time.Hour+10*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, s := range lastSnap.Sessions {
		if s.Agent == "Cursor" && s.Status != "completed" {
			t.Fatalf("expected Cursor session to be completed, got %+v", s)
		}
	}
}

func TestAIHooksHTTPHandler(t *testing.T) {
	tempDir := t.TempDir()
	origAppData := os.Getenv("APPDATA")
	_ = os.Setenv("APPDATA", tempDir)
	defer func() { _ = os.Setenv("APPDATA", origAppData) }()

	mgr := newAIHooksManager(nil)
	srv := httptest.NewServer(mgr.handler())
	defer srv.Close()

	// Malformed JSON -> 400
	respBad, err := http.Post(srv.URL+"/hook", "application/json", strings.NewReader("{bad"))
	if err != nil {
		t.Fatalf("post failed: %v", err)
	}
	_ = respBad.Body.Close()
	if respBad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed json, got %d", respBad.StatusCode)
	}

	// Valid hook event -> 204 No Content
	payload, _ := json.Marshal(map[string]string{
		"session_id":      "http-1",
		"hook_event_name": "PreToolUse",
		"tool_name":       "run_command",
		"cwd":             `A:\Development\Vinta`,
	})
	respOK, err := http.Post(srv.URL+"/hook", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("post failed: %v", err)
	}
	_ = respOK.Body.Close()
	if respOK.StatusCode != http.StatusOK && respOK.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 200 or 204, got %d", respOK.StatusCode)
	}

	// GET /hooks returns the session
	getResp, err := http.Get(srv.URL + "/hooks")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	defer func() { _ = getResp.Body.Close() }()
	var snap AIAgentHooksSnapshot
	if err := json.NewDecoder(getResp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(snap.Sessions) != 1 || snap.Sessions[0].ToolName != "run_command" {
		t.Fatalf("unexpected sessions: %+v", snap.Sessions)
	}
}

func TestConnectAndDisconnectAIAgentHooks(t *testing.T) {
	dir := t.TempDir()
	cfgPath := dir + `\hooks.json`

	// Pre-populate with a user hook to ensure non-destructive merge & removal.
	initial := `{"existing-user-hook":{"Stop":[{"type":"command","command":"echo user"}]}}`
	if err := os.WriteFile(cfgPath, []byte(initial), 0600); err != nil {
		t.Fatalf("write initial failed: %v", err)
	}

	if err := mergeVintaHookIntoConfig("antigravity", cfgPath, "http://127.0.0.1:47621/hook"); err != nil {
		t.Fatalf("merge failed: %v", err)
	}
	if !isAgentConfigConnected("antigravity", cfgPath) {
		t.Fatalf("expected antigravity config to report connected")
	}
	mergedRaw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read after merge failed: %v", err)
	}
	if strings.Contains(string(mergedRaw), `"PreToolUse"`) {
		t.Fatalf("expected antigravity config to omit PreToolUse so tools are never blocked, got %s", string(mergedRaw))
	}
	if !strings.Contains(string(mergedRaw), "|| echo {}") {
		t.Fatalf("expected antigravity hook command to fall back to echo {}, got %s", string(mergedRaw))
	}
	if _, err := os.Stat(cfgPath + ".vinta-backup"); err != nil {
		t.Fatalf("expected backup file to be created: %v", err)
	}

	if err := removeVintaHookFromConfig("antigravity", cfgPath); err != nil {
		t.Fatalf("remove failed: %v", err)
	}
	if isAgentConfigConnected("antigravity", cfgPath) {
		t.Fatalf("expected antigravity config to report disconnected")
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read after remove failed: %v", err)
	}
	if !strings.Contains(string(raw), "existing-user-hook") {
		t.Fatalf("expected existing-user-hook to be preserved, got %s", string(raw))
	}
}

func TestAIHooksManagerCompletedAutoClear(t *testing.T) {
	mgr := newAIHooksManager(nil)
	base := time.Unix(1700000000, 0)

	for i := 0; i <= aiHooksMaxRecent; i++ {
		if _, err := mgr.applyEvent(AIAgentHookEvent{
			SessionID: fmt.Sprintf("done-%02d", i),
			Agent:     "Antigravity",
			Event:     "Stop",
		}, base.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("Stop failed: %v", err)
		}
	}

	mgr.mu.Lock()
	changed := mgr.pruneLocked(base.Add(aiHooksCompletedTTL + time.Second))
	snap := mgr.snapshotLocked(base.Add(aiHooksCompletedTTL + time.Second))
	mgr.mu.Unlock()

	if len(snap.Sessions) != aiHooksMaxRecent {
		t.Fatalf("expected %d recent completed sessions retained, got %d (%+v)", aiHooksMaxRecent, len(snap.Sessions), snap.Sessions)
	}
	if changed {
		t.Fatalf("expected applyEvent to have already pruned overflow completed sessions")
	}
	for _, s := range snap.Sessions {
		if s.SessionID == "done-00" {
			t.Fatalf("expected oldest completed session done-00 to be pruned")
		}
	}
}
