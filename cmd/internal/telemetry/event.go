package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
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

// One random UUID per event, never derived from a project or installation.
func eventUUID() string {
	var u [16]byte
	rand.Read(u[:])
	u[6] = (u[6] & 0x0f) | 0x40
	u[8] = (u[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[:4], u[4:6], u[6:8], u[8:10], u[10:])
}

const deliveryBudget = 12 * time.Second

var client = &http.Client{
	Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment, DisableCompression: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func send(id string, b []byte, budget time.Duration) {
	if len(b) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	uuid := eventUUID()
	for attempt := 0; attempt < 2; attempt++ {
		if attempt != 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(250 * time.Millisecond):
			}
		}
		if ctx.Err() != nil || id != consent() {
			return
		}
		try, stop := context.WithTimeout(ctx, 5500*time.Millisecond)
		req, err := http.NewRequestWithContext(try, http.MethodPost, endpoint, bytes.NewReader(b))
		if err != nil {
			stop()
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "isotopo")
		req.Header.Set("X-Isotopo-Event", uuid)
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			stop()
			// Never retry a policy rejection or a rate limit.
			if resp.StatusCode < 500 {
				return
			}
		} else {
			stop()
		}
	}
}

func CLI(op, version string, code int, failed bool) {
	if !firstUse("cli", op) {
		submit(op, version, code, failed, launch)
	}
}

func submit(op, version string, code int, failed bool, dispatch func([]byte)) {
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
	if b := payload(id, "cli", op, result, version); len(b) > 0 {
		dispatch(b)
	}
}

// Bound background work in long-running servers. No project data is kept.
var slots = make(chan struct{}, 4)

func Record(surface, operation, result, version string) {
	if surface == "mcp" && firstUse(surface, operation) {
		return
	}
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
		go func() { defer func() { <-slots }(); send(id, b, deliveryBudget) }()
	default:
	}
}
