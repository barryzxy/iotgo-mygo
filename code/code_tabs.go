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
	t := ui.Untrack(c.Theme)
	// 当前页归宿主：轮询搬进信号，点击时同时写回。
	cur := live(func() int { return *current })
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		// The strip scrolls: tabs keep whole names.
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).
			FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
			for i, f := range files {
				on := func() bool { return i == cur.Get() }
				b := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Padding(t.Space(2), t.Space(3))).Checked(on).Role(ui.RoleTab)).Key(f.Name)
				bHot := kit.Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Surface, unit(on())) }, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get())) }, ui.Snappy).Get))
				// 下划线宽度跟着选中走：动画建一次，画笔里读 Peek。
				line := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
				b.Draw(func(p *ui.Painter, r ui.Rect) {
					if w := r.W * line.Peek(); w > 0 {
						p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H - 2, W: w, H: 2}, s.Palette.Accent, 0)
					}
				})
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(glyphFor(f.Name))).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.NoShrink(true))
						ui.Text(f.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					if !on() {
						*current = i
						cur.Set(i)
						sound.Play(sound.Select)
						kit.Log("CodeTabs", "selected", "index", i)
					}
				})
			}
		})
		// 页身随当前页重建：DynamicOn 在新的键上装配整块正文。
		ui.DynamicOn(cur.Get, func(i int) {
			f := files[i]
			body := ui.Column().Key("body." + f.Name).Style(s.Width(s.Fill))
			kit.Arrive(body, s.Transform{Y: t.Space(1)}, 0).Children(func() { codeBody(f.Lang, f.Code, true, nil, nil) })
		})
	})
	return root
}

func deref(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}
