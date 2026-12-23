package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Set by the release build; source builds retain their module revision.
var buildVersion = "dev"

func versionString() string {
	if buildVersion != "dev" {
		return buildVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return buildVersion
}

const starterSource = `nodes:
  scene:
    shape: composite
    layout: {mode: auto, gap: 2.5}
    parts:
      - {id: client, shape: rectangle, label: Client, geom: {w: 120, d: 90, h: 28}}
      - {id: api, shape: rectangle, label: API, geom: {w: 120, d: 90, h: 28}}
      - {id: db, shape: cylinder, label: Database, geom: {w: 90, d: 90, h: 50}}
    connectors:
      - {from: client, to: api, label: HTTPS, routing: orthogonal, arrow: triangle}
      - {from: api, to: db, label: query, routing: orthogonal, arrow: triangle}
`

func prepareStudio(args []string) (string, error) {
	if len(args) > 1 {
		return "", fmt.Errorf("usage: isotopo studio [file.yaml|file.d2|project.isotopo.json]")
	}
	if len(args) == 1 {
		return args[0], nil
	}
	return createStudioSource("architecture.yaml", starterSource, true)
}

// Flat side faces let the clearance check measure the visible stroke
// between adjacent service tiles, including under their front edges.
const blankSource = `canvas:
  iconMode: face
  background: "#FFFFFF"
  padding: 36
theme:
  shapes:
    rectangle: {effects: {cornerRadius: 0, faceSplit: false}}
  palette: {top: "#FFFFFF", left: "#C4D2DE", right: "#E4ECF2"}
  stroke: {color: "#61778B", width: 1.2}
  text: {family: Source Sans Pro, size: 18, color: "#162F42"}
nodes:
  scene:
    shape: composite
    parts: []
`

func prepareBlankStudio(files []string) (string, error) {
	name := "cloud.yaml"
	if len(files) > 1 {
		return "", fmt.Errorf("usage: isotopo studio --blank [new.yaml]")
	}
	if len(files) == 1 {
		name = files[0]
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".yaml", ".yml":
		return createStudioSource(name, blankSource, false)
	default:
		return "", fmt.Errorf("--blank requires a new .yaml or .yml file")
	}
}

func createStudioSource(name, source string, reuse bool) (string, error) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if reuse && os.IsExist(err) {
		return name, nil
	}
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(source)
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	fmt.Fprintf(os.Stderr, "Created %s. Studio edits auto-save to this file.\n", name)
	return name, nil
}

func doctor(out io.Writer) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "iso-topology %s · %s/%s\n", versionString(), runtime.GOOS, runtime.GOARCH)
	server, err := mcpExecutable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, server)
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		input.Close()
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	enc, dec := json.NewEncoder(input), json.NewDecoder(output)
	request := func(id int, method string, params any) (json.RawMessage, error) {
		if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
			return nil, err
		}
		var response struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := dec.Decode(&response); err != nil {
			return nil, err
		}
		if response.ID != id || len(response.Error) > 0 {
			return nil, fmt.Errorf("unexpected MCP response: %+v", response)
		}
		return response.Result, nil
	}
	if _, err := request(1, "initialize", map[string]any{"protocolVersion": "2024-11-05", "capabilities": map[string]any{}, "clientInfo": map[string]string{"name": "isotopo-doctor", "version": versionString()}}); err != nil {
		return fmt.Errorf("MCP initialization: %w", err)
	}
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); err != nil {
		return err
	}
	result, err := request(2, "tools/list", map[string]any{})
	if err != nil {
		return err
	}
	var listing struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(result, &listing); err != nil {
		return err
	}
	found := map[string]bool{}
	for _, t := range listing.Tools {
		found[t.Name] = true
	}
	for _, name := range []string{"iso_capabilities", "iso_design", "iso_validate", "iso_render"} {
		if !found[name] {
			return fmt.Errorf("MCP missing %s: reinstall a matching release", name)
		}
	}
	_ = input.Close()
	if err := cmd.Wait(); err != nil {
		return err
	}
	fmt.Fprintf(out, "CLI: %s\nMCP: %s\nMCP handshake and %d tools: OK\nStudio: run isotopo studio (open the printed local URL)\nSVG rendering needs no model API key. PNG export needs an optional rasterizer.\n", self, server, len(listing.Tools))
	return nil
}
