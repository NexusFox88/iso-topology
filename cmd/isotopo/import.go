package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/NexusFox88/iso-topology/integrations/trace"
)

const importHelp = `Usage: isotopo import jaeger <trace.json> --out <new-directory> [--trace N] [--aliases names.json] [--mode jaeger|observed]
       isotopo import jaeger <trace.json> --list

Read a local Jaeger OTLP download, a v3 response or an OTLP JSON export.
Use --list for numbered requests. Choose one with --trace (starting at 1).
Default mode uses Jaeger service hops. Use observed for cross-service parent/child pairs.
The offline report and editable sheets use aliases. Check timing and topology
before sharing. Requires Node.js 22 or newer. No package install or server needed.`

func importTrace(args []string, out, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || (len(args) == 2 && args[0] == "jaeger" && (args[1] == "--help" || args[1] == "-h")) {
		fmt.Fprintln(out, importHelp)
		return nil
	}
	if args[0] != "jaeger" {
		return fmt.Errorf("expected jaeger, see isotopo import --help")
	}
	if len(args) < 2 || strings.HasPrefix(args[1], "-") {
		return fmt.Errorf("supply a trace file before the import options")
	}
	flags := flag.NewFlagSet("import jaeger", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	list := flags.Bool("list", false, "list requests")
	dest := flags.String("out", "", "new directory")
	mode := flags.String("mode", "jaeger", "service-hop model")
	aliases := flags.String("aliases", "", "alias file")
	traceIndex := flags.String("trace", "", "request number")
	if err := flags.Parse(args[2:]); err != nil || flags.NArg() != 0 || (*list && flags.NFlag() != 1) || (!*list && *dest == "") {
		return fmt.Errorf("use --list alone or supply --out <new-directory>, see isotopo import jaeger --help")
	}
	if *mode != "jaeger" && *mode != "observed" {
		return fmt.Errorf("choose jaeger or observed mode")
	}
	adapterArgs := []string{args[1]}
	if *list {
		adapterArgs = append(adapterArgs, "--list")
	} else {
		adapterArgs = append(adapterArgs, "--mode", *mode, "--out", *dest)
		if *aliases != "" {
			adapterArgs = append(adapterArgs, "--aliases", *aliases)
		}
		if *traceIndex != "" {
			adapterArgs = append(adapterArgs, "--trace", *traceIndex)
		}
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return fmt.Errorf("install Node.js 22 or newer to import Jaeger traces")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "isotopo-trace-adapter-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err = os.CopyFS(dir, trace.Files); err != nil {
		return err
	}
	// Keep the caller's working directory for relative input and output paths.
	cmd := exec.Command(node, append([]string{filepath.Join(dir, "cli.mjs")}, adapterArgs...)...)
	cmd.Env = append(os.Environ(), "ISOTOPO="+exe)
	cmd.Stdout = out
	cmd.Stderr = stderr
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("trace import failed: %w", err)
	}
	return nil
}
