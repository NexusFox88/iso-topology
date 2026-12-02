//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"
)

func main() {
	callback := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 1 {
			return `{"error":"Expected one request"}`
		}
		result := process(args[0].String())
		b, err := json.Marshal(result)
		if err != nil {
			return `{"error":"Could not encode the result"}`
		}
		return string(b)
	})
	js.Global().Set("isotopoPlayground", callback)
	select {}
}
