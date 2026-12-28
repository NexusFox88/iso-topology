package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/cmd/internal/handoff"
)

const bundleUsage = "isotopo bundle <project.isotopo.json> <directory> [--png] [--check] [--views views.yaml] [--from ID --to ID | --edges 1,4] [--note TEXT]"

func bundleCommand(args []string, w io.Writer) error {
	var files []string
	var png, check bool
	opts := handoff.Options{Version: versionString()}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch arg {
		case "--help", "-h":
			fmt.Fprintln(w, bundleUsage)
			return nil
		case "--from", "--to", "--edges", "--note", "--views":
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return fmt.Errorf("%s needs a value", arg)
			}
			value := args[0]
			args = args[1:]
			switch arg {
			case "--from":
				opts.Selection.From = value
			case "--to":
				opts.Selection.To = value
			case "--views":
				if opts.Views != nil {
					return fmt.Errorf("use one --views file")
				}
				data, err := os.ReadFile(value)
				if err != nil {
					return err
				}
				opts.Views = data
			case "--note":
				opts.Note = value
			case "--edges":
				for _, field := range strings.Split(value, ",") {
					index, err := strconv.Atoi(field)
					if err != nil || index < 0 {
						return fmt.Errorf("expected zero-based edge numbers")
					}
					opts.Selection.Edges = append(opts.Selection.Edges, index)
				}
			}
		case "--png":
			png = true
		case "--check":
			check = true
		default:
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown option %s", arg)
			}
			files = append(files, arg)
		}
	}
	if len(files) != 2 {
		return fmt.Errorf("usage: %s", bundleUsage)
	}
	input, err := os.ReadFile(files[0])
	if err != nil {
		return err
	}
	bundle, err := handoff.Build(context.Background(), input, opts)
	if err != nil {
		return err
	}
	if png {
		if err := bundle.WithPNG(); err != nil {
			return err
		}
	}
	if check {
		err = bundle.Check(files[1])
	} else {
		err = bundle.Write(files[1])
	}
	if err == nil {
		if check {
			fmt.Fprintf(w, "%d files verified against %s\n", len(bundle.Files), files[0])
		} else {
			fmt.Fprintf(w, "Saved %d files to %s\n", len(bundle.Files), files[1])
		}
	}
	return err
}
