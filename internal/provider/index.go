package provider

import (
	"archive/zip"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type Index struct {
	Pack    Pack              `json:"pack"`
	Skipped map[string]string `json:"skipped,omitempty"`
}

var separator = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	s = strings.Trim(separator.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 52 {
		s = s[:52]
	}
	return s
}

// IndexFiles creates a reviewable manifest for local artwork without
// unpacking paths from the source archive. Identical base names in different
// categories never replace one another. Output is created exclusively.
func IndexFiles(source, dest string, metadata Pack) (Index, error) {
	result := Index{Pack: metadata, Skipped: map[string]string{}}
	if !key.MatchString(metadata.Namespace) || !key.MatchString(metadata.Version) || metadata.Source == "" || metadata.License == "" {
		return result, fmt.Errorf("provide --provider, --version, --source and --license")
	}
	var files fs.FS
	if strings.HasSuffix(source, ".zip") {
		z, e := zip.OpenReader(source)
		if e != nil {
			return result, e
		}
		defer z.Close()
		if len(z.File) > 16000 {
			return result, fmt.Errorf("archive has too many entries")
		}
		files = z
	} else {
		root, e := os.OpenRoot(source)
		if e != nil {
			return result, e
		}
		defer root.Close()
		files = root.FS()
	}
	entries := map[string][]byte{}
	used := map[string]bool{}
	total, seen := 0, 0
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		seen++
		if seen > 16000 {
			return fmt.Errorf("too many source files")
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(path.Ext(name))
		if ext != ".svg" && ext != ".png" {
			return nil
		}
		if !d.Type().IsRegular() || strings.Contains(name, "__MACOSX/") {
			result.Skipped[name] = "not a regular asset"
			return nil
		}
		b, e := limited(files, name, maxAsset)
		if e != nil {
			result.Skipped[name] = e.Error()
			return nil
		}
		total += len(b)
		if total > 15<<20 {
			return fmt.Errorf("choose a smaller subset of icons")
		}
		if ext == ".svg" {
			e = validateSVG(b)
		} else {
			e = validatePNG(b)
		}
		if e != nil {
			result.Skipped[name] = e.Error()
			return nil
		}
		title := strings.TrimSuffix(path.Base(name), path.Ext(name))
		id := slug(title)
		if id == "" {
			id = "asset-" + digest([]byte(name))[:10]
		}
		if used[id] {
			id += "-" + digest([]byte(name))[:10]
		}
		if used[id] {
			return fmt.Errorf("duplicate icon path %s", name)
		}
		used[id] = true
		cat := slug(path.Base(path.Dir(name)))
		if cat == "" {
			cat = "general"
		}
		relative := "icons/" + id + ext
		entries[relative] = b
		result.Pack.Services = append(result.Pack.Services, Service{ID: id, Category: cat, Name: strings.NewReplacer("-", " ", "_", " ").Replace(title), Aliases: []string{title}, Icon: relative, SHA256: digest(b)})
		return nil
	})
	if err != nil {
		return result, err
	}
	if len(entries) == 0 || len(entries) > 4096 {
		return result, fmt.Errorf("expected 1..4096 supported assets, found %d", len(entries))
	}
	raw, e := yaml.Marshal(result.Pack)
	if e != nil {
		return result, e
	}
	f, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return result, e
	}
	complete := false
	defer func() {
		f.Close()
		if !complete {
			os.Remove(dest)
		}
	}()
	z := zip.NewWriter(f)
	write := func(name string, data []byte) error {
		w, e := z.Create(name)
		if e != nil {
			return e
		}
		_, e = w.Write(data)
		return e
	}
	if e = write("manifest.yaml", raw); e != nil {
		return result, e
	}
	for _, s := range result.Pack.Services {
		if e = write(s.Icon, entries[s.Icon]); e != nil {
			return result, e
		}
	}
	if e = z.Close(); e != nil {
		return result, e
	}
	if e = f.Close(); e != nil {
		return result, e
	}
	if _, e = Load(dest); e != nil {
		return result, e
	}
	complete = true
	return result, nil
}
