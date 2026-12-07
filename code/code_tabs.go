package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeFile is one tab of a CodeTabs view.
type CodeFile struct {
	Name, Lang, Code string
}

// CodeTabs shows files as tabs over numbered code.
func CodeTabs(files []CodeFile, current *int) ui.Element {
	c := ui.Current()
	if len(files) == 0 || current == nil || *current < 0 || *current >= len(files) {
		panic(fmt.Sprintf("code: CodeTabs needs files and a tab, got %d of %d", deref(current), len(files)))
	}
	seen := map[string]bool{}
	for _, f := range files {
		if f.Name == "" || f.Code == "" || seen[f.Name] {
			panic(fmt.Sprintf("code: CodeTabs file %q needs a unique name and code", f.Name))
		}
		seen[f.Name] = true
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		// The strip scrolls: tabs keep whole names.
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).
			FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
			for i, f := range files {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(f.Name)
				on := i == *current
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Padding(t.Space(2), t.Space(3))).Checked(on).Role(ui.RoleTab))
				bg := t.SurfaceHover.Mix(t.Surface, unit(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on || b.Hovered())) }, ui.Snappy).Get))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				line := b.AnimateTo("line", unit(on), ui.Snappy)
				b.Draw(func(p *ui.Painter, r ui.Rect) {
					if line > 0 {
						w := r.W * line
						p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H - 2, W: w, H: 2}, s.Palette.Accent, 0)
					}
				})
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(glyphFor(f.Name))).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(f.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*current = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("CodeTabs", "selected", "index", i)
					}
				})
			}
		})
		f := files[*current]
		body := ui.Column().Key("body." + f.Name).Style(s.Width(s.Fill))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(body, s.Transform{Y: t.Space(1)}, 0).Children(func() { codeBody(f.Lang, f.Code, true, nil, nil) })
	})
	return root
}

func deref(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}
