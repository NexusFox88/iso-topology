package meshasset

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestAssetRecipeIsPortableInertMetadata(t *testing.T) {
	a, err := NewAsset(fixture(t), "Custom", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := a.Decode(Limits{})
	// Deliberately invalid executable text: restoring geometry must never run it.
	a.Recipe = &RecipeSource{Format: RecipeFormat, Code: "this is not executable modeling syntax", Brief: "A layered cache", RuntimeSHA256: strings.Repeat("a", 64)}
	data, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var saved Asset
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	after, err := saved.Decode(Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if *saved.Recipe != *a.Recipe || saved.ID() != a.ID() || before.SHA256 != after.SHA256 {
		t.Fatal("recipe round trip changed geometry or lost source")
	}
}

func TestAssetRecipeRejectsMalformedMetadata(t *testing.T) {
	a, err := NewAsset(fixture(t), "", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	valid := RecipeSource{Format: RecipeFormat, Code: "body = box(1, 1, 1)", RuntimeSHA256: strings.Repeat("b", 64)}
	cases := []RecipeSource{valid, valid, valid, valid, valid, valid}
	cases[0].Format = "unknown"
	cases[1].Code = ""
	cases[2].Code = strings.Repeat("x", MaxRecipeBytes+1)
	cases[3].Brief = string([]byte{0xff})
	cases[4].RuntimeSHA256 = "short"
	cases[5].Brief = strings.Repeat("x", MaxRecipeBriefBytes+1)
	for _, source := range cases {
		a.Recipe = &source
		if _, err := a.Decode(Limits{}); err == nil {
			t.Fatal("accepted invalid recipe metadata")
		}
	}
}

func TestAssetRecipeLibraryBudget(t *testing.T) {
	lib := Library{}
	count := MaxLibraryRecipeBytes / MaxRecipeBytes
	for i := 0; i <= count; i++ {
		data := rewrite(t, fixture(t), func(j map[string]any) { j["asset"].(map[string]any)["generator"] = fmt.Sprint("recipe-budget-", i) })
		a, err := NewAsset(data, "", Limits{})
		if err != nil {
			t.Fatal(err)
		}
		a.Recipe = &RecipeSource{Format: RecipeFormat, Code: strings.Repeat("#", MaxRecipeBytes), RuntimeSHA256: strings.Repeat("c", 64)}
		lib[a.ID()] = a
		if i == count-1 {
			if _, err = lib.Decode(Limits{}); err != nil {
				t.Fatal("valid aggregate rejected", err)
			}
		}
	}
	if _, err := lib.Decode(Limits{}); err == nil || !strings.Contains(err.Error(), "recipe byte limit") {
		t.Fatalf("unbounded library recipes: %v", err)
	}
}
