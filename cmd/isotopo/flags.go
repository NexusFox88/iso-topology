package main

import (
	"fmt"
	"os"
	"strings"
)

// CLI flag state — set by parseFlags. Layout is consulted only for .d2
// inputs (YAML/JSON have no layout step).
var (
	flagLayout     = "dagre"
	flagProjection = ""    // "" | iso | top — overrides canvas.projection
	flagRepair     = true  // projection-repair loop runs by default (L1); --no-repair opts out
	flagReport     = false // L2: emit report.json (R breakdown + located defects + patches)
	flagReadable   = false // --readable: legibility-first "documentation" profile (#11)
	flagWrite      = false // repair: persist fixes into the source file
	flagTheme      = ""    // --theme <name>: layer a built-in theme under the doc
	flagCompose    = false // repair: also run the composition pass (alignment snapping)
)

// parseFlags strips known flags from argv and returns the positional
// remainder. Kept hand-rolled (no `flag` package) because the CLI has
// exactly one optional flag and we want it to appear in any position.
func parseFlags(argv []string) ([]string, error) {
	positional := make([]string, 0, len(argv))
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "--layout":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("--layout requires a value")
			}
			flagLayout = argv[i+1]
			i++
		case strings.HasPrefix(a, "--layout="):
			flagLayout = strings.TrimPrefix(a, "--layout=")
		case a == "--projection":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("--projection requires a value")
			}
			flagProjection = argv[i+1]
			i++
		case strings.HasPrefix(a, "--projection="):
			flagProjection = strings.TrimPrefix(a, "--projection=")
		case a == "--repair":
			flagRepair = true
		case a == "--no-repair":
			flagRepair = false
		case a == "--report":
			flagReport = true
		case a == "--readable":
			flagReadable = true
		case a == "--write":
			flagWrite = true
		case a == "--compose":
			flagCompose = true
		case a == "--theme":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("--theme requires a value")
			}
			flagTheme = argv[i+1]
			i++
		case strings.HasPrefix(a, "--theme="):
			flagTheme = strings.TrimPrefix(a, "--theme=")
		default:
			positional = append(positional, a)
		}
	}
	switch flagLayout {
	case "dagre", "elk":
	default:
		return nil, fmt.Errorf("invalid --layout %q (want dagre|elk)", flagLayout)
	}
	switch flagProjection {
	case "", "iso", "top":
	default:
		return nil, fmt.Errorf("invalid --projection %q (want iso|top)", flagProjection)
	}
	return positional, nil
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  isotopo studio [--background] [file.yaml|file.d2|project.isotopo.json]
  isotopo studio [--background] --blank [new.yaml]
  isotopo setup <client> [--print] [--config PATH]
  isotopo setup --list
  isotopo cloud template [name]
  isotopo cloud official
  isotopo cloud search [--official] [--provider NAME] [--category NAME] [query]
  isotopo cloud index --provider NAME --version VERSION --source ORIGIN --license TERMS [--portable] <directory|icons.zip> <new.zip>
  isotopo cloud check|install <directory|pack.zip>
  isotopo import jaeger <trace.json> --list | --out <new-directory> [--trace N]
  isotopo doctor
  isotopo telemetry status|preview|enable|disable|reset  (on for new configurations, disable to opt out)
  isotopo version
  `+driftUsage+`
  `+networkUsage+`
  isotopo bridge < request.json
  `+reviewUsage+`
  `+verifyUsage+`
  `+bundleUsage+`
  `+motionUsage+`
  isotopo design [--clone ID[,ID...] [--reconnect INDEX[,INDEX...]]] [--state layout-state.json] [--width 960] [--readable] [--reading-views] [--reflow] <input.yaml|input.d2|project.isotopo.json|-> <output-dir>
  isotopo design --deliver [--expect-graph FILE] [--review-title TEXT [--review-summary TEXT]] <project.isotopo.json> <output-dir>
  isotopo render [--layout dagre|elk] [--projection iso|top] [--readable] [--no-repair] [--report] <input.yaml|input.d2|project.isotopo.json|-> <output-dir>
  isotopo snapshot [--no-repair] [--report] <input> <output-dir>
  isotopo design --extract-source project.isotopo.json new-source.yaml
  isotopo design --deliver --state project.isotopo.json new-source.yaml <output-dir>
  isotopo capabilities [--section icons|themes|shapes --query NAME[,NAME...]]
  isotopo appearance list
  isotopo appearance apply --node ID (--preset NAME | --assembly declaration.json) [--output file] <source|project.isotopo.json>

input formats:
  .yaml / .json  manual iso composite (precise placement)
  .d2            d2 graph source (auto-layout)

flags:
  --layout dagre      natural-bend polyline edges (default)
  --layout elk        orthogonal right-angle edges with obstacle avoidance
  --projection iso    2.5D isometric view (default)
  --projection top    flat top-down plan view (footprints + orthogonal edges)
  --readable          legibility-first "documentation" profile: upright screen
                      labels with a canvas-aware contrast chip + a padding floor
                      (opt-in; only fills gaps the author left blank)
  --theme <name>      layer a built-in design system under the document: role
                      styles (hero/tray/chip), text defaults, and the matching
                      canvas when the doc declares none. Names: run
                      "isotopo capabilities" (themes). Also available in-DSL
                      as theme: { use: <name> }

subcommands:
  design         architecture-first design: measured content, bounded routed
                 candidates, and explicit layout-state.json for stable edits.
                 Leaves source unchanged; inspect report.json for residual issues.
  render         render an input file to <output-dir> (auto-repairs by default;
                 --no-repair opts out, --report writes report.json)
  snapshot       render + rasterize to a FAITHFUL deterministic topology.png
                 (viewport == viewBox, no trim) — a trustworthy image to look at,
                 not a mis-cropping rasterization. Needs resvg (or ImageMagick).
  appearance     choose, build, apply or reset portable node appearances.
                 Presets work offline; custom generation is for Agent workflows.
  capabilities   emit structured JSON of supported shapes, primitives,
                 layouts, and style keys — intended for agents to read
                 before generating DSL
  validate <in>  parse + structural validate the input file. Emits JSON
                 of issues with paths and "did you mean" suggestions;
                 issues the repair loop can clear carry "repairable": true.
                 exit: 0 = clean, 2 = warnings only, 3 = errors
  repair <in> [--compose] [--write]
                 run the projection-repair loop (occlusions, overlaps,
                 label contrast) and persist the fixes into the source
                 file, comment-preserved. --compose additionally runs the
                 composition pass: bounded alignment snapping of
                 explicitly-offset parts onto neighbours' tracks (raises
                 evaluate's composition score; never creates overlaps).
                 Without --write, dry-run: print the fix report only.
                 exit: 0 = already clean, 2 = repairs found
  evaluate <in> [out-dir]
                 score auto-layout connection quality from the flat plan
                 view (crossings, edges-through-nodes, backward edges,
                 lengths, bends). JSON to stdout; with out-dir also writes
                 plan.svg with problems marked in red
  preview [--projection iso|top] <in> <out.svg> <id> [id...]
                 render a SUBSET of the scene to one SVG — a single node, a
                 container group (brings its whole subtree), or "edge:N" (the
                 connector plus both endpoints). Connectors whose endpoints
                 are both inside the selection are kept. The subset is
                 re-laid-out and cropped on its own. out.svg "-" writes stdout
  serve <in>     local live-preview server (default :8731, override with
                 ISOTOPO_PORT): the interactive topology.html with hover
                 source-mapping, zoom/pan, live source editing with autosave
                 to the bound file (nonempty parseable edits),
                 SVG/PNG export of the edited canvas, and the per-node
                 gallery at /nodes/`)
}
