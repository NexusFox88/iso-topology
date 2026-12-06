package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const setupHelp = `Usage: isotopo setup <client> [--print] [--config PATH]

Register through the installed client:
  codex, claude-code, gemini, opencode (v2), antigravity (agy)
Merge the isotopo entry into the client's configuration:
  cursor, copilot, vscode (Copilot), kiro, claude-desktop, roo (current project)
Print configuration and the client's import steps:
  cline, windsurf
Without choosing a client:
  isotopo setup generic        print portable local MCP configuration
  isotopo setup --print        same as generic
  isotopo setup --list         show these options

--print never changes client configuration. --config selects an explicit JSON
file for configuration-file clients. Existing different isotopo entries and
JSON with comments are left untouched; use --print to merge them in the client.
Use the existing agent account and its normal tool approvals. No isotopo API key.
`

// Let native client commands own configuration merging where available.
func agentRegistration(client, server string) (string, []string, error) {
	switch client {
	case "claude", "claude-code":
		return "claude", []string{"mcp", "add", "--scope", "user", "isotopo", "--", server}, nil
	case "codex":
		return "codex", []string{"mcp", "add", "isotopo", "--", server}, nil
	case "gemini", "gemini-cli":
		return "gemini", []string{"mcp", "add", "--scope", "user", "isotopo", server}, nil
	case "opencode":
		return "opencode", []string{"mcp", "add", "isotopo", "--global", "--", server}, nil
	case "antigravity":
		return "agy", []string{"mcp", "add", "isotopo", server}, nil
	default:
		return "", nil, fmt.Errorf("no native registration command for %q", client)
	}
}

func mcpExecutable() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return "", err
	}
	name := "isotopo-mcp"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	server := filepath.Join(filepath.Dir(self), name)
	if info, err := os.Stat(server); err == nil && !info.IsDir() {
		return server, nil
	}
	server, err = exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("MCP server missing: install both isotopo and isotopo-mcp from the same release")
	}
	return filepath.Abs(server)
}

func setupConfig(client, server string) ([]byte, error) {
	entry := map[string]any{"command": server, "args": []string{}}
	switch client {
	case "codex":
		// JSON string escaping is also valid for this TOML basic string.
		path, _ := json.Marshal(server)
		return []byte("[mcp_servers.isotopo]\ncommand = " + string(path) + "\nargs = []\n"), nil
	case "opencode":
		return json.MarshalIndent(map[string]any{"mcp": map[string]any{"servers": map[string]any{"isotopo": map[string]any{"type": "local", "command": []string{server}}}}}, "", "  ")
	case "copilot", "copilot-cli", "vscode", "vs-code":
		entry["type"] = "stdio"
		entry["tools"] = []string{"*"}
	case "generic", "claude", "claude-code", "claude-desktop", "gemini", "gemini-cli", "cursor", "kiro", "roo", "roo-code", "cline", "windsurf", "antigravity":
	default:
		return nil, fmt.Errorf("unknown client %q; run isotopo setup --list, or isotopo setup generic", client)
	}
	return json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"isotopo": entry}}, "", "  ")
}

func setupConfigPath(client, home, configDir, platform, copilotHome string) string {
	switch client {
	case "cursor":
		return filepath.Join(home, ".cursor", "mcp.json")
	case "kiro":
		return filepath.Join(home, ".kiro", "settings", "mcp.json")
	case "copilot", "copilot-cli", "vscode", "vs-code":
		if copilotHome == "" {
			copilotHome = filepath.Join(home, ".copilot")
		}
		return filepath.Join(copilotHome, "mcp-config.json")
	case "roo", "roo-code":
		return filepath.Join(".roo", "mcp.json")
	case "claude-desktop":
		if platform == "darwin" {
			return filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json")
		}
		return filepath.Join(configDir, "Claude", "claude_desktop_config.json")
	}
	return ""
}

// Preserve unrelated fields (including large JSON numbers), back up exact bytes,
// and never replace an existing server definition or a file we cannot parse.
func mergeSetupConfig(path string, fragment []byte) (string, error) {
	var patch map[string]map[string]json.RawMessage
	if err := json.Unmarshal(fragment, &patch); err != nil {
		return "", err
	}
	info, statErr := os.Lstat(path)
	if statErr != nil && !os.IsNotExist(statErr) {
		return "", statErr
	}
	if info != nil && !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file; use --print and the client's configuration editor", path)
	}
	original, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	root := map[string]json.RawMessage{}
	if len(original) > 0 {
		if err := json.Unmarshal(original, &root); err != nil || root == nil {
			return "", fmt.Errorf("%s is not a JSON object (comments/JSONC are not rewritten); use --print and merge in your client", path)
		}
	}
	servers := map[string]json.RawMessage{}
	if value, ok := root["mcpServers"]; ok {
		if err := json.Unmarshal(value, &servers); err != nil || servers == nil {
			return "", fmt.Errorf("%s: mcpServers is not an object; file unchanged", path)
		}
	}
	next := patch["mcpServers"]["isotopo"]
	if old, exists := servers["isotopo"]; exists {
		// Compare semantic values without float conversion.
		var oldEntry, newEntry map[string]json.RawMessage
		_ = json.Unmarshal(old, &oldEntry)
		_ = json.Unmarshal(next, &newEntry)
		oldJSON, _ := json.Marshal(oldEntry)
		newJSON, _ := json.Marshal(newEntry)
		if bytes.Equal(oldJSON, newJSON) {
			return "already configured", nil
		}
		return "", fmt.Errorf("%s already contains a different isotopo entry; file unchanged. Use --print to review and update it in your client", path)
	}
	servers["isotopo"] = next
	root["mcpServers"], _ = json.Marshal(servers)
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".isotopo-mcp-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	mode := os.FileMode(0600)
	if info != nil {
		mode = info.Mode().Perm()
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return "", err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	current, readErr := os.ReadFile(path)
	if (readErr != nil && !os.IsNotExist(readErr)) || !bytes.Equal(current, original) || (info == nil && readErr == nil) {
		return "", fmt.Errorf("%s changed during setup; file unchanged, retry setup", path)
	}
	backup := ""
	if info != nil {
		backup = path + ".isotopo-" + time.Now().UTC().Format("20060102T150405.000000000") + ".bak"
		f, err := os.OpenFile(backup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return "", err
		}
		_, writeErr := f.Write(original)
		closeErr := f.Close()
		if writeErr != nil {
			return "", writeErr
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	if backup != "" {
		return "backup: " + backup, nil
	}
	return "created", nil
}

func setupAgent(args []string, out, errOut io.Writer) error {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--list" || args[0] == "--help" || args[0] == "-h")) {
		_, err := io.WriteString(out, setupHelp)
		return err
	}
	client, configPath, printOnly := "", "", false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--print":
			printOnly = true
		case "--config":
			i++
			if i == len(args) {
				return fmt.Errorf("--config needs a path")
			}
			configPath = args[i]
		default:
			if strings.HasPrefix(args[i], "-") || client != "" {
				return fmt.Errorf("invalid setup argument %q; run isotopo setup --help", args[i])
			}
			client = args[i]
		}
	}
	if client == "" {
		client = "generic"
	}
	if _, err := setupConfig(client, ""); err != nil {
		return err
	}
	server, err := mcpExecutable()
	if err != nil {
		return err
	}
	fragment, err := setupConfig(client, server)
	if err != nil {
		return err
	}
	command, params, registrationErr := agentRegistration(client, server)
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	defaultPath := setupConfigPath(client, home, configDir, runtime.GOOS, os.Getenv("COPILOT_HOME"))
	if configPath != "" && (printOnly || defaultPath == "") {
		return fmt.Errorf("--config is for configuration-file clients, without --print; run isotopo setup --list")
	}
	if printOnly || (registrationErr != nil && defaultPath == "") {
		fmt.Fprintln(out, string(fragment))
		switch client {
		case "cline":
			fmt.Fprintln(errOut, "Cline: MCP Servers > Configure > Configure MCP Servers. Merge this entry under mcpServers, then reload the server.")
		case "windsurf":
			fmt.Fprintln(errOut, "Windsurf / Devin Local: open MCPs > the MCP configuration file (or View raw config). Merge this mcpServers entry and refresh. Config locations vary by version.")
		default:
			fmt.Fprintln(errOut, "Configuration only; no client settings changed. Import into your local stdio MCP client. Command is an absolute executable path; no arguments or environment variables are required. This is not an HTTP endpoint.")
		}
		return nil
	}
	if registrationErr == nil {
		cli, err := exec.LookPath(command)
		if err != nil {
			return fmt.Errorf("%s is not installed or not on PATH; use isotopo setup %s --print to import configuration manually", command, client)
		}
		if err := doctor(out); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, cli, params...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, errOut
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s registration failed: %w; use isotopo setup %s --print or inspect the client message above", command, err, client)
		}
	} else {
		if err := doctor(out); err != nil {
			return err
		}
		if configPath == "" {
			configPath = defaultPath
		}
		path, err := filepath.Abs(configPath)
		if err != nil {
			return err
		}
		result, err := mergeSetupConfig(path, fragment)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Configured %s (%s).\n", path, result)
	}
	fmt.Fprintf(out, "\nisotopo registered for %s using %s.\nOpen a new agent session in your project; check its MCP status and approve tools when prompted.\nAsk: Use isotopo to draw a document Q&A system: import documents, index them, retrieve relevant content, and return an answer with citations. Show me the diagram and keep an editable project.\nContinue: Add a cache and keep the rest of the diagram.\nFor manual refinement, ask your agent to open the saved project in local Studio.\nUses your existing agent account; no separate isotopo API key. Registration does not test model access.\n", client, server)
	return nil
}
