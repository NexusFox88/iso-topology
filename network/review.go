package network

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Move is a ticket from the trusted base, specifying exactly one changed plug.
type Move struct {
	Cable string `json:"cable"`
	From  string `json:"from"`
	To    string `json:"to"`
}

// Propose replaces only the endpoint token. Reject aliases, folded values and
// implicit conversions instead of reformatting the operator's file.
func Propose(src []byte, m Move) ([]byte, error) {
	inv, err := Parse(src)
	if err != nil {
		return nil, err
	}
	expected, err := inv.moved(m)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err = yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	field := func(n *yaml.Node, k string) *yaml.Node {
		if n != nil && n.Kind == yaml.MappingNode {
			for i := 0; i < len(n.Content); i += 2 {
				if n.Content[i].Value == k {
					return n.Content[i+1]
				}
			}
		}
		return nil
	}
	list := field(doc.Content[0], "cables")
	if list == nil || list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("write cables as a literal list before editing")
	}
	for i, c := range inv.Cables {
		if c.ID != m.Cable {
			continue
		}
		side := "a"
		if c.B == m.From {
			side = "b"
		}
		v := field(list.Content[i], side)
		if v == nil || v.Kind != yaml.ScalarNode || v.Anchor != "" || v.Tag != "!!str" {
			break
		}
		lines := bytes.SplitAfter(src, []byte("\n"))
		if v.Line < 1 || v.Line > len(lines) {
			break
		}
		line := []rune(string(lines[v.Line-1]))
		pos := v.Column - 1
		if v.Style == yaml.DoubleQuotedStyle || v.Style == yaml.SingleQuotedStyle {
			pos++
		} else if v.Style != 0 {
			break
		}
		if pos < 0 || pos+len(m.From) > len(line) || string(line[pos:pos+len(m.From)]) != m.From {
			break
		}
		lines[v.Line-1] = []byte(string(line[:pos]) + m.To + string(line[pos+len(m.From):]))
		out := bytes.Join(lines, nil)
		actual, err := Parse(out)
		if err == nil && reflect.DeepEqual(expected, actual) {
			return out, nil
		}
		break
	}
	return nil, fmt.Errorf("cannot safely replace %s; use a literal endpoint", m.From)
}

func (inv *Inventory) moved(m Move) (*Inventory, error) {
	if m.From == m.To {
		return nil, fmt.Errorf("ticket must change a port")
	}
	next := *inv
	next.Cables = slices.Clone(inv.Cables)
	for i := range next.Cables {
		c := &next.Cables[i]
		if c.ID != m.Cable {
			continue
		}
		switch m.From {
		case c.A:
			c.A = m.To
		case c.B:
			c.B = m.To
		default:
			return nil, fmt.Errorf("%s: expected an end at %s", m.Cable, m.From)
		}
		return &next, next.Validate()
	}
	return nil, fmt.Errorf("unknown cable %q", m.Cable)
}

// Verify compares the complete parsed inventory, including equipment positions,
// against a single authorized move. Formatting and comments are immaterial.
func (inv *Inventory) Verify(candidate *Inventory, m Move) error {
	if err := inv.Validate(); err != nil {
		return err
	}
	if err := candidate.Validate(); err != nil {
		return err
	}
	want, err := inv.moved(m)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(want, candidate) {
		return fmt.Errorf("expected only %s: %s → %s; check both ends, cable metadata, equipment and rack positions", m.Cable, m.From, m.To)
	}
	return nil
}

// Schedule returns spreadsheet-safe CSV with the lower U and port at each end.
func (inv *Inventory) Schedule() ([]byte, error) {
	if err := inv.Validate(); err != nil {
		return nil, err
	}
	devices := map[string]Device{}
	for _, d := range inv.Devices {
		devices[d.ID] = d
	}
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	w.Write([]string{"Cable", "Medium", "Rack A", "U A", "Device A", "Port A", "Rack B", "U B", "Device B", "Port B", "Domain"})
	for _, c := range inv.Cables {
		row := []string{c.ID, c.Medium}
		for _, end := range []string{c.A, c.B} {
			id, port, _ := strings.Cut(end, ":")
			d := devices[id]
			row = append(row, d.Rack, strconv.Itoa(d.U), id, port)
		}
		row = append(row, c.Domain)
		for i, s := range row {
			if v := strings.TrimSpace(s); v != "" && strings.ContainsRune("=+-@", rune(v[0])) {
				row[i] = "'" + s
			}
		}
		w.Write(row)
	}
	w.Flush()
	return b.Bytes(), w.Error()
}
