package editing

import "testing"

func TestPlainLabelPatch(t *testing.T) {
	for _, tc := range []struct{ old, value, expected string }{
		{"Old name", "编辑 图", "编辑 图"},
		{"Old name", "a: b", `"a: b"`},
		{"Old name", "A # comment", `"A # comment"`},
		{`"Old name"`, "New name", `"New name"`},
		{"Old name", "New name ", `"New name "`},
		{"Old name", "2026-01-01", `"2026-01-01"`},
	} {
		op := EditOp{Kind: "set-field", Fields: map[string]string{"label": tc.value}}
		wrap := func(s string) string { return "# unchanged\r\n  label: " + s + "\r\n  id: keep\r\n" }
		got := PreservePlainLabel(wrap(tc.old), []byte(wrap(`"`+tc.value+`"`)), op)
		if string(got) != wrap(tc.expected) {
			t.Errorf("label %q: %q", tc.value, got)
		}
	}
}

func TestPlainLabelWithInlineNote(t *testing.T) {
	op := EditOp{Kind: "set-field", Fields: map[string]string{"label": "C17 · B08"}}
	prefix := "    label:  "
	suffix := " \t# 工单 {C17}\r\n"
	old := prefix + "C17 · A08" + suffix
	edited := []byte(prefix + `"C17 · B08"` + suffix)
	if got := string(PreservePlainLabel(old, edited, op)); got != prefix+"C17 · B08"+suffix {
		t.Fatal(got)
	}
	for _, src := range []string{prefix + `"C17 · A08"` + suffix, prefix + "C17 · A08 # different\r\n"} {
		if got := string(PreservePlainLabel(src, edited, op)); got != string(edited) {
			t.Fatal(got)
		}
	}
}
