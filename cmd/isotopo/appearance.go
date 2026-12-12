package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func appearanceCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: isotopo appearance list|build|apply")
	}
	if args[0] == "list" {
		if len(args) != 1 {
			return fmt.Errorf("appearance list takes no arguments")
		}
		return json.NewEncoder(os.Stdout).Encode(nodecraft.Presets())
	}
	fs := flag.NewFlagSet("appearance "+args[0], flag.ContinueOnError)
	preset := fs.String("preset", "", "built-in node appearance")
	recipe := fs.String("recipe", "", "custom recipe file, for Agent workflows")
	assemblyFile := fs.String("assembly", "", "bounded native assembly JSON; rebuilds on size edits")
	assetFile := fs.String("asset", "", "saved node appearance asset JSON")
	name := fs.String("name", "", "descriptive asset name")
	brief := fs.String("brief", "", "desired appearance description saved with a custom recipe")
	output := fs.String("output", "", "write result to this file; default stdout")
	id := fs.String("node", "", "target node ID")
	reset := fs.Bool("reset", false, "restore the node's ordinary shape")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *brief != "" && *recipe == "" {
		return fmt.Errorf("--brief requires --recipe")
	}
	if len(*name) > 256 {
		return fmt.Errorf("name exceeds 256 bytes")
	}
	if args[0] != "build" && args[0] != "apply" {
		return fmt.Errorf("unknown appearance command %q", args[0])
	}
	sources := 0
	for _, s := range []string{*preset, *recipe, *assetFile, *assemblyFile} {
		if s != "" {
			sources++
		}
	}
	if *reset {
		sources++
	}
	if sources != 1 {
		return fmt.Errorf("choose exactly one of --preset, --recipe, --asset, --assembly or --reset")
	}
	if args[0] == "build" && (*reset || *assemblyFile != "" || fs.NArg() != 0) {
		return fmt.Errorf("appearance build requires a preset, recipe or asset and no source argument")
	}
	if args[0] == "apply" && (fs.NArg() != 1 || *id == "") {
		return fmt.Errorf("usage: isotopo appearance apply --node ID (--preset NAME | --assembly declaration.json) [--output file] <source.yaml|source.json|source.d2|project.isotopo.json>")
	}
	var a meshasset.Asset
	var err error
	switch {
	case *preset != "":
		a, err = nodecraft.Builtin(*preset)
	case *recipe != "":
		var script, program []byte
		script, err = readAppearanceFile(*recipe, nodecraft.MaxRecipeBytes)
		if err == nil {
			program, err = nodecraft.LoadRuntime(context.Background())
		}
		if err == nil {
			a, err = nodecraft.Build(context.Background(), program, nodecraft.Request{Name: *name, Recipe: string(script), Brief: *brief})
		}
	case *assetFile != "":
		var data []byte
		data, err = readAppearanceFile(*assetFile, nodecraft.MaxResultBytes*2)
		if err == nil {
			err = json.Unmarshal(data, &a)
		}
		if err == nil {
			_, err = a.Decode(meshasset.Limits{})
		}
	}
	if err != nil {
		return err
	}
	if *name != "" {
		a.Name = *name
	}
	encoded, err := json.Marshal(a)
	if err != nil {
		return err
	}
	out := encoded
	if args[0] == "apply" {
		source, err := readAppearanceFile(fs.Arg(0), 32<<20)
		if err != nil {
			return err
		}
		lang, _ := classifyInput(fs.Arg(0))
		var project *isotopo.DesignProject
		if isStudioProject(fs.Arg(0)) {
			p, e := isotopo.ParseDesignProject(source)
			if e != nil {
				return e
			}
			project = &p
			lang = p.Format
			source = []byte(p.Source)
		}
		value := string(encoded)
		if *reset {
			value = ""
		}
		fields := map[string]string{"asset": value}
		if *assemblyFile != "" {
			declaration, e := readAppearanceFile(*assemblyFile, 1<<20)
			if e != nil {
				return e
			}
			fields = map[string]string{"assembly": string(declaration)}
		}
		op := isotopo.EditOp{Kind: "set-appearance", Target: "node", ID: *id, Fields: fields}
		if project != nil {
			changed, result, e := isotopo.ApplyDesignOpText(lang, source, op, isotopo.DesignOptions{Previous: &project.State})
			if e != nil {
				return e
			}
			project.Source = string(changed)
			project.State = result.State
			out, err = json.MarshalIndent(project, "", "  ")
		} else {
			out, err = isotopo.ApplyOpText(lang, source, op)
		}
		if err != nil {
			return err
		}
	}
	if *output == "" {
		_, err = os.Stdout.Write(append(out, '\n'))
		return err
	}
	// Explicit output is atomically replaced, including an intentional in-place edit.
	file, err := os.CreateTemp(filepath.Dir(*output), ".appearance-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(out); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), *output)
}
func readAppearanceFile(path string, max int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("appearance input exceeds %d bytes", max)
	}
	return b, nil
}
