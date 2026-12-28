package drawing

import (
	"encoding/xml"
	"os"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/network"
)

func example(t *testing.T) Request {
	t.Helper()
	data, err := os.ReadFile("../testdata/office.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return Request{Source: string(data), Failure: "device:access_a", Move: &network.Move{Cable: "C17", From: "access_a:A08", To: "access_b:B08"}}
}

func TestNetworkMoveScenes(t *testing.T) {
	q := example(t)
	p, err := Preview(q)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Stages) != 3 || p.Proposal != strings.Replace(q.Source, q.Move.From, q.Move.To, 1) {
		t.Fatal("incomplete move")
	}
	for i, s := range p.Stages {
		if len(s.SVG) != 3 || s.Impact == nil {
			t.Fatal(s.Name)
		}
		want := []string{"lost", "lost", "unchanged"}[i]
		if s.Impact.Results[3].Device != "build02" || s.Impact.Results[3].Status != want {
			t.Fatalf("unexpected impact %+v", s.Impact)
		}
		for view, svg := range s.SVG {
			var root struct {
				XMLName xml.Name `xml:"svg"`
			}
			if err := xml.Unmarshal([]byte(svg), &root); err != nil {
				t.Fatal(view, err)
			}
			if i == 1 {
				if strings.Contains(svg, "C17") {
					t.Fatal("ghost cable", view)
				}
			} else {
				if !strings.Contains(svg, []string{q.Move.From, "", q.Move.To}[i]) || !strings.Contains(svg, "build02:eth0") {
					t.Fatal("stale endpoint", view)
				}
				if view == "iso" && (strings.Count(svg, "<circle ") != 2 || !strings.Contains(svg, "prefers-reduced-motion")) {
					t.Fatal("missing plugs or motion preference")
				}
			}
		}
	}
	if !strings.Contains(p.Stages[0].Schedule, "access_a,A08") || !strings.Contains(p.Stages[2].Schedule, "access_b,B08") || strings.Contains(p.Stages[1].Schedule, "C17,") {
		t.Fatal("inconsistent cable schedule")
	}
}

func TestNetworkAllCables(t *testing.T) {
	q := example(t)
	inv, err := network.Parse([]byte(q.Source))
	if err != nil {
		t.Fatal(err)
	}
	inv.Devices[0].Name = "</title><script>!"
	for _, c := range inv.Cables {
		svg, err := SVG(inv, "iso", Options{Focus: c.ID})
		if err != nil || strings.Contains(svg, "<script>") || strings.Contains(svg, "@keyframes") || !strings.Contains(svg, c.A) || !strings.Contains(svg, c.B) {
			t.Fatalf("%s: %v", c.ID, err)
		}
	}
	q.Focus = "C03"
	if _, err := Preview(q); err == nil {
		t.Error("accepted focus on different cable")
	}
	q.Move = nil
	p, err := Preview(q)
	if err != nil || len(p.Stages[0].Trace) != 2 {
		t.Fatal("panel trace", err)
	}
}

func TestNetworkElevationUsesBottomU(t *testing.T) {
	q := example(t)
	inv, err := network.Parse([]byte(q.Source))
	if err != nil {
		t.Fatal(err)
	}
	svg, err := SVG(inv, "elevation", Options{})
	if err != nil {
		t.Fatal(err)
	}
	// The drawing starts at y=144 and U37 occupies the sixth row.
	if !strings.Contains(svg, `<g data-id="access_a"><title>Access A · switch</title><rect x="91" y="244" width="466" height="19"`) || !strings.Contains(svg, "U41–42") {
		t.Fatal("rack unit shifted")
	}
}
