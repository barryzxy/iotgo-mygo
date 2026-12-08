package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlarmRowOptions tune an AlarmRow.
type AlarmRowOptions struct {
	// Days names the day toggles.
	Days choice.DayTogglesOptions
}

// AlarmRow shows time, days and a switch; off dims it.
func AlarmRow(label string, at time.Time, days *[7]bool, on *bool, o AlarmRowOptions) ui.Element {
	c := ui.Current()
	if label == "" || days == nil || on == nil {
		panic("datetime: AlarmRow needs a label, days and a switch")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	// 开关跟宿主指针走：关掉只把信号压低，视图不必重跑。
	onState := hostState(on, nil)
	loc := locale()
	return root.Children(func() {
		info := ui.Column().Style(s.Grow(1), s.Gap(t.Space(2)))
		// 关掉只把整块压低：补间自己跟着信号走，别在装配时读死。
		dim := ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(onState.Get()) }, ui.Smooth)
		info.Style(ui.LiveOpacity(dim)).Children(func() {
			ui.Column().Children(func() {
				ui.Text(i18n.FormatDate(loc, at, i18n.DateOptions{Skeleton: "jm"})).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(600))
				kit.Muted(label)
			})
			choice.DayToggles(label, days, o.Days).OnChange(func() {
				root.SetChanged()
				kit.Log("AlarmRow", "days")
			})
		})
		kit.Change(ui.Switch(onState, label), sound.Toggle, func() {
			root.SetChanged()
			kit.Log("AlarmRow", "switched", "on", onState.Peek())
		})
	})
}
