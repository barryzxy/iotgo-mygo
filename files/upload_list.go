package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UploadItem is one upload, its size and completion fraction.
type UploadItem struct {
	Name     string
	Size     int64
	Progress float64
}

// UploadListOptions word the uploads.
type UploadListOptions struct {
	Cancel, Empty, Of, Done string
}

// uploaded is the bytes sent, exact when done, never overflowing.
func uploaded(u UploadItem) int64 {
	f := float64(u.Size) * u.Progress
	if f >= float64(u.Size) {
		return u.Size
	}
	return int64(f)
}

// UploadList shows upload bars with cancel; cue Close.
func UploadList(label string, uploads *[]UploadItem, o UploadListOptions) ui.Element {
	c := ui.Current()
	if label == "" || uploads == nil {
		panic(fmt.Sprintf("files: UploadList %q needs a label and uploads", label))
	}
	seen := map[string]bool{}
	total := 0.0
	for _, u := range *uploads {
		if u.Name == "" || seen[u.Name] || u.Size < 0 || !(u.Progress >= 0 && u.Progress <= 1) || math.IsInf(u.Progress, 0) {
			panic(fmt.Sprintf("files: UploadList %q upload %q needs a unique name, a size and progress in [0,1]", label, u.Name))
		}
		seen[u.Name] = true
		total += u.Progress
	}
	def(&o.Cancel, "Cancel")
	def(&o.Empty, "No uploads")
	def(&o.Of, "of")
	def(&o.Done, "Done")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	cancel := -1
	root.Children(func() {
		kit.CardHead("cloud-upload", label, func() {
			if n := len(*uploads); n > 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(int(total/float64(n)*100+0.5))+"%").Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(*uploads) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(3))).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("cloud-upload")).Size(20, 20).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, u := range *uploads {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(u.Name)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5)), s.Radius(t.Radius)).Transition(rowExit)
				kit.Stagger(root, row, i).Children(func() {
					fileTile(FileItem{Name: u.Name}, t.Space(8))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(u.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(strconv.Itoa(int(u.Progress*100))+"%").Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						})
						ink := s.Palette.Accent
						if u.Progress == 1 {
							ink = s.Palette.Success
						}
						progressBar(u.Progress, ink)
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							sizeText(uploaded(u)).Style(s.FontSize(t.Rem(0.7)))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(o.Of).Style(s.FontSize(t.Rem(0.7)))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							sizeText(u.Size).Style(s.FontSize(t.Rem(0.7)))
						})
					})
					if u.Progress == 1 {
						ui.Icon(icon.Must("circle-check")).Size(18, 18).Style(s.NoShrink(true), s.TextColor(s.Palette.Success)).Label(o.Done + " " + u.Name)
						return
					}
					name := o.Cancel + " " + u.Name
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.Danger.Alpha(0.12*unit(b.Hovered())), ui.Snappy)).
						TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(b.Hovered())), ui.Snappy)).
						Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
					// TODO(mygo 1.0): this handler changes cancel, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						cancel = i
					})
				})
			}
		})
	})
	if cancel >= 0 {
		*uploads = slices.Delete(slices.Clone(*uploads), cancel, cancel+1)
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("UploadList", "canceled", "left", len(*uploads))
	}
	return root
}
