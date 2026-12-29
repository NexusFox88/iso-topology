package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/NexusFox88/iso-topology/cmd/internal/drawreview"
	"github.com/NexusFox88/iso-topology/cmd/internal/review"
)

const reviewUsage = "isotopo review <before.isotopo.json> <after.isotopo.json> [--json]\n  isotopo review <before.drawio> <after.drawio> [--insert FROM NEW TO] [--json]"

func reviewCommand(args []string, out io.Writer) error {
	var files []string
	var jsonOutput bool
	var insert []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--insert":
			if insert != nil || i+3 >= len(args) {
				return fmt.Errorf("usage: %s", reviewUsage)
			}
			insert = args[i+1 : i+4]
			i += 3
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
	isDraw := func(s string) bool { return strings.EqualFold(filepath.Ext(s), ".drawio") }
	if isDraw(files[0]) || isDraw(files[1]) || insert != nil {
		if !isDraw(files[0]) || !isDraw(files[1]) {
			return fmt.Errorf("draw.io review requires two .drawio files")
		}
		return reviewDrawIO(files, insert, jsonOutput, out)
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

func reviewDrawIO(files, insert []string, asJSON bool, out io.Writer) error {
	read := func(p string) ([]byte, error) {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return io.ReadAll(io.LimitReader(f, drawreview.MaxBytes+1))
	}
	a, err := read(files[0])
	if err != nil {
		return err
	}
	b, err := read(files[1])
	if err != nil {
		return err
	}
	report := drawreview.Compare(a, b, insert)
	if asJSON {
		err = json.NewEncoder(out).Encode(report)
	} else {
		_, err = io.WriteString(out, report.String())
	}
	if err != nil {
		return err
	}
	if report.Status == "violation" || report.Status == "unverified" {
		return fmt.Errorf("draw.io review: %s", report.Status)
	}
	return nil
}
