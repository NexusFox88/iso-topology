package style

import (
	"encoding/json"
	"testing"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

func TestDesignProfileDoesNotMutateBuiltinOrAuthoredTheme(t *testing.T) {
	reference := &model.Document{Theme: &model.Theme{Use: "technical"}}
	ResolveThemeUse(reference)
	before, _ := json.Marshal(reference.Theme)
	doc := &model.Document{}
	ApplyDesignProfile(doc)
	if *doc.Theme.Text.Size != 20 {
		t.Fatal("new diagram profile missing")
	}
	other := &model.Document{Theme: &model.Theme{Use: "technical"}}
	ResolveThemeUse(other)
	after, _ := json.Marshal(other.Theme)
	if string(before) != string(after) {
		t.Fatal("new diagram defaults polluted shared theme")
	}
	ApplyDesignProfile(reference)
	after, _ = json.Marshal(reference.Theme)
	if string(before) != string(after) {
		t.Fatal("explicit theme overwritten")
	}
}
