package telemetry

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

const endpoint = "https://iso-topology-telemetry.gobare-website.workers.dev/v1"

//go:embed events.json
var schema []byte

var operations = func() map[string][]string {
	var v map[string][]string
	if err := json.Unmarshal(schema, &v); err != nil {
		panic(err)
	}
	return v
}()

var release = regexp.MustCompile(`^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$`)

func payload(id, surface, operation, result, version string) []byte {
	if !installID.MatchString(id) || !slices.Contains(operations[surface], operation) || !slices.Contains([]string{"ok", "findings", "error"}, result) {
		return nil
	}
	version = strings.TrimPrefix(version, "v")
	if !release.MatchString(version) {
		version = "dev"
	}
	platform, arch := runtime.GOOS, runtime.GOARCH
	if platform != "darwin" && platform != "linux" && platform != "windows" {
		platform = "other"
	}
	if arch != "arm64" && arch != "amd64" {
		arch = "other"
	}
	b, _ := json.Marshal(map[string]string{
		"id": id, "surface": surface, "operation": operation, "result": result,
		"version": version, "os": platform, "arch": arch,
	})
	return b
}

// No retries, persistent queue, redirects or default HTTP client hooks.
var client = &http.Client{
	Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment, DisableCompression: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func send(id string, b []byte, budget time.Duration) {
	if len(b) == 0 || id != consent() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "isotopo")
	if resp, err := client.Do(req); err == nil {
		resp.Body.Close()
	}
}

// CLI waits only for a short delivery attempt. Commands never depend on it.
func CLI(op, version string, code int, failed bool) {
	id := consent()
	if id == "" {
		return
	}
	result := "ok"
	if failed {
		result = "error"
	} else if code != 0 {
		result = "findings"
	}
	send(id, payload(id, "cli", op, result, version), 900*time.Millisecond)
}

// Bound background work in long-running servers. No project data is kept.
var slots = make(chan struct{}, 4)

func Record(surface, operation, result, version string) {
	id := consent()
	if id == "" {
		return
	}
	b := payload(id, surface, operation, result, version)
	if len(b) == 0 {
		return
	}
	select {
	case slots <- struct{}{}:
		go func() { defer func() { <-slots }(); send(id, b, 3*time.Second) }()
	default:
	}
}
