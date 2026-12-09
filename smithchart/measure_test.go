package smithchart

import (
	"math"
	"testing"
)

// TestNormalizeZRoundTripsOhms 归一化与反归一化往返物理阻抗。
func TestNormalizeZRoundTripsOhms(t *testing.T) {
	z, ok := NormalizeZ(75, -12.5, 50)
	if !ok {
		t.Fatal("normalize")
	}
	if !nearly(z.R, 1.5) || !nearly(z.X, -0.25) {
		t.Fatalf("z=%+v", z)
	}
	r, x := DenormalizeZ(z, 50)
	if !nearly(r, 75) || !nearly(x, -12.5) {
		t.Fatalf("ohms %v %v", r, x)
	}
}

// TestZFromVSWRPhaseMatchesKnownResistance VSWR 3、零相位为实轴纯阻。
func TestZFromVSWRPhaseMatchesKnownResistance(t *testing.T) {
	z, ok := ZFromVSWRPhase(3, 0)
	if !ok {
		t.Fatal("ok")
	}
	if !nearly(z.R, 3) || !nearly(z.X, 0) {
		t.Fatalf("z=%+v", z)
	}
	mag, ok := GammaMagFromVSWR(3)
	if !ok || !nearly(mag, 0.5) {
		t.Fatalf("mag %v", mag)
	}
}

// TestGammaMagFromVSWRAtOpen 开路 |Γ|=1，VSWR 无穷。
func TestGammaMagFromVSWRAtOpen(t *testing.T) {
	mag, ok := GammaMagFromVSWR(math.Inf(1))
	if !ok || mag != 1 {
		t.Fatalf("mag %v ok %v", mag, ok)
	}
}

// TestZFromForwardReflectWatts 正反向功率与相位落在 VSWR 3 实轴。
func TestZFromForwardReflectWatts(t *testing.T) {
	pFwd := 100.0
	pRef := pFwd / 4 // |Γ|=1/2 → 实轴 VSWR 3
	z, ok := ZFromForwardReflectWatts(pFwd, pRef, 0, 50)
	if !ok {
		t.Fatal("expected z")
	}
	if !nearly(z.R, 3) || !nearly(z.X, 0) {
		t.Fatalf("z=%+v", z)
	}
	pf := WattsFromDBm(30)
	pr := WattsFromDBm(23.979)
	z2, ok := ZFromForwardReflectWatts(pf, pr, 0, 50)
	if !ok || math.Abs(z2.R-3) > 0.01 {
		t.Fatalf("dbm-derived watts z=%+v ok=%v", z2, ok)
	}
}
