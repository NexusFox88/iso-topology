package input

import (
	"fmt"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/meshasset"
)

// ResolveAssets binds a portable document's resource references before layout.
// It performs no I/O. Authored dimensions and geometry remain untouched; only
// private immutable mesh handles are attached after all references validate.
func ResolveAssets(doc *model.Document) error {
	if doc == nil {
		return nil
	}
	meshes, err := doc.Assets.Decode(meshasset.Limits{})
	if err != nil {
		return err
	}
	type binding struct {
		target **model.Appearance
		value  *model.Appearance
	}
	var pending []binding
	bind := func(a **model.Appearance, shape, path string, geom *model.Geom, content *model.Content) error {
		if *a == nil {
			return nil
		}
		if shape == "composite" || shape == "iso_text" || shape == "title" || model.IsContainerShape(shape) {
			return fmt.Errorf("%s: node appearance requires an atomic solid", path)
		}
		if (*a).Assembly != nil {
			if content != nil {
				return fmt.Errorf("%s.appearance.assembly: structured face content is not supported; keep the ordinary shape or move the information into a multiline node label", path)
			}
			if (*a).Asset != "" {
				return fmt.Errorf("%s: choose assembly or asset, not both", path)
			}
			var w, d, h float64
			if geom != nil {
				w, d, h = geom.W, geom.D, geom.H
			}
			compiled, err := meshasset.BuildAssembly((*a).Assembly, meshasset.AssemblyDimensions(w, d, h))
			if err != nil {
				return fmt.Errorf("%s.appearance.assembly: %w", path, err)
			}
			pending = append(pending, binding{a, model.WithAppearanceMesh(*a, compiled)})
			return nil
		}
		m, ok := meshes[(*a).Asset]
		if !ok {
			return fmt.Errorf("%s: node model resource %q is missing", path, (*a).Asset)
		}
		size := m.Size()
		if size[0] <= 0 || size[1] <= 0 || size[2] <= 0 {
			return fmt.Errorf("%s: node model must have a three-dimensional extent", path)
		}
		pending = append(pending, binding{a, model.WithAppearanceMesh(*a, m)})
		return nil
	}
	var walk func([]*model.CompositePart, string) error
	walk = func(parts []*model.CompositePart, path string) error {
		for i, p := range parts {
			if p == nil {
				continue
			}
			at := fmt.Sprintf("%s.parts[%d]", path, i)
			if err := bind(&p.Appearance, p.Shape, at, p.Geom, p.Content); err != nil {
				return err
			}
			if err := walk(p.Parts, at); err != nil {
				return err
			}
		}
		return nil
	}
	ids := make([]string, 0, len(doc.Nodes))
	for id := range doc.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := doc.Nodes[id]
		if n == nil {
			continue
		}
		path := "nodes." + id
		if err := bind(&n.Appearance, n.Shape, path, n.Geom, n.Content); err != nil {
			return err
		}
		if err := walk(n.Parts, path); err != nil {
			return err
		}
	}
	for _, p := range pending {
		*p.target = p.value
	}
	return nil
}
