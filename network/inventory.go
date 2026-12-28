// Package network describes physical rack positions and point-to-point cabling.
// Port names refer to hardware, independently of where an edge is drawn.
package network

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Inventory is a single, versioned physical installation. Root is the device
// whose connectivity is tested, normally the gateway.
type Inventory struct {
	Version int      `json:"version"`
	Root    string   `json:"root"`
	Racks   []Rack   `json:"racks"`
	Devices []Device `json:"devices"`
	Cables  []Cable  `json:"cables"`
}

type Rack struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Units int    `json:"units"`
}

// Device occupies [U, U+Height) counting up from the bottom. Only switches
// and routers forward between arbitrary ports. Panels forward only via Pairs.
type Device struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Kind   string     `json:"kind"`
	Rack   string     `json:"rack"`
	U      int        `json:"u"`
	Height int        `json:"height"`
	Ports  []string   `json:"ports"`
	Pairs  [][]string `json:"pairs,omitempty" yaml:"pairs,omitempty"`
	Domain string     `json:"domain,omitempty" yaml:"domain,omitempty"`
}

// Cable endpoints have the form device:port. Endpoint order is stable for review.
type Cable struct {
	ID     string `json:"id"`
	A      string `json:"a"`
	B      string `json:"b"`
	Medium string `json:"medium"`
	Domain string `json:"domain,omitempty" yaml:"domain,omitempty"`
}

const MaxBytes = 4 << 20

// Parse reads exactly one inventory and rejects unknown fields.
func Parse(data []byte) (*Inventory, error) {
	if len(data) > MaxBytes {
		return nil, errors.New("inventory exceeds 4 MiB")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var inv Inventory
	if err := dec.Decode(&inv); err != nil {
		return nil, fmt.Errorf("inventory: %w", err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("expected one inventory document")
	}
	if err := inv.Validate(); err != nil {
		return nil, err
	}
	return &inv, nil
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,47}$`)
var portName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/:-]{0,47}$`)

func label(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= 80 && strings.IndexFunc(s, unicode.IsControl) < 0
}

func (inv *Inventory) Validate() error {
	if inv == nil || inv.Version != 1 {
		return errors.New("expected physical inventory version 1")
	}
	if len(inv.Racks) < 1 || len(inv.Racks) > 64 || len(inv.Devices) > 512 || len(inv.Cables) > 4096 {
		return errors.New("expected 1–64 racks, at most 512 devices and 4096 cables")
	}
	racks := map[string][]string{}
	for _, r := range inv.Racks {
		if !identifier.MatchString(r.ID) || racks[r.ID] != nil || !label(r.Name) || r.Units < 1 || r.Units > 60 {
			return fmt.Errorf("rack %q: check unique id, name and units (1–60)", r.ID)
		}
		racks[r.ID] = make([]string, r.Units+1)
	}
	devices := map[string]string{}
	ports := map[string]string{}
	for _, d := range inv.Devices {
		if !identifier.MatchString(d.ID) || devices[d.ID] != "" || !label(d.Name) || (d.Domain != "" && !identifier.MatchString(d.Domain)) {
			return fmt.Errorf("device %q: check unique id, name and domain", d.ID)
		}
		switch d.Kind {
		case "switch", "router", "panel", "server", "storage", "appliance":
		default:
			return fmt.Errorf("device %s: unknown kind %q", d.ID, d.Kind)
		}
		devices[d.ID] = d.Kind
		slots := racks[d.Rack]
		if d.U < 1 || d.U >= len(slots) || d.Height < 1 || d.Height > len(slots)-d.U {
			return fmt.Errorf("device %s: outside rack %s at U%d", d.ID, d.Rack, d.U)
		}
		for i := d.U; i < d.U+d.Height; i++ {
			if slots[i] != "" {
				return fmt.Errorf("%s and %s overlap in %s U%d", d.ID, slots[i], d.Rack, i)
			}
			slots[i] = d.ID
		}
		if len(d.Ports) == 0 || len(d.Ports) > 512 {
			return fmt.Errorf("device %s: expected 1–512 ports", d.ID)
		}
		for _, p := range d.Ports {
			key := d.ID + ":" + p
			if _, ok := ports[key]; ok || !portName.MatchString(p) {
				return fmt.Errorf("duplicate or invalid port %q", key)
			}
			ports[key] = ""
		}
		paired := map[string]bool{}
		for _, pair := range d.Pairs {
			if d.Kind != "panel" || len(pair) != 2 {
				return fmt.Errorf("device %s: pairs require a panel and two port names", d.ID)
			}
			for _, p := range pair {
				if _, ok := ports[d.ID+":"+p]; !ok || paired[p] {
					return fmt.Errorf("panel %s: invalid or repeated port %s", d.ID, p)
				}
				paired[p] = true
			}
		}
		if d.Kind == "panel" && len(paired) != len(d.Ports) {
			return fmt.Errorf("panel %s: pair every front and rear port", d.ID)
		}
	}
	if devices[inv.Root] != "router" && devices[inv.Root] != "switch" {
		return errors.New("root must identify an existing router or switch")
	}
	cables := map[string]bool{}
	for _, c := range inv.Cables {
		if !identifier.MatchString(c.ID) || cables[c.ID] || !label(c.Medium) || (c.Domain != "" && !identifier.MatchString(c.Domain)) {
			return fmt.Errorf("cable %q: check unique id, medium and domain", c.ID)
		}
		cables[c.ID] = true
		if Owner(c.A) == Owner(c.B) {
			return fmt.Errorf("%s: ends must belong to different devices", c.ID)
		}
		for _, end := range []string{c.A, c.B} {
			prev, ok := ports[end]
			if !ok {
				return fmt.Errorf("%s: unknown port %s", c.ID, end)
			}
			if prev != "" {
				return fmt.Errorf("%s: port %s occupied by %s", c.ID, end, prev)
			}
			ports[end] = c.ID
		}
	}
	return nil
}

// Owner returns the device part of an endpoint, preserving colons in port names.
func Owner(endpoint string) string { id, _, _ := strings.Cut(endpoint, ":"); return id }
