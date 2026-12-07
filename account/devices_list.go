package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Device is one remembered device; Icon is optional.
type Device struct {
	ID, Name, Last, Icon string
}

// DevicesListOptions word the card; Seen and Label are formats.
type DevicesListOptions struct{ Title, Remove, Empty, Seen, Label string }

// DevicesList removes devices; cue Delete.
func DevicesList(devices *[]Device, o DevicesListOptions) ui.Element {
	c := ui.Current()
	if devices == nil {
		panic("account: DevicesList needs devices")
	}
	ids := make([]string, len(*devices))
	for i, d := range *devices {
		if d.Name == "" || d.Last == "" {
			panic(fmt.Sprintf("account: DevicesList %q needs a name and last seen", d.ID))
		}
		ids[i] = d.ID
	}
	unique("DevicesList", ids)
	def(&o.Title, "Devices")
	def(&o.Remove, "Remove")
	def(&o.Empty, "No remembered devices")
	def(&o.Seen, "Last seen %s")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	gen := listGen()
	root.Children(func() {
		kit.CardHead("laptop", o.Title, func() { kit.Chip(fmt.Sprint(len(*devices)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				if len(*devices) == 0 {
					empty("laptop", o.Empty)
				}
				for i, d := range *devices {
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), rowExit).Key(d.ID)
					rowHot := wireHover(row)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						mark := d.Icon
						def(&mark, "laptop")
						tile(mark, s.Palette.Accent, t.Space(9))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(d.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Seen, d.Last)).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						})
						b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, o.Remove, d.Name)).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).
							Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
						bHot := wireHover(b)
						b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0).Mix(s.Palette.Danger.Alpha(0.12), unit(bHot.Get())) }, ui.Snappy).Get))
						b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(bHot.Get())) }, ui.Snappy).Get))
						b.Children(func() { glyph("trash-2", 16) })
						// TODO(mygo 1.0): this handler changes remove, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							id := d.ID
							*devices = slices.DeleteFunc(slices.Clone(*devices), func(x Device) bool { return x.ID == id })
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Delete)
							kit.Log("DevicesList", "removed", "count", len(*devices))
						})
					})
				}
			})
		})
	})
	return root
}
