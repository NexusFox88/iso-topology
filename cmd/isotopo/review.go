package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/NexusFox88/iso-topology/cmd/internal/review"
)

const reviewUsage = "isotopo review <before.isotopo.json> <after.isotopo.json> [--json]"

func reviewCommand(args []string, out io.Writer) error {
	var files []string
	var jsonOutput bool
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOutput = true
		case "--help", "-h":
			_, err := fmt.Fprintln(out, "Usage:", reviewUsage)
			return err
		default:
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown option %q, usage: %s", arg, reviewUsage)
			}
			files = append(files, arg)
		}
	}
	if len(files) != 2 {
		return fmt.Errorf("usage: %s", reviewUsage)
	}
	before, err := os.ReadFile(files[0])
	if err != nil {
		return err
	}
	after, err := os.ReadFile(files[1])
	if err != nil {
		return err
	}
	report, err := review.Compare(context.Background(), before, after)
	if err != nil {
		return err
	}
	if jsonOutput {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	_, err = io.WriteString(out, reviewText(report))
	return err
}

func reviewText(r review.Report) string {
	var s strings.Builder
	n, c, t := r.Nodes, r.Connections, r.Routes
	fmt.Fprintf(&s, "Nodes: %d added, %d removed, %d moved in saved layout\n", len(n.Added), len(n.Removed), len(n.Moved))
	for _, id := range n.Added {
		fmt.Fprintln(&s, "  +", id)
	}
	for _, id := range n.Removed {
		fmt.Fprintln(&s, "  -", id)
	}
	for _, m := range n.Moved {
		fmt.Fprintf(&s, "  ~ %s: %v → %v\n", m.ID, m.Before, m.After)
	}
	for _, change := range n.Changed {
		fmt.Fprintf(&s, "  ~ %s: %s\n", change.ID, strings.Join(change.Fields, ", "))
	}
	fmt.Fprintf(&s, "Connections: %d added, %d removed, %d preserved\n", len(c.Added), len(c.Removed), c.Preserved)
	for _, e := range c.Removed {
		fmt.Fprintln(&s, "  -", e.From, "→", e.To)
	}
	for _, e := range c.Added {
		fmt.Fprintln(&s, "  +", e.From, "→", e.To)
	}
	for _, e := range c.Changed {
		fmt.Fprintf(&s, "  ~ %s → %s: %s\n", e.From, e.To, strings.Join(e.Fields, ", "))
	}
	if len(r.ProjectFields) > 0 {
		fmt.Fprintln(&s, "Project:", strings.Join(r.ProjectFields, ", "))
	}
	fmt.Fprintf(&s, "Routes: %d unchanged, %d changed, %d unverified\n", t.Unchanged, len(t.Changed), c.Preserved-t.Unchanged-len(t.Changed))
	for _, v := range t.Changed {
		fmt.Fprintf(&s, "  ~ %s → %s: length %g → %g, bends %d → %d", v.From, v.To, v.Before.Length, v.After.Length, v.Before.Bends, v.After.Bends)
		if !v.WorldChanged {
			fmt.Fprint(&s, " (drawing only)")
		}
		if !v.DrawingChanged {
			fmt.Fprint(&s, " (world path only)")
		}
		fmt.Fprintln(&s)
	}
	for _, v := range t.Unverified {
		fmt.Fprintf(&s, "  ? %s → %s (%d): %s\n", v.From, v.To, v.Count, v.Reason)
	}
	for _, d := range r.After.Issues {
		fmt.Fprintf(&s, "  %s %s: %s\n", d.Severity, d.Path, d.Message)
	}
	for _, d := range r.After.Defects {
		fmt.Fprintf(&s, "  %s %s %s: %s\n", d.Severity, d.Kind, d.Location, d.Message)
	}
	return s.String()
}
