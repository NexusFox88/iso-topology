package provider_test

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/render"
)

const manifest = `namespace: orbit
version: "1"
source: test
license: test
portable: true
services:
  - {id: relay, name: Relay, category: networking, aliases: [中继], icon: logo.svg}
`
const image = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="11" fill="#104077"/></svg>`

func setup(t *testing.T) string {
	t.Helper()
	t.Setenv("ISOTOPO_PACKS", t.TempDir())
	dir := t.TempDir()
	for file, data := range map[string]string{"manifest.yaml": manifest, "logo.svg": image} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
func TestServicePackOffline(t *testing.T) {
	dir := setup(t)
	if _, err := provider.Install(dir); err != nil {
		t.Fatal(err)
	}
	result, err := provider.Search(provider.Query{Query: "中继"}, true)
	if err != nil || result.Total != 1 {
		t.Fatal(result, err)
	}
	src := []byte(`# preserve
nodes:
  scene:
    shape: composite
    parts:
      - {id: one, shape: rectangle, icon: 'cloud://orbit@1/relay'}
      - {id: two, shape: rectangle, offset: {wx: 270}, icon: 'cloud://orbit@1/relay'}
`)
	var out [][]byte
	for _, prefix := range []string{"", "canvas: {iconMode: face}\n", "canvas:\n  padding: 18\n"} {
		data, err := editing.PortableServiceSource("yaml", append([]byte(prefix), src...))
		if err != nil || !bytes.Contains(data, src) || bytes.Count(data, []byte("data:image")) != 1 {
			t.Fatalf("%s %v", data, err)
		}
		out = append(out, data)
	}
	t.Setenv("ISOTOPO_PACKS", t.TempDir())
	if _, err := input.ParseYAML(src); err == nil {
		t.Error("missing pack accepted")
	}
	for _, data := range out {
		doc, e := input.ParseYAML(data)
		if e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(render.RenderScene(doc).SVG, result.Matches[0].Icon) {
			t.Fatal("asset missing in fresh environment")
		}
	}
}
func TestServicePackRejectsUnsafe(t *testing.T) {
	dir := setup(t)
	for _, bad := range []string{`<script/>`, `<style>.a{fill:url(https://example.com);}</style>`, `<linearGradient href="file:a"/>`, `<rect style="isolation: isolate;fill:url(file:a)"/>`, `<image href="https://example.org/a"/>`, `<path onload="alert(1)"/>`, `<rect fill="url(file:a)"/>`, `<foreignObject/>`} {
		if err := os.WriteFile(filepath.Join(dir, "logo.svg"), []byte("<svg>"+bad+"</svg>"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := provider.Install(dir); err == nil {
			t.Error(bad)
		}
	}
	for _, name := range []string{"../outside", "ok"} {
		full := filepath.Join(dir, "pack.zip")
		f, err := os.Create(full)
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		for file, data := range map[string]string{"manifest.yaml": manifest, "logo.svg": image, name: "extra"} {
			w, e := z.Create(file)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.Write([]byte(data)); e != nil {
				t.Fatal(e)
			}
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		f.Close()
		if _, e := provider.Install(full); (e == nil) != (name == "ok") {
			t.Fatalf("%s: %v", name, e)
		}
	}
}

func TestCloudPackAuditAndUpgrade(t *testing.T) {
	dir := setup(t)
	a, err := provider.Install(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.png"), []byte("oops"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "v2.zip")
	report, err := provider.IndexFiles(dir, path, provider.Pack{Namespace: "orbit", Version: "2", Source: "test", License: "test", Portable: true})
	if err != nil || report.Skipped["bad.png"] == "" {
		t.Fatal(report, err)
	}
	b, err := provider.Install(path)
	if err != nil {
		t.Fatal(err)
	}
	diff, err := provider.Compare(a, b)
	if err != nil || strings.Join(diff.Added, ",") != "logo" || strings.Join(diff.Removed, ",") != "relay" {
		t.Fatal(diff, err)
	}
	src := []byte(`nodes:
  scene:
    shape: composite
    parts:
      - {id: left, shape: rectangle, icon: 'cloud://orbit@1/relay'}
      - {id: right, shape: rectangle, icon: 'cloud://orbit@2/logo'}
      - {id: unknown, shape: rectangle, icon: 'cloud://orbit@3/logo'}
      - {id: unknown2, shape: rectangle, icon: 'cloud://orbit@4/logo'}
`)
	refs, err := editing.AuditServices(src)
	if err != nil || len(refs) != 4 || refs[0].Problem != "" || refs[1].Problem != "" || refs[2].Problem == "" || refs[3].Problem == "" {
		t.Fatal(refs, err)
	}
	if refs[2].Pack != "orbit@3" || refs[2].Problem != "pack not installed" || !strings.Contains(refs[2].Recovery, "orbit@3") || refs[3].Pack != "orbit@4" || !strings.Contains(refs[0].Recovery, "project.isotopo.json") {
		t.Fatal(refs)
	}

}

func TestCloudCatalogEnglishDefaults(t *testing.T) {
	t.Setenv("ISOTOPO_PACKS", t.TempDir())
	for alias, ref := range map[string]string{"应用型负载均衡": "alb", "云服务器": "ecs", "云数据库": "rds", "对象存储": "oss"} {
		r, err := provider.Search(provider.Query{Provider: "alibaba@1", Query: alias}, false)
		if err != nil || len(r.Matches) != 1 || r.Matches[0].Ref != "cloud://alibaba@1/"+ref {
			t.Fatalf("%s: %+v %v", alias, r, err)
		}
		if strings.Contains(r.Matches[0].Name, alias) {
			t.Errorf("localized default label for %s", ref)
		}
	}
}
