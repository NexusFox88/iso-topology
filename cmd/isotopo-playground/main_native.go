//go:build !js || !wasm

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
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
