//go:build js && wasm

// Command isotopo-worker registers the same JSON protocol as isotopo bridge.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/NexusFox88/iso-topology/cmd/internal/bridge"
)

var needsFullEngine = func() bool { return false }

func main() {
	var session bridge.Session
	register := func(name string, call func([]byte) bridge.Response) {
		invoke := js.FuncOf(func(this js.Value, args []js.Value) any {
			var raw []byte
			if len(args) == 1 {
				raw = []byte(args[0].String())
			}
			result := call(raw)
			if needsFullEngine() {
				return `{"protocol":1,"needsFullEngine":true}`
			}
			b, err := json.Marshal(result)
			if err != nil {
				return `{"protocol":1,"error":{"code":"runtimeFailed","path":"$","message":"Invalid renderer response."}}`
			}
			return string(b)
		})
		js.Global().Set(name, invoke)
	}
	register("isotopoBridge", session.Execute)
	register("isotopoEditSource", session.EditSource)
	select {}
}
