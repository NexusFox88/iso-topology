package input

import (
	"fmt"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/provider"
)

// ResolveServices binds versioned references on a freshly parsed document.
// A carried reference wins over every installed version. Never load paths
// or remote URLs from a carried asset table.
func ResolveServices(doc *model.Document) error {
	if doc == nil {
		return nil
	}
	packs := provider.Resolver{}
	resolved := map[string]string{}
	bind := func(icon *string, id string) error {
		ref := *icon
		if !strings.HasPrefix(ref, "cloud://") {
			return nil
		}
		if cached, ok := resolved[ref]; ok {
			*icon = cached
			return nil
		}
		raw := ""
		if doc.Canvas != nil {
			raw = doc.Canvas.ServiceAssets[ref]
		}
		if raw != "" {
			if _, _, err := provider.ParseReference(ref); err != nil {
				return fmt.Errorf("part %q: %s: %w", id, ref, err)
			}
			if err := provider.CheckArtwork(ref, raw); err != nil {
				return fmt.Errorf("part %q: %s: %w", id, ref, err)
			}
		} else {
			asset, err := packs.Lookup(ref)
			if err != nil {
				return fmt.Errorf("part %q: %s: %w", id, ref, err)
			}
			if !asset.Portable {
				return fmt.Errorf("part %q: %s is local-only; choose an embeddable resource for export", id, ref)
			}
			raw = asset.Icon
		}
		if doc.Canvas == nil {
			doc.Canvas = &model.Canvas{}
		}
		if doc.Canvas.IconMode == "" {
			doc.Canvas.IconMode = "face"
		}
		if doc.Canvas.ServiceAssets == nil {
			doc.Canvas.ServiceAssets = map[string]string{}
		}
		doc.Canvas.ServiceAssets[ref] = raw
		resolved[ref] = raw
		*icon = raw
		return nil
	}
	var walk func([]*model.CompositePart) error
	walk = func(parts []*model.CompositePart) error {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if err := bind(&p.Icon, p.ID); err != nil {
				return err
			}
			if err := walk(p.Parts); err != nil {
				return err
			}
		}
		return nil
	}
	keys := make([]string, 0, len(doc.Nodes))
	for k := range doc.Nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		n := doc.Nodes[k]
		if n == nil {
			continue
		}
		if err := bind(&n.Icon, k); err != nil {
			return err
		}
		if err := walk(n.Parts); err != nil {
			return err
		}
	}
	return nil
}
