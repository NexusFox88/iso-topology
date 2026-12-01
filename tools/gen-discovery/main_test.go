package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoveryCoverageAndVisibility(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"docs.json":   `{"name":"Example","description":"Test docs","seo":{"indexing":"navigable","metatags":{"canonical":"https://docs.example.com"}},"navigation":{"tabs":[{"groups":[{"pages":["index","guide","zh/index","excluded","https://external.example.com"]},{"hidden":true,"pages":["secret"]}]}]}}`,
		"index.mdx":   "---\ntitle: Home\ndescription: Start here\n---\nWelcome!\n",
		"zh/index.md": "---\ntitle: 中文首页\ndescription: 入门\n---\n欢迎\n",
		"guide.md":    "---\ntitle: Guide\ndescription: Build a diagram\n---\nRun the CLI.\n",
		"excluded.md": "---\ntitle: Hidden\ndescription: Hidden\nnoindex: true\n---\nExcluded content\n",
	}
	for name, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := generate(root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sitemap.xml", "llms.txt", "llms-full.txt"} {
		body, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), "https://docs.example.com/guide") {
			t.Fatalf("%s lacks guide", name)
		}
		for _, excluded := range []string{"secret", "excluded", "external.example.com", "mintlify.app"} {
			if strings.Contains(string(body), excluded) {
				t.Fatalf("%s includes %s", name, excluded)
			}
		}
		if name != "llms.txt" && (strings.Contains(string(body), "https://docs.example.com/zh/index") || !strings.Contains(string(body), "https://docs.example.com/zh")) {
			t.Fatalf("%s has incorrect localized home route", name)
		}
		before := string(body)
		if err := generate(root); err != nil {
			t.Fatal(err)
		}
		after, _ := os.ReadFile(filepath.Join(root, name))
		if before != string(after) {
			t.Fatalf("%s is nondeterministic", name)
		}
	}
	robots, _ := os.ReadFile(filepath.Join(root, "robots.txt"))
	if !strings.Contains(string(robots), "Sitemap: https://docs.example.com/sitemap.xml") {
		t.Fatal("robots sitemap differs")
	}
	if err := os.Remove(filepath.Join(root, "guide.md")); err != nil {
		t.Fatal(err)
	}
	if generate(root) == nil {
		t.Fatal("missing navigation source silently skipped")
	}
}

func TestRestrictedSourceFailsClosed(t *testing.T) {
	for _, marker := range []string{"groups: [staff]\n", "public: false\n", "auth: true\n"} {
		t.Run(marker, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(filepath.Join(root, "private.md"), []byte("---\ntitle: Private\ndescription: Private\n"+marker+"---\nDo not export"), 0644)
			if _, err := readPage(root, "private"); err == nil {
				t.Fatal("restricted source exported")
			}
		})
	}
}
