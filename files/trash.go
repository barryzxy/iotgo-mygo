package files

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrashOptions word the trash; Deleted takes the formatted date.
type TrashOptions struct {
	Restore, Empty, Note, Deleted string
	FormatDate                    func(t time.Time) string
}

// Trash lists deleted items to restore; cue Success.
func Trash(label string, items []FileItem, restored *int, o TrashOptions) ui.Element {
	c := ui.Current()
	if label == "" || restored == nil || *restored < -1 || *restored >= len(items) {
		panic(fmt.Sprintf("files: Trash %q needs a label and a restore index or -1", label))
	}
	for _, f := range items {
		validFile("Trash", f)
	}
	unique("Trash", label, items)
	def(&o.Restore, "Restore")
	def(&o.Empty, "Trash is empty")
	def(&o.Note, "Items are deleted forever after 30 days")
	def(&o.Deleted, "Deleted %s")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	t := c.Theme()
	root := kit.Card().FillWidth().Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("trash-2", label, func() {
			kit.Numeric(strconv.Itoa(len(items))).FontSize(t.Rem(0.75)).TextColor(s.Palette.TextMuted).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Children(func() {
			if len(items) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("trash-2")).Size(20, 20).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).FontSize(t.Rem(0.85))
				})
			}
			for i, f := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fileKey(f))
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Transition(rowExit)
				kit.Stagger(root, row, i).Children(func() {
					ui.Box().Style(s.Opacity(0.6)).Children(func() { fileTile(f, t.Space(8)) })
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						meta := fmt.Sprintf(o.Deleted, o.FormatDate(f.Modified))
						if f.Path != "" {
							meta += " · " + f.Path
						}
						kit.Muted(meta).FontSize(t.Rem(0.75)).FillWidth().SingleLine()
					})
					name := o.Restore + " " + f.Name
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(o.Restore).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must("rotate-ccw")).Size(12, 12)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Restore).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
						})
					})
					if b.Clicked() {
						*restored = i
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("Trash", "restored", "index", i)
					}
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Icon(icon.Must("info")).Size(12, 12).Style(s.TextColor(s.Palette.TextMuted))
			kit.Muted(o.Note).FontSize(t.Rem(0.75))
		})
	})
	return root
}
