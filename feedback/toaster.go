package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToasterOptions tune a Toaster.
type ToasterOptions struct {
	// Close names each close button; "Close" when empty.
	Close string
	// Placement is the window edge the stack hugs.
	Placement ToastPlacement
	// Inset clears a floating header the stack would sit under.
	Inset float32
}

// ToastPlacement is an edge the toast stack hugs.
type ToastPlacement uint8

// Placements pick one edge per axis; zero is bottom right.
const (
	ToastBottom ToastPlacement = 1 << iota
	ToastTop
	ToastLeft
	ToastRight
)

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var toastMotion = ui.ElementTransition{Animation: &ui.Snappy, Exit: &ui.Motion{X: 40}}

// toastTone reads a toast's Type as a tone.
func toastTone(kind string) Tone {
	switch kind {
	case "", "info":
		return ToneInfo
	case "success":
		return ToneSuccess
	case "warning":
		return ToneWarning
	case "error":
		return ToneDanger
	}
	panic("feedback: unknown toast type " + kind)
}

// Toaster styles window toasts; Type picks info, success, warning, error.
func Toaster(o ToasterOptions) ui.Element {
	c := ui.Current()
	if o.Close == "" {
		o.Close = "Close"
	}
	if o.Placement == 0 {
		o.Placement = ToastBottom | ToastRight
	}
	side, end := s.End, s.End
	if o.Placement&ToastLeft != 0 {
		side = s.Start
	}
	if o.Placement&ToastTop != 0 {
		end = s.Start
	}
	t := c.Theme()
	edge := t.Space(4)
	pad := [4]float32{edge, edge, edge, edge}
	if o.Placement&ToastTop != 0 {
		pad[0] += o.Inset
	} else {
		pad[2] += o.Inset
	}
	return ui.ToastViewportBase(func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(pad[0], pad[1], pad[2], pad[3]).Gap(t.Space(2)).AlignItems(side).Justify(end)
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		seen := ui.Local(viewport, "seen", func() map[uint64]bool { return map[uint64]bool{} })
		for _, toast := range toasts {
			tone := toastTone(toast.Type)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(toast.ID)
			// TODO(mygo 1.0): ui.ToastBase is gone: ToastViewportBase's toast function gets each toast's ToastParts, and c.AddToast adds one
			parts := ui.ToastBase(toast)
			if id := parts.Root.ID(); !(*seen)[id] {
				(*seen)[id] = true
				sound.Play(sound.Notify)
				kit.Log("Toaster", "shown", "count", len(toasts))
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			kit.Arrive(toastFace(parts.Root), s.Transform{Y: t.Space(4)}, 0).Transition(toastMotion).Children(func() {
				toastBody(tone, toast.Title, toast.Description)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				keys := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.End))
				// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
				if keys.Shortcut(0, ui.KeyEscape) {
					c.CloseToast(toast.ID)
					sound.Play(sound.Close)
					kit.Log("Toaster", "escaped")
				}
				keys.Children(func() {
					if kit.Clicked(cross(parts.CloseButton().Label(o.Close)), sound.Close) {
						kit.Log("Toaster", "closed")
					}
					if toast.Action != "" {
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						a := parts.ActionButton().Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
						bg := s.Palette.Surface
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						if a.Hovered() {
							bg = s.Palette.SurfaceHover
						}
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						a.Background(a.AnimateColor("bg", bg, quick))
						kit.Press(a).Children(func() { ui.Text(toast.Action).Style(s.SingleLine(true)) })
						if kit.Clicked(a, sound.Tap) {
							kit.Log("Toaster", "action")
						}
					}
				})
			})
		}
	})
}
