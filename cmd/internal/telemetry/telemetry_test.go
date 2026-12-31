package telemetry

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func isolate(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, key := range []string{"APPDATA", "HOME", "XDG_CONFIG_HOME"} {
		t.Setenv(key, dir)
	}
	for _, key := range []string{"CI", "GITHUB_ACTIONS", "GITLAB_CI", "BUILDKITE", "TF_BUILD", "JENKINS_URL", "DNT", "DO_NOT_TRACK"} {
		t.Setenv(key, "")
	}
	t.Setenv("ISOTOPO_TELEMETRY", "1")
}

func TestConsentLifecycle(t *testing.T) {
	isolate(t)
	path, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	run := func(action string) string {
		t.Helper()
		var out bytes.Buffer
		if err := Command([]string{action}, "v1.0.0", &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if !strings.Contains(run("status"), "on by default") || !strings.Contains(run("preview"), "00000000000000000000000000000000") {
		t.Fatal("default")
	}
	run("reset")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("dry commands wrote consent")
	}
	run("enable")
	id := consent()
	run("enable")
	if !installID.MatchString(id) || consent() != id || strings.Contains(run("preview"), id) {
		t.Fatal("unexpected id or leaked preview")
	}
	for _, key := range []string{"DO_NOT_TRACK", "DNT", "CI", "GITHUB_ACTIONS", "ISOTOPO_TELEMETRY"} {
		t.Run(key, func(t *testing.T) {
			value := "1"
			if key == "ISOTOPO_TELEMETRY" {
				value = "0"
			}
			t.Setenv(key, value)
			if consent() != "" || !strings.Contains(run("status"), "blocked") {
				t.Fatal("override ignored")
			}
			if Command([]string{"enable"}, "dev", io.Discard) == nil {
				t.Fatal("enabled under override")
			}
		})
	}
	run("reset")
	if consent() == "" || consent() == id {
		t.Fatal("reset did not rotate")
	}
	run("disable")
	run("disable")
	if consent() != "" {
		t.Fatal("disable failed")
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 32)), 0600); err != nil {
		t.Fatal(err)
	}
	if consent() != "" {
		t.Fatal("malformed config accepted")
	}
}

func TestBoundary(t *testing.T) {
	isolate(t)
	old := client.Transport
	defer func() { client.Transport = old }()
	received := make(chan *http.Request, 5)
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		received <- r
		return &http.Response{StatusCode: 202, Body: http.NoBody}, nil
	})
	CLI("render", "private", 0, false)
	if err := Command([]string{"enable"}, "dev", io.Discard); err != nil {
		t.Fatal(err)
	}
	id := consent()
	var packet []byte
	dispatch := func(b []byte) { packet = b }
	submit("customer-path", "dev", 0, false, dispatch)
	if packet != nil {
		t.Fatal("unknown operation launched helper")
	}
	submit("render", "1.2.3+private", 1, true, dispatch)
	Deliver(bytes.NewReader(append(packet, ' ')), "dev")
	Deliver(bytes.NewReader(packet), "1.2.3+private")
	if len(received) != 1 {
		t.Fatalf("unexpected requests: %d", len(received))
	}
	r := <-received
	if r.URL.String() != endpoint || r.Method != "POST" {
		t.Fatal("unexpected endpoint")
	}
	var fields map[string]string
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 7 || fields["version"] != "dev" || fields["id"] != id || fields["result"] != "error" || fields["surface"] != "cli" || fields["operation"] != "render" || fields["os"] == "" || fields["arch"] == "" {
		t.Fatal("invalid envelope")
	}
	for _, v := range [][]string{{"mcp", "private", "ok"}, {"cli", "render", "secret"}, {"cli", "save", "ok"}, {"bridge", "render", "ok"}} {
		if payload(id, v[0], v[1], v[2], "dev") != nil {
			t.Fatal("unknown field passed")
		}
	}
	b := payload(id, "studio", "save", "ok", "v1.2.3")
	if !bytes.Contains(b, []byte(`"version":"1.2.3"`)) {
		t.Fatal("release")
	}
	if err := Command([]string{"disable"}, "dev", io.Discard); err != nil {
		t.Fatal(err)
	}
	send(id, b, deliveryBudget)
	CLI("validate", "dev", 0, false)
	if len(received) > 0 {
		t.Fatal("sent after opt-out")
	}
}

func TestNoRedirect(t *testing.T) {
	if client.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("redirects can leak event data")
	}
}

func TestServerUsesCurrentConsent(t *testing.T) {
	isolate(t)
	old := client.Transport
	defer func() { client.Transport = old }()
	events := make(chan string, 4)
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		events <- string(body)
		return &http.Response{StatusCode: 202, Body: http.NoBody}, nil
	})
	record := func(surface, operation string) {
		t.Helper()
		Record(surface, operation, "ok", "dev")
		// Drain the bounded slots before checking that a blocked call made no request.
		for i := 0; i < cap(slots); i++ {
			slots <- struct{}{}
		}
		for i := 0; i < cap(slots); i++ {
			<-slots
		}
	}
	record("studio", "open")
	if err := Command([]string{"enable"}, "dev", io.Discard); err != nil {
		t.Fatal(err)
	}
	record("mcp", "unknown_personal_tool")
	record("mcp", "views")
	record("studio", "save")
	if err := Command([]string{"disable"}, "dev", io.Discard); err != nil {
		t.Fatal(err)
	}
	record("mcp", "validate")
	if len(events) != 2 || !strings.Contains(<-events, `"operation":"views"`) || !strings.Contains(<-events, `"operation":"save"`) {
		t.Fatal("long-lived clients must recheck consent and filter tool names")
	}
}

func TestTransientDelivery(t *testing.T) {
	isolate(t)
	old := client.Transport
	defer func() { client.Transport = old }()
	for _, tc := range []struct {
		name     string
		status   int
		attempts int
		disable  bool
	}{
		{"transport", 0, 2, false}, {"retry", 502, 2, false}, {"busy", 429, 1, false}, {"rejected", 400, 1, false}, {"reset", 503, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := Command([]string{"enable"}, "dev", io.Discard); err != nil {
				t.Fatal(err)
			}
			var ids []string
			client.Transport = transport(func(r *http.Request) (*http.Response, error) {
				ids = append(ids, r.Header.Get("X-Isotopo-Event"))
				if tc.disable {
					if err := Command([]string{"reset"}, "dev", io.Discard); err != nil {
						t.Fatal(err)
					}
				}
				if tc.status == 0 {
					return nil, errors.New("offline")
				}
				return &http.Response{StatusCode: tc.status, Body: http.NoBody}, nil
			})
			Deliver(bytes.NewReader(payload(consent(), "cli", "validate", "findings", "dev")), "dev")
			if len(ids) != tc.attempts || ids[0] != ids[len(ids)-1] || !regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$").MatchString(ids[0]) {
				t.Fatal(ids)
			}
		})
	}
}

// Exercise the same pipe and executable boundary without making an external request.
func TestOneShot(t *testing.T) {
	if name := os.Getenv("ISOTOPO_TEST_RECEIPT"); name != "" {
		client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			body, _ := io.ReadAll(r.Body)
			if err := os.WriteFile(name, body, 0600); err != nil {
				t.Fatal(err)
			}
			return &http.Response{StatusCode: 202, Body: http.NoBody}, nil
		})
		Deliver(os.Stdin, "dev")
		return
	}
	isolate(t)
	if err := Command([]string{"enable"}, "dev", io.Discard); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "receipt")
	cmd := exec.Command(os.Args[0], "-test.run=^TestOneShot$")
	cmd.Env = append(os.Environ(), "ISOTOPO_TEST_RECEIPT="+path)
	b := payload(consent(), "cli", "render", "ok", "dev")
	if err := start(cmd, b); err != nil {
		t.Fatal(err)
	}
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); {
		if got, err := os.ReadFile(path); err == nil && bytes.Equal(got, b) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("child did not receive the event")
}
