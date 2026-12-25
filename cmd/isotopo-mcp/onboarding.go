package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// This guidance travels with MCP initialization, so a first-time user needs
// neither a separate skill install nor a prompt containing tool/DSL internals.
const agentInstructions = `iso-topology turns the user's architecture description into an editable diagram. You author the source; never require the user to write YAML or learn the tool schema. For an ordinary diagram request, read iso_capabilities section=quickstart, model only the requested architecture, and call iso_design with an explicit output_dir inside the user's project (normally diagrams/architecture). Save the returned project.isotopo.json as the canonical source-and-layout pair. Inspect the report and actual SVG, fix at most two focused issues, and report remaining limitations honestly. Deliver the SVG as a visible image or clickable file link, not just a source listing or a success claim. The SVG is available without installing a rasterizer. For the next natural-language edit, read the latest saved project from disk, change its source while preserving IDs, comments and unrelated relationships, and pass its exact layout_state as previous to iso_design. After human edits in Studio, reread that same project before continuing; never reuse stale conversation source. When the user wants manual adjustment, run isotopo studio --background with the latest project path using your terminal and return its printed local URL and stop command. Use the background flag so Studio survives the agent reply; do not merely background an attached terminal command. ISOTOPO_PORT can select another port if the default 8731 is occupied; never stop an unrelated listener. source/project saves and exporting SVG are distinct. If your client cannot run a local server, provide the exact command instead. For edits, call iso_review with the before and after project objects. Supply expect only for a separately approved change. Do not open an external hosted editor or require a separate model API key for iso-topology; the agent uses its own configured model account.`

// Give terminal-capable agents a stable Studio command even when their host
// does not inherit the terminal's PATH (for example GUI MCP clients).
func initializationInstructions() string {
	self, err := os.Executable()
	if err != nil {
		return agentInstructions
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return agentInstructions
	}
	name := "isotopo"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	cli := filepath.Join(filepath.Dir(self), name)
	if info, err := os.Stat(cli); err == nil && !info.IsDir() {
		return agentInstructions + fmt.Sprintf(" The local Studio/CLI executable is %q; pass the saved project path as an argument after studio --background.", cli)
	}
	return agentInstructions
}
