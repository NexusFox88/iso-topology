package editing

import (
	"encoding/json"
	"fmt"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/meshasset"
	"github.com/NexusFox88/iso-topology/yamledit"
	"io"
	"strings"
)

// Applying a prepared appearance is pure source editing: no generation, network
// or filesystem access. Failure returns the original source without an orphan
// resource or a partially changed reference. Old assets stay available for undo.
func applyAppearance(format string, src []byte, op EditOp) ([]byte, error) {
	if format == "d2" {
		return applyD2Appearance(src, op)
	}
	if op.ID == "" {
		return src, fmt.Errorf("node appearance requires a target")
	}
	if _, err := input.Parse(src); err != nil {
		return src, err
	}
	if raw := op.Fields["assembly"]; raw != "" {
		if op.Fields["asset"] != "" {
			return src, fmt.Errorf("choose assembly or asset")
		}
		var declaration meshasset.Assembly
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&declaration); err != nil {
			return src, fmt.Errorf("invalid assembly: %w", err)
		}
		var extra any
		if decoder.Decode(&extra) != io.EOF {
			return src, fmt.Errorf("assembly requires one JSON object")
		}
		out, err := yamledit.SetAssembly(string(src), op.ID, raw)
		if err != nil {
			return src, err
		}
		if _, err = input.Parse([]byte(out)); err != nil {
			return src, fmt.Errorf("node assembly was not applied: %w", err)
		}
		return []byte(out), nil
	}
	assetID, encoded := "", ""
	if raw := op.Fields["asset"]; raw != "" {
		var asset meshasset.Asset
		if err := json.Unmarshal([]byte(raw), &asset); err != nil {
			return src, fmt.Errorf("invalid node appearance asset: %w", err)
		}
		if _, err := asset.Decode(meshasset.Limits{}); err != nil {
			return src, err
		}
		bytes, err := json.Marshal(asset)
		if err != nil {
			return src, err
		}
		encoded = string(bytes)
		assetID = asset.ID()
	}
	out, err := yamledit.SetAppearance(string(src), op.ID, assetID, encoded)
	if err != nil {
		return src, err
	}
	if _, err = input.Parse([]byte(out)); err != nil {
		return src, fmt.Errorf("node appearance was not applied: %w", err)
	}
	return []byte(out), nil
}
