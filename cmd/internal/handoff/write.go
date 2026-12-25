package handoff

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/NexusFox88/iso-topology/internal/raster"
)

// PNG rendering is opt-in and local to CLI. No rasterizer is needed for SVG.
func (b *Bundle) WithPNG() error {
	dir, err := os.MkdirTemp("", "isotopo-raster-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	images := map[string][]byte{}
	for _, mode := range []string{"top", "iso"} {
		src, dest := filepath.Join(dir, mode+".svg"), filepath.Join(dir, mode+".png")
		if err := os.WriteFile(src, b.Files[mode+".svg"], 0600); err != nil {
			return err
		}
		if err := raster.Rasterize(src, dest); err != nil {
			return fmt.Errorf("install resvg or omit --png: %w", err)
		}
		image, err := os.ReadFile(dest)
		if err != nil {
			return err
		}
		images[mode+".png"] = image
	}
	for name, data := range images {
		b.Files[name] = data
	}
	return b.Seal()
}

// Write publishes a complete directory on the destination filesystem.
func (b *Bundle) Write(dest string) error {
	dir, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	parent := filepath.Dir(dir)
	if err = os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".isotopo-bundle-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for name, data := range b.Files {
		if !filepath.IsLocal(name) || filepath.Base(name) != name {
			return fmt.Errorf("invalid artifact name")
		}
		if err = os.WriteFile(filepath.Join(stage, name), data, 0644); err != nil {
			return err
		}
	}
	if info, err := os.Lstat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("choose an empty output directory")
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return fmt.Errorf("output directory is not empty")
		}
		// Windows cannot rename a directory over an existing empty one.
		if err = os.Remove(dir); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Rename(stage, dir)
}

// Check compares regenerated contents, including the manifest, with the
// delivered files. The delivered manifest is never trusted as a source of paths.
func (b *Bundle) Check(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		want, ok := b.Files[name]
		if !ok || !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected file %s", name)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() != int64(len(want)) {
			return fmt.Errorf("%s is stale or incomplete", name)
		}
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if !bytes.Equal(want, got) {
			return fmt.Errorf("%s does not match this export", name)
		}
	}
	if len(entries) != len(b.Files) {
		return fmt.Errorf("incomplete export: expected %d files", len(b.Files))
	}
	return nil
}
