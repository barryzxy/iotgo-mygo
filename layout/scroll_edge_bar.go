package layout

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollEdgeBarOptions configures a ScrollEdgeBar.
type ScrollEdgeBarOptions struct {
	Style ScrollEdgeStyle
	// Bottom docks the bar at the bottom edge.
	Bottom bool
	// Height is the bar's height in DIPs; zero is 52.
	Height float32
	// Inset is the bar's edge and side gap in DIPs.
	Inset float32
	// Glass is the bar's material in ScrollEdgeGlass; zero is regular.
	Glass glass.Glass
	// Color makes the bar less see-through over glass.
	Color s.Color
	// Uncolored leaves glass and blur bare, without Color.
	Uncolored bool
	// Background is what content scrolls over; unset, the theme's.
	Background s.Color
}

// resolved fills the option defaults.
func (o ScrollEdgeBarOptions) resolved() ScrollEdgeBarOptions {
	c := ui.Current()
	if o.Height <= 0 {
		o.Height = 52
	}
	if o.Inset <= 0 {
		o.Inset = c.Theme().Space(3)
	}
	if o.Uncolored {
		o.Color = s.Color{}
	} else if (o.Style == ScrollEdgeGlass || o.Style == ScrollEdgeBlur) && o.Color.A == 0 {
		o.Color = o.Background
		if o.Color.A == 0 {
			o.Color = s.Palette.Background
		}
		if o.Style == ScrollEdgeGlass {
			o.Color = o.Color.Alpha(scrollEdgeGlassColor)
		} else {
			o.Color = o.Color.Alpha(scrollEdgeBlurColor)
		}
	}
	return o
}

// Extent is how far from the edge a bar reaches.
func (o ScrollEdgeBarOptions) Extent() float32 {
	r := o.resolved()
	return r.Inset + r.Height
}

// ScrollEdgeBar floats a bar of controls over scrolling content's edge.
func ScrollEdgeBar(o ScrollEdgeBarOptions, content func()) ui.Element {
	r := o.resolved()
	edge := ScrollEdgeOptions{Style: r.Style, Bottom: r.Bottom, Extent: r.Inset + r.Height, Background: r.Background}
	if r.Style == ScrollEdgeBlur {
		edge.Color, edge.Uncolored = r.Color, r.Uncolored
	}
	ScrollEdge(edge)
	// TODO(mygo 1.0): .Left(r.Inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Right(r.Inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(r.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(r.Height / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Row().Style(s.Position(s.Absolute), s.Left(r.Inset), s.Right(r.Inset), s.Height(r.Height), s.Padding(0, 6), s.Gap(6), s.Align(s.Center), s.Radius(r.Height/2))
	if r.Bottom {
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		bar.Style(s.Bottom(r.Inset))
	} else {
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		bar.Style(s.Top(r.Inset))
	}
	switch {
	case r.Style == ScrollEdgeGlass:
		material := r.Glass
		material.Interactive = false
		if r.Color.A > 0 {
			bar.Material(tinted{material, ui.LinearGradient{From: r.Color, To: r.Color}})
		} else {
			bar.Material(material)
		}
	case r.Style != ScrollEdgeBlur && r.Color.A > 0:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		bar.Style(s.Background(r.Color))
	default:
		bar.PassThrough(true)
	}
	if content != nil {
		bar.Children(content)
	}
	return bar
}
