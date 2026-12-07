package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConflictChoice is a conflict resolution.
type ConflictChoice uint8

// Conflict resolutions.
const (
	ConflictNone ConflictChoice = iota
	KeepMine
	KeepTheirs
	KeepBoth
)

// ConflictOptions word the two copies and the choices.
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
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		kit.CardHead("git-compare", label, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			copyCard := func(key, name string, f FileItem, on bool) {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(key)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				card := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				card.Background(card.AnimateColor("bg", t.Surface.Mix(s.Palette.Accent.Alpha(0.08), unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				card.Border(1, card.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
				card.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						fileTile(f, t.Space(7))
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(f.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Gap(t.Space(1))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								sizeText(f.Size).Style(s.FontSize(t.Rem(0.7)))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted("·").Style(s.FontSize(t.Rem(0.7)))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(o.FormatDate(f.Modified)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							})
						})
					})
				})
			}
			copyCard("mine", o.Yours, mine, *choice == KeepMine || *choice == KeepBoth)
			copyCard("theirs", o.Theirs, theirs, *choice == KeepTheirs || *choice == KeepBoth)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Children(func() {
			for _, it := range []struct {
				choice      ConflictChoice
				name, glyph string
			}{{KeepMine, o.Mine, "user"}, {KeepTheirs, o.KeepTheirs, "cloud"}, {KeepBoth, o.Both, "copy"}} {
				c.Key(it.choice)
				on := *choice == it.choice
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(it.name).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on).Role(ui.RoleRadio))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.AccentText, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(it.glyph)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(it.name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*choice = it.choice
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Conflict", "resolved", "choice", int(it.choice))
				}
			}
		})
	})
	return root
}
