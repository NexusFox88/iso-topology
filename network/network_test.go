package network

import (
	"bytes"
	"encoding/csv"
	"os"
	"slices"
	"strings"
	"testing"
)

func example(t *testing.T) ([]byte, *Inventory) {
	t.Helper()
	data, err := os.ReadFile("testdata/office.yaml")
	if err != nil {
		t.Fatal(err)
	}
	inv, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return data, inv
}

func TestBadInventory(t *testing.T) {
	data, _ := example(t)
	for _, p := range [][2]string{
		{"u: 37", "u: 42"}, {"height: 2", "height: 3"}, {"u: 25", "u: 0"}, {"u: 25", "u: 37"}, {"height: 2", "height: 0"},
		{"F02, R02]]", "F02, R01]]"}, {"pairs:", "pair:"}, {"R01, F02", "F01, F02"},
		{"access_a:A08", "access_a:A01"}, {"access_a:A08", "access_a:A99"}, {"id: C17", "id: C11"}, {"id: build02", "id: build01"},
		{"version: 1", "version: 1\nversion: 1"}, {"root: gateway", "root: build02"}, {"version: 1", "---\nversion: 1\n---"},
	} {
		if _, err := Parse(bytes.Replace(data, []byte(p[0]), []byte(p[1]), 1)); err == nil {
			t.Errorf("accepted %v", p)
		}
	}
}

var move = Move{"C17", "access_a:A08", "access_b:B08"}

func TestMove(t *testing.T) {
	data, inv := example(t)
	for _, quote := range []string{"", "'", "\""} {
		src := bytes.ReplaceAll(data, []byte(move.From), []byte(quote+move.From+quote))
		src = bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n"))
		proposed, err := Propose(src, move)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(proposed, bytes.Replace(src, []byte(move.From), []byte(move.To), 1)) {
			t.Fatal("unrelated bytes changed")
		}
		after, err := Parse(proposed)
		if err != nil {
			t.Fatal(err)
		}
		if err = inv.Verify(after, move); err != nil {
			t.Fatal(err)
		}
		reverted, err := Propose(proposed, Move{"C17", move.To, move.From})
		if err != nil || !bytes.Equal(src, reverted) {
			t.Fatal("rollback", err)
		}
		after.Devices[0].U--
		if inv.Verify(after, move) == nil {
			t.Fatal("unapproved movement")
		}
	}
	bad := move
	bad.To = "access_b:B07"
	wrong, err := Propose(data, bad)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := Parse(wrong)
	if err != nil || inv.Verify(candidate, move) == nil {
		t.Fatal("B07 should be valid but unauthorized", err)
	}
	for _, to := range []string{"access_b:B01", "access_b:B99", move.From, "build02:eth0", "a:\n"} {
		if _, err := Propose(data, Move{"C17", move.From, to}); err == nil {
			t.Errorf("accepted %q", to)
		}
	}
}

func result(t *testing.T, inv *Inventory, failure, device, status string) Result {
	t.Helper()
	report, err := inv.Analyze(failure)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range report.Results {
		if r.Device == device {
			if r.Status != status {
				t.Errorf("%s: expected %s, got %+v", failure, status, r)
			}
			return r
		}
	}
	t.Fatalf("missing %s", device)
	return Result{}
}

func TestImpacts(t *testing.T) {
	src, inv := example(t)
	result(t, inv, "device:access_a", "access_a", "removed")
	result(t, inv, "device:access_a", "build02", "lost")
	result(t, inv, "device:access_a", "backup", "unchanged")
	r := result(t, inv, "domain:feed_a", "build01", "degraded")
	if !slices.Equal(r.After, []string{"C02", "C04", "C06"}) || !slices.Equal(r.After, r.NewCritical) {
		t.Fatal(r)
	}
	result(t, inv, "cable:C03", "nas", "unchanged")
	result(t, inv, "device:patch_b", "build01", "degraded")
	result(t, inv, "device:patch_b", "backup", "unchanged")
	result(t, inv, "rack:A", "backup", "lost")
	result(t, inv, "cable:C01", "build02", "lost") // dual-connected hosts must not forward
	result(t, inv, "cable:C17", "build02", "lost")
	if _, err := inv.Analyze("domain:"); err == nil {
		t.Fatal("empty domain")
	}
	out, _ := Propose(src, move)
	proposed, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	r = result(t, proposed, "device:access_a", "build02", "unchanged")
	if !slices.Equal(r.After, []string{"C02", "C17"}) {
		t.Fatal(r)
	}
	inv.Cables = inv.Cables[:len(inv.Cables)-1]
	result(t, inv, "device:access_a", "build02", "already_offline")
}

func TestSchedule(t *testing.T) {
	_, inv := example(t)
	inv.Cables[0].Medium = " =formula"
	data, err := inv.Schedule()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil || len(rows) != 13 || rows[1][1] != "' =formula" || strings.Join(rows[12], ",") != "C17,Cat6A,A,37,access_a,A08,B,25,build02,eth0," {
		t.Fatal(rows, err)
	}
}

func TestTraceBothDirectionsAndLoops(t *testing.T) {
	_, inv := example(t)
	want := []Hop{{"C03", "access_a:A01", "patch_a:F01"}, {"C05", "patch_a:R01", "build01:eth0"}}
	for _, id := range []string{"C03", "C05"} {
		got, err := inv.Trace(id)
		if err != nil || !slices.Equal(want, got) {
			t.Fatalf("trace %s: %v %v", id, got, err)
		}
	}
	inv.Cables[2] = Cable{ID: "C03", A: "patch_b:R01", B: "patch_a:F01", Medium: "Cat6A"}
	inv.Cables[4] = Cable{ID: "C05", A: "patch_a:R01", B: "patch_b:F01", Medium: "Cat6A"}
	inv.Cables = slices.DeleteFunc(inv.Cables, func(c Cable) bool { return c.ID == "C04" || c.ID == "C06" })
	if _, err := inv.Trace("C05"); err == nil || !strings.Contains(err.Error(), "loop") {
		t.Fatal(err)
	}
}
