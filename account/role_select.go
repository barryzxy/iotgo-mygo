package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Role is one assignable role; Icon is optional.
type Role struct {
	Name, Description, Icon string
}

// RoleSelect picks a role with its description; cue Select.
func RoleSelect(label string, roles []Role, chosen *string) ui.Element {
	c := ui.Current()
	if label == "" || len(roles) == 0 || chosen == nil {
		panic(fmt.Sprintf("account: RoleSelect %q needs a label, roles and a choice", label))
	}
	names := make([]string, len(roles))
	for i, r := range roles {
		if r.Description == "" {
			panic(fmt.Sprintf("account: RoleSelect %q role %q needs a description", label, r.Name))
		}
		names[i] = r.Name
	}
	unique("RoleSelect", names)
	sel := ptrString(chosen)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup)
	root.Children(func() {
		ui.Text(label).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		for i, r := range roles {
			on := func() bool { return sel.Get() == r.Name }
			b := kit.Press(ui.ButtonBase().Label(r.Name).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius)).Checked(on)).Key(r.Name)
			bHot := wireHover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.06), unit(on()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
					mark := r.Icon
					def(&mark, "user")
					tileInk(mark, func() s.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }, t.Space(9))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(r.Name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(r.Description).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
					})
					ring := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					ring.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					ring.Children(func() {
						dot := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(s.Palette.Accent))
						// 圆点跟着信号缩放，弹入交给 Stagger。
						dot.Style(s.ScaleX(ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy).Get), s.ScaleY(ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy).Get))
					})
				})
			})
			b.OnClick(func() {
				if sel.Get() != r.Name {
					sel.Set(r.Name)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("RoleSelect", "selected", "index", i)
				}
			})
		}
	})
	return root
}
