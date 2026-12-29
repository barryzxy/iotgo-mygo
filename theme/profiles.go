// profiles.go 提供几套命名「主题档」：把散落的密度、材质、圆角、字号
// 与强调色打包成可一键选用的预设。只碰 theme 自有的旋钮（强调色要么作为
// 色值携带、交给调用方喂给 tonal.Scheme，要么点名一个本包的强调色族），
// 因此保持在 tier0。
package theme

import s "github.com/egoist/mygo/style"

// Profile 是一套命名的外观预设。Accent 只作色值携带，Density/Material 走语言层。
type Profile struct {
	Name string
	// Accent 是该档的展示色（选档面板上的那颗色块），以浅色那一档为准；
	// 装了 Family 的档真正生效的是族里按明暗挑出的那一支，见 Options。
	Accent         s.Color
	Family         string
	Radius         float32
	FontSize       float32
	Sans           string
	ThinScrollbars bool
	Density        Density
	Material       Material
}

// profiles 是内置主题档，每套突出一个不同的轴向。色相能对上强调色族的，
// 就用 Family 明暗各自标定，不再拿一只 hex 同时顶浅色与深色页。
var profiles = []Profile{
	{Name: "default", Accent: s.RGB(79, 70, 229), Radius: 6},
	{Name: "compact", Accent: s.RGB(79, 70, 229), Radius: 6, ThinScrollbars: true, Density: DensityCompact},
	{Name: "roomy", Accent: s.Hex("#0562ef"), Family: "blue", Radius: 10, Density: DensityRoomy},
	{Name: "flat", Accent: s.RGB(13, 148, 136), Radius: 4, Material: MaterialFlat},
	{Name: "rounded", Accent: s.Hex("#7747ff"), Family: "violet", Radius: 14, Material: MaterialElevated},
}

// Profiles 返回内置主题档，按展示顺序；返回副本防外部改写。
func Profiles() []Profile { return append([]Profile(nil), profiles...) }

// ProfileByName 按 id 找一档，找不到返回 false。
func ProfileByName(name string) (Profile, bool) {
	for _, p := range profiles {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

// Options 返回该档对应的主题选项（强调色、圆角、字号、滚动条），可直接交给 Apply。
// 档里写了 Family 就优先走族，让明暗各取自己标定过的那一支。
func (p Profile) Options() Options {
	accent := p.Accent
	o := Options{
		Accent:         &accent,
		Radius:         p.Radius,
		FontSize:       p.FontSize,
		Font:           p.Sans,
		ThinScrollbars: p.ThinScrollbars,
	}
	if fam, ok := FamilyByName(p.Family); ok {
		o.Family = &fam
	}
	return o
}

// Tune 把该档的密度、材质与字体栈装进 base 语言副本并返回，调用方再 Use 发布。
// 不改 base，也不产生副作用，因此可在选档预览里反复调用。
func (p Profile) Tune(base Language) Language {
	out := base.clone()
	out.Metrics.Density = p.Density
	out.Effects.Material = p.Material
	if p.Sans != "" {
		out.Typography.Sans = p.Sans
	}
	return out
}
