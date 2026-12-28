package block

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GateState 是发布门前一项检查的三种结局。
type GateState uint8

const (
	// GatePassed 这一项已经清了。零值同义，跟 dashboard.Up、devtools.StepPending 一个口径。
	GatePassed GateState = iota
	// GateWarned 可以放行，但得有人知道。
	GateWarned
	// GateBlocked 没清掉就不该按发布。
	GateBlocked
)

// GateCheck 是门前的一项：名字、一句说明、当下这一态。
type GateCheck struct {
	Name   string
	Detail string
	State  GateState
}

// ReleaseGateOptions 是这块要给人看的句子。
type ReleaseGateOptions struct {
	Title string
	Ship  string
	Copy  string
	// AllClear 是一个阻断项都没有时那句结论。
	AllClear string
	// Blocked 说还剩几项挡着，吃一个数字。
	Blocked string
	// Warned 说还剩几项值得看一眼，吃一个数字。
	Warned string
	// Released 是宿主已经按下发布之后的结论。
	Released string
	// States 依次给 Passed、Warned、Blocked 三态命名。
	States [3]string
}

// ReleaseGate 是一屏发布前检查：三态清单、一句汇总、一个只有清干净才按得动的
// 发布按钮。它返回三件——清单整块、发布按钮、抄清单按钮——因为宿主多半要把
// 后两个摆到自己的页脚里，而清单本身留在正文。
//
// decided 是宿主的「已发布」旗子：按下去只写它，不自己改清单，
// 所以一次误点不会把检查项悄悄划掉。
func ReleaseGate(checks []GateCheck, decided *bool, o ReleaseGateOptions) (root, ship, copy ui.Element) {
	c := ui.Current()
	if decided == nil {
		panic("block: ReleaseGate needs a decision")
	}
	def(&o.Title, "Release readiness")
	def(&o.Ship, "Ship it")
	def(&o.Copy, "Copy checklist")
	def(&o.AllClear, "Clear to ship")
	def(&o.Blocked, "%d check(s) still blocking")
	def(&o.Warned, "%d check(s) worth a look")
	def(&o.Released, "Shipped")
	for i, name := range [...]string{"Passed", "Warning", "Blocking"} {
		def(&o.States[i], name)
	}
	t := ui.Untrack(c.Theme)
	done := host(decided)
	blocked, warned := 0, 0
	for i, ck := range checks {
		if ck.Name == "" || ck.State > GateBlocked {
			panic(fmt.Sprintf("block: ReleaseGate check %d needs a name and a known state", i))
		}
		switch ck.State {
		case GateWarned:
			warned++
		case GateBlocked:
			blocked++
		}
	}
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// 结论要跟着宿主的 decided 换，而 Children 的体只跑装配那一轮：读数得
			// 包在一座岛里重建。用 DynamicOn 而不是 Dynamic：徽章自己的量尺、光标一并
			// 被追上去就会始终重做，入场那一下因此永远静不下来。
			ui.DynamicOn(done.Get, func(shipped bool) {
				// 汇总挂在结论徽章的角上：没阻断项就不挂那枚红点。
				gateVerdict(shipped, blocked, warned, o)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleList).Label(o.Title).Children(func() {
			for _, ck := range checks {
				gateRow(ck, o)
			}
		})
	})
	ship = button.Button(o.Ship, button.ButtonOptions{
		Variant: button.ButtonSolid, Icon: "rocket",
		Disabled: func() bool { return blocked > 0 || done.Get() },
	})
	ship.OnClick(func() {
		*decided = true
		sound.Play(sound.Success)
		kit.Log("ReleaseGate", "ship", o.Title)
	})
	copy = button.CopyButton(o.Copy, func() string { return gateList(checks, o) })
	return root, ship, copy
}

// gateVerdict 摆结论徽章：阻断项优先，其次看宿主是否已经发布，再退到告警数。
func gateVerdict(shipped bool, blocked, warned int, o ReleaseGateOptions) {
	switch {
	case blocked > 0:
		display.CountBadge(func() int { return blocked }, func() {
			display.Badge(fmt.Sprintf(o.Blocked, blocked), display.BadgeOptions{Variant: display.BadgeDanger, Icon: "circle-alert"})
		})
	case shipped:
		display.Badge(o.Released, display.BadgeOptions{Variant: display.BadgeSuccess, Icon: "badge-check"})
	case warned > 0:
		display.Badge(fmt.Sprintf(o.Warned, warned), display.BadgeOptions{Variant: display.BadgeWarning, Icon: "triangle-alert"})
	default:
		display.Badge(o.AllClear, display.BadgeOptions{Variant: display.BadgeSuccess, Icon: "circle-check"})
	}
}

// gateRow 画一项：状态图标、名字、说明、尾巴那枚状态徽章。
func gateRow(ck GateCheck, o ReleaseGateOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	glyph, variant := "circle-check", display.BadgeSuccess
	switch ck.State {
	case GateWarned:
		glyph, variant = "triangle-alert", display.BadgeWarning
	case GateBlocked:
		glyph, variant = "circle-alert", display.BadgeDanger
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleListItem).Label(ck.Name).Children(func() {
		display.Badge(o.States[ck.State], display.BadgeOptions{Variant: variant, Icon: glyph})
		ui.Text(ck.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.SingleLine(true))
		if ck.Detail != "" {
			kit.Muted(ck.Detail).Style(s.Grow(1), s.MinWidth(0), s.FontSize(t.Rem(0.75)), s.SingleLine(true))
		}
	})
}

// gateList 把清单抄成纯文本，一行一项：贴进工单或聊天里还读得通。
func gateList(checks []GateCheck, o ReleaseGateOptions) string {
	var b strings.Builder
	b.WriteString(o.Title)
	for _, ck := range checks {
		b.WriteString("\n- ")
		b.WriteString(o.States[ck.State])
		b.WriteString(": ")
		b.WriteString(ck.Name)
		if ck.Detail != "" {
			b.WriteString(" — ")
			b.WriteString(ck.Detail)
		}
	}
	return b.String()
}
