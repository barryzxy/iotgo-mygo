package layout

import (
	"github.com/egoist/mygo/plugins/glass"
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
	Color ui.Color
	// Uncolored leaves glass and blur bare, without Color.
	Uncolored bool
	// Background is what content scrolls over; unset, the theme's.
	Background ui.Color
}

// resolved fills the option defaults.
func (o ScrollEdgeBarOptions) resolved(c *ui.Context) ScrollEdgeBarOptions {
	if o.Height <= 0 {
		o.Height = 52
	}
	if o.Inset <= 0 {
		o.Inset = c.Theme().Space(3)
	}
	if o.Uncolored {
		o.Color = ui.Color{}
	} else if (o.Style == ScrollEdgeGlass || o.Style == ScrollEdgeBlur) && o.Color.A == 0 {
		o.Color = o.Background
		if o.Color.A == 0 {
			o.Color = c.Theme().Background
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
func (o ScrollEdgeBarOptions) Extent(c *ui.Context) float32 {
	r := o.resolved(c)
	return r.Inset + r.Height
}

// ScrollEdgeBar floats a bar of controls over scrolling content's edge.
func ScrollEdgeBar(c *ui.Context, o ScrollEdgeBarOptions, content func()) ui.Element {
	r := o.resolved(c)
	edge := ScrollEdgeOptions{Style: r.Style, Bottom: r.Bottom, Extent: r.Inset + r.Height, Background: r.Background}
	if r.Style == ScrollEdgeBlur {
		edge.Color, edge.Uncolored = r.Color, r.Uncolored
	}
	ScrollEdge(c, edge)
	bar := ui.Row(c).Absolute().Left(r.Inset).Right(r.Inset).Height(r.Height).
		Padding(0, 6).Gap(6).AlignItems(ui.Center).Radius(r.Height / 2)
	if r.Bottom {
		bar.Bottom(r.Inset)
	} else {
		bar.Top(r.Inset)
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
		bar.Background(r.Color)
	default:
		bar.PassThrough()
	}
	if content != nil {
		bar.Children(content)
	}
	return bar
}
