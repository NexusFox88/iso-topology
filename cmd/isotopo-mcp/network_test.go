package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestNetworkRPC(t *testing.T) {
	data, err := os.ReadFile("../../network/testdata/office.yaml")
	if err != nil {
		t.Fatal(err)
	}
	args := map[string]any{"inventory": string(data), "failure": "device:access_a", "move": map[string]string{"cable": "C17", "from": "access_a:A08", "to": "access_b:B08"}}
	request := func(ok bool) map[string]any {
		t.Helper()
		params, err := json.Marshal(map[string]any{"name": "iso_network", "arguments": args})
		if err != nil {
			t.Fatal(err)
		}
		res, rpcErr := dispatch(&rpcRequest{Method: "tools/call", Params: params})
		if rpcErr != nil {
			t.Fatal(rpcErr)
		}
		response := res.(map[string]any)
		if response["isError"] == ok {
			t.Fatalf("%+v", response)
		}
		if !ok {
			return nil
		}
		var v map[string]any
		if err = json.Unmarshal(response["structuredContent"].(json.RawMessage), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	v := request(true)
	if v["status"] != "proposed" || v["before"] == nil || v["after"] == nil || !strings.Contains(v["schedule"].(string), "access_b,B08") {
		t.Fatal(v)
	}
	args["candidate"] = v["proposal"]
	if request(true)["status"] != "pass" {
		t.Fatal("candidate failed")
	}
	args["candidate"] = strings.Replace(v["proposal"].(string), "access_b:B08", "access_b:B07", 1)
	request(false)
	args["candidate"] = nil
	request(false)
	delete(args, "move")
	request(false)
}
