package navigation

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadialMenuOptions tune a RadialMenu.
type RadialMenuOptions struct {
	// Stagger spaces the tools as they deal out, 0 to 70ms; 28ms when zero.
	Stagger time.Duration
	// Radius is the fan reach, 44 to 104; 68 when zero.
	Radius float32
	// OnPick runs with the index of the tool just picked.
	OnPick func(i int)
}

// radialMenuState remembers the fold between frames.
type radialMenuState struct {
	open     bool
	toggled  time.Time
	selected int
}

const (
	radialMenuButton = 56
	radialMenuTool   = 44
)

// clampf keeps v inside lo and hi.
func clampf(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

// RadialMenu tucks tools behind one round button. Pressing the button turns
// the plus into a cross and deals the tools out in a half circle; picking
// one tool marks it and folds the fan away.
func RadialMenu(items []NavItem, o RadialMenuOptions) ui.Element {
	c := ui.Current()
	if len(items) < 2 || len(items) > 6 {
		panic(fmt.Sprintf("navigation: RadialMenu wants 2 to 6 tools, got %d", len(items)))
	}
	for _, it := range items {
		if it.Label == "" {
			panic("navigation: RadialMenu tools need labels")
		}
		icon.Must(it.Icon)
	}
	if o.Stagger == 0 {
		o.Stagger = 28 * time.Millisecond
	}
	o.Stagger = min(max(o.Stagger, 0), 70*time.Millisecond)
	if o.Radius == 0 {
		o.Radius = 68
	}
	o.Radius = clampf(o.Radius, 44, 104)

	still := c.Preferences().ReduceMotion
	size := 2*o.Radius + radialMenuTool
	holder := ui.Box().Style(style.Width(size), style.Height(size)).Role(ui.RoleGroup).Label("Tool fan")
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(holder, "radial_menu", func() radialMenuState { return radialMenuState{selected: -1} })
	since := c.Now().Sub(st.toggled)
	cx, cy := size/2, size/2
	n := len(items)

	holder.Children(func() {
		for i := 0; i < n; i++ {
			// Deal left to right opening, back right to left closing.
			order := i
			if !st.open {
				order = n - 1 - i
			}
			wait := time.Duration(order) * o.Stagger
			target := unit(st.open && since >= wait) + unit(!st.open && since < wait)
			if st.toggled.IsZero() {
				target = 0
			}
			// Read the deal-out spring on the holder so it keeps animating
			// even while a folded tool is not built this frame.
			k := float32(target)
			if !still {
				if since < wait+o.Stagger {
					// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
					c.AnimationFrame()
				}
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
				k = holder.Spring(fmt.Sprintf("crychic.radial.out/%d", i), target,
					ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.3})
			}
			if k < 0.01 && !st.open {
				continue
			}
			// Sweep from the left, over the top, to the right.
			a := math.Pi * (1 - float64(i)/float64(n-1))
			x := cx + float32(math.Cos(a))*o.Radius*k
			y := cy - float32(math.Sin(a))*o.Radius*k
			bg, fg := style.Palette.Surface, style.Palette.Text
			if i == st.selected {
				bg, fg = style.Palette.Text, style.Palette.Surface
			}
			// A tool is a round button so it takes focus and clicks.
			tool := kit.Press(ui.ButtonBase().Key(i).Label(items[i].Label).Tooltip(items[i].Label))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := unit(tool.Hovered())
			if !still {
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				hover = tool.Spring("crychic.radial.hover", unit(tool.Hovered()), ui.SpringOptions{Duration: 160 * time.Millisecond, Bounce: 0.3})
			}
			s := clampf(k, 0, 1.2) * (1 + 0.08*hover)
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Center is an attribute now: put s.Center(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Absolute is an attribute now: put s.Absolute(…) in the element's Style, given a signal or a function of the state
			tool.Style(style.Position(style.Absolute)).Style(style.Left(x-radialMenuTool/2)).Style(style.Top(y-radialMenuTool/2)).Style(style.Width(radialMenuTool), style.Height(radialMenuTool)).Style(style.Radius(radialMenuTool/2)).Style(style.Background(bg)).Style(style.Align(style.Center), style.Justify(style.Center)).Style(style.ScaleX(s), style.ScaleY(s)).Style(ui.LiveOpacity(clampf(k*1.4, 0, 1))).Style(style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.06)}))
			tool.Children(func() {
				ui.Icon(icon.Must(items[i].Icon)).Style(style.Width(18), style.Height(18)).Style(style.TextColor(fg))
			})
			kit.Click(tool, sound.Tap, func() {
				st.selected, st.open, st.toggled = i, false, c.Now()
				holder.SetChanged()
				kit.Log("RadialMenu", "pick", "index", i)
				if o.OnPick != nil {
					o.OnPick(i)
				}
			})
		}

		// TODO(mygo 1.0): .Left(cx - radialMenuButton/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(cy - radialMenuButton/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn := kit.Press(ui.ButtonBase().Key("button").Label("Tool fan").Tooltip("Tool fan").
			Style(style.Position(style.Absolute), style.Left(cx-radialMenuButton/2), style.Top(cy-radialMenuButton/2), style.Radius(radialMenuButton/2), style.Background(style.Palette.
				Surface), style.Align(style.Center), style.Justify(style.Center)).Style(style.Width(radialMenuButton), style.Height(radialMenuButton)))
		kit.Click(btn, sound.Toggle, func() {
			st.open, st.toggled = !st.open, c.Now()
			holder.SetChanged()
			kit.Log("RadialMenu", "toggle", "open", st.open)
		})
		turn, press := unit(st.open), float32(0)
		if !still {
			turn = btn.Spring("crychic.radial.turn", unit(st.open), ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.25})
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			press = btn.Spring("crychic.radial.press", unit(btn.Pressed()), ui.SpringOptions{Duration: 140 * time.Millisecond})
		}
		btn.Style(style.ScaleX(1-0.06*press), style.ScaleY(1-0.06*press)).Children(func() {
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Icon(icon.Must("plus")).Style(style.Width(20), style.Height(20)).Style(style.TextColor(style.Palette.Text)).Style(style.Rotate(45 * turn))
		})
	})
	return holder
}
