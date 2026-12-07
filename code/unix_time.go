package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnixTimeOptions are the copy knobs of UnixTime.
type UnixTimeOptions struct {
	Epoch, Date, BadNumber, BadDate, Now string
	// FormatLong words the date; FormatSince its distance from now.
	FormatLong  func(t time.Time) string
	FormatSince func(now, at time.Time) string
}

// UnixTime converts between an epoch and a date; cue Tick.
func UnixTime(label string, epoch *int64, o UnixTimeOptions) (root, now ui.Element) {
	c := ui.Current()
	const layout = "2006-01-02 15:04:05"
	if label == "" || epoch == nil {
		panic(fmt.Sprintf("code: UnixTime %q needs a label and a bound epoch", label))
	}
	def(&o.Epoch, "Unix seconds")
	def(&o.Date, "Date (UTC)")
	def(&o.BadNumber, "not a whole number")
	def(&o.BadDate, "use "+layout)
	def(&o.Now, "Now")
	if o.FormatLong == nil {
		o.FormatLong = func(t time.Time) string { return t.Format("Monday, 2 January 2006") }
	}
	if o.FormatSince == nil {
		o.FormatSince = sinceText
	}
	t := c.Theme()
	root = kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() int64 { return *epoch })
	epochText := ui.Local(root, "epochText", func() string { return strconv.FormatInt(*epoch, 10) })
	dateText := ui.Local(root, "dateText", func() string { return timeUnix(*epoch, layout) })
	bad := ui.Local(root, "bad", func() string { return "" })
	if *epoch != *last {
		*last = *epoch
		*epochText = strconv.FormatInt(*epoch, 10)
		*dateText = timeUnix(*epoch, layout)
		*bad = ""
	}
	set := func(v int64, event string) {
		*epoch, *last = v, v
		*bad = ""
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("UnixTime", event)
	}
	root.Children(func() {
		kit.CardHead("clock", label, func() { now = action(o.Now, "timer", false) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					captioned(o.Epoch, func() {
						// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if ui.TextInput(epochText).Label(o.Epoch).Style(style.Font("monospace"), style.Width(style.Fill)).Changed() {
							if v, err := strconv.ParseInt(strings.TrimSpace(*epochText), 10, 64); err != nil {
								*bad = o.BadNumber
								root.SetChanged()
							} else {
								*dateText = timeUnix(v, layout)
								set(v, "epoch")
							}
						}
					})
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					captioned(o.Date, func() {
						// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if ui.TextInput(dateText).Label(o.Date).Style(style.Font("monospace"), style.Width(style.Fill)).Changed() {
							if v, err := parseTime(layout, strings.TrimSpace(*dateText)); err != nil {
								*bad = o.BadDate
								root.SetChanged()
							} else {
								*epochText = strconv.FormatInt(v, 10)
								set(v, "date")
							}
						}
					})
				})
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *bad != "" {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Row().Key("bad").Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("circle-x")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.TextColor(style.Palette.Danger))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(*bad).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.Danger))
				})
				return
			}
			at := time.Unix(*epoch, 0).UTC()
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).Children(func() {
				ui.Icon(icon.Must("calendar")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true), style.TextColor(style.Palette.Accent))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.FormatLong(at)).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.FormatSince(c.Now(), at)).Style(style.FontSize(t.Rem(0.8)), style.NoShrink(true))
			})
		})
	})
	now.OnClick(func() {
		v := c.Now().Unix()
		*epochText, *dateText = strconv.FormatInt(v, 10), timeUnix(v, layout)
		set(v, "now")
	})
	return root, now
}

// sinceText words at from now: calendar years, else age.
func sinceText(now, at time.Time) string {
	lo, hi, ahead := at, now, at.After(now)
	if ahead {
		lo, hi = now, at
	}
	text := ""
	if y := hi.Year() - lo.Year(); y > 0 {
		if hi.AddDate(-y, 0, 0).Before(lo) {
			y--
		}
		if y > 0 {
			text = strconv.Itoa(y) + "y"
		}
	}
	if text == "" {
		d := hi.Sub(lo)
		if d < time.Minute {
			return "now"
		}
		text = age(d)
	}
	if ahead {
		return "in " + text
	}
	return text + " ago"
}

// timeUnix formats epoch seconds in UTC.
func timeUnix(epoch int64, layout string) string {
	return time.Unix(epoch, 0).UTC().Format(layout)
}

// parseTime parses a UTC date to epoch seconds.
func parseTime(layout, s string) (int64, error) {
	tm, err := time.ParseInLocation(layout, s, time.UTC)
	if err != nil {
		return 0, err
	}
	return tm.Unix(), nil
}
