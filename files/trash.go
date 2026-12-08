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
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("trash-2", label, func() {
			kit.Numeric(strconv.Itoa(len(items))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Children(func() {
			if len(items) == 0 {
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Style(kit.Enter).Children(func() {
					ui.Icon(icon.Must("trash-2")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			}
			for i, f := range items {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Style(rowExit).Key(fileKey(f))
				kit.Stagger(root, row, i).Children(func() {
					ui.Box().Style(s.Opacity(0.6)).Children(func() { fileTile(f, t.Space(8)) })
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						meta := fmt.Sprintf(o.Deleted, o.FormatDate(f.Modified))
						if f.Path != "" {
							meta += " · " + f.Path
						}
						kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
					})
					name := o.Restore + " " + f.Name
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(o.Restore).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must("rotate-ccw")).Style(s.Width(12), s.Height(12))
							ui.Text(o.Restore).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
						})
					})
					b.OnClick(func() {
						*restored = i
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("Trash", "restored", "index", i)
					})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Icon(icon.Must("info")).Style(s.Width(12), s.Height(12)).Style(s.TextColor(s.Palette.TextMuted))
			kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)))
		})
	})
	return root
}
