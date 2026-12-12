package input

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/meshasset"
	"oss.terrastruct.com/d2/d2target"
)

// D2AppearancePrefix reserves only the first source line. It is a standard D2
// comment, so other D2 consumers retain the basic shapes. The architecture body
// is verbatim; a lookalike marker inside a label or later comment is not metadata.
const D2AppearancePrefix = "# isotopo-node-appearances: "
const D2AppearanceLimit = 32 << 20

type D2Appearances struct {
	Version int                         `json:"version"`
	Assets  meshasset.Library           `json:"assets,omitempty"`
	Nodes   map[string]model.Appearance `json:"nodes,omitempty"`
}

func ReadD2Appearances(src []byte) (D2Appearances, []byte, error) {
	meta := D2Appearances{Version: 1}
	if !bytes.HasPrefix(src, []byte(D2AppearancePrefix)) {
		return meta, src, nil
	}
	end := bytes.IndexByte(src, '\n')
	if end < 0 {
		end = len(src)
	}
	if end > D2AppearanceLimit {
		return meta, nil, fmt.Errorf("D2 node appearance resources exceed size limit")
	}
	meta = D2Appearances{}
	decoder := json.NewDecoder(bytes.NewReader(src[len(D2AppearancePrefix):end]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&meta); err != nil {
		return meta, nil, fmt.Errorf("D2 node appearance resources: %w", err)
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return meta, nil, fmt.Errorf("D2 node appearance resources must contain one object")
	}
	if meta.Version != 1 {
		return meta, nil, fmt.Errorf("unsupported D2 node appearance version %d", meta.Version)
	}
	if len(meta.Nodes) > 4096 {
		return meta, nil, fmt.Errorf("too many D2 node appearances")
	}
	return meta, src[min(end+1, len(src)):], nil
}

func bindD2Appearances(doc *model.Document, meta D2Appearances, diagram *d2target.Diagram) error {
	doc.Assets = meta.Assets
	ids := make([]string, 0, len(meta.Nodes))
	for id := range meta.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		a := meta.Nodes[id]
		if id == "" || (a.Asset == "" && a.Assembly == nil) {
			return fmt.Errorf("D2 node appearance requires a node and resource ID")
		}
		if _, ok := meta.Assets[a.Asset]; !ok && a.Assembly == nil {
			return fmt.Errorf("D2 node %q appearance resource %q is missing", id, a.Asset)
		}
	}
	var walk func([]*model.CompositePart)
	walk = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if a, ok := meta.Nodes[p.ID]; ok {
				copy := a
				p.Appearance = &copy
			}
			walk(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			walk(n.Parts)
		}
	}
	// References to temporarily absent nodes remain dormant, like unused assets.
	// This lets a source edit remove a node without losing its appearance on undo.
	if err := ResolveAssets(doc); err != nil {
		return err
	}
	shapes := map[string]d2target.Shape{}
	for _, s := range diagram.Shapes {
		shapes[s.ID] = s
	}
	var fit func([]*model.CompositePart)
	fit = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			fit(p.Parts)
			if p.Appearance == nil || p.Geom == nil {
				continue
			}
			if p.Appearance.Assembly == nil {
				mesh := model.AppearanceMesh(p.Appearance)
				if mesh == nil {
					continue
				}
				size := mesh.Size()
				scale := math.Min(p.Geom.W/size[0], p.Geom.D/size[1])
				w, d := size[0]*scale, size[1]*scale
				if p.Offset != nil {
					p.Offset.WX += (p.Geom.W - w) / 2
					p.Offset.WY += (p.Geom.D - d) / 2
				}
				p.Geom = &model.Geom{W: w, D: d, H: size[2] * scale}
			}
			// Native declarations retain their fixed-thickness D2 slot, but
			// share the same authored typography extraction as imported models.
			source := shapes[p.ID]
			color := resolveColor(source.GetFontColor())
			if color == "" {
				color = "#0A0F25"
			}
			fontSize := float64(source.FontSize)
			if fontSize <= 0 {
				fontSize = 16
			}
			if p.Style == nil {
				p.Style = &model.Style{}
			}
			p.Style.Text = &model.Text{Family: "Source Sans Pro", Color: color, Size: &fontSize}
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			fit(n.Parts)
		}
	}
	return nil
}
