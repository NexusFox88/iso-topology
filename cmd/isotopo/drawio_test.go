package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewDrawIO(t *testing.T) {
	const dir = "../../integrations/drawio-review/example/"
	for _, tc := range []struct {
		args []string
		want string
		fail bool
	}{
		{[]string{dir + "before.drawio", dir + "queued.drawio"}, "compared", false},
		{[]string{dir + "before.drawio", dir + "queued.drawio", "--insert", "api", "queue", "worker"}, "pass", false},
		{[]string{dir + "before.drawio", dir + "queued.drawio", "--insert", "api", "queue", "db"}, "violation", true},
	} {
		var b bytes.Buffer
		err := reviewCommand(append(tc.args, "--json"), &b)
		if (err != nil) != tc.fail || !json.Valid(b.Bytes()) || !strings.Contains(b.String(), `"status":"`+tc.want+`"`) {
			t.Fatal(tc, b.String(), err)
		}
	}
}
