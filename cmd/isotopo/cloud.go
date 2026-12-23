package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/provider"
)

func cloudCommand(args []string) error {
	usage := fmt.Errorf("usage: isotopo cloud official | search [--official] [--provider NAME] [--category NAME] [query] | template [name] | index [flags] <source> <dest.zip> | diff <old> <new> | audit <file> | extract <file> <group> | insert --template NAME <target.yaml> | insert [--label NAME] <file> <component> | check|install <directory|pack.zip>")
	if len(args) < 1 {
		return usage
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	switch args[0] {
	case "official":
		if len(args) != 1 {
			return usage
		}
		return encoder.Encode(provider.OfficialReleases())
	case "audit":
		if len(args) != 2 {
			return usage
		}
		source, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		if strings.HasSuffix(args[1], ".isotopo.json") {
			p, e := editing.ParseDesignProject(source)
			if e != nil {
				return e
			}
			if p.Format == "d2" {
				return fmt.Errorf("service audit requires YAML or JSON")
			}
			source = []byte(p.Source)
		}
		report, err := editing.AuditServices(source)
		if err != nil {
			return err
		}
		if err = encoder.Encode(report); err != nil {
			return err
		}
		for _, r := range report {
			if r.Problem != "" {
				return fmt.Errorf("unresolved service references")
			}
		}
		return nil
	case "diff":
		if len(args) != 3 {
			return usage
		}
		a, e := provider.Load(args[1])
		if e != nil {
			return e
		}
		b, e := provider.Load(args[2])
		if e != nil {
			return e
		}
		d, e := provider.Compare(a, b)
		if e != nil {
			return e
		}
		return encoder.Encode(d)
	case "extract", "insert":
		var label, template string
		if args[0] == "insert" {
			f := flag.NewFlagSet("cloud insert", flag.ContinueOnError)
			f.StringVar(&label, "label", "", "name of the inserted group")
			f.StringVar(&template, "template", "", "add a complete built-in template to the target YAML")
			if err := f.Parse(args[1:]); err != nil {
				return err
			}
			args = append([]string{"insert"}, f.Args()...)
			if template != "" {
				if label != "" || len(args) != 2 {
					return fmt.Errorf("usage: cloud insert --template NAME target.yaml")
				}
				src, err := os.ReadFile(args[1])
				if err != nil {
					return err
				}
				out, _, err := editing.InsertCloudTemplate(src, template, nil)
				if err != nil {
					return err
				}
				_, err = os.Stdout.Write(out)
				return err
			}
		}
		if len(args) != 3 {
			return fmt.Errorf("cloud extract source.yaml group-id | cloud insert [--label NAME] target.yaml group.json")
		}
		src, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		if args[0] == "extract" {
			c, e := editing.ExportComponent(src, args[2])
			if e != nil {
				return e
			}
			return encoder.Encode(c)
		}
		b, err := os.ReadFile(args[2])
		if err != nil {
			return err
		}
		out, _, err := editing.InsertComponent(src, b, label)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(out)
		return err
	case "template":
		if len(args) == 1 {
			return encoder.Encode(provider.Templates())
		}
		if len(args) != 2 {
			return usage
		}
		source, err := provider.Template(args[1])
		if err != nil {
			return err
		}
		_, err = fmt.Print(source)
		return err
	case "index":
		var meta provider.Pack
		f := flag.NewFlagSet("cloud index", flag.ContinueOnError)
		f.StringVar(&meta.Namespace, "provider", "", "unique namespace")
		f.StringVar(&meta.Version, "version", "", "immutable pack version")
		f.StringVar(&meta.Source, "source", "", "asset provenance")
		f.StringVar(&meta.License, "license", "", "terms or license identifier")
		f.BoolVar(&meta.Portable, "portable", false, "allow embedding the selected artwork in diagrams and projects")
		if err := f.Parse(args[1:]); err != nil {
			return err
		}
		if f.NArg() != 2 || !strings.HasSuffix(f.Arg(1), ".zip") {
			return fmt.Errorf("expected source directory or ZIP and a new output .zip")
		}
		report, err := provider.IndexFiles(f.Arg(0), f.Arg(1), meta)
		if err != nil {
			return err
		}
		return encoder.Encode(report)
	case "search":
		var q provider.Query
		f := flag.NewFlagSet("cloud search", flag.ContinueOnError)
		f.BoolVar(&q.Official, "official", false, "only verified artwork from installed vendor releases")
		f.IntVar(&q.Limit, "limit", 20, "maximum returned services (1..100)")
		f.IntVar(&q.Offset, "offset", 0, "skip matching services")
		f.StringVar(&q.Provider, "provider", "", "namespace or namespace@version")
		f.StringVar(&q.Category, "category", "", "service category")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		q.Query = strings.Join(f.Args(), " ")
		result, e := provider.Search(q, false)
		if e != nil {
			return e
		}
		return encoder.Encode(result)
	case "install", "check":
		if len(args) != 2 {
			return usage
		}
		fn := provider.Load
		if args[0] == "install" {
			fn = provider.Install
		}
		p, e := fn(args[1])
		if e != nil {
			return e
		}
		for i := range p.Services {
			p.Services[i].Icon = "cloud://" + p.Key() + "/" + p.Services[i].ID
		}
		return encoder.Encode(p)
	}
	return usage
}
