// package flow draws read-only runtime screens in native MyGo UI, built
// entirely out of Go values: shapes, positions, text, indicator rows, pipes
// whose dashes run or whose comet glides, and the state each part reads from
// a tag.
//
// A screen is a *Doc, made with the builder or filled in by hand, and
// shown with one component call:
//
//	doc := flow.New("Transmitter", 1920, 800).
//		Node("osc", flow.ShapeRectRound).At(20, 40, 150, 110).Title("Oscillator").
//		Dot("+15V", "osc.p15").
//		Node("buf", flow.ShapeTriangle).At(210, 30, 200, 140).Title("Buffer").
//		Link("osc", flow.SideRight, "buf", flow.SideLeft).Flow(flow.FlowForward).
//		MustDoc()
//
//	flow.Diagram(c, flow.DiagramProps{Doc: doc, Resolver: values.Value})
//
// Positions are the screen's own units, as drawn on paper; the view scales
// them by its zoom when it places elements and builds paths, so a screen
// keeps its proportions in any window. Nothing is read from a file and no
// protocol is known here: values come from props.Resolver, called while the
// view builds, and every label comes from the caller.
//
// Shapes are drawn with ui.Path in an element's Draw, and the same path
// answers HitTest, so a pointer reaches a triangle only where it paints.
// Pipes are painted in one Draw for the whole screen, and frames are asked
// for only while something flows or while the screen comes to a size the
// operator asked for.
//
// README.md beside this file is the guide its authors read: what every call
// is for, how a pipe finds its two ports, what makes one run and what
// leaves it still, and how a screen takes its values from an app that
// knows some protocol this one does not.
package flow
