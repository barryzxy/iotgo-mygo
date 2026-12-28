package block

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/dashboard"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ServiceUptime 是一个服务：当下这一态、近来的每日一格、以及它的事件线。
// Days 与 Notes 都可以留空——留空就不画那一格那条。
type ServiceUptime struct {
	Name   string
	Detail string
	Status dashboard.Status
	Days   []dashboard.UptimeDay
	Notes  []string
}

// StatusPageOptions 是给人看的文案；States 给三种状态命名。
type StatusPageOptions struct {
	Title    string
	Services string
	Events   string
	AllUp    string
	Impact   string
	Updated  string
	States   [3]string
}

// StatusPage 是一屏服务状态：一句总览、一张服务网格、每个服务一条 uptime、
// 最末是事件线。四样都是现成件，本件只拼不重画。at 是「截至何时」，
// 宿主换页时写它，这一句跟着换。
func StatusPage(services []ServiceUptime, at *time.Time, o StatusPageOptions) ui.Element {
	c := ui.Current()
	if len(services) == 0 || at == nil {
		panic("block: StatusPage needs services and a moment")
	}
	def(&o.Title, "Service status")
	def(&o.Services, "Services")
	def(&o.Events, "Recent events")
	def(&o.AllUp, "All systems operational")
	def(&o.Impact, "%d service(s) need attention")
	def(&o.Updated, "Updated %s")
	for i, name := range [...]string{"Operational", "Degraded", "Outage"} {
		def(&o.States[i], name)
	}
	grid := make([]dashboard.Service, len(services))
	notes, worst, issues := []string{}, dashboard.Up, 0
	for i, sv := range services {
		if sv.Name == "" || sv.Status > dashboard.Down {
			panic(fmt.Sprintf("block: StatusPage service %d needs a name and a known status", i))
		}
		grid[i] = dashboard.Service{Name: sv.Name, Detail: sv.Detail, Status: sv.Status}
		if sv.Status > worst {
			worst = sv.Status
		}
		if sv.Status != dashboard.Up {
			issues++
		}
		notes = append(notes, sv.Notes...)
	}
	t := ui.Untrack(c.Theme)
	now := host(at)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// 读数在闭包里现问，所以那句「截至何时」跟着宿主写的 at 换。
			kit.Muted(func() string { return fmt.Sprintf(o.Updated, now.Get().Format("2006-01-02 15:04")) }).
				Style(s.NoShrink(true), s.FontSize(t.Rem(0.75)))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			verdict(worst, issues, o)
		})
		dashboard.StatusGrid(grid, dashboard.StatusGridOptions{
			Title: o.Services, AllUp: o.AllUp, States: o.States,
		})
		for _, sv := range services {
			if len(sv.Days) == 0 {
				continue
			}
			dashboard.Uptime(sv.Days, dashboard.UptimeOptions{Title: sv.Name, States: o.States})
		}
		if len(notes) > 0 {
			ui.Text(o.Events).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
			display.Timeline(notes)
		}
	})
	return root
}

// verdict 摆那一枚总览徽章：Degraded 走 triangle-alert，Outage 走 circle-alert。
func verdict(st dashboard.Status, issues int, o StatusPageOptions) {
	glyph, variant, text := "circle-check", display.BadgeSuccess, o.AllUp
	switch st {
	case dashboard.Degraded:
		glyph, variant, text = "triangle-alert", display.BadgeWarning, fmt.Sprintf(o.Impact, issues)
	case dashboard.Down:
		glyph, variant, text = "circle-alert", display.BadgeDanger, fmt.Sprintf(o.Impact, issues)
	}
	display.Badge(text, display.BadgeOptions{Variant: variant, Icon: glyph})
}
