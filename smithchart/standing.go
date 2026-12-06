package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// A standing wave is the same measurement the chart is holding, said along the
// line instead of on the disk: the wave that comes back meets the one that was
// sent, and where their phases agree the voltage stands high and where they
// disagree it stands low. The places it does either are a half wavelength
// apart, which is the distance the chart's own rim is graduated with, so the
// line is laid along the disk's diameter - the load at the short circuit end,
// half a wavelength at the other - and its height is the voltage standing
// there. A matched line is the flat band that comes out of that, which is what
// a matched line is: the same voltage everywhere.

// waveSamples is how many places along the line the envelope is read at. It is
// odd so the middle of the line is one of them, and enough that a wave with
// four or five crests across the disk is drawn as the curve it is rather than
// as the corners of it.
const waveSamples = 121

// crest is the envelope read at one place along the line: where it stands in
// the chart's own units, from minus one at the load to one half a wavelength
// away, and how far it reaches off the axis in those same units - a share of
// the disk's radius, which is what a disk turns into DIPs.
type crest struct {
	at   float32
	tall float32
}

// StandingWaveAt is how large the voltage stands so many wavelengths from the
// load, on a line whose reflection coefficient at the load is g. The incident
// wave is one, so a matched line reads one everywhere and a line that returns
// everything reads nothing at its nodes. The phase turns twice as fast as the
// distance, since the wave has to run out and come back to meet itself, which
// is why half a wavelength is the whole of the story.
func StandingWaveAt(g Gamma, wavelengths float64) float64 {
	m := math.Min(g.Magnitude(), 1)
	// A reading at the centre returns nothing at all, and its phase is said to
	// be zero rather than left undefined: the answer does not depend on it.
	phase := g.Angle() - 4*math.Pi*wavelengths
	return math.Sqrt(1 + m*m + 2*m*math.Cos(phase))
}

// waveTall is that as a share of the tallest the same line ever stands, so
// that one is an antinode and the smallest a node - the ratio a standing-wave
// meter is read with, upside down.
func waveTall(g Gamma, wavelengths float64) float64 {
	m := math.Min(g.Magnitude(), 1)
	return StandingWaveAt(g, wavelengths) / (1 + m)
}

// waveCrests is the envelope sampled along the diameter, the tallest of them
// reaching that share of the radius off the axis. It is worked out in the
// chart's own plane so that a turned chart lays its line along its own diameter
// and a disk drawn small keeps the shape a disk drawn large shows, and painted
// from the samples rather than from a formula, which is what keeps the curve,
// the shading and the ticks telling one story.
func waveCrests(g Gamma, reach float32) []crest {
	out := make([]crest, waveSamples)
	for i := range out {
		f := float64(i) / (waveSamples - 1)
		out[i] = crest{
			at:   float32(-1 + 2*f),
			tall: float32(waveTall(g, f*0.5)) * reach,
		}
	}
	return out
}

// wave is the reading the standing wave is said from: what the pointer or the
// keys last settled on, and failing that the first place the chart holds up
// that is on the disk at all. With neither there is no measurement to lay along
// the line, and a wave said of nothing would be a band across the chart rather
// than an answer.
func (ch *chart) wave() (Gamma, bool) {
	if v := ch.view; v.Shown {
		return v.gamma, true
	}
	for _, pt := range ch.props.Points {
		if g := FromZ(pt.Z); g.Inside() {
			return g, true
		}
	}
	return Gamma{}, false
}

// paintWave lays the envelope along the disk's diameter: a pale band for the
// wave's reach, a stronger line for its crest, and a tick where it falls and
// where it stands. The whole of it is kept inside the disk, since the line it
// stands for runs on past both ends of the chart.
func (ch *chart) paintWave(p *ui.Painter, pal Palette, d disk) {
	g, ok := ch.wave()
	if !ok || d.R <= 0 {
		return
	}
	crests := waveCrests(g, pal.WaveReach)
	face := &ui.Path{}
	circle(face, d, Circle{R: 1})
	p.ClipPath(face, func() {
		// The glow first and widest, so the crests read as the top of a thing
		// rather than as a curve laid on a grid.
		p.FillPath(waveRibbon(d, crests, 1.6), pal.Wave.Alpha(0.12))
		ribbon := waveRibbon(d, crests, 1)
		p.FillPath(ribbon, pal.Wave.Alpha(0.3))
		p.StrokePath(ribbon.Join(ui.RoundJoin), max(pal.RingWidth, 0.5), pal.Wave)
		paintWaveNodes(p, pal, d, g, crests)
	})
}

// waveRibbon is the closed band between the envelope and its mirror, reached
// over that much further than it stands: one path for the shading and the line
// drawn around it, so the two cannot get out of step with each other.
func waveRibbon(d disk, crests []crest, k float32) *ui.Path {
	path := &ui.Path{}
	for i, c := range crests {
		x, y := d.at(Gamma{Re: float64(c.at), Im: float64(c.tall) * float64(k)})
		if i == 0 {
			path.MoveTo(x, y)
			continue
		}
		path.LineTo(x, y)
	}
	for i := len(crests) - 1; i >= 0; i-- {
		c := crests[i]
		x, y := d.at(Gamma{Re: float64(c.at), Im: -float64(c.tall) * float64(k)})
		path.LineTo(x, y)
	}
	return path.Close()
}

// paintWaveNodes ticks where the wave falls to its node and where it stands at
// its antinode, which are the two places a line is measured at and the reason
// the envelope is worth drawing rather than the ratio alone. A matched line has
// neither, and is left without ticks rather than with one at every sample.
func paintWaveNodes(p *ui.Painter, pal Palette, d disk, g Gamma, crests []crest) {
	if g.Magnitude() <= 0 {
		return
	}
	tick := float64(max(pal.Dot, 2)) / float64(d.R)
	for i := 1; i < len(crests)-1; i++ {
		prev, at, next := crests[i-1].tall, crests[i].tall, crests[i+1].tall
		falls, stands := at < prev && at < next, at > prev && at > next
		if !falls && !stands {
			continue
		}
		// A crest is ticked beyond the envelope it belongs to and a node
		// across the axis, which is the way a printed chart marks the two: one
		// says how high, the other says where the line is short.
		lo, hi := float64(at), float64(at)+tick
		if falls {
			lo, hi = -tick, tick
		}
		x0, y0 := d.at(Gamma{Re: float64(crests[i].at), Im: lo})
		x1, y1 := d.at(Gamma{Re: float64(crests[i].at), Im: hi})
		p.Line(x0, y0, x1, y1, max(pal.RingWidth, 0.5), pal.Wave)
	}
}
