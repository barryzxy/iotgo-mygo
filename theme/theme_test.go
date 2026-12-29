package theme

import (
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 自定义亮/暗强调色必须可读，且修改副本不能污染原主题或丢失高对比焦点。
func TestWithAccentIsolationAndContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		base := ui.LightTheme()
		if dark {
			base = ui.DarkTheme()
		}
		base.Focus.A = 255
		before := *base
		for _, color := range []style.Color{style.RGB(255, 255, 255), style.RGB(0, 0, 0), style.RGB(255, 230, 0), style.RGB(22, 119, 255), style.RGB(128, 0, 128)} {
			got := WithAccent(base, color)
			if !reflect.DeepEqual(*base, before) || got == base || got.Dark != dark || got.Accent != color || got.Focus.A != 255 {
				t.Fatal("主题被污染或用户设置丢失")
			}
			l1, l2 := relativeLuminance(got.Accent), relativeLuminance(got.AccentText)
			contrast := (max(l1, l2) + .05) / (min(l1, l2) + .05)
			if contrast < 4.5 {
				t.Fatalf("强调文字对比不足：%v / %g", color, contrast)
			}
		}
	}
}

// 悬停与按下不得把标签对比吃掉：方向必须朝文字色的对立面走。
// 回归现场：旧写法按主题明暗定向，浅色主题里给 amber、cyan 这类亮强调色时
// 标签是深字，一 hover 底色反而更暗，按钮上的字当场糊掉。
func TestAccentHoverKeepsLabelContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		base := ui.LightTheme()
		if dark {
			base = ui.DarkTheme()
		}
		for _, color := range []style.Color{
			style.RGB(243, 173, 32), // 琥珀：浅底下拿到深字
			style.RGB(83, 220, 166), // 青绿
			style.RGB(5, 98, 239),   // 蓝：白字
			style.RGB(255, 255, 255),
			style.RGB(0, 0, 0),
		} {
			got := WithAccent(base, color)
			rest := contrast(got.AccentText, got.Accent)
			hover := contrast(got.AccentText, got.AccentHover)
			if hover < rest-1e-6 {
				t.Fatalf("dark=%v %v 上悬停后对比从 %g 掉到 %g", dark, color, rest, hover)
			}
			if press := contrast(got.AccentText, got.AccentPressed); press < hover-1e-6 {
				t.Fatalf("dark=%v %v 上按下后对比从 %g 掉到 %g", dark, color, hover, press)
			}
		}
	}
}

// 强调色淡底必须分明暗，而且深色那一档更浓：同一个份额压在暗底上几乎看不出
// 来，选中行与 chip 底会比浅色主题弱一截。回归现场——库里三百多处把
// Alpha(0.12) 写死成不辨主题的数，这一支是它们收口后的唯一出口。
func TestAccentSoftSplitsByMode(t *testing.T) {
	light, dark, ok := AccentSoft().Pair()
	if !ok {
		t.Fatal("淡底不是成对的 token，换明暗不会跟着走")
	}
	if dark.A <= light.A {
		t.Fatalf("深色淡底不比浅色浓：light.A=%d dark.A=%d", light.A, dark.A)
	}
	// 两支都得是强调色本身：只改 alpha 字节，解出来换了色相就是拿错了 token。
	for _, dark := range []bool{false, true} {
		th := WithAccent(ui.LightTheme(), style.RGB(37, 99, 235))
		if dark {
			th = WithAccent(ui.DarkTheme(), style.RGB(37, 99, 235))
		}
		got := th.Resolve(AccentSoft())
		want := AccentWash.Pick(dark)
		if got.A != uint8(want*255+0.5) || got.R != th.Accent.R || got.G != th.Accent.G || got.B != th.Accent.B {
			t.Fatalf("dark=%v 淡底解成 %v，要为 Accent 的 %g 份额", dark, got, want)
		}
	}
}

// 软底三级在明暗两档各自都得是升序。回归现场：把静止那一档换成成对 token 时，
// 悬停与按下若还写 .18/.24，深色主题里就倒挂成静止 .20、悬停 .18——一上手反而变淡。
func TestAccentSoftLadder(t *testing.T) {
	for _, dark := range []bool{false, true} {
		side := func(c style.Color) uint8 {
			l, d, ok := c.Pair()
			if !ok {
				t.Fatal("软底某一档不是成对的 token")
			}
			if dark {
				return d.A
			}
			return l.A
		}
		rest, hover, press := side(AccentSoft()), side(AccentSoftHover()), side(AccentSoftPress())
		if !(rest < hover && hover < press) {
			t.Fatalf("dark=%v 软底三级不是升序：静止 %d 悬停 %d 按下 %d", dark, rest, hover, press)
		}
	}
}

// 拿强调色写字那一支要么够正文对比度，要么退回主题的文字色——宁可少一点
// 色相也不交出一个读不清的字。中间光位的强调色（浅底上的蓝、深底上的紫）
// 直接写 s.Palette.Accent 时正是差在 4.5 之外那一口气。
func TestAccentInkStaysReadable(t *testing.T) {
	for _, accent := range []style.Color{style.RGB(37, 99, 235), style.RGB(217, 119, 6), style.RGB(124, 58, 237), style.RGB(13, 148, 136)} {
		for _, dark := range []bool{false, true} {
			var ink, surface, text style.Color
			tt := ui.NewTesterWith(func() {
				th := ui.LightTheme()
				if dark {
					th = ui.DarkTheme()
				}
				// 装主题归宿主，但 tester 里这一句就是把宿主代劳了；archtest 的
				// checkThemeInstall 只扫非测试文件，不会因此报红。
				ui.Current().SetTheme(WithAccent(th, accent))
				c := ui.Untrack(ui.Current().Theme)
				ink, surface, text = AccentInk(), c.Surface, c.Text
				ui.Box()
			}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
			tt.Frame()
			if c := contrast(ink, surface); c < 4.5 && ink != text {
				t.Fatalf("dark=%v %v 上强调色文字对比只有 %g，又没退回正文色", dark, accent, c)
			}
		}
	}
}

// 强调态的描边要既看得出「这一张被选了」、又还属于主题的那套线：整圈直接描
// Accent 会把一块面板染成一颗按钮。拉一半在明暗两档都得成立。
func TestAccentBorderShiftsTowardAccent(t *testing.T) {
	gap := func(a, b style.Color) int {
		d := func(x, y uint8) int {
			if x > y {
				return int(x - y)
			}
			return int(y - x)
		}
		return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
	}
	for _, dark := range []bool{false, true} {
		var border, edge, accent style.Color
		tt := ui.NewTesterWith(func() {
			th := ui.LightTheme()
			if dark {
				th = ui.DarkTheme()
			}
			ui.Current().SetTheme(WithAccent(th, style.RGB(37, 99, 235)))
			c := ui.Untrack(ui.Current().Theme)
			border, edge, accent = c.Border, AccentBorder(), c.Accent
			ui.Box()
		}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
		tt.Frame()
		if edge == border {
			t.Fatalf("dark=%v 强调态描边与静止描边同色，选中的卡片没有边界信号", dark)
		}
		if edge == accent {
			t.Fatalf("dark=%v 强调态描边就是强调色本身，整块面板会被当成一颗按钮", dark)
		}
		if moved, whole := gap(edge, border), gap(border, accent); moved >= whole {
			t.Fatalf("dark=%v 描边朝强调色拉过了头：走了 %d，全程才 %d", dark, moved, whole)
		}
	}
}

// 软底状态色必须在明暗两种主题下都读得懂（Success/Warning/Danger/Info）。
// 软底是半透明的，要合成到页底后再量对比度。
func TestPaletteStatusReadable(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var col Colors
		tt := ui.NewTesterWith(func() {
			col = Palette()
			ui.Box()
		}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
		tt.SetDark(dark)
		tt.Frame()
		for _, s := range []Status{StatusNeutral, StatusSuccess, StatusWarning, StatusDanger, StatusInfo} {
			bg, fg := col.StatusColors(s)
			if c := contrast(fg, bg.Over(col.Background)); c < 4.5 {
				t.Fatalf("dark=%v 状态 %d 前景对比不足：%g", dark, s, c)
			}
		}
	}
}

// 分类色必须按索引循环取用，负索引不得越界 panic。
func TestSeriesColorWraps(t *testing.T) {
	var first, atLen, last, neg style.Color
	tt := ui.NewTesterWith(func() {
		first = SeriesColor(0)
		atLen = SeriesColor(len(seriesPalette))
		last = SeriesColor(len(seriesPalette) - 1)
		neg = SeriesColor(-1)
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if first != atLen {
		t.Fatal("索引到末尾未回绕到首色")
	}
	if neg != last {
		t.Fatal("负索引未回绕到末色")
	}
}

// shell 主题钩子必须跟随系统明暗和字号，启用强调色不能覆盖高对比度偏好。
func TestForFollowsPreferences(t *testing.T) {
	accent := style.RGB(22, 119, 255)
	var got *ui.Theme
	tt := ui.NewTesterWith(func() {
		ui.Box().DrawOver(func(*ui.Painter, ui.Rect) {
			got = For(Options{Accent: &accent, ThinScrollbars: true})
		})
	}, 240, 120, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	font := got.FontSize
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, HighContrast: true})
	tt.Frame()
	if !got.Dark || got.FontSize != font*1.5 || got.Accent != accent || got.Focus.A != 255 {
		t.Fatal("用户明暗、字号或高对比度偏好丢失")
	}
	if got.ScrollbarStyle.TrackWidth < got.ScrollbarStyle.ThumbWidth {
		t.Fatal("缩细滑块同时缩坏了命中区")
	}
	tt.SetDark(false)
	tt.Frame()
	if got.Dark || got.Accent != accent {
		t.Fatal("切回亮色后未正确更新主题")
	}
}

// 细滚动条开关必须双向可逆。For 从 c.Theme() 派生，而窗口上装着的多半就是
// 上一轮 Apply 交出去的那份：只写不回的话，宿主把开关切下去就看不到任何变化
// （demo 的主题页与兄弟仓的设置页都是这么失效的）。
func TestThinScrollbarsReverts(t *testing.T) {
	var wide, thin, back, again ui.Theme
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		Apply(Options{ThinScrollbars: false})
		wide = *c.Theme()
		Apply(Options{ThinScrollbars: true})
		thin = *c.Theme()
		Apply(Options{ThinScrollbars: false})
		back = *c.Theme()
		// 退回后必须还能再打开：退回写的是基线那一对，不是一次性的标记。
		Apply(Options{ThinScrollbars: true})
		again = *c.Theme()
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if thin.ScrollbarStyle.ThumbWidth != 2 || thin.ScrollbarStyle.TrackWidth < thin.ScrollbarStyle.ThumbWidth {
		t.Fatalf("打开细滚动条得到滑块 %v / 命中区 %v", thin.ScrollbarStyle.ThumbWidth, thin.ScrollbarStyle.TrackWidth)
	}
	if back.ScrollbarStyle.ThumbWidth != wide.ScrollbarStyle.ThumbWidth ||
		back.ScrollbarStyle.TrackWidth != wide.ScrollbarStyle.TrackWidth ||
		back.ScrollbarWidth != wide.ScrollbarWidth {
		t.Fatalf("关掉细滚动条没让滑块回粗：%+v，想要 %+v", back.ScrollbarStyle, wide.ScrollbarStyle)
	}
	if again.ScrollbarStyle.ThumbWidth != 2 {
		t.Fatalf("二次打开细滚动条得到滑块 %v", again.ScrollbarStyle.ThumbWidth)
	}
}

// 退回只认自己写下的那一组数：宿主在 Options.Base 里自带的滚动条样式不得被
// thin=false 抹平，否则「没开细滑块」会连别人调过的 14 DIP 方块一起清掉。
func TestThinScrollbarsKeepsHostStyle(t *testing.T) {
	host := Base(false)
	host.ScrollbarWidth = 14
	host.ScrollbarStyle = ui.ScrollbarStyle{TrackWidth: 20, ThumbWidth: 14}
	var got *ui.Theme
	tt := ui.NewTesterWith(func() {
		got = For(Options{Base: host})
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if got.ScrollbarWidth != 14 || got.ScrollbarStyle.ThumbWidth != 14 || got.ScrollbarStyle.TrackWidth != 20 {
		t.Fatalf("细滑块关闭把宿主的滚动条样式抹掉了：%+v / %v", got.ScrollbarStyle, got.ScrollbarWidth)
	}
}

// 「跟随系统主色」与「字号=系统」两档必须真的退得回去。Apply 的起点是窗口上当前
// 那份主题，而它多半就是上一轮交出去的——只写不回，选过一次颜色字号后再切回「系统」
// 就什么也不会发生（与细滚动条同一根因）。
func TestUnsetChoicesRevertToSystem(t *testing.T) {
	accent := style.RGB(22, 119, 255)
	var tinted, plain, stock ui.Theme
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		stock = *Base(false).WithPreferences(ui.Untrack(c.Preferences))
		Apply(Options{Accent: &accent, FontSize: 21, ThinScrollbars: true})
		tinted = *c.Theme()
		Apply(Options{})
		plain = *c.Theme()
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if tinted.Accent != accent || tinted.FontSize != 21 || tinted.ScrollbarStyle.ThumbWidth != 2 {
		t.Fatalf("前一步就没装上去：%+v / %v", tinted.Accent, tinted.FontSize)
	}
	// 基线就是 MyGo 自己会装的那一份：同明暗、再按当前桌面偏好走一遍。
	if plain.Accent != stock.Accent {
		t.Fatalf("强调色没退回系统那一支：%v，想要 %v", plain.Accent, stock.Accent)
	}
	if plain.FontSize != stock.FontSize {
		t.Fatalf("字号没退回系统那一档：%v，想要 %v", plain.FontSize, stock.FontSize)
	}
	if plain.ScrollbarStyle.ThumbWidth != 0 || plain.ScrollbarWidth != 0 {
		t.Fatalf("滚动条没退回基线：%+v / %v", plain.ScrollbarStyle, plain.ScrollbarWidth)
	}
}

// 窗口失焦时强调色不得褪成灰：MyGo 的基色主题给明暗两套都定了 InactiveAccent 那支
// #71717a，引擎在窗口不是活动窗口时按褪过的这一份绘制（ui/windowstate.go drawnTheme）。
// 回归现场——应用刚打开、一下都没点的时候，主按钮、开关、页签选中态与 rail 图标全是一片
// 灰，用户挑的那一族当场看不见，点一下才回来。
func TestThemeKeepsItsAccentWhileInactive(t *testing.T) {
	violet, ok := FamilyByName("violet")
	if !ok {
		t.Fatal("族表里没有 violet")
	}
	hex := style.RGB(37, 99, 235)
	cases := []struct {
		name string
		o    Options
	}{
		{"选族", Options{Family: &violet}},
		{"自定义单色", Options{Accent: &hex}},
		{"跟随系统", Options{}},
	}
	for _, dark := range []bool{false, true} {
		for _, c := range cases {
			var got *ui.Theme
			tt := ui.NewTesterWith(func() {
				o := c.o
				o.Base = Base(dark)
				got = For(o)
				ui.Box()
			}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
			tt.Frame()
			if !got.InactiveAccent.IsSet() {
				continue // 没设这一支 = 本来就不褪
			}
			if off, on := got.Resolve(got.InactiveAccent), got.Resolve(got.Accent); off != on {
				t.Fatalf("dark=%v %s：失焦褪成 %v，强调色是 %v", dark, c.name, off, on)
			}
		}
	}
}
