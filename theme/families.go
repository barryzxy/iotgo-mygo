// families.go 是策展的强调色族：同一个色相标到两个光位——浅色页面上压得住的
// 那一只、深色页面上浮得起来的那一只。
//
// 借鉴的是 cyenoch/mygoui（uiarc/tokens.go 的 accentEntry 表，八族 day/night
// 双标定）。为什么不拿本库现成的 tonal.Presets 顶：那一族是「种子」，喂给
// tonal.Scheme 会连背景、面、边框、文字一起按音阶重画，适合整套换肤；而兄弟仓
// 存进配置的只是一颗强调色 hex，明暗共用同一个数——近黑的底上一只 #0562ef 会
// 沉进背景里，那里要的是 #6ba3ff。这一层只回答「这个色相在这一档用哪一只」，
// 不动中性色。
//
// 与 tonal 的分工就此划开：整套主题走 tonal.Scheme（它自己已经按明暗取 40/80
// 两个音阶），只换强调色走这里。Neutral 一族用 Oklch 的等明度灰，与本包里其余
// 感知标定同源（见 blend.go），不是随手写的两个灰值。
package theme

import s "github.com/egoist/mygo/style"

// AccentFamily 是一套命名强调色族。Light 与 Dark 是同一色相在两种主题下各自
// 标定过的强调色，不是彼此的明暗变体：色相与彩度都按那一档的底单独挑过。
type AccentFamily struct {
	Name  string
	Light s.Color
	Dark  s.Color
}

// Color 按主题明暗交回该族标定过的那一支。
func (f AccentFamily) Color(dark bool) s.Color {
	if dark {
		return f.Dark
	}
	return f.Light
}

// accentFamilies 按展示顺序排列。色值取自参考实现的八族 day/night 基准色
// （不是它各自的 strong/subtle 派生档——那几支本库由 WithAccent 现算）。
var accentFamilies = []AccentFamily{
	{"neutral", s.Oklch(.33, 0, 0), s.Oklch(.80, 0, 0)},
	{"violet", s.Hex("#7747ff"), s.Hex("#a78bff")},
	{"blue", s.Hex("#0562ef"), s.Hex("#6ba3ff")},
	{"green", s.Hex("#0db879"), s.Hex("#53dca6")},
	{"amber", s.Hex("#f3ad20"), s.Hex("#ffcb62")},
	{"orange", s.Hex("#f48120"), s.Hex("#ffad5e")},
	{"coral", s.Hex("#f15f55"), s.Hex("#ff9386")},
	{"rose", s.Hex("#ed4e9d"), s.Hex("#ff8bc5")},
}

// Accents 返回内置强调色族，按展示顺序；给副本，外部改不动内置表。
func Accents() []AccentFamily { return append([]AccentFamily(nil), accentFamilies...) }

// FamilyByName 按 id 找一族，找不到返回 false。
func FamilyByName(name string) (AccentFamily, bool) {
	for _, f := range accentFamilies {
		if f.Name == name {
			return f, true
		}
	}
	return AccentFamily{}, false
}
