package diagnostics_test

import (
	"reflect"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

func TestIssueClassificationKeepsDistinctMatchingContracts(t *testing.T) {
	warning := model.Issue{Severity: model.SeverityWarning, Path: "nodes.a", Message: "same diagnostic"}
	failure := warning
	failure.Severity = model.SeverityError
	before := []model.Issue{warning, warning, failure}
	original := append([]model.Issue(nil), before...)
	after := []model.Issue{failure}
	diff := diagnostics.DiffIssues(before, after)
	// DiffIssues is a multiset comparison of path/message, ignoring severity.
	if len(diff.Remained) != 1 || len(diff.Fixed) != 2 || len(diff.New) != 0 {
		t.Fatalf("changed diff matching: %+v", diff)
	}
	marked := diagnostics.MarkRepairable(before, after)
	// Repairability is severity/path/message membership, not occurrence counting.
	if !marked[0].Repairable || !marked[1].Repairable || marked[2].Repairable {
		t.Fatalf("changed repairability matching: %+v", marked)
	}
	if !reflect.DeepEqual(before, original) {
		t.Fatal("classification mutated its input")
	}
	marked = diagnostics.MarkRepairable([]model.Issue{warning, warning}, []model.Issue{warning})
	if marked[0].Repairable || marked[1].Repairable {
		t.Fatal("duplicate issue membership changed")
	}
	warning.Repairable = true
	marked = diagnostics.MarkRepairable([]model.Issue{warning}, []model.Issue{warning})
	if !marked[0].Repairable {
		t.Fatal("existing repairability flag was cleared")
	}
	if diagnostics.MarkRepairable(nil, nil) == nil {
		t.Fatal("empty result must retain its non-nil slice contract")
	}
}
