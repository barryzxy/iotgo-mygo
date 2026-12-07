// Package smithchart draws a Smith chart: the impedance of a feed, its
// reflection coefficient and its standing-wave ratio, on the disk of the
// reflection-coefficient plane.
//
// Nothing here knows a protocol, a file or a word of the app's language. The
// impedances are the caller's, already normalized to its reference; the chart
// is one call in the view that shows it:
//
//	smithchart.Chart(c, smithchart.Props{
//		Points: []smithchart.Point{{Z: smithchart.Z{R: 2.4, X: -0.2}, VSWR: true}},
//		Labels: smithchart.Labels{Rings: true, Resistance: true, Reactance: true},
//		View:   &a.smithView,
//		Label:  "Feeder impedance",
//		OnPick: a.noteSmith,
//	})
//
// The chart's own plane is the disk where |Γ| is at most one, its axes
// pointing right and up as a printed chart's do, and its centre a matched
// load. Z and Gamma turn an impedance into a place there and back:
// Γ = (z − 1) / (z + 1), which maps a resistance to a circle centred at
// (r/(1+r), 0) with radius 1/(1+r), and a reactance to a circle centred at
// (1, 1/x) with radius 1/|x| kept to the piece on the disk. Those two
// families are the grid.
//
// It is drawn from a ui.Path in one Draw, since that is what a chart with no
// pixels of its own can be built out of: an arc is up to four cubic curves
// because a path holds no arc command, and no frames are asked for at all - a
// chart whose data changed is rebuilt by the app that holds it, and the
// rebuild paints it. The pointer reads an impedance back out of the same
// mapping, the arrow keys move that reading, Props.Snap can pull the pointer
// onto the sweep or the crossing it stands nearest without pulling the keys
// along with it, and everything the chart shows is also said to assistive
// technology, which is what makes it a chart rather than a picture of one.
// FormatZ and FormatGamma write a reading the way the chart writes it, for an
// app that repeats one beside the disk.
//
// What is graduated round the edge is what a printed chart carries, and what
// vue-smith-chart draws: the wavelengths toward the generator, marked every
// 0.002 of a wavelength and numbered every 0.01; the same places read the
// other way toward the load, a half wavelength behind; and the angle of the
// reflection coefficient, marked every 2 degrees and numbered every tenth.
// Labels.Rings, Labels.RimLoad and Labels.RimDegrees ask for the three of them
// one by one, Labels.FineGrid lays the dense net of rings and arcs a
// measurement is read between under the ones the grid is named for, and
// Props.Rotate turns the whole chart about its centre - half a turn is the
// admittance chart, the very same readings held the other way about.
//
// vue turns a group of its marks with the chart, so its figures go sideways
// with the rim; these are written upright, and the columns are spaced by the
// width of the figures themselves. That is why the room the chart asks its box
// for is measured from them rather than fixed, and why a chart given larger
// numbers is graduated wider.
//
// A printed chart is not drawn with the colours of the window it was screenshotted
// out of, so Scheme offers four sets for it: an instrument's screen, a slide, a
// journal figure, and four grays for a photocopier. Scheme.Palette is the one a
// caller hands to Props.Palette, and three rules say what is in it: the hue comes
// from the scheme, the strength from the level - a scheme's ink is painted whole for
// the line the reader came for and mixed back into the face for the grid it is read
// against - and the lightness from the theme, because a print's deepest inks are the
// same hue as a dark window and would vanish in it. A scheme names five roles and
// no more: the sweep, the second net, the standing-wave ring, the equal-Q arcs and
// the marks. The face, the rim and the figures stay the theme's.
//
// Colour is told apart twice over, by line as well, since a monotone copy, a
// colour-blind eye and a figure shrunk into a caption all lose the hues. Style is
// how a line is broken - whole, dashed, long-dashed, dash-and-dot, dotted - and the
// pattern is measured from the line's own width so a chart the size of a corner of
// the window still shows a broken line as broken. Palette.AdmittanceWidth is the
// second net's stroke, which is how a printed chart says which of its two nets the
// reading was taken on: the other one is drawn finer.
package smithchart
