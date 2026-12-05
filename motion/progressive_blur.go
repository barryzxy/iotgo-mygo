package motion

import "github.com/egoist/mygo/ui"

// BlurDirection names the edge a ProgressiveBlur scrim runs along.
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
	Tint ui.Color
	// Radius rounds the stage; 12 when zero.
	Radius float32
}

// ProgressiveBlur lays a stepped frosted scrim along one edge of a media box so
// a caption stays legible over a picture, the blur deepening layer by layer
// toward that edge. Media paints first, then the scrim, then any overlay, so
// the caption sits above the blur without extra z-ordering.
func ProgressiveBlur(c *ui.Context, media func(), overlay func(), o ProgressiveBlurOptions) ui.Element {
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
	defaultTint := ui.RGBA(255, 255, 255, 0.85)
	if t.Dark {
		defaultTint = ui.RGBA(9, 9, 11, 0.88)
	}
	tint := pickColor(o.Tint, defaultTint)
	stage := ui.Box(c).Radius(o.Radius).Clip().FillWidth().Height(t.Space(24))
	stage.Children(func() {
		if media != nil {
			media()
		}
		for i := range o.Layers {
			frac := float32(i+1) / float32(o.Layers)
			span := o.Coverage * 100 * (1 - float32(i)/float32(o.Layers)*0.72)
			alpha := float32(tint.A) / 255 * (0.12 + 0.22*frac*frac)
			layer := ui.Box(c).Key(i).Absolute().Blur(float32(i+1) * o.BlurIntensity).PassThrough()
			switch o.Direction {
			case BlurTop:
				layer.Top(0).Left(0).Right(0).HeightPercent(span).
					LinearGradient(ui.LinearGradient{Angle: 180, From: tint.Alpha(alpha), To: ui.Transparent})
			case BlurLeft:
				layer.Top(0).Bottom(0).Left(0).WidthPercent(span).
					LinearGradient(ui.LinearGradient{Angle: 90, From: tint.Alpha(alpha), To: ui.Transparent})
			case BlurRight:
				layer.Top(0).Bottom(0).Right(0).WidthPercent(span).
					LinearGradient(ui.LinearGradient{Angle: 270, From: tint.Alpha(alpha), To: ui.Transparent})
			default:
				layer.Bottom(0).Left(0).Right(0).HeightPercent(span).
					LinearGradient(ui.LinearGradient{Angle: 0, From: tint.Alpha(alpha), To: ui.Transparent})
			}
		}
		if overlay == nil {
			return
		}
		ov := ui.Box(c).Absolute().Left(0).Right(0).Padding(t.Space(3))
		if o.Direction == BlurTop {
			ov.Top(0)
		} else {
			ov.Bottom(0)
		}
		ov.Children(overlay)
	})
	return stage
}
