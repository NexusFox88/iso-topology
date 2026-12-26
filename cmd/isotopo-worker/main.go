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
	invoke := js.FuncOf(func(this js.Value, args []js.Value) any {
		var raw []byte
		if len(args) == 1 {
			raw = []byte(args[0].String())
		}
		result := session.Execute(raw)
		if needsFullEngine() {
			return `{"protocol":1,"needsFullEngine":true}`
		}
		b, err := json.Marshal(result)
		if err != nil {
			return `{"protocol":1,"error":{"code":"runtimeFailed","path":"$","message":"Invalid renderer response."}}`
		}
		return string(b)
	})
	js.Global().Set("isotopoBridge", invoke)
	select {}
}
