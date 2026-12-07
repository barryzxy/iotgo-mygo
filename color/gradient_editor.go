package color

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GradientEditorOptions tune a GradientEditor.
type GradientEditorOptions struct {
	// Stop names each handle; it formats the stop's percent.
	Stop string
}

// GradientEditor drags stops along a bar; a click adds one.
func GradientEditor(label string, stops *[]ui.GradientStop, o GradientEditorOptions) ui.Element {
	c := ui.Current()
	if label == "" || stops == nil || len(*stops) < 2 {
		panic("color: GradientEditor needs a label and two stops")
	}
	for i, s := range *stops {
		if !(s.At >= 0 && s.At <= 1) {
			panic(fmt.Sprintf("color: GradientEditor stop %d is at %v, outside 0 to 1", i, s.At))
		}
	}
	def(&o.Stop, "Stop at %.0f%%")
	t := c.Theme()
	w, h, hs := t.Space(72), t.Space(8), t.Space(5)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Align(style.Center), style.Gap(t.Space(1))).Label(label)
	return root.Children(func() {
		bar := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(w), style.Height(h)).Style(style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border)))
		// TODO(mygo 1.0): this handler changes *stops, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		bar.OnClick(func() {
			at := float32(0.5)
			// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
			if x, _, over := bar.PointerPosition(); over {
				at = max(0, min(x/w, 1))
			}
			*stops = append(*stops, ui.GradientStop{Color: sample(*stops, at), At: at})
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("GradientEditor", "added", "stops", len(*stops))
		})
		g := ui.LinearGradient{Angle: 90, Stops: sorted(*stops)}
		bar.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			checker(p, r, t)
			p.FillGradient(r, g, 0)
		}))
		ui.Box().Style(style.Width(w+hs), style.Height(hs)).Children(func() {
			for i := range *stops {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				handle(root, stops, i, w, hs, o.Stop)
			}
		})
	})
}

// handle is one draggable stop; it cues Drop.
func handle(root ui.Element, stops *[]ui.GradientStop, i int, w, hs float32, name string) {
	s := &(*stops)[i]
	// TODO(mygo 1.0): .Left(s.At * w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(s.At*w), style.Radius(999), style.BorderWidth(2), style.BorderColor(style.Palette.Text), style.Cursor(style.CursorGrab)).Style(style.Width(hs), style.Height(hs)).
		Focusable().Role(ui.RoleSlider).Label(fmt.Sprintf(name, s.At*100)).Range(0, 1, float64(s.At))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	held := ui.Local(b, "held", func() bool { return false })
	moved := false
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, _, ok := b.Dragged(); ok {
		*held = true
		if dx != 0 {
			s.At, moved = max(0, min(s.At+dx/w, 1)), true
		}
	} else if *held {
		*held = false
		sound.Play(sound.Drop)
		kit.Log("GradientEditor", "dropped", "stop", i)
	}
	for _, k := range []struct {
		key  ui.Key
		step float32
	}{{ui.KeyLeft, -0.01}, {ui.KeyRight, 0.01}} {
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if b.Shortcut(0, k.key) {
			s.At, moved = max(0, min(float32(math.Round(float64((s.At+k.step)*100)))/100, 1)), true
			sound.Play(sound.Drop)
		}
	}
	if moved {
		root.SetChanged()
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	k := 1 + 0.2*b.AnimateTo("grip", unit(*held), ui.Snappy)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return s.Color }, ui.Snappy).Get)).Style(style.ScaleX(k), style.ScaleY(k))
}

// sorted copies stops in order along the bar.
func sorted(stops []ui.GradientStop) []ui.GradientStop {
	out := slices.Clone(stops)
	slices.SortStableFunc(out, func(a, b ui.GradientStop) int { return cmp.Compare(a.At, b.At) })
	return out
}

// sample is the gradient's color at at.
func sample(stops []ui.GradientStop, at float32) style.Color {
	s := sorted(stops)
	if at <= s[0].At {
		return s[0].Color
	}
	for i := 1; i < len(s); i++ {
		if at <= s[i].At {
			return s[i-1].Color.Mix(s[i].Color, (at-s[i-1].At)/max(s[i].At-s[i-1].At, 1e-6))
		}
	}
	return s[len(s)-1].Color
}
