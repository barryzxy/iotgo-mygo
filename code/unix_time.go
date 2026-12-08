package code

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	// 秒数归宿主；两个输入框各绑一条信号，是同一枚秒数的两种写法。
	// live 把宿主自己的写入搬进来，Watch 再把它们写回两个框。
	ep := live(func() int64 { return *epoch })
	epochText := ui.NewSignal(strconv.FormatInt(*epoch, 10))
	dateText := ui.NewSignal(timeUnix(*epoch, layout))
	bad := ui.NewSignal("")
	ui.Watch(ep.Get, func(v, _ int64) {
		epochText.Set(strconv.FormatInt(v, 10))
		dateText.Set(timeUnix(v, layout))
		bad.Set("")
	})
	set := func(v int64, event string) {
		*epoch = v
		ep.Set(v)
		sound.Play(sound.Tick)
		kit.Log("UnixTime", event)
	}
	// epochChanged rewrites the date from the seconds field; a bad number shows
	// why and leaves the seconds alone.
	epochChanged := func() {
		v, err := strconv.ParseInt(strings.TrimSpace(epochText.Peek()), 10, 64)
		if err != nil {
			bad.Set(o.BadNumber)
			return
		}
		set(v, "epoch")
	}
	// dateChanged rewrites the seconds from the date field.
	dateChanged := func() {
		v, err := parseTime(layout, strings.TrimSpace(dateText.Peek()))
		if err != nil {
			bad.Set(o.BadDate)
			return
		}
		set(v, "date")
	}
	root.Children(func() {
		kit.CardHead("clock", label, func() { now = action(o.Now, "timer", false) })
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3))).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					captioned(o.Epoch, func() {
						in := ui.TextInput(epochText)
						in.Label(o.Epoch).Style(style.Font("monospace"), style.Width(style.Fill))
						in.OnChange(epochChanged)
					})
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					captioned(o.Date, func() {
						in := ui.TextInput(dateText)
						in.Label(o.Date).Style(style.Font("monospace"), style.Width(style.Fill))
						in.OnChange(dateChanged)
					})
				})
			})
			ui.Show(func() bool { return bad.Get() != "" }, func() {
				ui.Row().Key("bad").Style(style.Gap(t.Space(1.5)), style.Align(style.Center), kit.Enter).Children(func() {
					ui.Icon(icon.Must("circle-x")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.TextColor(style.Palette.Danger))
					ui.Text(bad.Get).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.Danger))
				})
			}, func() {
				// 日期行只在没有错误时出现，和原来的提前返回一致。
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).Children(func() {
					ui.Icon(icon.Must("calendar")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true), style.TextColor(style.Palette.Accent))
					at := func() time.Time { return time.Unix(ep.Get(), 0).UTC() }
					ui.Text(func() string { return o.FormatLong(at()) }).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					kit.Muted(func() string { return o.FormatSince(c.Now(), at()) }).Style(style.FontSize(t.Rem(0.8)), style.NoShrink(true))
				})
			})
		})
	})
	now.OnClick(func() {
		v := c.Now().Unix()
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
