package theme

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 每一层投影在明暗两档都得真有外投影：深色只留一条内缘的话，卡片与描边控件
// 在暗底上就是贴在地上的，而组件为了看得见只好自己写纯黑——库里一百二十多处
// 投影不分明暗就是这么来的。
func TestEveryLayerCastsInBothModes(t *testing.T) {
	lang := Default()
	layers := []struct {
		name  string
		layer Layer
	}{
		{"field", LayerField}, {"card", LayerCard},
		{"tooltip", LayerTooltip}, {"panel", LayerPanel}, {"overlay", LayerOverlay},
	}
	for _, side := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		for _, l := range layers {
			drops := 0
			ink := float32(0)
			for _, sh := range shadowsFor(lang.Elevation, l.layer, side.dark) {
				if !sh.Inset {
					drops++
					if a := float32(sh.Color.A) / 255; a > ink {
						ink = a
					}
				}
			}
			if drops == 0 {
				t.Errorf("%s 的 %s 一层外投影都没有", side.name, l.name)
				continue
			}
			// 深色底上同样的黑看不出来，所以份额必须不低于浅色那一档。
			if side.dark {
				if light := maxDropInk(lang.Elevation, l.layer, false); ink < light {
					t.Errorf("%s 的 %s 深色墨色 %g 不比浅色 %g 更浓", side.name, l.name, ink, light)
				}
			}
		}
	}
}

// maxDropInk 返回某层某明暗里最浓的那一条外投影的份额。
func maxDropInk(e Elevation, layer Layer, dark bool) float32 {
	best := float32(0)
	for _, sh := range shadowsFor(e, layer, dark) {
		if !sh.Inset {
			if a := float32(sh.Color.A) / 255; a > best {
				best = a
			}
		}
	}
	return best
}

// maxDropBlur 返回某层某明暗外投影里最大的那个模糊半径，也就是「离底多远」。
func maxDropBlur(e Elevation, layer Layer, dark bool) float32 {
	best := float32(0)
	for _, sh := range shadowsFor(e, layer, dark) {
		if !sh.Inset && sh.Blur > best {
			best = sh.Blur
		}
	}
	return best
}

// 梯子得真的是一级一级向上的：五层里若有两层在同一个明暗下又同墨又同距，
// 组件挑哪一层都是一个样，这一层就白设了。浅色靠半径分开、深色靠墨色分开，
// 两边各钉各的那一条。
func TestElevationLadderRises(t *testing.T) {
	e := Default().Elevation
	// 枚举值只是声明序，不是高度序，所以按语义从低到高点名。
	order := []struct {
		name  string
		layer Layer
	}{{"field", LayerField}, {"resting", LayerCard}, {"tooltip", LayerTooltip}, {"panel", LayerPanel}, {"overlay", LayerOverlay}}
	for _, side := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		for i := 1; i < len(order); i++ {
			prev, cur := order[i-1], order[i]
			pb, cb := maxDropBlur(e, prev.layer, side.dark), maxDropBlur(e, cur.layer, side.dark)
			pi, ci := maxDropInk(e, prev.layer, side.dark), maxDropInk(e, cur.layer, side.dark)
			if cb < pb || ci < pi {
				t.Errorf("%s 的 %s 反而比 %s 更低：半径 %g 对 %g、墨色 %g 对 %g",
					side.name, cur.name, prev.name, cb, pb, ci, pi)
				continue
			}
			// 浮起的那三层必须至少有一维严格向上，否则两层就是同一层。
			if i >= 2 && cb == pb && ci == pi {
				t.Errorf("%s 的 %s 与 %s 又同墨又同距（半径 %g、墨色 %g），梯子断了一级",
					side.name, cur.name, prev.name, cb, ci)
			}
		}
	}
}

// Cast 把「一份语言 × 一层 × 明暗」的转换记下来：s.Shadow 收多于一层的列表时
// 每调一次就新建一次链表，而投影属性在装配一轮里要装几十次。
func TestCastIsMemoized(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	var light, again s.Attr
	ui.NewTesterWith(func() {
		c := ui.Current()
		c.SetTheme(ui.LightTheme())
		light = Cast(LayerOverlay)
		again = Cast(LayerOverlay)
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()

	// 比得上才说明真的命中了缓存：attr 里那个指向链表的指针是同一个。
	// 这条能报，是因为同值重建一定换地址。
	if light != again {
		t.Error("同一份语言同一层同一个明暗，Cast 第二次仍去新建了属性")
	}
}

// 深色那一格存的必须是深色的墨。不能拿两个 attr 比地址：每次新建都是新地址，
// 内容相同也显得「不一样」，那等于没断言。
func TestCastSplitsInkByMode(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	ui.NewTesterWith(func() {
		c := ui.Current()
		c.SetTheme(ui.LightTheme())
		Cast(LayerOverlay)
		c.SetTheme(ui.DarkTheme())
		Cast(LayerOverlay)
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()

	light, dark := casts[LayerOverlay][0].Load(), casts[LayerOverlay][1].Load()
	if light == nil || dark == nil {
		t.Fatal("两个明暗没一边存下过投影")
	}
	if li, di := outerInk(light.boxes), outerInk(dark.boxes); di <= li {
		t.Errorf("深色那一格装的墨 %g 不比浅色 %g 更浓，它读的不是深色那一份列表", di, li)
	}
}

// outerInk 返回一组投影里最浓的那一条外投影的份额（不含内缘）。
func outerInk(boxes []s.BoxShadow) float32 {
	best := float32(0)
	for _, b := range boxes {
		if !b.Inset {
			if a := float32(b.Color.A) / 255; a > best {
				best = a
			}
		}
	}
	return best
}

// 换一档语言（这里是平面材质）之后，记忆化不能把旧的那份继续端出来：
// 平面材质靠描边分层，外投影那一档得整体去掉。
func TestCastFollowsRepublishedLanguage(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	read := func() (dropped bool, boxes []s.BoxShadow) {
		ui.NewTesterWith(func() {
			c := ui.Current()
			c.SetTheme(ui.LightTheme())
			Cast(LayerOverlay)
			ui.Box()
		}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
		e := casts[LayerOverlay][0].Load()
		for _, b := range e.boxes {
			if !b.Inset {
				dropped = true
			}
		}
		return dropped, e.boxes
	}
	if before, _ := read(); !before {
		t.Fatal("浮起材质下本应有外投影，后面的对比就没有意义")
	}

	flat := Current()
	flat.Effects.Material = MaterialFlat
	if err := Use(flat); err != nil {
		t.Fatal(err)
	}
	after, boxes := read()
	if after {
		t.Errorf("换成平面材质后 Cast 仍编码着外投影：%+v", boxes)
	}
}
