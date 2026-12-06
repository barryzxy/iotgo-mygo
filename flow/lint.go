package flow

import (
	"fmt"
	"strings"
)

// A hand-drawn screen goes wrong in two ways no picture of it shows at a
// glance: a pipe that was meant to run flat leaves its stage a few units
// high and draws itself a slow slope nobody designed, and a box put down
// beside another ends up half on top of it. Neither is illegal — Validate
// lets both through, and a deliberate diagonal is a legitimate thing to
// draw — so they come back as findings rather than errors, for whoever
// reviews a screen: a report panel, a build, a person.
//
// The near-miss only counts while it is small. A line that drops ninety
// units was designed that way; one that drops five was a hand that slipped,
// and the difference is the whole reason to look.

// findingSlack is how far apart two ports may be and still read as a slip
// of the hand rather than a slope someone meant to draw.
const findingSlack = 8

// FindingKind is what a screen got wrong that is worth a person's eye.
type FindingKind int

const (
	// FindingSlantHoriz is a pipe between two side ports whose stages are
	// not on the same middle line, so the pipe slopes.
	FindingSlantHoriz FindingKind = iota
	// FindingSlantVert is a lead between two top or bottom ports whose
	// centers are not above each other.
	FindingSlantVert
	// FindingOverlap is two nodes drawn partly on top of each other.
	FindingOverlap
)

// String names the finding for logs and tests.
func (k FindingKind) String() string {
	switch k {
	case FindingSlantHoriz:
		return "slant"
	case FindingSlantVert:
		return "vertical slant"
	case FindingOverlap:
		return "overlap"
	}
	return "finding"
}

// Finding is one thing worth looking at, said as data: who is involved and
// by how much, so whoever shows it can put words on it in their own
// language.
type Finding struct {
	Kind FindingKind
	// Nodes are the node IDs involved, and Link what joins them, empty for
	// a pair of nodes that simply sit on each other.
	Nodes []string
	Link  string
	// Delta is how far off it is, in the screen's units: for a slant the
	// difference between two middle lines, for an overlap the share of the
	// smaller box that is covered, from 0 to 1.
	Delta float32
}

// String is the finding in one line, for a log or a test failure.
func (f Finding) String() string {
	switch f.Kind {
	case FindingOverlap:
		return fmt.Sprintf("nodes %s cover %.0f%% of each other", strings.Join(f.Nodes, " and "), f.Delta*100)
	}
	return fmt.Sprintf("%s %s between %s is off by %.1f units", f.Link, f.Kind, strings.Join(f.Nodes, " and "), f.Delta)
}

// Lint reports what a screen looks like rather than what it is: it returns
// no error, because none of these findings stops a screen drawing. A
// screen that has not been checked for hard mistakes should be Validate's
// business first.
func (d *Doc) Lint() []Finding {
	var out []Finding
	out = append(out, d.slants()...)
	return append(out, d.overlaps()...)
}

// slants finds the leads that were meant to be flat and are not. Only a
// straight lead with both ends at a node's side is looked at: one that
// turns at via points or routes along the axes is drawn in steps anyway,
// and a lead to a place on the
// canvas has no middle line of its own.
func (d *Doc) slants() []Finding {
	var out []Finding
	for _, l := range d.Links {
		if l.Route != RouteStraight || len(l.Via) > 0 {
			continue
		}
		from, fromSide, ok1 := resolvePort(d, l.From)
		to, toSide, ok2 := resolvePort(d, l.To)
		if !ok1 || !ok2 {
			continue
		}
		horizontal := isSide(fromSide, SideLeft, SideRight) && isSide(toSide, SideLeft, SideRight)
		vertical := isSide(fromSide, SideTop, SideBottom) && isSide(toSide, SideTop, SideBottom)
		if !horizontal && !vertical {
			continue
		}
		delta := from.Y - to.Y
		kind := FindingSlantHoriz
		if vertical {
			delta, kind = from.X-to.X, FindingSlantVert
		}
		if delta < 0 {
			delta = -delta
		}
		if delta == 0 || delta > findingSlack {
			continue
		}
		out = append(out, Finding{
			Kind:  kind,
			Nodes: []string{l.From.Node, l.To.Node},
			Link:  linkName(l),
			Delta: delta,
		})
	}
	return out
}

// overlaps finds the nodes drawn on top of each other. A group's frame is
// left out of both sides: its whole point is to hold what sits inside it.
func (d *Doc) overlaps() []Finding {
	nodes := d.VisibleNodes()
	boxes := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n.Shape != ShapeGroup {
			boxes = append(boxes, n)
		}
	}
	var out []Finding
	for i, a := range boxes {
		for _, b := range boxes[i+1:] {
			share := cover(a.Box, b.Box)
			if share <= 0.25 {
				continue
			}
			out = append(out, Finding{
				Kind:  FindingOverlap,
				Nodes: []string{a.ID, b.ID},
				Delta: share,
			})
		}
	}
	return out
}

// cover is how much of the smaller of
// two boxes the other one sits on, from
// 0 to 1. Boxes that only touch along an edge cover nothing.
func cover(a, b Box) float32 {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.Right(), b.Right())
	y1 := min(a.Bottom(), b.Bottom())
	if x1 <= x0 || y1 <= y0 {
		return 0
	}
	small := min(a.W*a.H, b.W*b.H)
	if small <= 0 {
		return 0
	}
	return (x1 - x0) * (y1 - y0) / small
}

// isSide reports whether a port is at one of the sides named.
func isSide(s Side, of ...Side) bool {
	for _, want := range of {
		if s == want {
			return true
		}
	}
	return false
}

// linkName is a link for a finding to
// point at: the ID its author gave it,
// or the two ends it joins when it has none.
func linkName(l Link) string {
	if l.ID != "" {
		return fmt.Sprintf("link %q", l.ID)
	}
	return fmt.Sprintf("lead %s->%s", l.From.Node, l.To.Node)
}
