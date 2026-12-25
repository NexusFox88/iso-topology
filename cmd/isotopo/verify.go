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

const verifyUsage = "isotopo verify <before.isotopo.json> <after.isotopo.json> --expect <rules.json> [--json]"

func verifyCommand(args []string, out io.Writer) (int, error) {
	var projects []string
	var path string
	var jsonOutput bool
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch arg {
		case "-h", "--help":
			_, err := fmt.Fprintln(out, "Usage:", verifyUsage, "\nExit 0 for a match, 1 for a violation, 2 for invalid input or insufficient evidence.")
			return 0, err
		case "--json":
			jsonOutput = true
		case "--expect":
			if path != "" || len(args) == 0 || strings.HasPrefix(args[0], "-") {
				return 2, fmt.Errorf("supply one --expect file")
			}
			path, args = args[0], args[1:]
		default:
			if strings.HasPrefix(arg, "-") {
				return 2, fmt.Errorf("unknown option %q", arg)
			}
			projects = append(projects, arg)
		}
	}
	if len(projects) != 2 || path == "" {
		return 2, fmt.Errorf("usage: %s", verifyUsage)
	}
	before, err := os.ReadFile(projects[0])
	if err != nil {
		return 2, err
	}
	after, err := os.ReadFile(projects[1])
	if err != nil {
		return 2, err
	}
	rules, err := os.ReadFile(path)
	if err != nil {
		return 2, err
	}
	v, err := review.Verify(context.Background(), before, after, rules)
	if err != nil {
		return 2, err
	}
	if jsonOutput {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		err = enc.Encode(v)
	} else {
		var s strings.Builder
		fmt.Fprintf(&s, "Verification: %s\n", v.Status)
		for _, x := range v.Violations {
			want, _ := json.Marshal(x.Expected)
			got, _ := json.Marshal(x.Actual)
			fmt.Fprintf(&s, "  ! %s %q: expected %s, got %s\n", x.Rule, x.Object, want, got)
		}
		for _, node := range v.AddedNodes {
			fmt.Fprintf(&s, "  + %q: %q (%s)\n", node.ID, node.Label, node.Shape)
		}
		s.WriteString(reviewText(v.Report))
		_, err = io.WriteString(out, s.String())
	}
	if err != nil {
		return 2, err
	}
	return v.ExitCode(), nil
}
