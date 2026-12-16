package tmaitools

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是一块电池能撑多久：容量除以平均电流，再按容量标称时的效率打折。
//
// 平均电流由「活动电流 × 活动占比 + 休眠电流 × 剩下的部分」来，而不是让人自己填一个
// 平均数——那正是这一件要答的问题。用占比而不是「活动几分钟、休眠几分钟」（原型的写法）
// 有两个好处：少一格输入，且占比不随你假设的周期长度变（把 5 分钟/55 分钟改成 1 小时/
// 11 小时，平均电流一个样）。要算纯休眠那一档，把活动占比填 0 就够了。
//
// 第三行「纯休眠能撑多久」是这一件最想让人看见的那一行：手上这块板 99 % 的时间在睡，
// 而续航只掉了三成——那一行的差值说的是唤醒那一次的代价，比平均数有用。

// batDaysPerYear 与 batMonthHours 是把小时折成天/月/年时用的那两个常数。取 365.24 与
// 30.44 而不是 365 与 30：续航一算就是好几个月，用 30 天当月会把「一年」数成十三个月。
const (
	batDaysPerYear = 365.24
	batMonthHours  = 30.44 * 24
)

// batAvg 是那一格加权平均：active·duty% + sleep·(100−duty)%。三个数都读不出时回 NaN，
// 不回 0——0 mA 是一个说得通的数（拔了电池），拿它当「没答案」会读出一句假话。
func batAvg(active, duty, sleep float64) float64 {
	if !aboveZero(active) || !aboveZero(sleep) || duty < 0 || duty > 100 {
		return math.NaN()
	}
	return active*duty/100 + sleep*(100-duty)/100
}

// batHours 是把容量折成小时：capacity(mAh) × 效率 / 平均电流(mA)。单位在这一条里对冲掉了，
// 所以电流既可按 mA 填也可按 µA 填，只要与容量的那一格同源。
//
// 效率收在 (0, 100]：100 % 是说「DC-DC 与自放电我另算」，那是一条合法的问法；超过 100
// 是说不出话的——没有人能从电池里取出比它存的更多的电荷。
func batHours(capacity, eff, avg float64) float64 {
	if !aboveZero(capacity) || !aboveZero(avg) || eff <= 0 || eff > 100 {
		return math.NaN()
	}
	return capacity * eff / 100 / avg
}

// batSpan 把小时写成一串由宽到窄的问法：小时永远写，够一天补天，够一月补月，够一年补年。
// 不是四个一起写——「2 h · 0.08 d · 0.003 mo」那三截只是同一个数的四种拼法，摆在一行里
// 会把面板唯一的宽读数变成噪声。
func batSpan(hours float64, o BatteryToolOptions) string {
	if math.IsNaN(hours) || !(hours > 0) {
		return "—"
	}
	// 单位四个词全走说法位：h 与 d 在中文图纸上也通行，但「月」「年」折成 mo/y 就没人读了，
	// 与其让两件混着写，不如四个一起交给宿主。
	out := []string{twoText(hours) + " " + o.Hour}
	if d := hours / 24; d >= 1 {
		out = append(out, twoText(d)+" "+o.Day)
		if mo := hours / batMonthHours; mo >= 1 {
			out = append(out, twoText(mo)+" "+o.Month)
			if y := hours / (24 * batDaysPerYear); y >= 1 {
				out = append(out, twoText(y)+" "+o.Year)
			}
		}
	}
	return strings.Join(out, " · ")
}

// batComplain 把五格草稿换成宿主那两句话之一：先问哪一格读不出数，再问两个百分数落没落
// 在说得出的范围内。顺序不能反——「8,5」那串才打一半时读不出数，这时候说百分数不对是把人
// 往错的格子上支走。空格不算错：那只是一格还没打字。
func batComplain(cap, active, duty, sleep, eff string, o BatteryToolOptions) string {
	texts := [5]string{cap, active, duty, sleep, eff}
	// 五格按两条读法分：容量与两格电流必须高过零（0 mAh 的电池不存在），占比与效率走占空比
	// 那一条读法——它认 0（活动占比为 0 就是「一直睡着」），负数照样拒（与 PWM 那件同一口径）。
	pct := [5]bool{false, false, true, false, true}
	vals := [5]float64{}
	for i, text := range texts {
		if blank(text) {
			return ""
		}
		v, err := parseNum(text)
		if pct[i] {
			v, err = parseDuty(text)
		}
		if err != nil {
			return o.Bad
		}
		vals[i] = v
	}
	// 效率那一格要落在 (0, 100]：100 % 是说「DC-DC 与自放电我另算」，是一条合法的问法，
	// 0 % 却说不出话——没人能从电池里取出比它存的更多的电荷，也没有一半容量凭空消失。
	if vals[2] > 100 || vals[4] > 100 || vals[4] == 0 {
		return o.Pct
	}
	return ""
}

// BatteryToolOptions 是电池续航那一件的说法位。
type BatteryToolOptions struct {
	// 五格输入的标题，单位写在标题里，框里只放数字。
	Capacity, Active, Duty, Sleep, Eff string
	// Average 是加权后的平均电流，Runtime 是按它算出的续航，Standby 是「活动占比归零」
	// 时能撑多久——第三行只在活动占比不满 100 时才画，否则它与第二行是同一个数。
	Average, Runtime, Standby string
	// Hour 与 Day、Month、Year 是续航那四个单位词：中文宿主写「小时/天/月/年」，
	// 英文留 h/d/mo/y。折进一句读数里而不是让每件自己拼，是因为这一行的全部用处就在单位。
	Hour, Day, Month, Year string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个数」，
	// Pct 是「这个百分数说不出话」——后者改的是占比与效率那两格。
	Copy, Bad, Pct string
	// Hint 是那句「容量按 0.2C/20 °C 标、低温与 Peukert 会打折」的交代，整句由宿主给。
	Hint string
}

// BatteryTool 按容量、活动与休眠电流及其占比算续航，并另报纯休眠那一档能撑多久。
//
// 五个数都归宿主：那是一台产品的既成事实，换一页也该还在。三行读数全是现算的，绝不回写
// 任何一格——把算出的平均电流塞回活动电流那格，人下一轮就再也看不出自己填的是峰值。
func BatteryTool(label string, capacity, active, duty, sleep, eff *float64, o BatteryToolOptions) ui.Element {
	if label == "" || capacity == nil || active == nil || duty == nil || sleep == nil || eff == nil {
		panic(fmt.Sprintf("tmaitools: BatteryTool %q needs a label and five bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Capacity, "Capacity (mAh)")
	word(&o.Active, "Active current (mA)")
	word(&o.Duty, "Active share (%)")
	word(&o.Sleep, "Sleep current (mA)")
	word(&o.Eff, "Efficiency (%)")
	word(&o.Average, "Average current")
	word(&o.Runtime, "Runtime")
	word(&o.Standby, "Sleep only")
	word(&o.Hour, "h")
	word(&o.Day, "d")
	word(&o.Month, "mo")
	word(&o.Year, "y")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Pct, "not a percentage from 0 to 100")

	caps := kit.MirrorPtr(capacity)
	acts := kit.MirrorPtr(active)
	duts := kit.MirrorPtr(duty)
	slps := kit.MirrorPtr(sleep)
	effs := kit.MirrorPtr(eff)
	// 五格草稿是本件自己的态：打到「8,」还差后半截时不该把上一轮的续航冲掉。
	// 起稿一律用宿主那几个数的规范形态（numEcho），因为这里存的是数而不是文本。
	cpT := ui.NewSignal(numEcho(*capacity))
	acT := ui.NewSignal(numEcho(*active))
	duT := ui.NewSignal(numEcho(*duty))
	slT := ui.NewSignal(numEcho(*sleep))
	efT := ui.NewSignal(numEcho(*eff))
	bad := ui.NewSignal("")

	note := func() {
		bad.Set(batComplain(cpT.Peek(), acT.Peek(), duT.Peek(), slT.Peek(), efT.Peek(), o))
	}
	// read 分两条：容量与两格电流走 parseNum（只收正数），占比与效率走 parseDuty（要收得住
	// 0）。写回框里的规范形态同一个 numEcho 就够。
	typeIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func() {
		return func() {
			if got, err := read(draft.Peek()); err == nil {
				num.Set(got)
			}
			note()
		}
	}
	hostIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func(float64, float64) {
		return func(v, _ float64) {
			if got, err := read(draft.Peek()); err != nil || got != v {
				draft.Set(numEcho(v))
			}
			note()
		}
	}
	ui.Watch(caps.Get, hostIn(cpT, caps, parseNum))
	ui.Watch(acts.Get, hostIn(acT, acts, parseNum))
	ui.Watch(duts.Get, hostIn(duT, duts, parseDuty))
	ui.Watch(slps.Get, hostIn(slT, slps, parseNum))
	ui.Watch(effs.Get, hostIn(efT, effs, parseDuty))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Capacity, func() { fieldText(cpT, o.Capacity).OnChange(typeIn(cpT, caps, parseNum)) })
			face(o.Active, func() { fieldText(acT, o.Active).OnChange(typeIn(acT, acts, parseNum)) })
			face(o.Duty, func() { fieldText(duT, o.Duty).OnChange(typeIn(duT, duts, parseDuty)) })
			face(o.Sleep, func() { fieldText(slT, o.Sleep).OnChange(typeIn(slT, slps, parseNum)) })
			face(o.Eff, func() { fieldText(efT, o.Eff).OnChange(typeIn(efT, effs, parseDuty)) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就三行一起撤掉：留一行上一轮的小时数比不留更让人以为自己那格填对了
			// ——占比敲成 150 时平均电流仍在，只问宿主就看不出那一格已经说不出话。
			ui.Show(func() bool {
				return !math.IsNaN(batHours(caps.Get(), effs.Get(), batAvg(acts.Get(), duts.Get(), slps.Get())))
			}, func() {
				// 平均电流要问两遍（它自己、还有续航那行用的都是它），但它不是跨帧的态：
				// 包成闭包才每行都从信号现问（与结温、晶振那两件同一口径）。
				avg := func() float64 { return batAvg(acts.Get(), duts.Get(), slps.Get()) }
				hours := func() float64 { return batHours(caps.Get(), effs.Get(), avg()) }
				// 电流是 mA 记账的，写成安培走 siText，让 41 mA 与 20 µA 各自落在合适的量级上。
				readout(o.Average, func() string { return siText(avg()/1000, "A") }, o.Copy)
				wideReadout(o.Runtime, func() string { return batSpan(hours(), o) }, o.Copy)
				// 占比满 100 时纯休眠那一行就是续航那一行，重复一遍只会让人以为是两个数。
				ui.Show(func() bool { return duts.Get() < 100 }, func() {
					wideReadout(o.Standby, func() string {
						return batSpan(batHours(caps.Get(), effs.Get(), slps.Get()), o)
					}, o.Copy)
				})
			})
		})
	})
	return root
}
