package review

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestReviewVerification(t *testing.T) {
	for _, s := range scenarios(t) {
		t.Run(s.name, func(t *testing.T) {
			origA, origB := bytes.Clone(s.before), bytes.Clone(s.after)
			v, err := Verify(t.Context(), s.before, s.after, []byte(s.rules))
			if err != nil || v.Status != s.status || len(v.Unverified) != 0 {
				t.Fatalf("err=%v status=%s issues=%+v unknown=%v", err, v.Status, v.Violations, v.Unverified)
			}
			if v.Status == "pass" && v.ExitCode() != 0 || v.Status == "violation" && (v.ExitCode() != 1 || len(v.Violations) == 0) {
				t.Fatal(v)
			}
			if !reflect.DeepEqual(v.Report, compare(t, s.before, s.after)) {
				t.Fatal("verify lost report data")
			}
			if !bytes.Equal(s.before, origA) || !bytes.Equal(s.after, origB) {
				t.Fatal("changed input")
			}
			if s.name == "wrong till" {
				want := []string{
					"old.port-front → lane2.port-back",
					"old.port-right → lane1.port-left",
					"new.port-right → lane2.port-left",
					"new.port-right → lane1.port-left",
				}
				if len(v.Violations) != len(want) {
					t.Fatal(v.Violations)
				}
				for i, object := range want {
					if v.Violations[i].Object != object {
						t.Fatal(v.Violations)
					}
				}
			}
		})
	}
}

func TestReviewVerificationBoundaries(t *testing.T) {
	original := project(t, source)
	parallel := project(t, source+"    - {from: a.port-right, to: b.port-left, label: async}\n")
	proj, err := iso.ParseDesignProject(original)
	if err != nil {
		t.Fatal(err)
	}
	proj.State.DisplayWidth = 1280
	width := encode(t, proj)
	sql := scenarios(t)[5]
	after := queue(t, "after")
	move, err := iso.ParseDesignProject(after)
	if err != nil {
		t.Fatal(err)
	}
	pos := move.State.Positions["worker"]
	pos.X++
	move.State.Positions["worker"] = pos
	moved := encode(t, move)
	pos.Locked = !pos.Locked
	move.State.Positions["worker"] = pos
	const none = `{"version":1}`
	const free = `{"version":1,"preserve":{"positions":false}}`
	const twice = `{"version":1,"connections":{"add":[{"from":"a.port-right","to":"b.port-left"},{"from":"a.port-right","to":"b.port-left"}]}}`
	for _, tc := range []struct {
		name          string
		a, b          []byte
		rules         string
		code, unknown int
		rule          string
	}{
		{"empty", original, original, none, 0, 0, ""},
		{"missing edit", sql.before, sql.before, sql.rules, 1, 0, "nodes.labels"},
		{"wrong label", sql.before, reviseSource(t, sql.before, "label: Check", "label: Parse"), sql.rules, 1, 0, "nodes.labels"},
		{"added style", after, reviseSource(t, after, "label: Worker", "label: Jobs\n      role: hero"), `{"version":1,"nodes":{"labels":{"worker":"Jobs"}}}`, 1, 0, "nodes.fields"},
		{"moved", after, moved, none, 1, 0, "preserve.positions"},
		{"moved approved", after, moved, free, 0, 0, ""},
		{"lock", after, encode(t, move), free, 1, 0, "nodes.fields"},
		{"unknown", parallel, parallel, none, 2, 1, ""},
		{"missing repeated edge", original, parallel, twice, 1, 1, "connections.add"},
		{"width", original, width, none, 1, 1, "project.fields"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, err := Verify(t.Context(), tc.a, tc.b, []byte(tc.rules))
			if err != nil || v.ExitCode() != tc.code || len(v.Unverified) != tc.unknown {
				t.Fatalf("%v status=%s %+v %+v", err, v.Status, v.Violations, v.Unverified)
			}
			if tc.rule != "" && (len(v.Violations) == 0 || v.Violations[0].Rule != tc.rule) {
				t.Fatal(v.Violations)
			}
		})
	}
}

func TestReviewVerificationErrors(t *testing.T) {
	p := project(t, source)
	for _, rules := range []string{`{}`, `{"version":2}`, `{"version":1}{}`, `{"version":1,"unknown":true}`, `{"version":1,"nodes":{"labels":{"missing":"X"}}}`, `{"version":1,"preserve":{"routes":null}}`, `{"version":1,"version":1}`, `{"version":1,"Version":1}`, `{"version":1,"connections":{"add":[{"from":"no","to":"b"}]}}`} {
		if _, err := Verify(t.Context(), p, p, []byte(rules)); err == nil || !strings.Contains(err.Error(), "expect:") {
			t.Errorf("unexpected verdict for %s: %v", rules, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Verify(ctx, p, p, []byte(`{"version":1}`)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
