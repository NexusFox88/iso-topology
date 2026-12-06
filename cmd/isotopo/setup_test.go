package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAgentRegistrationPreservesExecutableArgument(t *testing.T) {
	// Spaces must remain one argv item; no shell interpolation or PATH dependency.
	server := filepath.Join(t.TempDir(), "directory with spaces", "isotopo-mcp")
	for _, tc := range []struct {
		client, command string
		args            []string
	}{
		{"claude-code", "claude", []string{"mcp", "add", "--scope", "user", "isotopo", "--", server}},
		{"codex", "codex", []string{"mcp", "add", "isotopo", "--", server}},
		{"gemini", "gemini", []string{"mcp", "add", "--scope", "user", "isotopo", server}},
		{"opencode", "opencode", []string{"mcp", "add", "isotopo", "--global", "--", server}},
		{"antigravity", "agy", []string{"mcp", "add", "isotopo", server}},
	} {
		command, args, err := agentRegistration(tc.client, server)
		if err != nil || command != tc.command || !reflect.DeepEqual(args, tc.args) {
			t.Fatalf("%s: %q %q %v", tc.client, command, args, err)
		}
	}
	if _, _, err := agentRegistration("unknown", server); err == nil {
		t.Fatal("unknown client accepted")
	}
}

func TestSetupMergePreservesConfigurationAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	original := []byte("{\n  \"large\": 9007199254740993, \"mcpServers\": {\"existing\": {\"command\": \"other\", \"env\": {\"TOKEN\": \"preserve\"}}}\n}\n")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	config, _ := setupConfig("cursor", filepath.Join(t.TempDir(), "path with spaces", "isotopo-mcp"))
	result, err := mergeSetupConfig(path, config)
	if err != nil {
		t.Fatal(err)
	}
	backup := strings.TrimPrefix(result, "backup: ")
	saved, _ := os.ReadFile(backup)
	if !bytes.Equal(saved, original) {
		t.Fatal("backup changed the original bytes")
	}
	data, _ := os.ReadFile(path)
	if !bytes.Contains(data, []byte("9007199254740993")) || !bytes.Contains(data, []byte("preserve")) {
		t.Fatalf("unrelated fields lost: %s", data)
	}
	again, err := mergeSetupConfig(path, config)
	if err != nil || again != "already configured" {
		t.Fatalf("repeat: %q %v", again, err)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(after, data) {
		t.Fatal("repeat changed config")
	}
	different, _ := setupConfig("cursor", "/different/server")
	if _, err := mergeSetupConfig(path, different); err == nil {
		t.Fatal("replaced existing server")
	}
	after, _ = os.ReadFile(path)
	if !bytes.Equal(after, data) {
		t.Fatal("conflict changed config")
	}
}

func TestSetupRefusesAmbiguousConfiguration(t *testing.T) {
	for _, content := range []string{"// keep my comment\n{}", "null", "[]", `{"mcpServers":null}`, `{"mcpServers":[]}`, `{"mcpServers":{"isotopo":{"command":"existing"}}}`} {
		path := filepath.Join(t.TempDir(), "mcp.json")
		_ = os.WriteFile(path, []byte(content), 0600)
		config, _ := setupConfig("cursor", "/server")
		if _, err := mergeSetupConfig(path, config); err == nil {
			t.Fatalf("accepted %s", content)
		}
		after, _ := os.ReadFile(path)
		if string(after) != content {
			t.Fatalf("changed %s", content)
		}
	}
}

func TestSetupClientFormatsAndPaths(t *testing.T) {
	for _, client := range []string{"claude-code", "gemini", "cursor", "kiro", "copilot", "vscode", "claude-desktop", "roo", "cline", "windsurf", "antigravity", "generic"} {
		data, err := setupConfig(client, `C:\Program Files\isotopo-mcp.exe`)
		if err != nil {
			t.Fatal(err)
		}
		var config map[string]map[string]struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal(data, &config); err != nil || config["mcpServers"]["isotopo"].Command != `C:\Program Files\isotopo-mcp.exe` {
			t.Fatalf("%s: %s %v", client, data, err)
		}
	}
	home := t.TempDir()
	if got := setupConfigPath("copilot", home, "", "linux", "/custom-copilot"); got != filepath.Join("/custom-copilot", "mcp-config.json") {
		t.Fatal(got)
	}
	if got := setupConfigPath("claude-desktop", home, "/config", "darwin", ""); got != filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json") {
		t.Fatal(got)
	}
	if got := setupConfigPath("roo", home, "", "linux", ""); got != filepath.Join(".roo", "mcp.json") {
		t.Fatal(got)
	}
	data, err := setupConfig("opencode", "/server")
	if err != nil || !bytes.Contains(data, []byte(`"servers"`)) || !bytes.Contains(data, []byte(`"local"`)) {
		t.Fatalf("OpenCode v2: %s %v", data, err)
	}
}
