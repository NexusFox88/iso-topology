package delivery

import (
	iso "github.com/NexusFox88/iso-topology"
	"testing"
)

func TestCheckedEditUsesOriginalWidth(t *testing.T) {
	prev := &iso.LayoutState{Version: 1, Presentation: "reading-v3", DisplayWidth: 800, Positions: map[string]iso.LayoutPosition{"point": {W: 70}}}
	opts := iso.DesignOptions{Previous: prev}
	var result iso.DesignResult
	result.State.DisplayWidth = 801
	result.Report.Display = &iso.DisplayReport{Targets: []iso.DisplayTarget{{Width: 801, MinimumEmPX: 12}}}
	if CheckSavedWidth(opts, result) == nil {
		t.Fatal("accepted a larger canvas to hide illegible text")
	}
	result.Report.Display.Targets[0].MinimumEmPX = 13
	if err := CheckSavedWidth(opts, result); err != nil {
		t.Fatal(err)
	}
	result.Report.Display = nil
	opts.Reflow = true
	if err := CheckSavedWidth(opts, result); err != nil {
		t.Fatal("explicit reflow must still use the ordinary delivery checks", err)
	}
}
