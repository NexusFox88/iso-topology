package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
	"reflect"
	"testing"
)

func TestNegotiatedScarceCorridor(t *testing.T) {
	c := func(p [][2]float64) negotiatedCandidate {
		return negotiatedCandidate{Points: p, Bends: geometry.PlanBends(p), Length: geometry.PlanLen(p)}
	}
	req := []negotiatedRequest{{Width: 2, Candidates: []negotiatedCandidate{c([][2]float64{{0, 0}, {100, 0}}), c([][2]float64{{0, 0}, {0, 30}, {100, 30}, {100, 0}})}}, {Width: 2, Candidates: []negotiatedCandidate{c([][2]float64{{20, 0}, {80, 0}})}}}
	chosen, r := negotiate(req)
	if chosen[0] != 1 || r.After.Overlap != 0 || r.After.Physical != 0 {
		t.Fatalf("flexible route did not yield: %v %+v", chosen, r)
	}
	for i := 0; i < 5; i++ {
		next, report := negotiate(req)
		if !reflect.DeepEqual(chosen, next) || !reflect.DeepEqual(r, report) {
			t.Fatal("nondeterministic negotiation")
		}
	}
}
func TestNegotiatedDoesNotBuyPhysicalFailure(t *testing.T) {
	req := []negotiatedRequest{{Width: 2, Candidates: []negotiatedCandidate{{Points: [][2]float64{{0, 0}, {100, 0}}}, {Points: [][2]float64{{0, 30}, {100, 30}}, Physical: 1}}}, {Width: 2, Candidates: []negotiatedCandidate{{Points: [][2]float64{{20, 0}, {80, 0}}}}}}
	chosen, r := negotiate(req)
	if chosen[0] != 0 || r.Status != "needs-attention" {
		t.Fatal("unsafe solution certified", chosen, r)
	}
}
func TestNegotiatedCapacity(t *testing.T) {
	region := []geometry.ScreenRegion{{{{0, -30}, {100, -30}, {100, -10}, {0, -10}}}, {{{0, 10}, {100, 10}, {100, 30}, {0, 30}}}}
	capacity, w := corridorCapacity([2]float64{10, 0}, [2]float64{90, 0}, 10, region)
	if capacity != 2 || w != 20 {
		t.Fatal(capacity, w)
	}
}

func TestNegotiatedReversedScarcityOrder(t *testing.T) {
	flexible := negotiatedRequest{Width: 2, Candidates: []negotiatedCandidate{{Points: [][2]float64{{0, 0}, {100, 0}}}, {Points: [][2]float64{{0, 30}, {100, 30}}}}}
	fixed := negotiatedRequest{Width: 2, Candidates: []negotiatedCandidate{{Points: [][2]float64{{20, 0}, {80, 0}}}}}
	for _, req := range [][]negotiatedRequest{{flexible, fixed}, {fixed, flexible}} {
		_, r := negotiate(req)
		if r.After.Overlap != 0 || r.After.Physical != 0 {
			t.Fatalf("scarcity depends on insertion order: %+v", r)
		}
	}
}

func TestNegotiatedCapacityAffectsSelection(t *testing.T) {
	narrow := negotiatedCandidate{Points: [][2]float64{{0, 0}, {100, 0}}, Corridors: []candidateCorridor{{A: [2]float64{0, 0}, B: [2]float64{100, 0}, Capacity: 1, Width: 12, Pitch: 10}}}
	wide := negotiatedCandidate{Points: [][2]float64{{0, 40}, {100, 40}}}
	req := []negotiatedRequest{{Width: 2, Candidates: []negotiatedCandidate{narrow, wide}}, {Width: 2, Candidates: []negotiatedCandidate{{Points: [][2]float64{{0, 9}, {100, 9}}}}}}
	chosen, r := negotiate(req)
	if r.Before.Capacity == 0 || r.After.Capacity != 0 || chosen[0] != 1 {
		t.Fatalf("capacity did not constrain assignment: %v %+v", chosen, r)
	}
}

func TestNegotiatedBudgetKeepsAcceptedAssignment(t *testing.T) {
	req := make([]negotiatedRequest, 64)
	for i := range req {
		req[i].Width = 2
		for k := 0; k < 16; k++ {
			req[i].Candidates = append(req[i].Candidates, negotiatedCandidate{Points: [][2]float64{{0, float64(k)}, {100, float64(k)}}})
		}
	}
	selected, r := negotiate(req)
	if !r.Exhausted || r.Operations > r.Budget || r.Status != "budget-exhausted" {
		t.Fatalf("unbounded or incorrectly certified: %+v", r)
	}
	overlap := 0.0
	for i, k := range selected {
		for j := 0; j < i; j++ {
			overlap += routePairCost(req[i].Candidates[k].Points, req[j].Candidates[selected[j]].Points, 8).overlap
		}
	}
	if math.Abs(overlap-r.After.Overlap) > .01 {
		t.Fatalf("published a partially evaluated assignment: %v != %v", overlap, r.After.Overlap)
	}
}
