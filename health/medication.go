package health

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dose is one scheduled dose; At is its time label.
type Dose struct {
	Name, Amount, At string
	Taken            bool
}

// MedicationOptions word the list; Mark takes name and time.
type MedicationOptions struct{ Title, Count, Mark, Done string }

// Medication lists doses with taken marks; cue Toggle.
func Medication(doses *[]Dose, o MedicationOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Medication")
	if doses == nil || len(*doses) == 0 {
		panic(fmt.Sprintf("health: Medication %q needs doses", o.Title))
	}
	keys := make([]string, len(*doses))
	for i, d := range *doses {
		if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.At) == "" {
			panic(fmt.Sprintf("health: Medication dose %d needs a name and a time", i))
		}
		keys[i] = strconv.Quote(d.Name) + " " + strconv.Quote(d.At)
	}
	unique("Medication", keys)
	def(&o.Count, "%d of %d taken")
	def(&o.Mark, "%s at %s")
	def(&o.Done, "All taken")
	t := c.Theme()
	// 每剂一条信号：视图只装配一轮，直接翻 (*doses)[i].Taken 既不会让行变色，也不会让
	// 顶部的计数 chip 重算。Watch 负责把信号抄回宿主，宿主读到的仍是它给的那份切片。
	marks := make([]*ui.Signal[bool], len(*doses))
	for i, d := range *doses {
		marks[i] = ui.NewSignal(d.Taken)
		ui.Watch(marks[i].Get, func(v, _ bool) { (*doses)[i].Taken = v })
	}
	// numTaken 由信号推出来，chip 与「全部完成」分支都读它，不必再手动加减。
	numTaken := ui.NewMemo(func() int {
		n := 0
		for _, m := range marks {
			if m.Get() {
				n++
			}
		}
		return n
	})
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("pill", o.Title, func() {
			// kit.Chip 收的是纯文本，颜色换了要重建整块，所以按计数换 key 重建。
			ui.DynamicOn(numTaken.Get, func(n int) {
				if n == len(marks) {
					kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.7}, 0).Key("done")
				} else {
					kit.Chip(fmt.Sprintf(o.Count, n, len(marks)), s.Palette.Accent).Key(n)
				}
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, d := range *doses {
				on := marks[i]
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(keys[i])
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Success.Alpha(0.06), unit(on.Get())) }, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					tile("pill", func() s.Color { return t.Accent.Mix(t.TextMuted, unit(on.Get())) }, t.Space(9))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						name := ui.Text(d.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// 旧写法是「服过就补一层灰」，绑定色只能整条给，所以把未服色写成主题正文色。
						name.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.TextMuted, unit(on.Get())) }, ui.Snappy).Get))
						if d.Amount != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(d.Amount).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph("clock", 12)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(d.At).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true), s.MaxWidth(t.Space(18)), s.SingleLine(true))
					})
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Mark, d.Name, d.At)).Checked(on).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Key("mark")
					hot := wireHover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(hot.Get())).Mix(t.Success, unit(on.Get()))
					}, ui.Snappy).Get))
					b.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Success, unit(on.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
					b.Children(func() {
						ui.Show(on, func() {
							kit.Arrive(glyph("check", 16), s.Transform{Scale: 0.3}, 0).Key("check")
						})
					})
					b.OnClick(func() {
						on.Set(!on.Get())
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Medication", "marked", "dose", i, "taken", on.Get())
					})
				})
			}
		})
	})
	return root
}
