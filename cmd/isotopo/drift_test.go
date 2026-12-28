package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDriftExitStatus(t *testing.T) {
	root := t.TempDir()
	save := func(name, s string) string {
		file := filepath.Join(root, name)
		if err := os.WriteFile(file, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	diagram := "../../docs/assets/checkout-views/payments.yaml"
	rule := save("map.yaml", "version: 1\nbind:\n  k8s/Service/core/api: api\n  tf/aws_db_instance.orders: orders\n")
	manifest := "apiVersion: v1\nkind: Service\nmetadata: {name: api, namespace: core}\n"
	cluster := save("cluster.yaml", manifest)
	plan := save("show.json", `{"format_version":"1.2","values":{"root_module":{"resources":[{"mode":"managed","address":"aws_db_instance.orders","values":{"secret":"secretvalue"}}]}}}`)
	run := func(want int) {
		var buf bytes.Buffer
		code, err := driftCommand([]string{diagram, rule, "--kubernetes", cluster, "--terraform", plan}, &buf)
		if code != want || (err != nil) != (want == 2) || strings.Contains(buf.String(), "secretvalue") {
			t.Fatalf("want %d, got %d, %s, %v", want, code, buf.String(), err)
		}
	}
	run(0)
	save("cluster.yaml", manifest+"---\n"+strings.Replace(manifest, "name: api", "name: redis", 1))
	run(1)
	save("show.json", "invalid")
	run(2)
}
