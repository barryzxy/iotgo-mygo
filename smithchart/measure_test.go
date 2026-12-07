package smithchart

import (
	"math"
	"testing"
)

// Normalize and denormalize round-trip physical impedance.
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

// VSWR three at zero phase is a pure resistance on the real axis.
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

// An open circuit has |Γ| = 1 and infinite VSWR.
func TestGammaMagFromVSWRAtOpen(t *testing.T) {
	mag, ok := GammaMagFromVSWR(math.Inf(1))
	if !ok || mag != 1 {
		t.Fatalf("mag %v ok %v", mag, ok)
	}
}

// Forward and reflected power with phase land on the real axis at VSWR 3.
func TestZFromForwardReflectWatts(t *testing.T) {
	pFwd := 100.0
	pRef := pFwd / 4 // |Γ| = 1/2 → VSWR 3 on the real axis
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
