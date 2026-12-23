package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioOfficialFilter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ISOTOPO_PACKS", dir)
	path := filepath.Join(dir, "studio.yaml")
	if err := os.WriteFile(path, []byte("nodes: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	h, e := studioHandler(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []struct{ suffix, expect string }{{"&official=1", `"total":0`}, {"", "cloud://aws@1/ec2"}} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/services?provider=aws&q=ec2"+s.suffix, nil))
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), s.expect) {
			t.Fatal(rr.Code, rr.Body.String())
		}
	}
}
