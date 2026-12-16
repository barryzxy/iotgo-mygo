package tmaitools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是结温：一颗壳耗掉若干瓦，热阻把它抬到环境之上多少度，离上限还剩几度。
//
// 它与额定功率那一件是一对：那一件答「扛不扛得住功率」，这一件答「那个功率会让它烧到
// 多少度」。datasheet 上的 θJA 与 150 °C 是两行分开写的，算错的那一步也从来是把它们
// 加错了一格——所以这里把余量单独摆出来，而不是只报一个结温让人自己减。

// parseCelsius 读温度那一格。与 parseNum 不同，它认负数与 0：零下 40 °C 的室外与 0 °C 的
// 冷库都是这一件要算的情形，把「环境在零下」当成没填会让人挑不出那句超限到底是怎么来的。
//
// 度数符号、末尾的 C 与排印用的长负号都认下来——那三段是从 datasheet 上复制时最常粘进来的
// 装饰，拒掉它们只会让人以为自己的数写错了。
func parseCelsius(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	t = strings.ReplaceAll(t, ",", ".")
	t = strings.ReplaceAll(t, "−", "-")
	t = strings.TrimSuffix(strings.TrimSuffix(t, "°C"), "°")
	t = strings.TrimSuffix(t, "C")
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("tmaitools: %q is not a temperature", text)
	}
	return v, nil
}

// thJunction 是结温：环境 + P × θ。算不出来时回 NaN 而不是 0——0 °C 是一个完全可能的
// 结温（冷库里的一颗），拿它当「没答案」会让人读出一句假话。
func thJunction(watts, theta, ambient float64) float64 {
	if !aboveZero(watts) || !aboveZero(theta) {
		return math.NaN()
	}
	return ambient + watts*theta
}

// thLeft 是离上限还剩几度。负的那一截是真会读出来的（已经超了），所以这里不抹零：
// 「-8 °C」比一句红字更让人知道该降多少。
func thLeft(limit, junction float64) float64 {
	if !aboveZero(limit) || math.IsNaN(junction) {
		return math.NaN()
	}
	return limit - junction
}

// degText 把一个温度写成「85.5 °C」。不走 siText 那张量级表：半度的余量被它印成
// 「500 m°C」是笑话，而这一件要读的数从来就在几百以内。算不出来的那一格留一个破折号，
// 不留 0——「0 °C」说的是一间冷库。
func degText(v float64) string {
	if math.IsNaN(v) {
		return "—"
	}
	return twoText(v) + " °C"
}

// thComplain 把四格草稿换成宿主那两句话之一：先问读不读得出数，再问结温越没越过上限。
//
// 顺序是有讲究的——「1,5」那串才打完一半时那一格可能读成 0，这时候说「超过上限」是把人
// 往电路那边支走，而该说的只有「这格读不出一个数」。空草稿不算错：那只是一格还没打字。
func thComplain(watts, theta, ambient, limit string, o JunctionToolOptions) string {
	for _, text := range [4]string{watts, theta, ambient, limit} {
		if blank(text) {
			return ""
		}
	}
	w, err := parseNum(watts)
	if err != nil {
		return o.Bad
	}
	th, err := parseNum(theta)
	if err != nil {
		return o.Bad
	}
	amb, err := parseCelsius(ambient)
	if err != nil {
		return o.Bad
	}
	lim, err := parseNum(limit)
	if err != nil {
		return o.Bad
	}
	// 到这里四格都读得出了，只剩那一种要改设计的情形：结温顶上去了。
	if thJunction(w, th, amb) > lim {
		return o.Over
	}
	return ""
}

// JunctionToolOptions 是结温那一件的说法位。
type JunctionToolOptions struct {
	// Power、Theta、Ambient 与 Limit 是四格输入的标题（单位写在标题里，框里只放数字）。
	// Power 与额定功率那一件的读数同名同义：那是同一个人从上一步抄过来的数。
	Power, Theta, Ambient, Limit string
	// Junction 是算出来的结温，Headroom 是离上限还剩几度（负数即已经超了）。
	Junction, Headroom string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个数」，Over 是「结温顶到了上限」。
	Copy, Bad, Over string
	// Hint 是那句「θJA 是按 datasheet 那块板测的」的交代，整句由宿主给，留空就不画。
	Hint string
}

// JunctionTool 按耗散功率、热阻与环境温度算结温，并报出它离上限还剩几度。
//
// 四个数都归宿主：那是手上这颗芯片的四个既成事实，换一页也该还在。两行读数全是现算的，
// 不回写任何一格——结温是推论，写回环境那一格会把下一次计算带成一个自我循环的数。
func JunctionTool(label string, watts, theta, ambient, limit *float64, o JunctionToolOptions) ui.Element {
	if label == "" || watts == nil || theta == nil || ambient == nil || limit == nil {
		panic(fmt.Sprintf("tmaitools: JunctionTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Power, "Power dissipated")
	word(&o.Theta, "Theta (°C/W)")
	word(&o.Ambient, "Ambient (°C)")
	word(&o.Limit, "Limit (°C)")
	word(&o.Junction, "Junction (°C)")
	word(&o.Headroom, "Headroom")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Over, "junction is past the limit")

	wat := kit.MirrorPtr(watts)
	rat := kit.MirrorPtr(theta)
	env := kit.MirrorPtr(ambient)
	lim := kit.MirrorPtr(limit)
	// 四格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	watT := ui.NewSignal(numEcho(*watts))
	ratT := ui.NewSignal(numEcho(*theta))
	envT := ui.NewSignal(numEcho(*ambient))
	limT := ui.NewSignal(numEcho(*limit))
	bad := ui.NewSignal("")

	note := func() {
		bad.Set(thComplain(watT.Peek(), ratT.Peek(), envT.Peek(), limT.Peek(), o))
	}
	// typeIn 与 hostIn 与限流、额定功率那两件同一条口径：认得出一个数才写宿主，认不出只报
	// 一句，把人刚敲到一半的那串字留着。read 按格分——环境走认负数的那一条，其余三格要正的。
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
	ui.Watch(wat.Get, hostIn(watT, wat, parseNum))
	ui.Watch(rat.Get, hostIn(ratT, rat, parseNum))
	ui.Watch(env.Get, hostIn(envT, env, parseCelsius))
	ui.Watch(lim.Get, hostIn(limT, lim, parseNum))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Power, func() { fieldText(watT, o.Power).OnChange(typeIn(watT, wat, parseNum)) })
			face(o.Theta, func() { fieldText(ratT, o.Theta).OnChange(typeIn(ratT, rat, parseNum)) })
			face(o.Ambient, func() { fieldText(envT, o.Ambient).OnChange(typeIn(envT, env, parseCelsius)) })
			face(o.Limit, func() { fieldText(limT, o.Limit).OnChange(typeIn(limT, lim, parseNum)) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就两行一起撤掉：留一行「0 °C」比不留更危险——那看着像一个很凉的芯片，
			// 而实情是有一格没填（与限流那件同一条口径）。
			ui.Show(func() bool { return !math.IsNaN(thJunction(wat.Get(), rat.Get(), env.Get())) }, func() {
				// 结温要算两遍（那一行本身、还有余量用的减法），但它不是跨帧的态：存成变量
				// 会在装配那一轮冻住，包成闭包才每行都从信号现问（与分压那件同一口径）。
				j := func() float64 { return thJunction(wat.Get(), rat.Get(), env.Get()) }
				readout(o.Junction, func() string { return degText(j()) }, o.Copy)
				readout(o.Headroom, func() string { return degText(thLeft(lim.Get(), j())) }, o.Copy)
			})
		})
	})
	return root
}
