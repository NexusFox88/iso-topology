package evidence

import (
	"encoding/json"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

const diagram = `nodes:
  scene:
    shape: composite
    parts:
      - {id: api, shape: rectangle}
      - {id: store, shape: cylinder}
`
const kube = `apiVersion: v1
kind: Service
metadata: {name: api, namespace: orders}
---
apiVersion: v1
kind: List
items:
  - {apiVersion: apps/v1, kind: Deployment, metadata: {name: app}}
  - {apiVersion: v1, kind: Secret, stringData: {password: do-not-print}}
`
const tf = `{"format_version":"1.2","planned_values":{"root_module":{
 "resources":[{"mode":"data","address":"data.aws_region.current"}],
 "child_modules":[{"address":"module.data","resources":[
 {"address":"module.data.aws_db_instance.db[0]","mode":"managed","values":{"password":"do-not-print"}}
 ]}]}}, "prior_state":{"values":{"root_module":{"resources":[{"mode":"managed","address":"old"}]}}}}`
const rules = `version: 1
bind:
  k8s/Service/orders/api: api
  k8s/Deployment/default/app: api
  tf/module.data.aws_db_instance.db[0]: store
`

func TestIdentityOnly(t *testing.T) {
	var i Inventory
	if err := i.Kubernetes([]byte(kube)); err != nil {
		t.Fatal(err)
	}
	if err := i.Terraform([]byte(tf)); err != nil {
		t.Fatal(err)
	}
	doc, err := iso.Parse([]byte(diagram))
	if err != nil {
		t.Fatal(err)
	}
	scene, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: diagram, State: scene.State})
	for _, src := range [][]byte{[]byte(diagram), p} {
		r, err := i.Check([]byte(rules), src)
		if err != nil || r.Status != "pass" || r.Matched != 3 || r.Skipped != 2 {
			t.Fatal(r, err)
		}
	}
	if err := i.Kubernetes([]byte("apiVersion: v1\nkind: Service\nmetadata: {name: redis}")); err != nil {
		t.Fatal(err)
	}
	r, err := i.Check([]byte(rules), []byte(diagram))
	if err != nil || len(r.Findings) != 1 || r.Findings[0].Resource != "k8s/Service/default/redis" || r.Findings[0].Problem != "unmapped" {
		t.Fatal(r, err)
	}
	r, err = i.Check([]byte(rules+"  k8s/Service/default/redis: cache\n"), []byte(diagram))
	if err != nil || r.Findings[0].Problem != "missing_or_ambiguous_part" {
		t.Fatal(r, err)
	}
	r, err = i.Check([]byte(rules+"ignore: {k8s/Service/default/redis: Separate environment}"), []byte(diagram))
	if err != nil || r.Status != "pass" || r.Ignored != 1 {
		t.Fatal(r, err)
	}
	if err = i.Kubernetes([]byte(kube)); err == nil {
		t.Fatal("duplicate identity")
	}
}

func TestMalformedEvidence(t *testing.T) {
	var i Inventory
	for _, bad := range []string{"", "apiVersion: v1\nkind: Service", "kind: ConfigMap\napiVersion: v1", "metadata: {name: [do-not-print]}", "---\napiVersion: v1\nkind: Service\nmetadata: {name: a, name: b}"} {
		if err := i.Kubernetes([]byte(bad)); err == nil || strings.Contains(err.Error(), "do-not-print") {
			t.Errorf("bad manifest accepted or disclosed: %v", err)
		}
	}
	for _, bad := range []string{"", strings.Replace(tf, "1.2", "2.0", 1), strings.Replace(tf, `"prior_state"`, `"complete":false,"prior_state"`, 1), strings.Replace(tf, `"prior_state"`, `"errored":true,"prior_state"`, 1), `{"format_version":"1.2","values":{}}`} {
		if err := i.Terraform([]byte(bad)); err == nil {
			t.Error("invalid plan accepted")
		}
	}
	if err := i.Terraform([]byte(strings.Replace(tf, "planned_values", "values", 1))); err != nil {
		t.Fatal(err)
	}
	r, err := i.Check([]byte(rules), []byte(diagram))
	if err != nil || len(r.Findings) != 2 || r.Findings[0].Problem != "missing_resource" {
		t.Fatal(r, err)
	}
	for _, bad := range []string{"version: 2", "version: 1\nother: true", rules + "ignore: {k8s/Service/orders/api: excluded}", rules + "ignore: {obsolete: ''}"} {
		if _, err := i.Check([]byte(bad), []byte(diagram)); err == nil {
			t.Error("invalid rules accepted")
		}
	}
}
