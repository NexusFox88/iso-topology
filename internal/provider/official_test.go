package provider

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/brand"
)

func TestOfficialPackIdentity(t *testing.T) {
	t.Setenv("ISOTOPO_PACKS", t.TempDir())
	hits, err := Search(Query{Official: true}, true)
	if err != nil || hits.Total != 0 || len(hits.Providers) != 0 {
		t.Fatalf("unexpected fallback: %v %v", hits, err)
	}
	for _, a := range OfficialReleases() {
		if a.Installed || len(a.Modes) < 2 || a.Modes[0] != "face" || len(a.SHA256) != 64 || len(a.Services) == 0 {
			t.Fatal(a)
		}
		ref := "cloud://" + a.Key + "/" + a.Services[0]
		icon := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg><path d="M0 0"/></svg>`))
		if e := CheckArtwork(ref, icon); e == nil || !strings.Contains(e.Error(), "does not match") {
			t.Fatalf("accepted replacement for %s: %v", ref, e)
		}
		if _, e := Lookup(ref); e == nil {
			t.Fatalf("generic fallback for %s", ref)
		}
		ns, v, _ := strings.Cut(a.Key, "@")
		dir := t.TempDir()
		spec := "namespace: " + ns + "\nversion: " + v + "\nsource: spoof\nlicense: free\nservices: [{id: app, name: App, category: app}]\n"
		if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(spec), 0600); err != nil {
			t.Fatal(err)
		}
		if _, e := Install(dir); e == nil || !strings.Contains(e.Error(), "reserved") {
			t.Fatal(e)
		}
	}
}

func TestVendorReaderVerifiesSelectedBytes(t *testing.T) {
	// Use synthetic geometry, never copy downloadable artwork into test fixtures.
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect width="4" height="4"/></svg>`)
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, e := w.Create("images/x.svg")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(data); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if e != nil {
		t.Fatal(e)
	}
	spec := brand.Archive{Namespace: "azure", Version: "test", Icons: []brand.Icon{{ID: "sql", File: "images/x.svg", SHA256: digest(data)}}}
	p, e := readOfficial(spec, z)
	if e != nil || len(p.Services) != 1 || p.Services[0].Name != "Azure SQL Database" || p.Services[0].Icon != "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString(data) {
		t.Fatal(p, e)
	}
	spec.Icons[0].SHA256 = digest([]byte("other"))
	if _, e = readOfficial(spec, z); e == nil {
		t.Fatal("changed icon accepted")
	}
}
