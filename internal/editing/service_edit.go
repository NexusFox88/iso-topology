package editing

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

func applyService(format string, src []byte, op EditOp) ([]byte, error) {
	if format != "yaml" {
		return src, fmt.Errorf("service insertion requires YAML")
	}
	ref := op.Fields["ref"]
	asset, err := provider.Lookup(ref)
	if err != nil {
		return src, err
	}
	if !asset.Portable {
		return src, fmt.Errorf("this pack does not permit embedding")
	}
	doc, err := input.ParseYAML(src)
	if err != nil {
		return src, err
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return src, fmt.Errorf("choose a composite scene")
	}
	_, hasX := op.Fields["centerX"]
	_, hasY := op.Fields["centerY"]
	parent := op.Fields["parent"]
	if hasX != hasY || (op.ID != "" && hasX) || (parent != "" && !hasX) {
		return src, fmt.Errorf("specify both centerX and centerY for a new service")
	}
	var out []byte
	if op.ID != "" {
		p := scene.FindPart(doc, op.ID)
		if p == nil || model.IsContainerShape(p.Shape) || len(p.Parts) > 0 || p.Appearance != nil {
			return src, fmt.Errorf("choose a service tile")
		}
		out, err = ApplyOpText(format, src, EditOp{Kind: "set-field", Target: "node", ID: op.ID, Fields: map[string]string{"icon": ref}})
	} else {
		var name string
		for n := range doc.Nodes {
			name = n
		}
		_, base, _ := strings.Cut(ref, "/")
		id := base[strings.LastIndexByte(base, '/')+1:]
		base = id
		used := reservedPartIDs(doc)
		for i := 2; used[id]; i++ {
			id = fmt.Sprintf("%s-%d", base, i)
		}
		item := &model.CompositePart{ID: id, Shape: "rectangle", Label: asset.Name, Icon: ref}
		if doc.Scene().Layout == nil && op.Fields["sizing"] != "auto" {
			if err := placeService(doc, item, op.Fields, hasX); err != nil {
				return src, err
			}
		} else if hasX {
			return src, fmt.Errorf("automatic layout controls positions. Click the service to add it")
		}
		path, e := childListPath(doc, []string{"nodes", name}, parent)
		if e != nil {
			return src, e
		}
		var text string
		text, err = yamledit.AppendItems(string(src), path, []*model.CompositePart{item})
		out = []byte(text)
	}
	if err != nil {
		return src, err
	}
	if !strings.Contains(string(out), ref) {
		return src, fmt.Errorf("service reference not applied")
	}
	result, err := PortableServiceSource(format, out)
	if err != nil {
		return src, err
	}
	return result, nil
}

// centerX/Y are the inverse projection of the cursor on the ground plane.
// For an iso drop lift the pick plane to the top of the new tile. One unit
// of height corresponds to +1 on both axes (sin 30° = 1/2).
func placeService(doc *model.Document, item *model.CompositePart, f map[string]string, drop bool) error {
	item.Geom = &model.Geom{W: 165, D: 136, H: 26}
	item.Style = &model.Style{Text: &model.Text{Orient: "screen", Weight: "600"}}
	rects := scene.PlanFootprints(layout.ResolvedLayout(doc.Scene(), doc.Canvas), doc.Theme)
	if !drop {
		right := 0.0
		for _, r := range rects {
			right = math.Max(right, r.X+r.W)
		}
		// In isometric projection the next tile extends back by its depth
		// on the screen x-axis. Keep its silhouette clear of the preceding
		// service caption. The first tile keeps the original left inset.
		gap := 80.
		if len(rects) > 0 {
			gap = item.Geom.D
		}
		item.Offset = &model.WorldPoint{WX: right + gap}
		return nil
	}
	x, ex := strconv.ParseFloat(f["centerX"], 64)
	y, ey := strconv.ParseFloat(f["centerY"], 64)
	if ex != nil || ey != nil || !(math.Abs(x) <= 1e6 && math.Abs(y) <= 1e6) {
		return fmt.Errorf("invalid drop coordinates")
	}
	view := f["view"]
	if view == "" && doc.Canvas != nil {
		view = doc.Canvas.Projection
	}
	if view != "" && view != "iso" && view != "top" {
		return fmt.Errorf("invalid drop view")
	}
	originX, originY, z := 0., 0., 0.
	parent := -1
	if id := f["parent"]; id != "" {
		p := scene.FindPart(doc, id)
		if p == nil || !model.IsContainerShape(p.Shape) || p.Layout != nil {
			return fmt.Errorf("choose a manual group")
		}
		for i, r := range rects {
			if r.Id == id {
				originX, originY, z = r.X, r.Y, r.Z+scene.GroupSubstrateHeight(p)
				parent = i
				break
			}
		}
		if parent < 0 {
			return fmt.Errorf("group not found")
		}
	}
	if view != "top" {
		x += z + item.Geom.H
		y += z + item.Geom.H
	}
	x -= item.Geom.W / 2
	y -= item.Geom.D / 2
	if parent >= 0 {
		r := rects[parent]
		if x < r.X || y < r.Y || x+item.Geom.W > r.X+r.W || y+item.Geom.D > r.Y+r.D {
			return fmt.Errorf("drop further inside %s or enlarge the group", r.Id)
		}
	}
	for _, r := range rects {
		if r.Parent == parent && x < r.X+r.W && x+item.Geom.W > r.X && y < r.Y+r.D && y+item.Geom.D > r.Y {
			return fmt.Errorf("drop overlaps %s. Choose an open space", r.Id)
		}
	}
	item.Offset = &model.WorldPoint{WX: x - originX, WY: y - originY}
	return nil
}

func reservedPartIDs(doc *model.Document) map[string]bool {
	used := map[string]bool{}
	if doc.Canvas != nil {
		for _, scope := range doc.Canvas.Scopes {
			used[scope.ID] = true
		}
	}
	scene.WalkParts(doc, func(p *model.CompositePart) { used[p.ID] = true })

	return used
}
