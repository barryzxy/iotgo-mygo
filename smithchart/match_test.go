package smithchart

import "testing"

func TestComputeMatchAdviceL(t *testing.T) {
	a := ComputeMatchAdvice(Z{R: 0.4, X: 0.3}, 50, 1e6, MatchOptions{Topologies: []MatchTopology{MatchTopologyL}})
	if a.Status != MatchOK {
		t.Fatalf("status=%s msg=%s", a.Status, a.Message)
	}
	if len(a.Solutions) == 0 {
		t.Fatal("expected L solutions")
	}
}

func TestComputeMatchAdvicePiT(t *testing.T) {
	a := ComputeMatchAdvice(Z{R: 0.4, X: 0.3}, 50, 1e6, MatchOptions{})
	if a.Status != MatchOK {
		t.Fatalf("status=%s", a.Status)
	}
	if len(a.Solutions) < 2 {
		t.Fatalf("want multi solutions, got %d", len(a.Solutions))
	}
	for i := 1; i < len(a.Solutions); i++ {
		if a.Solutions[i].Score+1e-9 < a.Solutions[i-1].Score {
			t.Fatalf("not sorted by score")
		}
	}
}

func TestComputeMatchAdviceMatched(t *testing.T) {
	a := ComputeMatchAdvice(Z{R: 1.01, X: 0}, 50, 1e6, MatchOptions{})
	if a.Status != MatchMatched {
		t.Fatalf("want matched, got %s", a.Status)
	}
}

// BuildMatchWaypoints should end near the match centre for a known L solution.
func TestBuildMatchWaypointsReachesCentre(t *testing.T) {
	a := ComputeMatchAdvice(Z{R: 0.4, X: 0.3}, 50, 1e6, MatchOptions{Topologies: []MatchTopology{MatchTopologyL}})
	if a.Status != MatchOK || len(a.Solutions) == 0 {
		t.Fatal("need an L solution")
	}
	wp := a.Solutions[0].Waypoints
	if len(wp) < 2 {
		t.Fatal("path too short")
	}
	end := wp[len(wp)-1]
	if matchResidual(end) > 0.05 {
		t.Fatalf("path end %+v too far from centre", end)
	}
}
