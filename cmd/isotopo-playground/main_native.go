//go:build !js || !wasm

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--paired-preview" {
		var raw json.RawMessage
		if err := json.NewDecoder(os.Stdin).Decode(&raw); err != nil {
			log.Fatal(err)
		}
		result := process(string(raw))
		if result.Error != "" || result.Plan == "" || result.SVG == "" {
			log.Fatalf("paired preview: %s", result.Error)
		}
		if err := json.NewEncoder(os.Stdout).Encode(map[string]string{"plan": result.Plan, "iso": result.SVG}); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) != 2 || os.Args[1] != "--previews" {
		fmt.Println("Build the browser playground with scripts/build-playground.sh.")
		return
	}
	// Use the same request and layout pipeline as the live worker.
	var templates map[string]json.RawMessage
	if err := json.NewDecoder(os.Stdin).Decode(&templates); err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"service", "cache", "rag", "mcp"} {
		result := process(string(templates[name]))
		if result.Error != "" || result.SVG == "" {
			log.Fatalf("%s: %s", name, result.Error)
		}
		if err := os.WriteFile("dist/playground/"+name+".svg", []byte(result.SVG), 0644); err != nil {
			log.Fatal(err)
		}
	}
}
