package yamledit

import (
	"strings"
	"testing"
)

func TestScalarEditKeepsCommentAndLineEndings(t *testing.T) {
	for _, old := range []string{"API", "C#4", "Tenant's API", `'it''s #1'`, `"say \" #1"`, `"notes: |"`, "标签"} {
		for _, eol := range []string{"\n", "\r\n"} {
			prefix := "parts:" + eol + "  - id: gateway" + eol + "    label:  "
			suffix := " \t # 备注 #1 {ticket}: |" + eol + "    shape: rectangle" + eol
			src := prefix + old + suffix
			got, ok := SetField(src, 1, []string{"label"}, "Proxy")
			if !ok || got != prefix+"Proxy"+suffix {
				t.Errorf("editing %q got %q", old, got)
			}
		}
	}
}

func TestScalarEditPreservesSiblings(t *testing.T) {
	for _, tc := range []struct{ line, key, value, want string }{
		{"  - from: api   # upstream", "from", "web", "  - from: web   # upstream"},
		{"  - id: a\r\n    label: Original # keep", "label", "", "  - id: a\r\n    # keep"},
		{"  - id: a\r\n    label: Original", "label", "", "  - id: a"},
		{"  - id: a\r\n    label: |-\r\n      Hello", "label", "New", "  - id: a\r\n    label: New"},
		{"  - id: a\r\n    label: # empty", "label", "New", "  - id: a\r\n    label: New # empty"},
		{"  - id: a\r\n    style: # palette\r\n      width: 2 # px", "style.width", "4", "  - id: a\r\n    style: # palette\r\n      width: 4 # px"},
		{"  - id: a", "label", "New", "  - id: a\r\n    label: New"},
		{"  - id: a", "style.width", "4", "  - id: a\r\n    style: { width: 4 }"},
	} {
		end := "\r\n    shape: rectangle\r\n"
		got, ok := SetFieldRaw(tc.line+end, 0, strings.Split(tc.key, "."), tc.value)
		if !ok || got != tc.want+end {
			t.Errorf("%q got %q, want %q", tc.line, got, tc.want+end)
		}
	}
}

func TestCommentOnIDDoesNotBecomeAnInlineMap(t *testing.T) {
	src := "  - id: api # {team} owns this service\n    label: Old # keep\n"
	got, ok := SetField(src, FindPartIDLine(src, "api"), []string{"label"}, "New")
	if !ok || got != strings.Replace(src, "Old", "New", 1) {
		t.Fatalf("edited %q", got)
	}
}

func TestFlowFieldCommentIsNotPartOfValue(t *testing.T) {
	for _, body := range []string{
		"  - { id: a, style: { width: 2 }, label: \"} #1\" }",
		"  - { id: a, style: { width: 2 }, label: Tenant's API }",
		"  - id: a\r\n    style: { width: 2 }",
	} {
		const suffix = "  # keep {rough dimensions}\r\n"
		got, ok := SetFieldRaw(body+suffix, 0, []string{"style", "width"}, "3")
		if !ok || got != strings.Replace(body, "width: 2", "width: 3", 1)+suffix {
			t.Fatalf("changed comment or unrelated field in %q", got)
		}
	}
}
