package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	strokes := ui.Local(root, "strokes", func() []signatureStroke { return nil })
	current := ui.Local(root, "current", func() *ui.Path { return nil })
	drawing := ui.Local(root, "drawing", func() bool { return false })
	completed := ui.Local(root, "completed", func() bool { return false })
	return root.Children(func() {
		pad := ui.Box().Style(s.Width(o.Width), s.Height(o.Height)).Style(s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		pad.HandleInput(func(ev ui.InputEvent) bool {
			// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button != 0 {
					return false
				}
				path := (&ui.Path{}).MoveTo(ev.X, ev.Y)
				*current = path
				*drawing = true
				return true
			case ui.InputPointerMove:
				if *drawing && *current != nil {
					(*current).LineTo(ev.X, ev.Y)
				}
				return *drawing
			case ui.InputPointerUp:
				if *drawing && *current != nil {
					*strokes = append(*strokes, signatureStroke{path: **current, at: ev.Time})
					*current = nil
					*drawing = false
					*completed = true
				}
				return true
			default:
				return false
			}
		})
		pad.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			p.Transform(ui.Translation(r.X, r.Y).Around(0, 0), func() {
				for _, stroke := range *strokes {
					age := c.Now().Sub(stroke.at)
					alpha := float32(age) / float32(200*time.Millisecond)
					if age < 200*time.Millisecond {
						// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
						c.AnimationFrame()
					}
					p.StrokePath(&stroke.path, t.Space(0.5), s.Palette.Text.Alpha(min(1, alpha)))
				}
				if *current != nil {
					p.StrokePath(*current, t.Space(0.5), s.Palette.Text)
				}
			})
		}))
		if *completed {
			*completed = false
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("SignaturePad", "stroke", "count", len(*strokes))
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		clear := ui.ButtonBase().Label(o.Clear).Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		kit.Press(clear).Children(func() {
			ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(o.Clear)
		})
		kit.Click(clear, sound.Close, func() {
			*strokes = nil
			root.SetChanged()
			kit.Log("SignaturePad", "cleared")
		})
	})
}
