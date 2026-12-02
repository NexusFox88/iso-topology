//go:build !js || !wasm

package main

import "fmt"

func main() { fmt.Println("Build the browser playground with scripts/build-playground.sh.") }
