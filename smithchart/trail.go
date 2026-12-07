package smithchart

import (
	"math"
	"time"
)

// ValidLoadZ says whether a normalized impedance is a passive load the chart
// can show and match: on the unit disk with positive resistance.
func ValidLoadZ(z Z) bool {
	return InsideUnitDisk(z) && z.R > 0
}

// Trail keeps recent chart positions for a live feed. It drops duplicates that
// sit too close together or arrive too soon, and caps length so a long run does
// not paint one solid smear.
type Trail struct {
	// Max is how many points to keep; zero means smithTrailDefaultMax.
	Max int
	// MinGap is the least |Δz| before another sample is kept; zero uses default.
	MinGap float64
	// MinInterval is the shortest time between samples at the same place; zero
	// uses one second.
	MinInterval time.Duration

	pts []Z
	at  time.Time
}

const (
	trailDefaultMax      = 240
	trailDefaultMinGap   = 0.008
	trailDefaultInterval = time.Second
)

func (t *Trail) limits() (max int, gap float64, every time.Duration) {
	max, gap, every = trailDefaultMax, trailDefaultMinGap, trailDefaultInterval
	if t.Max > 0 {
		max = t.Max
	}
	if t.MinGap > 0 {
		gap = t.MinGap
	}
	if t.MinInterval > 0 {
		every = t.MinInterval
	}
	return max, gap, every
}

// Append tries to record z at at. It returns whether the trail grew.
func (t *Trail) Append(z Z, at time.Time) bool {
	if !ValidLoadZ(z) {
		return false
	}
	_, gap, every := t.limits()
	if len(t.pts) > 0 {
		last := t.pts[len(t.pts)-1]
		if math.Hypot(z.R-last.R, z.X-last.X) < gap && at.Sub(t.at) < every {
			return false
		}
	}
	t.pts = append(t.pts, z)
	t.at = at
	max, _, _ := t.limits()
	if len(t.pts) > max {
		t.pts = append([]Z(nil), t.pts[len(t.pts)-max:]...)
	}
	return true
}

// Clear drops every sample.
func (t *Trail) Clear() {
	t.pts, t.at = nil, time.Time{}
}

// Len is how many samples are held.
func (t *Trail) Len() int { return len(t.pts) }

// Points returns a copy of valid samples for drawing a trace. Fewer than two
// valid points yields nil.
func (t *Trail) Points() []Z {
	if len(t.pts) < 2 {
		return nil
	}
	out := make([]Z, 0, len(t.pts))
	for _, z := range t.pts {
		if ValidLoadZ(z) {
			out = append(out, z)
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// TrailTrace is a sweep line through trail points, using the palette trace ink.
func TrailTrace(points []Z, pal Palette) Trace {
	if len(points) < 2 {
		return Trace{}
	}
	return Trace{Points: append([]Z(nil), points...), Color: pal.Trace}
}
