package project

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickAddOptions word the field, due chip and note.
type QuickAddOptions struct{ Placeholder, Add, Due, Added, NoDue, DateFormat string }

// QuickAdd enters a task with parsed due; cue Pop.
func QuickAdd(title *string, due *time.Time, created *bool, o QuickAddOptions) (root, add ui.Element) {
	c := ui.Current()
	if title == nil || due == nil || created == nil {
		panic("project: QuickAdd needs title, due, and state")
	}
	def(&o.Placeholder, "Task and due")
	def(&o.Add, "Add")
	def(&o.Due, "Due %s")
	def(&o.Added, "Added · %s")
	def(&o.NoDue, "no due date")
	def(&o.DateFormat, "Mon, Jan 2")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(2)), s.Padding(t.Space(2.5)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() bool { return false })
	note := ui.Local(root, "note", func() string { return "" })
	parsed := parseQuickDue(c.Now(), *title)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			field := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border))
			field.Children(func() {
				glyph("circle-plus", 16).Style(s.TextColor(s.Palette.TextMuted))
				in := ui.TextInputBase(title).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
						return false
					}
					*pending = true
					return true
				})
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				field.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(in.Focused())) }, ui.Snappy).Get))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				in.OnChange(func() {
					*note = ""
					root.SetChanged()
				})
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(parsed.IsZero())
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if !parsed.IsZero() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
						Accent.Alpha(0.12)), s.TextColor(s.Palette.
						Accent))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(chip, s.Transform{Scale: 0.7}, 0).Children(func() {
						glyph("calendar", 12)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf(o.Due, parsed.Format(o.DateFormat)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{})
					})
				} else {
					glyph("corner-down-left", 14).Style(s.TextColor(s.Palette.TextMuted))
				}
			})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			add = kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(2), t.Space(3.5)), s.Radius(t.Radius), s.NoShrink(true), s.TextColor(s.Palette.
				AccentText)).Disabled(strings.TrimSpace(*title) == ""))
			add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(add.Hovered())) }, ui.Snappy).Get))
			add.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Add).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *note != "" {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(1)), s.TextColor(s.Palette.Success))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				glyph("circle-check", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(*note).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
	})
	if *pending || add.Clicked() {
		*pending = false
		*due = parseQuickDue(c.Now(), *title)
		*created = true
		when := o.NoDue
		if !due.IsZero() {
			when = fmt.Sprintf(o.Due, due.Format(o.DateFormat))
		}
		*note = fmt.Sprintf(o.Added, when)
		add.SetChanged()
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("QuickAdd", "added", "hasDue", !due.IsZero())
	}
	return root, add
}

func parseQuickDue(now time.Time, title string) time.Time {
	text := strings.ToLower(strings.TrimSpace(title))
	for _, field := range strings.Fields(text) {
		switch field {
		case "today":
			return now
		case "tomorrow":
			return now.AddDate(0, 0, 1)
		default:
			if parsed, err := time.ParseInLocation("2006-01-02", field, now.Location()); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}
