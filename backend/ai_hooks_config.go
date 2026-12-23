// Package backend provides per-agent AI hook configuration inspection and installation helpers.
package backend

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// AIAgentIntegrationInfo describes an external AI coding agent's hook config status.
type AIAgentIntegrationInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ConfigPath string `json:"configPath"`
	Detected   bool   `json:"detected"`
	Connected  bool   `json:"connected"`
}

type aiAgentSpec struct {
	id         string
	name       string
	detectDir  func(home string) string
	configPath func(home string) string
}

func getAIAgentSpecs() []aiAgentSpec {
	return []aiAgentSpec{
		{
			id:         "claude",
			name:       "Claude Code",
			detectDir:  func(home string) string { return filepath.Join(home, ".claude") },
			configPath: func(home string) string { return filepath.Join(home, ".claude", "settings.json") },
		},
		{
			id:         "codex",
			name:       "Codex",
			detectDir:  func(home string) string { return filepath.Join(home, ".codex") },
			configPath: func(home string) string { return filepath.Join(home, ".codex", "hooks.json") },
		},
		{
			id:         "antigravity",
			name:       "Antigravity",
			detectDir:  func(home string) string { return filepath.Join(home, ".gemini") },
			configPath: func(home string) string { return filepath.Join(home, ".gemini", "config", "hooks.json") },
		},
		{
			id:         "cursor",
			name:       "Cursor",
			detectDir:  func(home string) string { return filepath.Join(home, ".cursor") },
			configPath: func(home string) string { return filepath.Join(home, ".cursor", "hooks.json") },
		},
		{
			id:         "freebuff",
			name:       "Freebuff",
			detectDir:  func(home string) string { return filepath.Join(home, ".agents") },
			configPath: func(home string) string { return filepath.Join(home, ".agents", "hooks.json") },
		},
	}
}

func getAgentHomeDir() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return os.Getenv("USERPROFILE")
}

func isVintaHookEntry(v any) bool {
	encoded, err := json.Marshal(v)
	if err != nil {
		return false
	}
	s := string(encoded)
	return strings.Contains(s, "127.0.0.1:") && strings.Contains(s, "/hook")
}

func isAgentConfigConnected(agentID, cfgPath string) bool {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return false
	}
	var root map[string]any
	if json.Unmarshal(raw, &root) != nil {
		return false
	}
	if agentID == "antigravity" {
		_, ok := root["vinta-tracker"]
		return ok
	}
	return isVintaHookEntry(root["hooks"])
}

func readJSONObjectOrEmpty(cfgPath string) (map[string]any, error) {
	raw, err := os.ReadFile(cfgPath)
	if os.IsNotExist(err) {
		return make(map[string]any), nil
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return make(map[string]any), nil
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("existing config is not valid JSON: %w", err)
	}
	if root == nil {
		root = make(map[string]any)
	}
	return root, nil
}

func backupConfigIfNeeded(cfgPath string) {
	if _, err := os.Stat(cfgPath); err != nil {
		return
	}
	backupPath := cfgPath + ".vinta-backup"
	if _, err := os.Stat(backupPath); err == nil {
		return
	}
	if data, err := os.ReadFile(cfgPath); err == nil {
		_ = os.WriteFile(backupPath, data, 0600)
	}
}

func writeJSONObject(cfgPath string, root map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, append(encoded, '\n'), 0600)
}

func agentHookCommand(endpoint, agentLabel, eventName string) string {
	return fmt.Sprintf(
		`curl.exe -s -m 1 -X POST "%s?agent=%s&event=%s" -H "Content-Type: application/json" --data-binary @- || echo {}`,
		endpoint,
		url.QueryEscape(agentLabel),
		url.QueryEscape(eventName),
	)
}

func mergeVintaHookIntoConfig(agentID, cfgPath, endpoint string) error {
	root, err := readJSONObjectOrEmpty(cfgPath)
	if err != nil {
		return err
	}
	backupConfigIfNeeded(cfgPath)

	if agentID == "antigravity" {
		root["vinta-tracker"] = map[string]any{
			"SessionStart":   []any{map[string]any{"type": "command", "command": agentHookCommand(endpoint, "Antigravity", "SessionStart")}},
			"PreInvocation":  []any{map[string]any{"type": "command", "command": agentHookCommand(endpoint, "Antigravity", "PreInvocation")}},
			"PostToolUse":    []any{map[string]any{"matcher": "", "hooks": []any{map[string]any{"type": "command", "command": agentHookCommand(endpoint, "Antigravity", "PostToolUse")}}}},
			"PostInvocation": []any{map[string]any{"type": "command", "command": agentHookCommand(endpoint, "Antigravity", "PostInvocation")}},
			"Stop":           []any{map[string]any{"type": "command", "command": agentHookCommand(endpoint, "Antigravity", "Stop")}},
		}
		return writeJSONObject(cfgPath, root)
	}

	hooksMap, _ := root["hooks"].(map[string]any)
	if hooksMap == nil {
		hooksMap = make(map[string]any)
	}

	if agentID == "cursor" {
		if _, ok := root["version"]; !ok {
			root["version"] = 1
		}
		for evName, payloadEvent := range map[string]string{
			"beforeSubmitPrompt": "SessionStart",
			"stop":               "Stop",
		} {
			existing, _ := hooksMap[evName].([]any)
			filtered := make([]any, 0, len(existing)+1)
			for _, item := range existing {
				if !isVintaHookEntry(item) {
					filtered = append(filtered, item)
				}
			}
			filtered = append(filtered, map[string]any{
				"command": fmt.Sprintf(`curl -s -X POST %s -H "Content-Type: application/json" -d "{\"agent\":\"Cursor\",\"event\":\"%s\"}"`, endpoint, payloadEvent),
			})
			hooksMap[evName] = filtered
		}
		root["hooks"] = hooksMap
		return writeJSONObject(cfgPath, root)
	}

	// Claude Code, Codex, and Freebuff format
	agentLabel := "Claude Code"
	events := []string{"SessionStart", "PreToolUse", "PostToolUse", "Stop"}
	if agentID == "codex" {
		agentLabel = "Codex"
	}
	if agentID == "freebuff" {
		agentLabel = "Freebuff"
		events = []string{"PreToolUse", "PostToolUse"}
	}
	for _, evName := range events {
		existing, _ := hooksMap[evName].([]any)
		filtered := make([]any, 0, len(existing)+1)
		for _, item := range existing {
			if !isVintaHookEntry(item) {
				filtered = append(filtered, item)
			}
		}
		cmd := agentHookCommand(endpoint, agentLabel, evName)
		filtered = append(filtered, map[string]any{
			"hooks": []any{map[string]any{
				"type":    "command",
				"command": cmd,
			}},
		})
		hooksMap[evName] = filtered
	}
	root["hooks"] = hooksMap
	return writeJSONObject(cfgPath, root)
}

func removeVintaHookFromConfig(agentID, cfgPath string) error {
	root, err := readJSONObjectOrEmpty(cfgPath)
	if err != nil {
		return err
	}
	if agentID == "antigravity" {
		delete(root, "vinta-tracker")
		return writeJSONObject(cfgPath, root)
	}
	hooksMap, _ := root["hooks"].(map[string]any)
	if hooksMap == nil {
		return nil
	}
	for evName, rawList := range hooksMap {
		items, ok := rawList.([]any)
		if !ok {
			continue
		}
		kept := make([]any, 0, len(items))
		for _, item := range items {
			if !isVintaHookEntry(item) {
				kept = append(kept, item)
			}
		}
		if len(kept) == 0 {
			delete(hooksMap, evName)
		} else {
			hooksMap[evName] = kept
		}
	}
	if len(hooksMap) == 0 {
		delete(root, "hooks")
	} else {
		root["hooks"] = hooksMap
	}
	return writeJSONObject(cfgPath, root)
}

// GetAIAgentIntegrations returns detection and connection status for supported AI coding agents.
func (a *App) GetAIAgentIntegrations() []AIAgentIntegrationInfo {
	home := getAgentHomeDir()
	specs := getAIAgentSpecs()
	res := make([]AIAgentIntegrationInfo, 0, len(specs))
	for _, sp := range specs {
		dir := sp.detectDir(home)
		cfg := sp.configPath(home)
		_, dirErr := os.Stat(dir)
		res = append(res, AIAgentIntegrationInfo{
			ID:         sp.id,
			Name:       sp.name,
			ConfigPath: cfg,
			Detected:   dirErr == nil,
			Connected:  isAgentConfigConnected(sp.id, cfg),
		})
	}
	return res
}

// ConnectAIAgentHook safely merges Vinta's local hook into the specified agent's config file.
func (a *App) ConnectAIAgentHook(agentID string) ([]AIAgentIntegrationInfo, error) {
	snap := a.GetAIAgentHooks()
	endpoint := snap.Endpoint
	if endpoint == "" {
		endpoint = "http://127.0.0.1:47621/hook"
	}
	home := getAgentHomeDir()
	for _, sp := range getAIAgentSpecs() {
		if sp.id == agentID {
			if err := mergeVintaHookIntoConfig(sp.id, sp.configPath(home), endpoint); err != nil {
				return a.GetAIAgentIntegrations(), err
			}
			return a.GetAIAgentIntegrations(), nil
		}
	}
	return a.GetAIAgentIntegrations(), fmt.Errorf("unknown agent %q", agentID)
}

// DisconnectAIAgentHook removes only Vinta's hook entries from the specified agent's config file.
func (a *App) DisconnectAIAgentHook(agentID string) ([]AIAgentIntegrationInfo, error) {
	home := getAgentHomeDir()
	for _, sp := range getAIAgentSpecs() {
		if sp.id == agentID {
			if err := removeVintaHookFromConfig(sp.id, sp.configPath(home)); err != nil {
				return a.GetAIAgentIntegrations(), err
			}
			return a.GetAIAgentIntegrations(), nil
		}
	}
	return a.GetAIAgentIntegrations(), fmt.Errorf("unknown agent %q", agentID)
}
