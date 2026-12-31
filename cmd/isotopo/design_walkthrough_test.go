package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
)

// Run the published exercise against copies. The missing edge must stop
// publication until the user asks for a repair, in either language.
func TestCheckedDeliveryWalkthrough(t *testing.T) {
	for _, name := range []string{"uploads", "uploads-zh"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			read := func(path string) []byte {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			base := filepath.Join("..", "..", "docs", "assets", "reading", name)
			draft := filepath.Join(dir, "draft.yaml")
			frozen := filepath.Join(dir, "contract.json")
			out := filepath.Join(dir, "handoff")
			src := read(base + "-draft.yaml")
			if err := os.WriteFile(draft, src, 0600); err != nil {
				t.Fatal(err)
			}
			if err := designCommand([]string{"--seal-requirements", base + "-requirements.yaml", frozen}); err != nil {
				t.Fatal(err)
			}
			if err := designCommand([]string{"--deliver", "--requirements", frozen, draft, out}); err == nil || !strings.Contains(err.Error(), "missing_edge") {
				t.Fatalf("expected missing edge, got %v", err)
			}
			current := filepath.Join(out, "current.json")
			if _, err := os.Stat(current); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected publication: %v", err)
			}
			if err := designCommand([]string{"--deliver", "--requirements", frozen, "--repair-missing", draft, out}); err != nil {
				t.Fatal(err)
			}
			var snap delivery.Snapshot
			if err := json.Unmarshal(read(current), &snap); err != nil {
				t.Fatal(err)
			}
			rev := filepath.Join(out, snap.Revision)
			var check delivery.RequirementCheck
			if err := json.Unmarshal(read(filepath.Join(rev, "requirements.json")), &check); err != nil {
				t.Fatal(err)
			}
			if check.Report.Matched != 5 || check.Report.Required != 5 || len(check.Repaired) != 1 {
				t.Fatalf("unexpected result: %v %v", check.Report, check.Repaired)
			}
			if !bytes.Equal(src, read(draft)) {
				t.Fatal("the draft was modified")
			}
			if !bytes.Equal(read(base+".isotopo.json"), read(filepath.Join(rev, "project.isotopo.json"))) {
				t.Fatal("the published project no longer matches the repaired draft")
			}
			for _, f := range []string{"read.html", "details.md", "coverage.json", "detail-001.svg", "topology.svg", "plan.svg"} {
				if len(read(filepath.Join(rev, f))) == 0 {
					t.Fatalf("empty file %s", f)
				}
			}
		})
	}
}
