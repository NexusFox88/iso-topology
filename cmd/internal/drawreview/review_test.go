package drawreview

import (
	"os"
	"strings"
	"testing"
)

func TestQueue(t *testing.T) {
	read := func(s string) string {
		b, err := os.ReadFile("../../../integrations/drawio-review/example/" + s + ".drawio")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	before, after := read("before"), read("queued")
	for _, x := range []struct{ name, find, replace, want string }{
		{"success", "", "", "pass"},
		{"one pixel", `x="480"`, `x="481"`, "violation"},
		{"rewire", `target="worker"`, `target="db"`, "violation"},
		{"unrelated edge", `target="db"`, `target="api"`, "violation"},
		{"parallel", "</root>", `<mxCell id="another" parent="1" edge="1" source="api" target="queue"/></root>`, "violation"},
		{"duplicate", `id="worker"`, `id="api"`, "unverified"},
		{"missing target", `target="worker"`, `target="unknown"`, "unverified"},
		{"nested", `vertex="1" parent="1"`, `vertex="1" parent="worker"`, "unverified"},
		{"bad geometry", `x="480"`, `x="NaN"`, "unverified"},
		{"compressed", "<mxGraphModel>", "abc<mxGraphModel>", "unverified"},
		{"rotation", "rounded=1", "rotation=90", "unverified"},
		{"point", "</mxCell>", `<mxPoint/></mxCell>`, "unverified"},
		{"second page", "</mxfile>", "<diagram/></mxfile>", "unverified"},
	} {
		t.Run(x.name, func(t *testing.T) {
			r := Compare([]byte(before), []byte(strings.Replace(after, x.find, x.replace, 1)), []string{"api", "queue", "worker"})
			if r.Status != x.want {
				t.Fatal(r.String())
			}
		})
	}
}
