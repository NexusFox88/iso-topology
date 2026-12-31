package delivery

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/catalog"
	d "github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"gopkg.in/yaml.v3"
)

// Draft is supplied before drawing. Project persistence deliberately excludes
// the prompt. A seal detects accidental changes, it is not authentication.
type Draft struct {
	Brief          string `yaml:"brief" json:"brief"`
	d.Requirements `yaml:",inline"`
	Remove         []d.RequirementEdge `yaml:"remove,omitempty" json:"remove,omitempty"`
	RemoveNodes    []string            `yaml:"remove_nodes,omitempty" json:"remove_nodes,omitempty"`
	Relays         []string            `yaml:"relays,omitempty" json:"relays,omitempty"`
	Unresolved     []string            `yaml:"unresolved,omitempty" json:"unresolved,omitempty"`
}

type Contract struct {
	Removed   []d.RequirementEdge `json:"removed,omitempty"`
	Prior     string              `json:"previous_inventory_sha256,omitempty"`
	Version   int                 `json:"version"`
	Graph     d.Requirements      `json:"graph"`
	Parent    string              `json:"parent_sha256,omitempty"`
	History   string              `json:"history"`
	Inherited int                 `json:"inherited"`
	Evidence  d.BriefAudit        `json:"evidence"`
	Relays    []string            `json:"relays,omitempty"`
	Digest    string              `json:"digest"`
}

// The inventory is a separate assertion from an independently recognized
// transfer in the brief. Do not give a model's interpretation repair rights.
type Obligation struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	ClauseIDs []int  `json:"mentions,omitempty"`
}
type RequirementCheck struct {
	Obligations []Obligation        `json:"edge_origins"`
	Contract    Contract            `json:"contract"`
	Report      d.RequirementReport `json:"report"`
	Repaired    []int               `json:"repaired,omitempty"`
	Before      string              `json:"before_sha256,omitempty"`
}

func hashBytes(b []byte) string     { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (c Contract) checksum() string { c.Digest = ""; b, _ := json.Marshal(c); return hashBytes(b) }
func (c Contract) Validate() error {
	for _, cl := range c.Evidence.Clauses {
		if cl.Start < 0 || cl.End <= cl.Start || cl.End > c.Evidence.Bytes || len(cl.Digest) != 64 {
			return errors.New("invalid clause evidence")
		}
	}
	if c.Version != 1 || c.checksum() != c.Digest {
		return errors.New("requirements changed: seal the reviewed brief again")
	}
	if c.Inherited < 0 || c.Inherited > len(c.Graph.Edges) || len(c.Evidence.Unresolved) > 0 {
		return errors.New("unresolved requirements")
	}
	for _, span := range c.Evidence.Spans {
		if span.Start < 0 || span.End <= span.Start || span.End > c.Evidence.Bytes || span.Index < 0 || span.Index >= len(c.Graph.Edges) {
			return errors.New("invalid evidence range")
		}
		e := c.Graph.Edges[span.Index]
		if span.From != e.From || span.To != e.To {
			return errors.New("stale edge evidence")
		}
	}
	return c.Graph.Validate()
}
func decodeOne(data []byte, v any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("expected exactly one requirements document")
	}
	return nil
}

func ProjectContract(data []byte) (*Contract, error) {
	var p struct {
		Contract *Contract `json:"requirements"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	if p.Contract != nil {
		return p.Contract, p.Contract.Validate()
	}
	return nil, nil
}

func WithContract(data []byte, c *Contract) ([]byte, error) {
	if c == nil {
		return data, nil
	}
	if e := c.Validate(); e != nil {
		return nil, e
	}
	var p struct {
		iso.DesignProject
		Contract *Contract `json:"requirements"`
	}
	if e := json.Unmarshal(data, &p); e != nil {
		return nil, e
	}
	p.Contract = c
	return json.MarshalIndent(p, "", "  ")
}

func inherit(parent []byte, c *Contract) error {
	p, err := iso.ParseDesignProject(parent)
	if err != nil {
		return err
	}
	prev, err := ProjectContract(parent)
	if err != nil {
		return err
	}
	c.Parent = hashBytes(parent)
	if prev != nil {
		c.Prior = prev.Digest
		c.Graph = prev.Graph
		c.Relays = prev.Relays
		c.History = "inherited"
		if prev.History == "unknown" {
			c.History = "unknown"
		}
		return nil
	}
	// Legacy projects have no evidence of the original user's intent. Preserve
	// the stored inventory but label the historical coverage as unknown.
	c.History = "unknown"
	if p.Format != "yaml" && p.Format != "json" {
		return errors.New("cannot inherit requirements from this project format")
	}
	doc, err := input.Parse([]byte(p.Source))
	if err != nil {
		return err
	}
	if doc.Scene() == nil {
		return errors.New("previous project missing scene")
	}
	g := Inventory(doc)
	for _, n := range g.Nodes {
		c.Graph.Nodes = append(c.Graph.Nodes, d.RequirementNode{ID: n.ID, Parent: n.Parent, Label: n.Label})
	}
	for _, e := range g.Edges {
		c.Graph.Edges = append(c.Graph.Edges, d.RequirementEdge{From: e.From, To: e.To, Label: e.Label})
	}
	return nil
}

var qualifierToken = regexp.MustCompile(`[A-Za-z][A-Za-z0-9_.-]*`)
var numberedService = regexp.MustCompile(`^[A-Za-z]+[0-9]+$`)

// A diagram label may be more specific than the request, even when the
// source and inventory agree. Check qualifiers added to a literal role,
// not local IDs, translations, or existing names in an incremental edit.
func checkQualifiers(brief string, nodes []d.RequirementNode) error {
	lower := strings.ToLower(brief)
	for _, n := range nodes {
		label := strings.TrimSpace(n.Label)
		if label == "" || strings.Contains(lower, strings.ToLower(label)) {
			continue
		}
		for _, pos := range qualifierToken.FindAllStringIndex(label, -1) {
			word := label[pos[0]:pos[1]]
			if strings.Contains(lower, strings.ToLower(word)) {
				continue
			}
			rest := strings.Trim(label[:pos[0]]+label[pos[1]:], " ()（）[]_-·:/")
			if len([]rune(rest)) < 2 || !strings.Contains(lower, strings.ToLower(rest)) {
				continue
			}
			specific := numberedService.MatchString(word)
			if !specific && len(word) > 2 {
				for _, uri := range catalog.MatchIcon(word).Values {
					if strings.HasPrefix(uri, "iso://si/") || strings.HasPrefix(uri, "iso://brand/") {
						specific = true
						break
					}
				}
			}
			if specific {
				return fmt.Errorf("unresolved: role %q adds %q to %q without support in the brief. Keep the requested label or confirm the implementation", n.ID, word, rest)
			}
		}
	}
	return nil
}

func Seal(data, parent []byte) (Contract, error) {
	var draft Draft
	var c Contract
	if err := decodeOne(data, &draft); err != nil {
		return c, err
	}
	if strings.TrimSpace(draft.Brief) == "" {
		return c, errors.New("brief must contain the user's original request")
	}
	if len(draft.Unresolved) > 0 {
		return c, fmt.Errorf("unresolved: %v", draft.Unresolved)
	}
	c.Version = 1
	c.History = "new"
	if len(parent) > 0 {
		if err := inherit(parent, &c); err != nil {
			return c, err
		}
	}
	g := &c.Graph
	for _, edge := range draft.Remove {
		i := slices.Index(g.Edges, edge)
		if i < 0 {
			return c, fmt.Errorf("cannot remove unknown requirement %v", edge)
		}
		g.Edges = slices.Delete(g.Edges, i, i+1)
	}
	for _, id := range draft.RemoveNodes {
		i := slices.IndexFunc(g.Nodes, func(n d.RequirementNode) bool { return n.ID == id })
		if i < 0 {
			return c, fmt.Errorf("cannot remove unknown role %q", id)
		}
		g.Nodes = slices.Delete(g.Nodes, i, i+1)
		c.Relays = slices.DeleteFunc(c.Relays, func(s string) bool { return s == id })
	}
	c.Removed = draft.Remove
	c.Inherited = len(g.Edges)
	seen := map[string]bool{}
	for _, n := range draft.Nodes {
		if seen[n.ID] {
			return c, fmt.Errorf("duplicate role %q", n.ID)
		}
		seen[n.ID] = true
		i := slices.IndexFunc(g.Nodes, func(v d.RequirementNode) bool { return v.ID == n.ID })
		if i < 0 {
			g.Nodes = append(g.Nodes, n)
		} else {
			g.Nodes[i] = n
		}
	}
	g.Edges = append(g.Edges, draft.Edges...)
	for _, id := range draft.Relays {
		if !slices.ContainsFunc(g.Nodes, func(n d.RequirementNode) bool { return n.ID == id }) {
			return c, fmt.Errorf("unknown relay %q", id)
		}
		if !slices.Contains(c.Relays, id) {
			c.Relays = append(c.Relays, id)
		}
	}
	if err := g.Validate(); err != nil {
		return c, err
	}
	if len(parent) == 0 {
		if err := checkQualifiers(draft.Brief, draft.Nodes); err != nil {
			return c, err
		}
	}
	c.Evidence = d.AuditBrief(draft.Brief, g, draft.Remove...)
	if len(c.Evidence.Unresolved) > 0 {
		return c, fmt.Errorf("unresolved: %v", c.Evidence.Unresolved)
	}
	for _, e := range g.Edges {
		if e.Kind != "forbid" && e.Kind != "unreachable" {
			continue
		}
		for _, v := range g.Edges {
			if (v.Kind == "direct" || v.Kind == "") && e.From == v.From && e.To == v.To && (e.Label == "" || e.Label == v.Label) && e.Flow == v.Flow {
				return c, fmt.Errorf("conflicting requirements %s → %s", v.From, v.To)
			}
		}
	}
	c.Digest = c.checksum()
	return c, nil
}

func (c Contract) Check(doc *iso.Document) d.RequirementReport {
	r := d.CheckRequirements(c.Graph, doc)
	var relays []string
	for _, role := range c.Relays {
		relays = append(relays, r.Bindings[role])
	}
	r.Notices = d.RelayNotices(r.Flows, relays)
	return r
}

func (c Contract) Origins() []Obligation {
	out := make([]Obligation, len(c.Graph.Edges))
	counts := map[d.RequirementEdge]int{}
	explicit := c.authority()
	for i, e := range c.Graph.Edges {
		counts[e]++
		encoded, _ := json.Marshal(e)
		item := Obligation{ID: fmt.Sprintf("%s-%d", hashBytes(encoded)[:16], counts[e]), Source: "inventory"}
		switch {
		case i < c.Inherited:
			item.Source = "parent"
		case explicit[i]:
			item.Source = "brief"
		}
		for k, cl := range c.Evidence.Clauses {
			if slices.Contains(cl.Roles, model.EdgeEndpointBase(e.From)) || slices.Contains(cl.Roles, model.EdgeEndpointBase(e.To)) {
				item.ClauseIDs = append(item.ClauseIDs, k)
			}
		}
		out[i] = item
	}
	return out
}

func (c Contract) authority() map[int]bool {
	allowed := map[int]bool{}
	for i, e := range c.Graph.Edges {
		if i < c.Inherited {
			continue
		}
		for _, s := range c.Evidence.Spans {
			if s.Index == i && e.From == s.From && e.To == s.To {
				allowed[i] = true
			}
		}
	}
	return allowed
}

func (c Contract) Candidate(format string, src []byte, doc *iso.Document, prev *iso.LayoutState, repair bool) ([]byte, *RequirementCheck, error) {
	if err := c.Validate(); err != nil {
		return src, nil, err
	}
	check := &RequirementCheck{Contract: c, Report: c.Check(doc), Obligations: c.Origins()}
	if len(check.Report.Problems) == 0 {
		return src, check, nil
	}
	if repair && format == "yaml" {
		proposed, changes, err := editing.RestoreRequiredEdges(src, c.Graph, c.authority(), prev)
		if err != nil {
			b, _ := json.Marshal(check.Report)
			return src, check, fmt.Errorf("requirements incomplete: %s (repair declined: %w)", b, err)
		}
		if len(changes) > 0 {
			next, e := input.Parse(proposed)
			if e != nil {
				return src, check, e
			}
			check.Report = c.Check(next)
			check.Repaired = changes
			check.Before = hashBytes(src)
			if len(check.Report.Problems) == 0 {
				return proposed, check, nil
			}
		}
	}
	b, _ := json.Marshal(check.Report)
	return src, check, fmt.Errorf("requirements incomplete: %s", b)
}

func (t *Transaction) Reconcile(contract *Contract, parent []byte, format string, src []byte, doc *iso.Document, opts *iso.DesignOptions, repair bool) ([]byte, *iso.Document, error) {
	if contract == nil && len(parent) > 0 {
		prev, e := ProjectContract(parent)
		if e != nil {
			return src, doc, e
		}
		if prev != nil {
			copy := *prev
			copy.Prior = prev.Digest
			copy.Removed = nil
			copy.Parent = hashBytes(parent)
			copy.Inherited = len(copy.Graph.Edges)
			if copy.History != "unknown" {
				copy.History = "inherited"
			}
			copy.Digest = copy.checksum()
			contract = &copy
		}
	}
	if contract == nil {
		return src, doc, nil
	}
	parentHash := ""
	if len(parent) > 0 {
		parentHash = hashBytes(parent)
	}
	if contract.Parent != parentHash || len(parent) == 0 && opts.Previous != nil {
		return src, doc, errors.New("requirements parent mismatch: provide the original project and seal the delta against it")
	}
	out, check, err := contract.Candidate(format, src, doc, opts.Previous, repair)
	if err != nil {
		return src, doc, err
	}
	if !bytes.Equal(out, src) {
		next, e := input.Parse(out)
		if e != nil {
			return src, doc, e
		}
		doc = next
	}
	*opts = editing.CheckedProjectOptions(doc, *opts)
	t.Requirements = check
	return out, doc, nil
}
