package provider

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/NexusFox88/iso-topology/internal/brand"
	"github.com/NexusFox88/iso-topology/iso25d"
)

//go:embed packs/*/manifest.yaml
var builtin embed.FS

var builtinPacks = sync.OnceValues(func() ([]Pack, error) {
	entries, err := builtin.ReadDir("packs")
	if err != nil {
		return nil, err
	}
	var out []Pack
	for _, entry := range entries {
		sub, e := fs.Sub(builtin, "packs/"+entry.Name())
		if e != nil {
			return nil, e
		}
		p, e := readPack(sub)
		if e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, nil
})

func home() (string, error) {
	dir := os.Getenv("ISOTOPO_PACKS")
	if dir != "" {
		return dir, nil
	}
	d, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(d, "iso-topology", "services"), nil
}
func (p Pack) Key() string { return p.Namespace + "@" + p.Version }

func Install(location string) (Pack, error) {
	p, e := Load(location)
	if e != nil {
		return Pack{}, e
	}
	defaults, e := builtinPacks()
	if e != nil {
		return Pack{}, e
	}
	for _, bp := range defaults {
		if bp.Key() == p.Key() {
			return Pack{}, fmt.Errorf("built-in pack %s is immutable", p.Key())
		}
	}
	dir, e := home()
	if e != nil {
		return Pack{}, e
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return Pack{}, e
	}
	raw, e := json.Marshal(p)
	if e != nil {
		return Pack{}, e
	}
	f, e := os.CreateTemp(dir, ".import-*")
	if e != nil {
		return Pack{}, e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(raw)
	ce := f.Close()
	if e != nil {
		return Pack{}, e
	}
	if ce != nil {
		return Pack{}, ce
	}
	dest := filepath.Join(dir, p.Key()+".json")
	if e = os.Link(f.Name(), dest); e != nil {
		if errors.Is(e, fs.ErrExist) {
			old, err := os.ReadFile(dest)
			if err == nil && digest(old) == digest(raw) {
				return p, nil
			}
			return Pack{}, fmt.Errorf("%s already exists with different content; choose another version", p.Key())
		}
		return Pack{}, e
	}
	return p, nil
}

func cached(dir, name string) (Pack, error) {
	raw, e := limited(os.DirFS(dir), name, maxPack+4<<20)
	if e != nil {
		return Pack{}, e
	}
	var p Pack
	if e = json.Unmarshal(raw, &p); e != nil || p.Key()+".json" != name || !key.MatchString(p.Namespace) || !key.MatchString(p.Version) {
		return Pack{}, fmt.Errorf("invalid cached pack %s", name)
	}
	if err := verifyOfficialCache(p); err != nil {
		return Pack{}, err
	}
	for _, s := range p.Services {
		data := []byte(s.Icon)
		if !strings.HasPrefix(s.Icon, "iso://") || !iso25d.KnownIsoIconURI(s.Icon) {
			head, b64, _ := strings.Cut(s.Icon, ",")
			if head != "data:image/png;base64" && head != "data:image/svg+xml;base64" {
				return Pack{}, fmt.Errorf("invalid cache icon %s", s.ID)
			}
			data, e = base64.StdEncoding.DecodeString(b64)
			if e != nil || len(data) > maxAsset || ValidateEmbedded(s.Icon) != nil {
				return Pack{}, fmt.Errorf("invalid asset for %s", s.ID)
			}
		}
		if digest(data) != s.SHA256 {
			return Pack{}, fmt.Errorf("damaged asset %s", s.ID)
		}
	}
	return p, nil
}

type Match struct {
	Official   bool     `json:"official,omitempty"`
	IconModes  []string `json:"icon_modes,omitempty"`
	NativeSize float64  `json:"native_size,omitempty"`
	Ref        string   `json:"ref"`
	Name       string   `json:"name"`
	Category   string   `json:"category"`
	Aliases    []string `json:"aliases,omitempty"`
	Source     string   `json:"source"`
	License    string   `json:"license"`
	Portable   bool     `json:"portable"`
	SHA256     string   `json:"sha256"`
	Icon       string   `json:"icon,omitempty"`
}

func match(p Pack, s Service, preview bool) Match {
	m := Match{Ref: "cloud://" + p.Key() + "/" + s.ID, Name: s.Name, Category: s.Category, Aliases: s.Aliases, Source: p.Source, License: p.License, Portable: p.Portable, SHA256: s.SHA256}
	if brand.Find(p.Key()) != nil {
		m.Official = true
		m.IconModes = []string{"face", "upright", "floating"}
		i, _ := brand.Identify(s.Icon)
		m.NativeSize = i.Size
	}
	if preview && p.Portable {
		m.Icon = iso25d.ResolveBrandIcon(s.Icon)
	}
	return m
}

type Query struct {
	Official bool   `json:"official,omitempty"`
	Provider string `json:"provider"`
	Category string `json:"category"`
	Query    string `json:"query"`
	Offset   int    `json:"offset"`
	Limit    int    `json:"limit"`
}
type Results struct {
	Providers  []string            `json:"providers,omitempty"`
	Categories []string            `json:"categories,omitempty"`
	Boundaries map[string][]string `json:"boundaries,omitempty"`
	Matches    []Match             `json:"matches"`
	Total      int                 `json:"total"`
	Warnings   []string            `json:"warnings,omitempty"`
}

func Search(q Query, preview bool) (Results, error) {
	r := Results{Matches: []Match{}}
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.Offset < 0 || q.Limit < 1 || q.Limit > 100 {
		return r, fmt.Errorf("offset must be nonnegative and limit 1..100")
	}
	q.Query = strings.ToLower(strings.TrimSpace(q.Query))
	icons := map[string]string{}
	visit := func(p Pack) {
		if q.Official && brand.Find(p.Key()) == nil {
			return
		}
		if preview {
			r.Providers = append(r.Providers, p.Key())
		}
		if q.Provider != "" && q.Provider != p.Namespace && q.Provider != p.Key() {
			return
		}
		if preview && len(p.Boundaries) > 0 {
			if r.Boundaries == nil {
				r.Boundaries = map[string][]string{}
			}
			r.Boundaries[p.Key()] = p.Boundaries
		}
		for _, s := range p.Services {
			if preview && s.Category != "" {
				r.Categories = append(r.Categories, s.Category)
			}
			if q.Category != "" && q.Category != s.Category {
				continue
			}
			haystack := p.Key() + " " + s.ID + " " + s.Name + " " + s.Category + " " + strings.Join(s.Aliases, " ")
			if strings.Contains(strings.ToLower(haystack), q.Query) {
				m := match(p, s, false)
				if preview && m.Portable {
					icons[m.Ref] = s.Icon
				}
				r.Matches = append(r.Matches, m)
			}
		}
	}
	builtins, e := builtinPacks()
	if e != nil {
		return r, e
	}
	for _, p := range builtins {
		visit(p)
	}
	if dir, e := home(); e == nil {
		files, e := os.ReadDir(dir)
		if e != nil && !os.IsNotExist(e) {
			return r, e
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".json") || !f.Type().IsRegular() {
				continue
			}
			p, e := cached(dir, f.Name())
			if e != nil {
				r.Warnings = append(r.Warnings, e.Error())
				continue
			}
			visit(p)
		}
	}
	sort.Slice(r.Matches, func(i, j int) bool { return r.Matches[i].Ref < r.Matches[j].Ref })
	r.Total = len(r.Matches)
	start := min(q.Offset, r.Total)
	r.Matches = r.Matches[start:min(start+q.Limit, r.Total)]
	if preview {
		sort.Strings(r.Providers)
		sort.Strings(r.Categories)
		r.Categories = slices.Compact(r.Categories)
		var size int
		for i, m := range r.Matches {
			if !m.Portable {
				continue
			}
			m.Icon = iso25d.ResolveBrandIcon(icons[m.Ref])
			size += len(m.Icon)
			if size > 8<<20 {
				return r, fmt.Errorf("preview exceeds 8 MiB, narrow the search")
			}
			r.Matches[i] = m
		}
	}
	return r, nil
}

// Resolver retains validated packs only for the lifetime of one document.
type Resolver map[string]Pack

func Lookup(ref string) (Match, error) { return Resolver{}.Lookup(ref) }
func ParseReference(ref string) (string, string, error) {
	name, id, ok := strings.Cut(strings.TrimPrefix(ref, "cloud://"), "/")
	ns, v, _ := strings.Cut(name, "@")
	if !ok || !strings.HasPrefix(ref, "cloud://") || !key.MatchString(ns) || !key.MatchString(v) || !key.MatchString(id) {
		return "", "", fmt.Errorf("expected cloud://namespace@version/service")
	}
	return name, id, nil
}

func (cache Resolver) Lookup(ref string) (Match, error) {
	name, id, err := ParseReference(ref)
	if err != nil {
		return Match{}, err
	}
	find := func(p Pack) (Match, error) {
		for _, s := range p.Services {
			if s.ID == id {
				return match(p, s, true), nil
			}
		}
		return Match{}, fmt.Errorf("service %s missing in %s", id, name)
	}
	packs, e := builtinPacks()
	if e != nil {
		return Match{}, e
	}
	for _, p := range packs {
		if p.Key() == name {
			return find(p)
		}
	}
	if p, ok := cache[name]; ok {
		return find(p)
	}
	dir, e := home()
	if e != nil {
		return Match{}, e
	}
	p, e := cached(dir, name+".json")
	if e != nil {
		return Match{}, fmt.Errorf("install pack %s with isotopo cloud install: %w", name, e)
	}
	if cache != nil {
		cache[name] = p
	}
	return find(p)
}
