// Package provider validates local-only, versioned, declarative service packs.
package provider

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/brand"
	"github.com/NexusFox88/iso-topology/iso25d"
	"gopkg.in/yaml.v3"
)

type Pack struct {
	Namespace  string    `json:"namespace"`
	Version    string    `json:"version"`
	Source     string    `json:"source"`
	License    string    `json:"license"`
	Portable   bool      `json:"portable"`
	Boundaries []string  `json:"boundaries,omitempty"`
	Services   []Service `json:"services"`
}
type Service struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Aliases  []string `json:"aliases,omitempty"`
	Icon     string   `json:"icon"`
	SHA256   string   `json:"sha256"`
}

const maxPack = 24 << 20
const maxAsset = 512 << 10

var key = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

func digest(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

func Load(location string) (Pack, error) {
	if strings.HasSuffix(location, ".zip") {
		if p, ok, err := officialArchive(location); ok || err != nil {
			return p, err
		}
		z, e := zip.OpenReader(location)
		if e != nil {
			return Pack{}, e
		}
		defer z.Close()
		if len(z.File) > 8192 {
			return Pack{}, fmt.Errorf("too many entries")
		}
		seen := map[string]bool{}
		for _, f := range z.File {
			name := strings.TrimSuffix(f.Name, "/")
			if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") || seen[name] || f.Mode()&fs.ModeSymlink != 0 {
				return Pack{}, fmt.Errorf("unsafe or duplicate archive entry %q", name)
			}
			seen[name] = true
		}
		return readPack(z)
	}
	root, e := os.OpenRoot(location)
	if e != nil {
		return Pack{}, e
	}
	defer root.Close()
	return readPack(root.FS())
}

func limited(fsys fs.FS, name string, max int) ([]byte, error) {
	if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") {
		return nil, fmt.Errorf("invalid relative file %q", name)
	}
	info, err := fs.Stat(fsys, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(max) {
		return nil, fmt.Errorf("not a regular file within budget: %s", name)
	}
	f, e := fsys.Open(name)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if len(b) > max {
		return nil, fmt.Errorf("file too large: %s", name)
	}
	return b, e
}

func readPack(fsys fs.FS) (Pack, error) {
	raw, err := limited(fsys, "manifest.yaml", 2<<20)
	if err != nil {
		return Pack{}, err
	}
	var p Pack
	d := yaml.NewDecoder(bytes.NewReader(raw))
	d.KnownFields(true)
	if err = d.Decode(&p); err != nil {
		return Pack{}, err
	}
	if d.Decode(&yaml.Node{}) != io.EOF {
		return Pack{}, fmt.Errorf("expected one manifest")
	}
	if !key.MatchString(p.Namespace) || !key.MatchString(p.Version) || strings.TrimSpace(p.License) == "" || strings.TrimSpace(p.Source) == "" || len(p.Services) < 1 || len(p.Services) > 4096 {
		return Pack{}, fmt.Errorf("expected namespace, version, source, license and 1–4096 services")
	}
	if brand.Find(p.Key()) != nil {
		return Pack{}, fmt.Errorf("reserved vendor pack %s: use the unmodified official ZIP", p.Key())
	}
	seen := map[string]bool{}
	total := len(raw)
	for i := range p.Services {
		s := &p.Services[i]
		if !key.MatchString(s.ID) || !key.MatchString(s.Category) || seen[s.ID] || strings.TrimSpace(s.Name) == "" {
			return Pack{}, fmt.Errorf("invalid or duplicate service %q", s.ID)
		}
		seen[s.ID] = true
		data := []byte(s.Icon)
		if strings.HasPrefix(s.Icon, "iso://") {
			if !iso25d.KnownIsoIconURI(s.Icon) {
				return Pack{}, fmt.Errorf("unknown symbol %s", s.Icon)
			}
		} else {
			data, err = limited(fsys, s.Icon, maxAsset)
			if err != nil {
				return Pack{}, fmt.Errorf("%s: %w", s.ID, err)
			}
			mime := "image/svg+xml"
			switch strings.ToLower(path.Ext(s.Icon)) {
			case ".svg":
				err = validateSVG(data)
			case ".png":
				mime = "image/png"
				err = validatePNG(data)
			default:
				return Pack{}, fmt.Errorf("expected SVG or PNG for %s", s.ID)
			}
			if err != nil {
				return Pack{}, fmt.Errorf("%s: %w", s.ID, err)
			}
			s.Icon = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		}
		total += len(s.Icon)
		if total > maxPack {
			return Pack{}, fmt.Errorf("pack exceeds %d bytes", maxPack)
		}
		hash := digest(data)
		if s.SHA256 != "" && s.SHA256 != hash {
			return Pack{}, fmt.Errorf("checksum mismatch for %s", s.ID)
		}
		s.SHA256 = hash
	}
	return p, nil
}

// Only static vector geometry is accepted. This is deliberately narrower
// than arbitrary browser SVG. Permit only literal local paint references,
// flat class fill rules and isolation. No external loads or executable content.
var fragment = regexp.MustCompile(`^#[a-zA-Z0-9_:.~-]+$`)
var flatFills = regexp.MustCompile(`^(?:[.]([A-Za-z_][A-Za-z_0-9-]*)[{]fill:(?:#[A-Fa-f0-9]{6}|url[(]#[A-Za-z_0-9.:-]+[)]);[}])+$`)
var paintRef = regexp.MustCompile(`^url\(#[A-Za-z_0-9.:-]+\)$`)

func validateSVG(data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	depth, count := 0, 0
	var css *strings.Builder
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.Directive:
			return fmt.Errorf("SVG directive")
		case xml.ProcInst:
			if v.Target != "xml" || count > 0 {
				return fmt.Errorf("SVG processing instruction")
			}
		case xml.StartElement:
			if css != nil {
				return fmt.Errorf("nested CSS element")
			}
			count++
			if count > 8192 || depth >= 64 || depth == 0 && (count != 1 || v.Name.Local != "svg") {
				return fmt.Errorf("invalid SVG root or size")
			}
			depth++
			switch v.Name.Local {
			case "style":
				css = &strings.Builder{}
			case "svg", "g", "title", "desc", "defs", "path", "line", "polyline", "polygon", "rect", "circle", "ellipse", "linearGradient", "radialGradient", "stop", "clipPath", "mask", "text", "tspan":
			default:
				return fmt.Errorf("unsupported SVG element %s", v.Name.Local)
			}
			for _, attr := range v.Attr {
				k := strings.ToLower(attr.Name.Local)
				value := strings.ToLower(strings.TrimSpace(attr.Value))
				if k == "href" && (v.Name.Local == "linearGradient" || v.Name.Local == "radialGradient") && fragment.MatchString(value) {
					continue
				}
				if k == "style" && value == "isolation: isolate" {
					continue
				}
				if strings.HasPrefix(k, "on") || k == "style" || k == "href" || k == "src" || k == "base" || strings.ContainsAny(value, "\\@") || strings.Contains(value, "/*") || strings.Contains(value, "url") && !paintRef.MatchString(value) {
					return fmt.Errorf("unsupported SVG attribute %s", k)
				}
			}
		case xml.EndElement:
			if css != nil {
				if !flatFills.MatchString(strings.TrimSpace(css.String())) {
					return fmt.Errorf("unsupported SVG stylesheet")
				}
				css = nil
			}
			depth--
		case xml.CharData:
			if css != nil {
				css.Write(v)
			}
			if depth == 0 && strings.TrimSpace(string(v)) != "" {
				return fmt.Errorf("data outside SVG")
			}
		}
	}
	if count < 2 || depth != 0 {
		return fmt.Errorf("empty SVG")
	}
	return nil
}

func ValidateEmbedded(raw string) error {
	head, payload, _ := strings.Cut(raw, ",")
	if len(payload) > base64.StdEncoding.EncodedLen(maxAsset) {
		return fmt.Errorf("embedded icon too large")
	}
	data, e := base64.StdEncoding.DecodeString(payload)
	if e != nil {
		return e
	}
	switch head {
	case "data:image/svg+xml;base64":
		return validateSVG(data)
	case "data:image/png;base64":
		return validatePNG(data)
	}
	return fmt.Errorf("expected embedded SVG or PNG")
}

func validatePNG(data []byte) error {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 2048 || cfg.Height > 2048 {
		return fmt.Errorf("invalid PNG")
	}
	_, err = png.Decode(bytes.NewReader(data))
	return err
}
