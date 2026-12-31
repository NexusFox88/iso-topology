// Command isotopo — DSL → iso topology renderer.
//
// Usage:
//
//	isotopo render [--layout dagre|elk] <input.yaml|input.d2|-> <output-dir>
//	isotopo capabilities                       # structured JSON of supported features
//
// The render subcommand output directory is laid out as two tiers:
//
//	<out>/
//	├── topology.svg              # the full scene
//	├── topology.html             # embed snippet + editable DSL source
//	├── topology.<yaml|d2>        # source copy (for re-rendering)
//	└── nodes/
//	    ├── _index.html           # gallery of all per-part SVGs
//	    ├── <id>.svg              # standalone iso element
//	    ├── <id>.html             # embed snippet + per-part DSL fragment
//	    └── <id>.yaml             # per-part DSL fragment
package main

import (
	"fmt"
	"os"

	"github.com/NexusFox88/iso-topology/cmd/internal/bridge"
	"github.com/NexusFox88/iso-topology/cmd/internal/telemetry"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "telemetry":
		if telemetry.RunChild(os.Args[2:], versionString()) {
			return
		}
		if err := telemetry.Command(os.Args[2:], versionString(), os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	case "bridge":
		if len(os.Args) == 3 && (os.Args[2] == "--help" || os.Args[2] == "-h") {
			fmt.Println(`isotopo bridge < request.json
Read one protocol 1 JSON request from stdin and write a JSON response to stdout.
To list supported operations, send {"protocol":1,"operation":"capabilities"}.
Exit status 0 indicates success and 2 indicates failure.`)
			return
		}
		if len(os.Args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: isotopo bridge < request.json")
			os.Exit(2)
		}
		if err := bridge.Serve(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	case "version", "--version":
		fmt.Println("isotopo " + versionString())
	case "import":
		if err := importTrace(os.Args[2:], os.Stdout, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "setup":
		if err := setupAgent(os.Args[2:], os.Stdout, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "drift":
		code, err := driftCommand(os.Args[2:], os.Stdout)
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "drift:", err)
		}
		os.Exit(code)
	case "network":
		err := networkCommand(os.Args[2:], os.Stdout)
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "network:", err)
			os.Exit(1)
		}
	case "cloud":
		err := cloudCommand(os.Args[2:])
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "cloud:", err)
			os.Exit(1)
		}
	case "doctor":
		if err := doctor(os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "studio":
		if err := studioCommand(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

	case "appearance":
		if err := appearanceCommand(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "motion":
		code, err := motionCommand(os.Args[2:], os.Stdout)
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "motion:", err)
		}
		if code != 0 {
			os.Exit(code)
		}
	case "bundle":
		err := bundleCommand(os.Args[2:], os.Stdout)
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bundle:", err)
			os.Exit(1)
		}
	case "verify":
		code, err := verifyCommand(os.Args[2:], os.Stdout)
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "verify:", err)
			os.Exit(2)
		}
		os.Exit(code)
	case "review":
		err := reviewCommand(os.Args[2:], os.Stdout)
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
	case "design":
		err := designCommand(os.Args[2:])
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "render":
		args, err := parseFlags(os.Args[2:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			usage()
			os.Exit(2)
		}
		if len(args) != 2 {
			usage()
			os.Exit(2)
		}
		code, err := renderFile(args[0], args[1])
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		os.Exit(code)
	case "snapshot":
		args, err := parseFlags(os.Args[2:])
		if err != nil || len(args) != 2 {
			usage()
			os.Exit(2)
		}
		code, err := snapshotFile(args[0], args[1])
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		os.Exit(code)
	case "capabilities":
		if err := capabilitiesCommand(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "serve":
		args, err := parseFlags(os.Args[2:])
		if err != nil || len(args) != 1 {
			usage()
			os.Exit(2)
		}
		if err := serveFile(args[0]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "repair":
		// isotopo repair <input.yaml> [--write]
		//   dry-run: print the fix report as JSON, touch nothing.
		//   --write: persist the fixes into the source file, comment-preserved.
		// exit: 0 = nothing to repair, 2 = repairs found (applied with --write).
		args, err := parseFlags(os.Args[2:])
		if err != nil || len(args) != 1 {
			usage()
			os.Exit(2)
		}
		code, err := repairFile(args[0], flagWrite)
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		os.Exit(code)
	case "validate":
		if len(os.Args) != 3 {
			usage()
			os.Exit(2)
		}
		code, err := validateFile(os.Args[2])
		report(code, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		os.Exit(code)
	case "evaluate":
		// isotopo evaluate <input> [output-dir]
		//   prints the plan-view layout scorecard as JSON; if output-dir is
		//   given, also writes plan.svg with crossings/tunnelling marked red.
		if len(os.Args) < 3 || len(os.Args) > 4 {
			usage()
			os.Exit(2)
		}
		outDir := ""
		if len(os.Args) == 4 {
			outDir = os.Args[3]
		}
		err := evaluateFile(os.Args[2], outDir)
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "preview":
		// isotopo preview [--projection iso|top] <input> <out.svg> <id> [id...]
		//   render a SUBSET of the scene (parts / containers / edge:N) to one SVG.
		args, err := parseFlags(os.Args[2:])
		if err != nil || len(args) < 3 {
			usage()
			os.Exit(2)
		}
		err = previewFile(args[0], args[1], args[2:])
		report(0, err)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func report(code int, err error) {
	for _, arg := range os.Args[2:] {
		if arg == "--help" || arg == "-h" {
			return
		}
	}
	telemetry.CLI(os.Args[1], versionString(), code, err != nil)
}
