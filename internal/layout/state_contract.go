package layout

import (
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// ValidateLayoutState rejects ambiguous identities and corrupt persisted data.
// Stale entries for deleted parts are legal and disappear in the next capture.
func ValidateLayoutState(source *model.Node, state *LayoutState) error {
	ids := map[string]bool{}
	var walk func([]*model.CompositePart) error
	walk = func(parts []*model.CompositePart) error {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if strings.TrimSpace(p.ID) == "" || ids[p.ID] {
				return fmt.Errorf("design requires unique, non-empty part IDs; invalid ID %q", p.ID)
			}
			ids[p.ID] = true
			if err := walk(p.Parts); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(source.Parts); err != nil {
		return err
	}
	if state == nil {
		return nil
	}
	if state.Presentation != "" && state.Presentation != "compact" && state.Presentation != "whole-words" && !IsReadingPresentation(state.Presentation) {
		return fmt.Errorf("invalid design presentation %q", state.Presentation)
	}
	if state.Purpose != "" && state.Purpose != "overview" && state.Purpose != "explanation" && state.Purpose != "deployment" {
		return fmt.Errorf("invalid design purpose %q", state.Purpose)
	}
	if state.DisplayWidth != 0 && (state.DisplayWidth < 160 || state.DisplayWidth > 10000 || math.IsNaN(state.DisplayWidth) || math.IsInf(state.DisplayWidth, 0)) {
		return fmt.Errorf("invalid design display width")
	}
	if state.Version != 1 {
		return fmt.Errorf("unsupported layout state version %d", state.Version)
	}
	if len(state.Routes) > 64 {
		return fmt.Errorf("too many saved routes")
	}
	routeKeys := make([]string, 0, len(state.Routes))
	for key := range state.Routes {
		routeKeys = append(routeKeys, key)
	}
	sort.Strings(routeKeys)
	for _, key := range routeKeys {
		if !model.ValidRoutePreference(state.Routes[key]) {
			return fmt.Errorf("invalid saved route %q", key)
		}
	}
	keys := make([]string, 0, len(state.Positions))
	for key := range state.Positions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		p := state.Positions[key]
		if !finiteLayoutPosition(p) || p.W < 0 || p.D < 0 || p.H < 0 {
			return fmt.Errorf("invalid layout state geometry for %q", key)
		}
		for _, component := range strings.Split(key, "/") {
			id, err := url.PathUnescape(component)
			if err != nil || strings.TrimSpace(id) == "" || url.PathEscape(id) != component {
				return fmt.Errorf("invalid layout state path %q", key)
			}
		}
	}
	return nil
}

// ApplyLayoutLocks runs for every candidate, including an explicit reflow.
// Locks constrain parent-local placement, not parent placement or node size.
// A newly authored place/position/offset takes precedence over a saved lock.
func ApplyLayoutLocks(resolved, source *model.Node, state *LayoutState) {
	if state == nil {
		return
	}
	var walk func([]*model.CompositePart, []*model.CompositePart, string)
	walk = func(parts, authored []*model.CompositePart, parent string) {
		byID := map[string]*model.CompositePart{}
		for _, p := range authored {
			if p != nil {
				byID[p.ID] = p
			}
		}
		for _, p := range parts {
			if p == nil {
				continue
			}
			src := byID[p.ID]
			if src == nil {
				continue
			}
			key := layoutStateKey(parent, p.ID)
			if old, ok := state.Positions[key]; ok && old.Locked && src.Offset == nil && src.Position == nil && src.Place == nil {
				p.Offset = &model.WorldPoint{WX: old.X, WY: old.Y, WZ: old.Z}
				p.Position = nil
			}
			walk(p.Parts, src.Parts, key)
		}
	}
	walk(resolved.Parts, source.Parts, "")
}

func PreserveLayoutLocks(current *LayoutState, previous *LayoutState) {
	if previous == nil {
		return
	}
	for id, p := range current.Positions {
		p.Locked = previous.Positions[id].Locked
		current.Positions[id] = p
	}
}
