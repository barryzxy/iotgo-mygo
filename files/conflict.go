package files

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConflictChoice 是一种冲突处理办法。
type ConflictChoice uint8

// Conflict resolutions.
const (
	ConflictNone ConflictChoice = iota
	KeepMine
	KeepTheirs
	KeepBoth
)

// ConflictOptions 给两份副本与那几个选项配文案。
type ConflictOptions struct {
	Yours, Theirs, Mine, KeepTheirs, Both string
	FormatDate                            func(t time.Time) string
}

// Conflict compares two copies, keeping one or both; cue Select.
func Conflict(label string, mine, theirs FileItem, choice *ConflictChoice, o ConflictOptions) ui.Element {
	c := ui.Current()
	validFile("Conflict", mine)
	validFile("Conflict", theirs)
	if label == "" || choice == nil || *choice > KeepBoth {
		panic(fmt.Sprintf("files: Conflict %q needs a label and a known choice", label))
	}
	def(&o.Yours, "Your copy")
	def(&o.Theirs, "Their copy")
	def(&o.Mine, "Keep mine")
	def(&o.KeepTheirs, "Keep theirs")
	def(&o.Both, "Keep both")
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	t := ui.Untrack(c.Theme)
	// 两张副本卡与按钮排的亮态都读这只信号：SetChanged 只触发 OnChange、
	// 不重建子树，装配轮算出的 on 会一直僵在初值，所以点选要靠它推岛重画。
	sel := ui.NewSignal(*choice)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		kit.CardHead("git-compare", label, nil)
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			copyCard := func(key, name string, f FileItem, on bool) {
				card := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)), s.Radius(t.Radius)).Key(key)
				card.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(s.Palette.Accent.Alpha(0.08), unit(on)) }, ui.Snappy).Get))
				card.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				card.Children(func() {
					kit.Muted(name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						fileTile(f, t.Space(7))
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(f.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
							ui.Row().Style(s.Gap(t.Space(1))).Children(func() {
								sizeText(f.Size).Style(s.FontSize(t.Rem(0.7)))
								kit.Muted("·").Style(s.FontSize(t.Rem(0.7)))
								kit.Muted(o.FormatDate(f.Modified)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							})
						})
					})
				})
			}
			ui.DynamicOn(sel.Get, func(ch ConflictChoice) {
				copyCard("mine", o.Yours, mine, ch == KeepMine || ch == KeepBoth)
				copyCard("theirs", o.Theirs, theirs, ch == KeepTheirs || ch == KeepBoth)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Children(func() {
			ui.DynamicOn(sel.Get, func(ch ConflictChoice) {
				for _, it := range []struct {
					choice      ConflictChoice
					name, glyph string
				}{{KeepMine, o.Mine, "user"}, {KeepTheirs, o.KeepTheirs, "cloud"}, {KeepBoth, o.Both, "copy"}} {
					on := ch == it.choice
					b := kit.Press(ui.ButtonBase().Label(it.name).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on).Role(ui.RoleRadio)).Key(it.choice)
					bHot := kit.Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on)) }, ui.Snappy).Get))
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must(it.glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true))
							ui.Text(it.name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
					})
					b.OnClick(func() {
						if !on {
							*choice = it.choice
							sel.Set(it.choice)
							sound.Play(sound.Select)
							kit.Log("Conflict", "resolved", "choice", int(it.choice))
						}
					})
				}
			})
		})
	})
	return root
}
