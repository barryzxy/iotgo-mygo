package smithchart

// The four ladders the chart draws: each family asks the caller's list first and
// its own density second, so a family can be drawn, thinned or left out without
// touching how the others are picked. Painting, numbering and snapping all read
// these four, which is what keeps a curve, its figure and the pull onto its
// crossing from ever disagreeing about which rungs exist.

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
// off the same ladders - the caller's list when it listed any, its density's
// ladder otherwise. The second net is thinned by the same rule, the crowding
// being a property of the curves rather than of which way round they are held.
func (ch *chart) admittanceResistance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Conductance
	if vals == nil {
		vals = ch.props.Grid.AdmittanceDensity.Resistance()
	}
	if ch.props.Grid.Thin {
		vals = thinResistance(vals, d.R, figureGap(pal))
	}
	return vals
}

func (ch *chart) admittanceReactance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Susceptance
	if vals == nil {
		vals = ch.props.Grid.AdmittanceDensity.Reactance()
	}
	if ch.props.Grid.Thin {
		vals = thinReactance(vals, d.R, figureGap(pal))
	}
	return vals
}
