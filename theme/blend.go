// blend.go 是中性色的推导层：面抬一档、线加深一档、墨往底色推一档，
// 全在 Oklab 里算，不在 sRGB 的伽马值上按比例混。
//
// 为什么不能再用 Color.Mix：伽马编码把大部分码字分给了暗端，于是同一个
// 0.06 的份额，从白往黑推只迈两级灰，从黑往白推却迈十几级——深色主题下
// 「淡一层」直接糊成灰，浅色主题下又几乎看不出来。Oklab 的光位是均匀的，
// 一份份额在两端就是一样重，明暗两套才配成对。
//
// 份额成对给定（浅色 / 深色），因为两端要迈的步数本就不等价：深色底下
// 一个面靠抬亮分开，浅色底下靠压暗分开，需要的份额不同。组件要推一个
// 自己带来的颜色时用这里的具名份额，别再散写字面数。
package theme

import s "github.com/egoist/mygo/style"

// white 与 black 是「抬向纸」「压向墨」两个绝对锚点。混色锚点用它们而不是
// 主题的 Background / Text：宿主的主题常常带色相，拿它当锚点会把那份色相越推越浓。
var (
	white = s.RGB(255, 255, 255)
	black = s.RGB(0, 0, 0)
)

// Shares 是一对成对的混合份额：浅色主题用 Light，深色主题用 Dark。
type Shares struct {
	Light, Dark float32
}

// Mix 在 Oklab 里把 c 朝 o 推一档，份额按 dark 选。返回值属于调用方。
func (sh Shares) Mix(c, o s.Color, dark bool) s.Color {
	return c.MixOklab(o, sh.Pick(dark))
}

// Pick 返回该档明暗下的份额。
func (sh Shares) Pick(dark bool) float32 {
	if dark {
		return sh.Dark
	}
	return sh.Light
}

// 中性推导的具名份额。取值以「两端的观感对齐」为准，不是把浅色那档照抄给深色：
// 深色底往白推、浅色底往黑推，同样的字面数在两边不是同样的重。
var (
	// SoftFill 是淡底：占位块、轨道、muted 面，朝主题的墨色推一档。
	SoftFill = Shares{Light: .055, Dark: .05}
	// RaiseFace 把控件面抬向纸，用来让浮层比它更干净。浅色下控件面已经贴着
	// 纸，抬了反而脏，所以那一档是 0。
	RaiseFace = Shares{Light: 0, Dark: .045}
	// AccentEdge 与 AccentPressStep 是强调色悬停、按下时朝标签对面推的两档。
	AccentEdge, AccentPressStep = Shares{Light: .08, Dark: .08}, Shares{Light: .16, Dark: .16}
	// StrongLine 是承重的那一条描边：分组、聚焦控件的外框。
	StrongLine = Shares{Light: .22, Dark: .26}
	// NudgeInk 是 readableInk 每轮把前景朝墨推进的步长。
	NudgeInk = Shares{Light: .18, Dark: .18}
	// ScrollGrab 与 ScrollActive 是滑块悬停、拖动时朝文字色推的两档。
	ScrollGrab, ScrollActive = Shares{Light: .22, Dark: .18}, Shares{Light: .36, Dark: .3}
)
