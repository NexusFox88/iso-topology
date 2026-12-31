package routing

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"testing"
)

func TestSavedTracksRespectEdgeIdentity(t *testing.T) {
	a := &model.Connector{From: "source", To: "sink"}
	b := &model.Connector{From: "source", To: "sink"}
	edges := []*model.Connector{a, b}
	r := &ReadingRouter{}
	saved := CaptureTracks(edges, []ConnectorRoute{{Index: 0, World: [][2]float64{{10, 22}, {70, 22}}}, {Index: 1, World: [][2]float64{{10, 72}, {70, 72}}}})
	if len(saved) != 2 || !AutomaticTracks(saved) {
		t.Fatal(saved)
	}
	c := &model.Connector{From: "sink", To: "source"}
	r.PreferRoutes([]*model.Connector{a, c, b}, saved)
	if len(r.prior) != 2 || r.prior[c] != nil || r.prior[a][0][1] != 22 || r.prior[b][0][1] != 72 {
		t.Fatal(r.prior)
	}
	for k, v := range saved {
		v.World[1][1] += 5
		saved[k] = v
	}
	r.PreferRoutes(edges, saved)
	if len(r.prior) != 0 {
		t.Fatal("diagonal preference replaced orthogonal path")
	}
	for k, v := range saved {
		v.PreserveCorners = true
		saved[k] = v
	}
	if AutomaticTracks(saved) {
		t.Fatal("manual route accepted as an inferred track")
	}
}
