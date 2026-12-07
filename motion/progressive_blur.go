package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// BlurDirection names the edge a ProgressiveBlur scrim runs along.
)

type BlurDirection string

// The four scrim edges.
const (
	BlurTop    BlurDirection = "top"
	BlurBottom BlurDirection = "bottom"
	BlurLeft   BlurDirection = "left"
	BlurRight  BlurDirection = "right"
)

// ProgressiveBlurOptions tune a ProgressiveBlur scrim.
type ProgressiveBlurOptions struct {
	// Direction is the edge the blur runs along; bottom when empty.
	Direction BlurDirection
	// Layers is how many stacked blur steps; 6 when zero.
	Layers int
	// BlurIntensity scales each layer's blur; 1.6 when zero.
	BlurIntensity float32
	// Coverage is the fraction of the box the scrim spans; 0.52 when zero.
	Coverage float32
	// Tint is the scrim colour; a near-opaque surface tone when zero.
	Tint s.Color
	// Radius rounds the stage; 12 when zero.
	Radius float32
}

// ProgressiveBlur lays a stepped frosted scrim along one edge of a media box so
// a caption stays legible over a picture, the blur deepening layer by layer
// toward that edge. Media paints first, then the scrim, then any overlay, so
// the caption sits above the blur without extra z-ordering.
func ProgressiveBlur(media func(), overlay func(), o ProgressiveBlurOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	if o.Direction == "" {
		o.Direction = BlurBottom
	}
	if o.Layers <= 0 {
		o.Layers = 6
	}
	if o.BlurIntensity <= 0 {
		o.BlurIntensity = 1.6
	}
	if o.Coverage <= 0 {
		o.Coverage = 0.52
	}
	if o.Radius <= 0 {
		o.Radius = 12
	}
	defaultTint := s.RGBA(255, 255, 255, 0.85)
	if t.Dark {
		defaultTint = s.RGBA(9, 9, 11, 0.88)
	}
	tint := pickColor(o.Tint, defaultTint)
	// TODO(mygo 1.0): .Radius(o.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	stage := ui.Box().Style(s.Radius(o.Radius), s.Overflow(s.Clip), s.Width(s.Fill), s.Height(t.Space(24)))
	stage.Children(func() {
		if media != nil {
			media()
		}
		for i := range o.Layers {
			frac := float32(i+1) / float32(o.Layers)
			span := o.Coverage * 100 * (1 - float32(i)/float32(o.Layers)*0.72)
			alpha := float32(tint.A) / 255 * (0.12 + 0.22*frac*frac)
			layer := ui.Box().Key(i).Style(s.Position(s.Absolute)).Blur(float32(i+1) * o.BlurIntensity).PassThrough(true)
			switch o.Direction {
			case BlurTop:
				// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .HeightPercent is an attribute now: put s.HeightPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				layer.Style(s.Top(0)).Style(s.Left(0)).Style(s.Right(0)).Style(s.Height(s.Percent(span))).Style(ui.GradientFill(ui.LinearGradient{Angle: 180, From: tint.Alpha(alpha), To: s.Transparent}))
			case BlurLeft:
				// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				layer.Style(s.Top(0)).Style(s.Bottom(0)).Style(s.Left(0)).Style(s.Width(s.Percent(span))).Style(ui.GradientFill(ui.LinearGradient{Angle: 90, From: tint.Alpha(alpha), To: s.Transparent}))
			case BlurRight:
				// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				layer.Style(s.Top(0)).Style(s.Bottom(0)).Style(s.Right(0)).Style(s.Width(s.Percent(span))).Style(ui.GradientFill(ui.LinearGradient{Angle: 270, From: tint.Alpha(alpha), To: s.Transparent}))
			default:
				// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .HeightPercent is an attribute now: put s.HeightPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
				layer.Style(s.Bottom(0)).Style(s.Left(0)).Style(s.Right(0)).Style(s.Height(s.Percent(span))).Style(ui.GradientFill(ui.LinearGradient{Angle: 0, From: tint.Alpha(alpha), To: s.Transparent}))
			}
		}
		if overlay == nil {
			return
		}
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ov := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Padding(t.Space(3)))
		if o.Direction == BlurTop {
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			ov.Style(s.Top(0))
		} else {
			// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
			ov.Style(s.Bottom(0))
		}
		ov.Children(overlay)
	})
	return stage
}
