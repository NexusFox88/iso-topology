package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNetworkCLI(t *testing.T) {
	const src = "../../network/testdata/office.yaml"
	run := func(ok bool, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := networkCommand(args, &out); (err == nil) != ok {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	if !strings.Contains(run(true, "schedule", src), "C17,Cat6A,A,37,access_a,A08,") {
		t.Error("missing jack")
	}
	if !strings.Contains(run(true, "impact", src, "device:access_a"), `"status": "lost"`) {
		t.Error("missing outage")
	}
	run(false, "impact", src, "cable:missing")
	p := filepath.Join(t.TempDir(), "next.yaml")
	for _, port := range []string{"B07", "B08"} {
		data := run(true, "move", src, "C17", "access_a:A08", "access_b:"+port)
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		run(port == "B08", "verify", src, p, "C17", "access_a:A08", "access_b:B08")
	}
}
