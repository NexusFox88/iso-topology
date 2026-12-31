package main

import (
	"github.com/NexusFox88/iso-topology/cmd/internal/telemetry"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudioPrivacy(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"HOME", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(k, home)
	}
	for _, k := range []string{"DNT", "CI", "DO_NOT_TRACK", "GITHUB_ACTIONS", "GITLAB_CI", "BUILDKITE", "TF_BUILD", "JENKINS_URL"} {
		t.Setenv(k, "")
	}
	t.Setenv("ISOTOPO_TELEMETRY", "1")
	h := studioPrivacy()
	const local = "http://localhost:8731"
	call := func(host, origin, action, signal string, code int) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, host+"/api/privacy", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Isotopo-Privacy", action)
		if signal != "" {
			r.Header.Set(signal, "1")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		b := w.Body.String()
		if w.Code != code || strings.Contains(b, home) || strings.Contains(b, "\"id\"") {
			t.Fatalf("status %d: %s", w.Code, b)
		}
		return b
	}
	call(local, "", "enable", "", 403)
	call(local, "https://remote.test", "enable", "", 403)
	call("http://remote.test:8731", "http://remote.test:8731", "enable", "", 403)
	call(local, local, "", "", 400)
	for _, signal := range []string{"DNT", "Sec-GPC"} {
		call(local, local, "enable", signal, 403)
		if !strings.Contains(call(local, local, "open", signal, 200), signal) {
			t.Fatal("missing browser override")
		}
	}
	if !telemetry.Status().Pending {
		t.Fatal("untrusted request initialized setting")
	}
	if !strings.Contains(call(local, local, "open", "", 200), `"first":true`) || !strings.Contains(call(local, local, "open", "", 200), `"first":false`) {
		t.Fatal("incorrect first open")
	}
	call(local, local, "disable", "DNT", 200)
	if telemetry.Status().Enabled {
		t.Fatal("could not opt out")
	}
	call(local, local, "enable", "", 200)
	t.Setenv("CI", "1")
	call(local, local, "disable", "", 200)
	call(local, local, "enable", "", 403)
	if telemetry.Status().Enabled {
		t.Fatal("CI overrode opt out")
	}
}
