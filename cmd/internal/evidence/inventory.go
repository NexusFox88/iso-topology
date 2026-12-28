// Package evidence extracts only object identities from local deployment files.
// Values, environment variables and credentials do not belong in reports.
package evidence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

type Inventory struct {
	resources map[string]bool
	skipped   int
}

func (i *Inventory) add(id string) error {
	if i.resources == nil {
		i.resources = map[string]bool{}
	}
	if id == "" || strings.IndexFunc(id, unicode.IsControl) >= 0 || len(id) > 1024 {
		return errors.New("invalid or oversized resource identity")
	}
	if i.resources[id] {
		return fmt.Errorf("duplicate resource %q", id)
	}
	i.resources[id] = true
	return nil
}

type manifest struct {
	Version  string `yaml:"apiVersion"`
	Kind     string
	Metadata struct{ Name, Namespace string }
	Items    []manifest
}

var k8sName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)

func (i *Inventory) kube(m manifest) error {
	switch m.Version + "/" + m.Kind {
	case "v1/List":
		for _, item := range m.Items {
			if err := i.kube(item); err != nil {
				return err
			}
		}
		return nil
	case "v1/Service", "apps/v1/Deployment", "apps/v1/StatefulSet", "apps/v1/DaemonSet", "networking.k8s.io/v1/Ingress", "batch/v1/Job", "batch/v1/CronJob":
	default:
		if m.Kind == "" || m.Version == "" {
			return errors.New("expected Kubernetes apiVersion and kind")
		}
		i.skipped++
		return nil
	}
	ns := m.Metadata.Namespace
	if ns == "" {
		ns = "default"
	}
	if !k8sName.MatchString(ns) || !k8sName.MatchString(m.Metadata.Name) {
		return fmt.Errorf("%s requires a concrete metadata.name and namespace", m.Kind)
	}
	return i.add("k8s/" + m.Kind + "/" + ns + "/" + m.Metadata.Name)
}

// Kubernetes accepts a rendered manifest stream. Mask decoder errors because
// they can contain scalar values from unrelated configuration.
func (i *Inventory) Kubernetes(data []byte) error {
	d := yaml.NewDecoder(bytes.NewReader(data))
	prior := len(i.resources)
	for n := 1; ; n++ {
		var m *manifest
		err := d.Decode(&m)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("cannot read Kubernetes document %d", n)
		}
		if m != nil {
			if err = i.kube(*m); err != nil {
				return err
			}
		}
	}
	if len(i.resources) == prior {
		return errors.New("no supported Kubernetes resources in input")
	}
	return nil
}

type module struct {
	Resources []struct{ Mode, Address string }
	Children  []module `json:"child_modules"`
}
type values struct {
	Root *module `json:"root_module"`
}

func (i *Inventory) collect(m module) error {
	for _, r := range m.Resources {
		switch r.Mode {
		case "data":
			i.skipped++
		case "managed":
			if r.Address == "" {
				return errors.New("missing managed resource address")
			}
			if err := i.add("tf/" + r.Address); err != nil {
				return err
			}
		default:
			return errors.New("unsupported Terraform resource mode")
		}
	}
	for _, child := range m.Children {
		if err := i.collect(child); err != nil {
			return err
		}
	}
	return nil
}

var terraformVersion = regexp.MustCompile(`^1\.[0-9]+$`)

// Terraform reads the values representation of terraform show -json. A plan
// uses planned_values, never prior_state or the set of changed objects.
func (i *Inventory) Terraform(data []byte) error {
	var raw struct {
		Version  string  `json:"format_version"`
		Planned  *values `json:"planned_values"`
		State    *values `json:"values"`
		Errored  bool    `json:"errored"`
		Complete *bool   `json:"complete"`
	}
	if json.Unmarshal(data, &raw) != nil || !terraformVersion.MatchString(raw.Version) || raw.Errored || (raw.Complete != nil && !*raw.Complete) {
		return errors.New("expected a complete Terraform format 1.x plan or state in JSON")
	}
	if (raw.Planned == nil) == (raw.State == nil) {
		return errors.New("expected exactly one of planned_values or values")
	}
	v := raw.Planned
	if v == nil {
		v = raw.State
	}
	if v.Root == nil {
		return errors.New("missing Terraform root_module")
	}
	return i.collect(*v.Root)
}
