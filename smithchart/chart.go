package smithchart

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

// keyStep is how far an arrow moves the reading, as a share of the disk's
// radius: far enough that a walk to a point of interest ends, short enough
// that it can be stopped where it should be.
const keyStep = 0.02

// Grid is which rings the chart's net is made of.
type Grid struct {
	// Density picks the ladder each family is drawn with, for a caller that
	// wants a chart busier or plainer rather than a list of rings. An
	// explicit Resistance or Reactance below wins over it, and a Density left
	// at zero says nothing either way.
	Density Density
	// Resistance and Reactance are the values each family is drawn for, in
	// the system's own units. Left out, they are the rings a printed chart
	// carries; an empty slice asks for none of that family at all.
	Resistance []float64
	Reactance  []float64
	// Admittance draws the conductance and susceptance net over the
	// impedance one, half a turn round the same disk: the same chart read the
	// other way, which is what a parallel equivalent is. Its own Density picks
	// how thickly it is laid, since two nets at their fullest would be one
	// shading. The rings it draws are the impedance ones turned over, so a
	// chart that says its readings as conductance turns the whole disk as
	// well - see Props.Rotate.
	Admittance        bool
	AdmittanceDensity Density
	// Thin cuts the crowded ends out of every ladder the chart draws, the named
	// one and the dense net under it. Each family of curves converges on the open
	// circuit and, past the matched point, back on the short one, so a long ladder
	// is a wall of ink at the two ends of the axis where no line can be pointed
	// at. With this said, a rung is drawn only where it stands the room the chart
	// asks of it from the rung kept before it, measured out from the matched centre,
	// and that room is doubled once for each stage of the tails: the middle keeps
	// its whole ladder, the mesh past it coarsens by steps rather than stopping at
	// one line, and the figures go with the curves they name.
	Thin bool
}

// Labels says which of the chart's own markings are drawn. What they say is
// never a word: the rings are named by figures, and the rim by a share of a
// wavelength or a degree, so nothing here has to be translated to be read.
type Labels struct {
	// Rings writes the wavelengths toward the generator round the edge, and
	// marks where the next one of them begins.
	Rings bool
	// RimLoad adds the second column of the same scale, the wavelengths
	// toward the load, just outside the generator's own. RimDegrees adds the
	// angle of the reflection coefficient, in degrees, outside both.
	RimLoad    bool
	RimDegrees bool
	// Resistance numbers each ring where it crosses the axis, and
	// Reactance each arc where its own curve runs out to the edge.
	Resistance bool
	Reactance  bool
	// Conductance and Susceptance number the second net's rings and arcs, in
	// its own colour. They say nothing at all while Grid.Admittance is not
	// drawn, since a figure naming a curve that is not there is worse than no
	// figure.
	Conductance bool
	Susceptance bool
	// FineGrid is the one thing in here that writes no figure: the dense net
	// of rings a printed chart lays under the ones it names, for reading a
	// measurement between two of them.
	FineGrid bool
	// Axis is the line of no reactance, drawn from the short circuit to the
	// open one. A chart's grid crosses it and is numbered along it, so a chart
	// without it is a chart whose figures float; it is said here rather than
	// left to the grid because a caller that wants only its sweep on the disk
	// wants no lines at all.
	Axis bool
	// Coordinates squares the disk with the other coordinate line: the places
	// whose reflection coefficient is purely imaginary, at right angles to the
	// axis through the matched centre. A printed chart carries it so a reading
	// can be squared against the axis it is off.
	Coordinates bool
	// Quality rings the disk with the arcs of equal Q, each through the short
	// circuit and the open one, numbered at its own top. They are the chart's
	// way of saying how reactive a circuit is for the resistance it brings
	// with it, which neither family of rings says on its own.
	Quality bool
	// StandingWave lays the voltage of the standing wave along the axis, the
	// measurement the chart is holding said as a line rather than as a point.
	// It needs a reading to be said at all: see its own comment in standing.go.
	StandingWave bool
}

// AllLabels is the chart with everything it can write written, which is what
// a picture of a chart for a document, or a hand-drawn example, wants. The
// axis is of them because every chart has always had it; the coordinate line,
// the Q arcs and the standing wave are not, because they are readings worked
// out on the disk rather than figures the disk itself carries.
func AllLabels() Labels {
	return Labels{
		Rings:      true,
		RimLoad:    true,
		RimDegrees: true,
		FineGrid:   true,
		Resistance: true,
		Reactance:  true,
		Axis:       true,
	}
}

// anyRim says whether a column of figures is written outside the disk's edge
// at all, which is what the room the chart asks its box for is kept for.
func (l Labels) anyRim() bool { return l.Rings || l.RimLoad || l.RimDegrees }

// Point is one impedance held up on the chart.
type Point struct {
	Z Z
	// Name is what the caller calls it, written beside it: the chart knows
	// no words of its own, so an unnamed point is a dot and nothing more.
	Name string
	// Color is the dot's own, where the caller has one to keep; left out,
	// it is the palette's.
	Color ui.Color
	// VSWR rings the chart through the point, which is what makes a standing
	// wave ratio something an eye can follow round the chart.
	VSWR bool
}

// Trace is a sweep: impedances measured one after another, joined by a line.
type Trace struct {
	Name   string
	Points []Z
	Color  ui.Color
}

// Props is what a chart is shown with.
type Props struct {
	Grid   Grid
	Labels Labels
	Points []Point
	Traces []Trace
	// View is the app's own memory of the chart: the reading the pointer is
	// asking for, and the size it was read at. Left out, the chart shows the
	// grid and the points but holds no reading of its own.
	View *View
	// Palette is the chart's look; left out, it follows the window's theme.
	Palette *Palette
	// Label names the chart to assistive technology, in the app's language,
	// and is the only string a chart asks its caller for.
	Label string
	// Rotate turns the whole chart about its centre, in degrees, clockwise as
	// it is looked at. Half a turn is the admittance chart, where the short
	// circuit reads as an open one and the chart is worked backwards: it is
	// the same disk and the same numbers, since nothing about a measurement
	// changes but the way it is held. A quarter turn hangs a chart that is
	// read from the top off the wall.
	Rotate float64
	// Scale is how much of the box the disk is given: one, or nothing said,
	// is the largest chart the box holds with room for its figures. Past it
	// the chart is zoomed in and its edge runs off what the box shows, which
	// is what a measurement crowded near one part of the disk asks for; below
	// it the whole chart shrinks, which is what a figure too small to read
	// asks for. The pointer, the keys and the rim all follow the disk it is
	// said to, so a reading taken on a zoomed chart is the same reading.
	Scale float64
	// Snap says what the pointer is pulled onto: the sweep it is passing over,
	// or the crossing of the net it is pointing at. Left at none, the reading is
	// the plain place the cursor stands, as it has always been. Only the pointer
	// is pulled - the arrows still walk the plane rung by rung, because a key
	// that snapped to the nearest crossing could never be used to step past it.
	Snap Snap
	// OnPick is called with the impedance the pointer let go of, or the one
	// an arrow key settled on. With none, the chart takes no pointer and no
	// keys at all: it is then a picture of a measurement, and a fine one.
	OnPick func(Z)
}

// View is what a chart remembers between builds. Its own fields are what it
// shows; the rest is how it comes back from a frame to the next.
type View struct {
	// Picked is where the pointer or the keys last put the reading, and
	// Shown says there is a reading to show at all. The chart writes both.
	// An app that wants a reading of its own on the chart says so with Show:
	// what is drawn is kept as a place on the plane rather than as the
	// impedance it stands for, because the disk's right edge is an open
	// circuit and its figures are beyond number going and coming, so
	// reading them back would lose the place altogether.
	Picked Z
	Shown  bool

	gamma Gamma
	held  bool
	disk  disk
	// pal is the look the last frame was painted with, kept beside the disk it
	// went with: the pointer has no theme to ask, and what it pulls to has to be
	// the net that was drawn rather than the ladder before it was thinned.
	pal  Palette
	keys ui.Handle
}

// Show puts the chart's reading at an impedance, as though the pointer had
// let go of it there. A place off the disk is no place on the chart, and
// takes the reading away rather than sliding it to the edge and calling it
// measured.
func (v *View) Show(z Z) {
	g := FromZ(z)
	if !g.Inside() {
		v.Shown = false
		return
	}
	v.set(g)
}

// Place is where the chart's reading stands, which is not the same thing as
// what impedance it is read as: at the disk's edge there is no impedance to
// round-trip back from, so an app that works a standing-wave ratio out of a
// reading has to work it out of the place. With no reading at all the centre
// is said, and Shown says that too.
func (v *View) Place() Gamma { return v.gamma }

// set is what the chart does with a place it has decided to read.
func (v *View) set(g Gamma) {
	v.gamma, v.Picked, v.Shown = g, g.Z(), true
}

// chart is a Chart for one build. It holds nothing that outlives the build;
// the props, the view and the app's own state do.
type chart struct {
	props Props
	view  *View
}

func newChart(props Props) *chart {
	ch := &chart{props: props, view: props.View}
	if ch.view == nil {
		ch.view = &View{}
	}
	return ch
}

// Chart shows a Smith chart as a native component: one call in the app's own
// view, filling what the layout gives it.
//
//	smithchart.Chart(c, smithchart.Props{
//		Points: []smithchart.Point{{Z: a.feeder, VSWR: true}},
//		Labels: smithchart.Labels{Rings: true, Resistance: true, Reactance: true},
//		View:   &a.smithView, Label: "Smith Chart", OnPick: a.noteSmith,
//	})
//
// It returns an element, which the app must not keep: only its props, its
// view and its handles outlive the build.
func Chart(c *ui.Context, props Props) ui.Element {
	return newChart(props).build(c)
}

// palette is the chart's colors: the caller's when it brought them, with the
// measures it left out filled in from the theme's.
func (ch *chart) palette(c *ui.Context) Palette {
	pal := DefaultPalette(c.Theme())
	if ch.props.Palette != nil {
		pal = ch.props.Palette.filled(pal)
	}
	return pal
}

func (ch *chart) build(c *ui.Context) ui.Element {
	pal := ch.palette(c)
	root := ui.Box(c.Key("smithchart")).Fill().Clip()
	root.Bind(&ch.view.keys)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		// The pointer's coordinates are the element's own, so the disk is
		// kept as the box measured it and only moved back for the painting:
		// this is the frame the next event has to be read against.
		// Turning it is said to the same disk the pointer is read from, so a
		// turned chart picks up the place it paints rather than the one a
		// straight chart would have put there.
		ch.view.disk = diskFor(ui.Rect{W: r.W, H: r.H}, ch.margin(pal)).
			turned(ch.props.Rotate * math.Pi / 180).zoomed(ch.zoom())
		ch.view.pal = pal
		// The box is what the chart promised the app around it, and a zoom past
		// one's own edge keeps the middle of the disk rather than the rim: what
		// no longer fits is cut here, because the box's Clip says nothing about
		// what a Draw callback paints and an uncut rim figure lands on a
		// neighbour's title.
		p.Clip(r, 0, func() {
			ch.paint(p, pal, ch.view.disk.offset(r.X, r.Y), r)
		})
	})
	root = root.Label(ch.props.Label).Description(ch.readout())
	if ch.props.OnPick != nil {
		root = root.Focusable().HandleInput(ch.pointer())
		ch.bindKeys(c)
	}
	return root
}

// zoom is the share of the box the disk is given. Nothing said is all of it,
// which is the chart a caller gets for asking nothing; anything else is
// worked out of the box it stands in, so a chart asked to fill twice the room
// it has is drawn twice as large rather than clipped to the same radius.
func (ch *chart) zoom() float32 {
	if ch.props.Scale <= 0 {
		return 1
	}
	return float32(ch.props.Scale)
}

// margin is how much each side of the box gives up to the figures written
// outside the disk's edge. A box too narrow for them still gets the largest
// disk it holds; the figures then run past it rather than shrink the chart
// they name.
func (ch *chart) margin(pal Palette) float32 {
	if ch.props.Labels.anyRim() {
		return rimRoom(pal, ch.props.Labels)
	}
	if ch.props.Labels.Reactance || ch.props.Labels.Resistance {
		return pal.TextSize * 0.6
	}
	return 0
}

// rimRoom is how far the rim's graduation reaches outside the disk's edge. The
// figures are turned with the rim, so what lies out along the radius is their
// height rather than their width, and the outermost thing written is the circle
// that closes the band: the room is measured from it, plus half its own stroke,
// so that the box is never told to hold a line cut in two. Of the columns the
// caller asked for, it is measured from the furthest out, and that column's
// numbers are the ones measured.
func rimRoom(pal Palette, l Labels) float32 {
	columns := rimColumns(l, pal)
	if len(columns) == 0 {
		return 0
	}
	return rimBezel(columns, pal) + 2
}

// resistance and reactance are the rings the grid is drawn for: what the caller
// listed when it listed any, and what its density asks for otherwise, cut back at
// the two ends of the axis when the chart is asked to thin them. The room a rung
// has to stand in is measured on the disk it is drawn on, so a chart zoomed past
// its own edge or shrunk into a corner thins itself for the size it is shown at.
func (ch *chart) resistance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Resistance
	if vals == nil {
		vals = ch.props.Grid.Density.Resistance()
	}
	if ch.props.Grid.Thin {
		vals = thinResistance(vals, d.R, figureGap(pal))
	}
	return vals
}

func (ch *chart) reactance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Reactance
	if vals == nil {
		vals = ch.props.Grid.Density.Reactance()
	}
	if ch.props.Grid.Thin {
		vals = thinReactance(vals, d.R, figureGap(pal))
	}
	return vals
}

// admittanceResistance and admittanceReactance are the same two families of
// the second net, which is the first turned over: a conductance ring is a
// resistance ring held the other way, so the values it is drawn for are read
// off the same ladders. The second net is thinned by the same rule, the crowding
// being a property of the curves rather than of which way round they are held.
func (ch *chart) admittanceResistance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.AdmittanceDensity.Resistance()
	if ch.props.Grid.Thin {
		vals = thinResistance(vals, d.R, figureGap(pal))
	}
	return vals
}

func (ch *chart) admittanceReactance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.AdmittanceDensity.Reactance()
	if ch.props.Grid.Thin {
		vals = thinReactance(vals, d.R, figureGap(pal))
	}
	return vals
}

// pointer is the chart's own take on the mouse and the finger: the place it
// is over is an impedance, read out of the same mapping the grid was drawn
// with. What is let go of is what the app is told.
func (ch *chart) pointer() func(ui.InputEvent) bool {
	return func(ev ui.InputEvent) bool {
		v := ch.view
		if v.disk.R <= 0 {
			return false
		}
		switch {
		case ev.Kind == ui.InputPointerDown && ev.Button == 0:
			ch.look(ev.X, ev.Y)
			v.held = true
			return true
		case ev.Kind == ui.InputPointerMove:
			ch.look(ev.X, ev.Y)
			return true
		case ev.Kind == ui.InputPointerUp:
			held := v.held
			v.held = false
			// A release the system took, or one with the pointer off the chart,
			// is the end of a drag rather than the caller saying which
			// impedance they meant.
			if held && !ev.Canceled && v.Shown {
				ch.props.OnPick(v.Picked)
			}
			return held
		}
		return false
	}
}

// look is what the pointer is reading: the impedance under it, where the
// pointer is on the disk, and nothing where it has gone off into the margin
// the figures live in or past the edge of the chart altogether - a reading
// that stuck to the edge would be a measurement that was never made. Where the
// chart was asked to snap, the place is pulled onto the sweep or the crossing
// it stands nearest before it is read, so what is painted, what is read out and
// what the app is told are all the one pulled place.
func (ch *chart) look(x, y float32) {
	g := ch.view.disk.gammaAt(x, y)
	if !g.Inside() {
		ch.view.Shown = false
		return
	}
	ch.view.set(ch.snap(g))
}

// bindKeys moves a reading about the chart without a pointer, which is what
// makes it a control rather than a picture: the arrows step over the plane
// and Enter says what was walked to, as letting go of the pointer does.
func (ch *chart) bindKeys(c *ui.Context) {
	step := func(dx, dy float64) func() {
		return func() {
			v := ch.view
			g := v.gamma
			if !v.Shown {
				// With no reading yet, the arrows begin at the matched
				// centre rather than at the edge of the chart.
				g = Gamma{}
			}
			g.Re += dx * keyStep
			g.Im += dy * keyStep
			if g.Magnitude() > 1 {
				// Running off the chart stops on its edge, and exactly on
				// it: a reading left a hair inside would walk out the open
				// circuit as a resistance of a thousand trillion, said as a
				// measurement rather than as an open.
				g = At(g.Angle(), 1)
			}
			v.set(g)
		}
	}
	ch.view.keys.OnShortcut(c, 0, ui.KeyLeft, step(-1, 0))
	ch.view.keys.OnShortcut(c, 0, ui.KeyRight, step(1, 0))
	ch.view.keys.OnShortcut(c, 0, ui.KeyUp, step(0, 1))
	ch.view.keys.OnShortcut(c, 0, ui.KeyDown, step(0, -1))
	ch.view.keys.OnShortcut(c, 0, ui.KeyEnter, func() {
		v := ch.view
		if !v.Shown {
			return
		}
		ch.props.OnPick(v.Picked)
	})
}

// readout is what the chart says about itself to assistive technology: the
// reading the pointer is asking for, or the points it holds. Figures need no
// translation, which is why the chart can say them itself.
func (ch *chart) readout() string {
	if ch.view.Shown {
		return FormatZ(ch.view.Picked)
	}
	var parts []string
	for _, p := range ch.props.Points {
		g := FromZ(p.Z)
		if !g.Inside() {
			continue
		}
		if p.Name != "" {
			parts = append(parts, p.Name+" "+FormatZ(p.Z))
			continue
		}
		parts = append(parts, FormatZ(p.Z))
	}
	return strings.Join(parts, ", ")
}
