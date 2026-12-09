package smithchart

import (
	"testing"
	"time"
)

// TestTrailDedupesNearbySamples 过近且过快的重复采样应被忽略。
func TestTrailDedupesNearbySamples(t *testing.T) {
	var tr Trail
	now := time.Now()
	z := Z{R: 0.8, X: 0.1}
	if !tr.Append(z, now) {
		t.Fatal("first sample")
	}
	if tr.Append(z, now.Add(100*time.Millisecond)) {
		t.Fatal("duplicate should not extend trail")
	}
	tr.MinInterval = 0
	if !tr.Append(Z{R: 0.95, X: 0.2}, now.Add(time.Second)) {
		t.Fatal("moved sample")
	}
	if tr.Len() != 2 {
		t.Fatalf("len %d", tr.Len())
	}
	if pts := tr.Points(); len(pts) != 2 {
		t.Fatalf("draw points %d", len(pts))
	}
}

// TestTrailSkipsInvalidLoads 无效负载不得进入 trail。
func TestTrailSkipsInvalidLoads(t *testing.T) {
	var tr Trail
	if tr.Append(Z{R: -0.2, X: 0.1}, time.Now()) {
		t.Fatal("negative r")
	}
	if tr.Len() != 0 {
		t.Fatal("trail should stay empty")
	}
}
