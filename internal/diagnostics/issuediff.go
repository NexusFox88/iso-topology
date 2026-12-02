package diagnostics

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// IssueDiff summarises what changed between two Validate calls.
type IssueDiff struct {
	Fixed    []model.Issue `json:"fixed"`    // in before, not in after
	New      []model.Issue `json:"new"`      // in after, not in before
	Remained []model.Issue `json:"remained"` // in both
}

// DiffIssues compares two issue lists (before and after an edit).
// Issues are matched by (Path, Message) pair.
func DiffIssues(before, after []model.Issue) IssueDiff {
	type key struct{ path, msg string }
	beforeSet := map[key][]model.Issue{}
	for _, iss := range before {
		k := key{iss.Path, iss.Message}
		beforeSet[k] = append(beforeSet[k], iss)
	}
	afterSet := map[key][]model.Issue{}
	for _, iss := range after {
		k := key{iss.Path, iss.Message}
		afterSet[k] = append(afterSet[k], iss)
	}

	var diff IssueDiff

	// Remained and Fixed: iterate before
	for k, bList := range beforeSet {
		aList := afterSet[k]
		// matched count
		matched := len(bList)
		if len(aList) < matched {
			matched = len(aList)
		}
		diff.Remained = append(diff.Remained, bList[:matched]...)
		if len(bList) > matched {
			diff.Fixed = append(diff.Fixed, bList[matched:]...)
		}
	}

	// New: in after but not before (or more occurrences)
	for k, aList := range afterSet {
		bList := beforeSet[k]
		if len(aList) > len(bList) {
			diff.New = append(diff.New, aList[len(bList):]...)
		}
	}

	return diff
}

// MarkRepairable flags every issue in `before` that no longer appears in
// `after` (the validation of a repaired clone) as auto-repairable, so agents
// and humans can tell "this warning will be fixed by `isotopo repair --write`
// (and is already auto-fixed at render time)" apart from issues that need a
// hand edit. Matching is exact on severity+path+message.
func MarkRepairable(before, after []model.Issue) []model.Issue {
	remaining := make(map[string]bool, len(after))
	for _, is := range after {
		remaining[issueKey(is)] = true
	}
	out := make([]model.Issue, len(before))
	for i, is := range before {
		if !remaining[issueKey(is)] {
			is.Repairable = true
		}
		out[i] = is
	}
	return out
}

func issueKey(is model.Issue) string {
	return string(is.Severity) + "\x00" + is.Path + "\x00" + is.Message
}
