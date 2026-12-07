package devtools

import (
	"fmt"
	"hash/fnv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Frame is one stack frame with its sample count.
type Frame struct {
	Name     string
	Value    int64
	Children []Frame
}

// FlameGraphOptions word the panel; Share takes name and percent.
type FlameGraphOptions struct{ Title, Samples, Share string }

// FlameGraph stacks frames by width; picks a name; cue Select.
func FlameGraph(root Frame, selected *string, o FlameGraphOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("devtools: FlameGraph needs a selection")
	}
	check(root)
	def(&o.Title, "CPU profile")
	def(&o.Samples, "%d samples")
	def(&o.Share, "%s · %.1f%% of samples")
	t := c.Theme()
	box := card().Role(ui.RoleGroup)
	pick := ""
	box.Children(func() {
		kit.CardHead("flame", o.Title, func() { kit.Chip(fmt.Sprintf(o.Samples, root.Value), s.Palette.Accent) })
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3))).Children(func() { flame(root, 0, *selected, &pick) })
		if *selected != "" {
			var total int64
			sum(root, *selected, &total)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(*selected)
			share := float64(total) / float64(root.Value) * 100
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(kit.Muted(fmt.Sprintf(o.Share, *selected, share)).Style(s.FontSize(t.Rem(0.78)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))), s.Transform{}, 0)
		}
	})
	if pick != "" && pick != *selected {
		*selected = pick
		box.SetChanged()
		sound.Play(sound.Select)
		kit.Log("FlameGraph", "selected")
	}
	return box
}

// flame draws f over its children, sized by value.
func flame(f Frame, depth int, selected string, pick *string) {
	c := ui.Current()
	t := c.Theme()
	h := fnv.New32a()
	h.Write([]byte(f.Name))
	ink := t.Warning.Mix(t.Danger, float32(h.Sum32()%100)/100*0.7)
	on := f.Name == selected
	// TODO(mygo 1.0): .Grow(float32(f.Value)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Grow(float32(f.Value)), s.Basis(0), s.MinWidth(0)).Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(t.Space(6)), s.Padding(0, t.Space(1)), s.Radius(t.Radius*0.4), s.BorderWidth(1), s.BorderColor(s.Palette.
			Background)).Checked(on))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", ink.Alpha(0.3).Mix(ink.Alpha(0.5), unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.45), unit(on)), ui.Snappy))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(depth)*60*time.Millisecond)
		b.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(f.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.65)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		})
		// TODO(mygo 1.0): this handler changes *pick, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*pick = f.Name
		})
		if len(f.Children) == 0 {
			return
		}
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			rest := f.Value
			seen := map[string]int{}
			for _, k := range f.Children {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprintf("%q#%d", k.Name, seen[k.Name]))
				seen[k.Name]++
				flame(k, depth+1, selected, pick)
				rest -= k.Value
			}
			if rest > 0 {
				c.Key("rest")
				// TODO(mygo 1.0): .Grow(float32(rest)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Grow(float32(rest)), s.Basis(0))
			}
		})
	})
}

// check panics on frames that cannot be drawn.
func check(f Frame) {
	if f.Name == "" || f.Value <= 0 {
		panic(fmt.Sprintf("devtools: FlameGraph frame %q needs a name and a positive value", f.Name))
	}
	var kids int64
	for _, k := range f.Children {
		check(k)
		kids += k.Value
		if kids > f.Value || kids < 0 {
			panic(fmt.Sprintf("devtools: FlameGraph frame %q has children over its value", f.Name))
		}
	}
}

// sum adds the values of frames named name, outermost only.
func sum(f Frame, name string, total *int64) {
	if f.Name == name {
		*total += f.Value
		return
	}
	for _, k := range f.Children {
		sum(k, name, total)
	}
}
