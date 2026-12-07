package layout

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollEdgeStyle picks how a bar separates from content under it.
type ScrollEdgeStyle int

const (
	// ScrollEdgeGlass caps the bar in one glass capsule.
	ScrollEdgeGlass ScrollEdgeStyle = iota
	// ScrollEdgeSoft fades content into the background, no blur.
	ScrollEdgeSoft
	// ScrollEdgeHard frosts content evenly under the bar.
	ScrollEdgeHard
	// ScrollEdgeBlur blurs content, more nearer the edge.
	ScrollEdgeBlur
)

// Extra room effects take past the bar.
const (
	scrollEdgeSoftExtra = 10
	scrollEdgeBlurExtra = 24
	scrollEdgeBlur      = 6
)

// Default alphas of glass and blur tints.
const (
	scrollEdgeGlassColor = 0.85
	scrollEdgeBlurColor  = 0.93
	scrollEdgeBackground = 0.93
)

// Alphas glass.ScrollEdge lays the background at soft and hard edges.
const (
	glassSoftEdge = 0.85
	glassHardEdge = 0.8245
)

// ScrollEdgeOptions configures a ScrollEdge.
type ScrollEdgeOptions struct {
	Style ScrollEdgeStyle
	// Bottom rises from the bottom edge, not the top.
	Bottom bool
	// Extent is how far from the edge it reaches.
	Extent float32
	// Background is what content scrolls over; unset, the theme's.
	Background s.Color
	// Color tints ScrollEdgeBlur, fading with it.
	Color s.Color
	// Uncolored leaves the blur bare, without Color.
	Uncolored bool
}

// ScrollEdge draws a bar's edge effect alone, for custom controls.
func ScrollEdge(o ScrollEdgeOptions) ui.Element {
	edge := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0)).PassThrough(true)
	if o.Bottom {
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		edge.Style(s.Bottom(0))
	} else {
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		edge.Style(s.Top(0))
	}
	extent := max(0, o.Extent)
	bg := o.Background
	if bg.A == 0 {
		bg = s.Palette.Background
	}
	thicken := func(base float32) s.Color {
		return bg.Alpha(1 - (1-scrollEdgeBackground)/(1-base))
	}
	switch o.Style {
	case ScrollEdgeGlass:
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		edge.Style(s.Height(extent))
	case ScrollEdgeHard:
		over := thicken(glassHardEdge)
		material := glass.ScrollEdge{Hard: true, Bottom: o.Bottom, Background: o.Background}
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		edge.Style(s.Height(extent)).Material(tinted{material, ui.LinearGradient{From: over, To: over}})
	case ScrollEdgeBlur:
		mask := &ui.LinearGradient{From: s.RGB(0, 0, 0), To: s.Transparent, Angle: 180, Start: 0.3, End: 1}
		if o.Bottom {
			mask.Angle = 0
		}
		blur := glass.Blur{Radius: scrollEdgeBlur, Mask: mask}
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		edge.Style(s.Height(extent + scrollEdgeBlurExtra))
		color := o.Color
		if color.A == 0 {
			color = bg.Alpha(scrollEdgeBlurColor)
		}
		if !o.Uncolored {
			tint := *mask
			tint.From, tint.To = color, color.Alpha(0)
			edge.Material(tinted{blur, tint})
		} else {
			edge.Material(blur)
		}
	default:
		over := ui.LinearGradient{From: thicken(glassSoftEdge), To: bg.Alpha(0), Angle: 180}
		if o.Bottom {
			over.Angle = 0
		}
		material := glass.ScrollEdge{Bottom: o.Bottom, Background: o.Background}
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		edge.Style(s.Height(extent + scrollEdgeSoftExtra)).Material(tinted{material, over})
	}
	return edge
}

// tinted paints a color, solid or fading, over a material.
type tinted struct {
	material ui.Material
	tint     ui.LinearGradient
}

// PaintMaterial lays the material, then the tint, over box.
func (m tinted) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	m.material.PaintMaterial(p, box, radii)
	p.FillGradient(box, m.tint, radii[0])
}
