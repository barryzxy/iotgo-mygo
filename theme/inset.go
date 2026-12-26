// inset.go 定义容器内边距的档位。卡片、面板、工具条、行、标签各自写一次
// 性数字，是「同一个容器在不同包里差三四 DIP」的全部来源：这里把留白
// 收拢成六档，一档只有**一个数**（四边相同），取值全是 Space 的半整数倍，
// 因此随密度与字号一起收放。
package theme

import (
	"github.com/egoist/mygo/ui"
)

// Inset 是一档容器内边距。零值是 InsetBadge，让「没特别要求」的小块拿到
// 最紧的一档，而不是悄悄撑成卡片的留白。
type Inset uint8

const (
	// InsetBadge 是贴在小件上的计数与按键：计数气泡、kbd、单位角标。
	InsetBadge Inset = iota
	// InsetChip 是一行文字大小的可选中块：chip、tag、状态徽章。
	InsetChip
	// InsetBar 是一条只有一行控件的横杆：工具条、分页条、表头、菜单项。
	InsetBar
	// InsetRow 是带说明的一行，或卡片里成组的字段：列表行、内嵌凹槽。
	InsetRow
	// InsetCard 是带边框与底色的面：卡片、面板、弹层的内容区。
	InsetCard
	// InsetSection 是成块分区：大表单、登录卡、空态，需要更多呼吸。
	InsetSection
)

// insets 是档位到 Space 倍数的表。一档一格，四边同值——纵横分开的档位会让
// 同一个容器在不同包被写成两种观感，而「四边一样」才是能被眼睛认出来的均匀。
// 用表而不是 switch，好让 inset_test.go 逐项检查「档位递增、留白也递增」。
var insets = [...]float32{
	1,   // InsetBadge
	1.5, // InsetChip
	2,   // InsetBar
	2.5, // InsetRow
	3.5, // InsetCard
	5.5, // InsetSection
}

// steps 返回档位的 Space 倍数；越界档位收到最宽的一档，不会 panic 在绘制里。
func (i Inset) steps() float32 {
	if int(i) >= len(insets) {
		i = Inset(len(insets) - 1)
	}
	return insets[i]
}

// Pad 返回这一档的内边距（DIP，已按密度缩放），直接交给 s.Padding 就是四边相同：
//
//	ui.Row().Style(s.Padding(theme.InsetCard.Pad()))
//
// 它不收参数：密度与字号从当前窗口那一帧的 Theme 里读（所以只能在绘制轮里调，
// 不能拿 const 存起来）。s.Padding 只给一个值时铺满四边，所以档位也只给一个值。
// 要单侧留白（满幅横杆、安全区）由调用方写成两值或四值，那个 0 是版式决定，不是档位。
//
// 与 Space 同一个口径：数在装配那一轮取一次，换档靠壳重装配那一轮跟上（见 Use）。
func (i Inset) Pad() float32 {
	c := ui.Current()
	return ui.Untrack(c.Theme).Space(i.steps())
}
