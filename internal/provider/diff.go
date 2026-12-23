package provider

import (
	"fmt"
	"slices"
	"sort"
)

// PackDiff compares stable service IDs. Removed IDs still work in projects
// that carry the old artwork or use the old installed namespace and version.
type PackDiff struct {
	From         string   `json:"from"`
	To           string   `json:"to"`
	Added        []string `json:"added"`
	Removed      []string `json:"removed"`
	Artwork      []string `json:"artwork_changed"`
	Metadata     []string `json:"metadata_changed"`
	TermsChanged bool     `json:"terms_changed"`
}

func Compare(before, after Pack) (PackDiff, error) {
	if before.Namespace != after.Namespace {
		return PackDiff{}, fmt.Errorf("compare versions of one provider")
	}
	d := PackDiff{From: before.Key(), To: after.Key(), Added: []string{}, Removed: []string{}, Artwork: []string{}, Metadata: []string{}, TermsChanged: before.Portable != after.Portable || before.License != after.License || before.Source != after.Source}
	old := map[string]Service{}
	for _, s := range before.Services {
		old[s.ID] = s
	}
	for _, s := range after.Services {
		prev, ok := old[s.ID]
		if !ok {
			d.Added = append(d.Added, s.ID)
			continue
		}
		if prev.SHA256 != s.SHA256 {
			d.Artwork = append(d.Artwork, s.ID)
		}
		if prev.Name != s.Name || prev.Category != s.Category || !slices.Equal(prev.Aliases, s.Aliases) {
			d.Metadata = append(d.Metadata, s.ID)
		}
		delete(old, s.ID)
	}
	for id := range old {
		d.Removed = append(d.Removed, id)
	}
	for _, list := range [][]string{d.Added, d.Removed, d.Artwork, d.Metadata} {
		sort.Strings(list)
	}
	return d, nil
}
