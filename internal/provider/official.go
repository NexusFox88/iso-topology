package provider

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/brand"
)

const useTerms = "See vendor terms before use. For original proportions use canvas.iconMode: upright. Face projection changes the displayed geometry."

// Recognize only reviewed releases, before applying the entry-count limit
// for general-purpose ZIPs. The AWS archive includes over 8,000 entries.
// Never extract a path from the archive into the user's filesystem.
func officialArchive(location string) (Pack, bool, error) {
	f, err := os.Open(location)
	if err != nil {
		return Pack{}, false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Pack{}, false, err
	}
	if !info.Mode().IsRegular() {
		return Pack{}, false, fmt.Errorf("expected regular file")
	}
	if info.Size() > 26<<20 {
		return Pack{}, false, nil
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, 26<<20+1))
	if err != nil {
		return Pack{}, false, err
	}
	if n > 26<<20 {
		return Pack{}, false, nil
	}
	hash := hex.EncodeToString(h.Sum(nil))
	for _, a := range brand.Archives() {
		if a.Archive != hash {
			continue
		}
		z, e := zip.NewReader(f, n)
		if e != nil {
			return Pack{}, true, e
		}
		p, e := readOfficial(a, z)
		return p, true, e
	}
	return Pack{}, false, nil
}

func readOfficial(a brand.Archive, z *zip.Reader) (Pack, error) {
	packs, err := builtinPacks()
	if err != nil {
		return Pack{}, err
	}
	p := Pack{Namespace: a.Namespace, Version: a.Version, Source: a.Source, License: useTerms, Portable: true}
	services := map[string]Service{}
	for _, bp := range packs {
		if bp.Namespace == a.Namespace {
			p.Boundaries = bp.Boundaries
			for _, s := range bp.Services {
				services[s.ID] = s
			}
		}
	}
	for _, i := range a.Icons {
		data, e := limited(z, i.File, maxAsset)
		if e != nil {
			return Pack{}, e
		}
		if digest(data) != i.SHA256 {
			return Pack{}, fmt.Errorf("unexpected vendor artwork for %s", i.ID)
		}
		mime := "image/png"
		if strings.HasSuffix(i.File, ".svg") {
			mime = "image/svg+xml"
		}
		s := services[i.ID]
		if s.ID == "" {
			s = Service{ID: i.ID, Name: i.Name, Category: i.Category}
		}
		s.SHA256 = i.SHA256
		s.Icon = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		if err := ValidateEmbedded(s.Icon); err != nil {
			return Pack{}, fmt.Errorf("%s: %w", i.ID, err)
		}
		p.Services = append(p.Services, s)
	}
	return p, nil
}

func verifyOfficialCache(p Pack) error {
	a := brand.Find(p.Key())
	if a == nil {
		return nil
	}
	if p.Source != a.Source || p.License != useTerms || !p.Portable || len(a.Icons) != len(p.Services) {
		return fmt.Errorf("invalid vendor metadata for %s", p.Key())
	}
	for j, s := range p.Services {
		i := a.Icons[j]
		if i.ID != s.ID || i.SHA256 != s.SHA256 {
			return fmt.Errorf("vendor checksum mismatch for %s", s.ID)
		}
	}
	return nil
}

// CheckArtwork also authenticates the service ID in embedded projects. A valid
// product icon for a different service must never be silently substituted.
func CheckArtwork(ref, raw string) error {
	if err := ValidateEmbedded(raw); err != nil {
		return err
	}
	name, id, err := ParseReference(ref)
	if err != nil {
		return err
	}
	if a := brand.Find(name); a != nil {
		if i, ok := brand.Identify(raw); ok && i.ID == id {
			for _, want := range a.Icons {
				if want.ID == id && want.SHA256 == i.SHA256 {
					return nil
				}
			}
		}
		return fmt.Errorf("vendor artwork does not match %s", ref)
	}
	return nil
}

// OfficialReleases lists supported downloads without fetching anything or
// giving an MCP client a filesystem or network installation capability.
type Release struct {
	Key       string   `json:"key"`
	Source    string   `json:"source"`
	Filename  string   `json:"filename"`
	SHA256    string   `json:"sha256"`
	Services  []string `json:"services"`
	Installed bool     `json:"installed"`
	Modes     []string `json:"icon_modes"`
}

func OfficialReleases() []Release {
	var result []Release
	for _, a := range brand.Archives() {
		key := a.Namespace + "@" + a.Version
		item := Release{Key: key, Source: a.Source, Filename: a.Filename, SHA256: a.Archive, Modes: []string{"face", "upright", "floating"}}
		for _, i := range a.Icons {
			item.Services = append(item.Services, i.ID)
		}
		_, err := Lookup("cloud://" + key + "/" + item.Services[0])
		item.Installed = err == nil
		result = append(result, item)
	}
	return result
}
