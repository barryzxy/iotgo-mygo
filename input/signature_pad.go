package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignaturePadOptions tune a SignaturePad.
type SignaturePadOptions struct {
	// Width and Height size the pad; Clear labels its action.
	Width, Height float32
	Clear         string
}

type signatureStroke struct {
	path ui.Path
	at   time.Time
}

// SignaturePad draws pointer strokes and clears them.
func SignaturePad(o SignaturePadOptions) ui.Element {
	c := ui.Current()
	if o.Width == 0 {
		o.Width = c.Theme().Rem(20)
	}
	if o.Height == 0 {
		o.Height = c.Theme().Rem(12)
	}
	if o.Clear == "" {
		o.Clear = "Clear signature"
	}
	if !finite(float64(o.Width)) || !finite(float64(o.Height)) || o.Width <= 0 || o.Height <= 0 {
		panic("input: SignaturePad needs a positive size")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)))
	// A slice of strokes is not something a signal can hold; the pad is repainted
	// whenever a stroke is added, extended or cleared.
	var strokes []signatureStroke
	var current *ui.Path
	drawing := false
	// drawn counts the strokes finished, which is what asks for the tick.
	drawn := ui.NewSignal[int](0)
	ui.Watch(drawn.Get, func(n, was int) {
		if n == was || n == 0 {
			return
		}
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("SignaturePad", "stroke", "count", len(strokes))
	})
	return root.Children(func() {
		pad := ui.Box().Style(s.Width(o.Width), s.Height(o.Height)).Style(s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
		pad.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				current = (&ui.Path{}).MoveTo(ev.X, ev.Y)
				drawing = true
			case ui.PointerMove:
				if drawing && current != nil {
					current.LineTo(ev.X, ev.Y)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if drawing && current != nil {
					strokes = append(strokes, signatureStroke{path: *current, at: c.Now()})
					current = nil
					drawing = false
					drawn.Set(drawn.Peek() + 1)
				}
			}
			pad.Repaint()
		})
		pad.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			p.Transform(ui.Translation(r.X, r.Y).Around(0, 0), func() {
				fading := false
				for _, stroke := range strokes {
					age := c.Now().Sub(stroke.at)
					alpha := float32(age) / float32(200*time.Millisecond)
					if age < 200*time.Millisecond {
						fading = true
					}
					p.StrokePath(&stroke.path, t.Space(0.5), s.Palette.Text.Alpha(min(1, alpha)))
				}
				if current != nil {
					p.StrokePath(current, t.Space(0.5), s.Palette.Text)
				}
				// the strokes fade in, so the pad keeps asking
				// for frames until the last one is done
				if fading {
					p.RepaintNext()
				}
			})
		}))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		clear := ui.ButtonBase().Label(o.Clear).Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		kit.Press(clear).Children(func() {
			ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(o.Clear)
		})
		kit.Click(clear, sound.Close, func() {
			strokes = nil
			current = nil
			drawing = false
			root.SetChanged()
			kit.Log("SignaturePad", "cleared")
			pad.Repaint()
		})
	})
}
