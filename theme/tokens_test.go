package theme

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// durationsOf 摘出动效时长用于比较：MotionTokens 带着 Easing（函数类型），
// 整个结构体不能用 == 比。
func durationsOf(m MotionTokens) [9]time.Duration {
	return [...]time.Duration{m.State, m.Reveal, m.Shift, m.Roll, m.Page,
		m.Popup, m.Dialog, m.Drawer, m.Resize}
}

// Use 必须拒绝会让组件崩掉的值（MyGo 对负时长 panic），拒绝时保持原样发布，
// 成功时补齐零值。
func TestUseValidatesAndFills(t *testing.T) {
	defer Use(Default())
	before := durationsOf(Motion())

	bad := Current()
	bad.Motion.Page = -time.Second
	if err := Use(bad); err == nil {
		t.Fatal("负时长没有被拒绝")
	}
	bad = Current()
	bad.Effects.SpinnerPeriod = -time.Millisecond
	if err := Use(bad); err == nil {
		t.Fatal("负周期没有被拒绝")
	}
	if got := durationsOf(Motion()); got != before {
		t.Fatalf("失败的 Use 改动了已发布的语言：%v", got)
	}

	// 只填一个字段的语言也算合法：宿主调一个旋钮不该丢下其余的。
	if err := Use(Language{Metrics: MetricTokens{Radius: 3}}); err != nil {
		t.Fatal(err)
	}
	if got := Metrics(); got.Radius != 3 || got.TextBase != Default().Metrics.TextBase {
		t.Fatalf("部分语言里的参考字号没补齐：%+v", got)
	}

	// 时长留 0 的宿主想要「立刻到位」，不能拿到 MyGo 默认的 500ms 弹簧；
	// 但周期留 0 必须回到可用值，组件要除以它。
	sparse := Current()
	sparse.Motion = MotionTokens{}
	sparse.Typography = TypeTokens{}
	sparse.Effects = EffectTokens{}
	if err := Use(sparse); err != nil {
		t.Fatal(err)
	}
	if got := Motion(); got.State != instant || got.Drawer != instant || got.Resize != instant {
		t.Fatalf("零时长没有归一到 instant：%v", got)
	}
	if fx := Effects(); fx.SpinnerPeriod < time.Millisecond || fx.SweepPeriod < time.Millisecond {
		t.Fatalf("零周期没有回落到内置值：%v / %v", fx.SpinnerPeriod, fx.SweepPeriod)
	}
	if a := Anim(MotionPopup); a.Ease == nil || a.Duration != instant {
		t.Fatalf("缺曲线的 Anim 交给了 MyGo 默认值：%+v", a)
	}
	if MonoFont() == "" {
		t.Fatal("空的等宽栈没有落回通用 monospace")
	}
	if len(Typography().Roles) < len(Default().Typography.Roles) {
		t.Fatal("部分字阶角色被丢弃，Style 会拿不到 RoleH1")
	}
}

// 离开动画要比进入短并且落在毫秒上；只改透明度的要声明 NonMotion，
// 否则桌面要求减少动效时淡入淡出会一起消失。
func TestMotionKinds(t *testing.T) {
	defer Use(Default())
	for _, kind := range []MotionKind{MotionState, MotionReveal, MotionShift,
		MotionRoll, MotionPage, MotionPopup, MotionDialog, MotionDrawer, MotionResize} {
		in, out := Anim(kind), Out(kind)
		if in.Duration <= out.Duration {
			t.Fatalf("%d 的离开动画不比进入短：%v / %v", kind, in.Duration, out.Duration)
		}
		if out.Duration%time.Millisecond != 0 {
			t.Fatalf("%d 的离开时长没有落在毫秒上：%v", kind, out.Duration)
		}
		if in.Ease == nil || out.Ease == nil {
			t.Fatalf("%d 的曲线为空", kind)
		}
		if in.NonMotion || !Fade(kind).NonMotion || !FadeOut(kind).NonMotion {
			t.Fatalf("%d 的 NonMotion 标记反了", kind)
		}
	}
	if Instant().Duration != instant {
		t.Fatal("Instant 不是最短时长")
	}
}

// 度量随主题字号缩放（系统放大文字时控件要跟着长高），档位要各就各位。
func TestMetricsFollowFontSize(t *testing.T) {
	var at14, at21, icon s.Color
	tt := ui.NewTesterWith(func() {
		h := Height(ShapeButton, SizeMD)
		if h != 32 {
			t.Errorf("参考字号下的中按钮是 %g，应为 32", h)
		}
		if chip := Height(ShapeChip, SizeLG); chip != 28 {
			t.Errorf("大 chip 是 %g，应为 28", chip)
		}
		if sm := Height(ShapeButton, SizeSM); sm >= h {
			t.Errorf("小按钮 %g 不低于中按钮 %g", sm, h)
		}
		if got, want := Icon(SizeMD), Metrics().IconMD; got != want {
			t.Errorf("中图标 %g 应为 %g", got, want)
		}
		at14 = s.RGB(uint8(h), uint8(Icon(SizeLG)), 0)
		Apply(Options{FontSize: 21})
		at21 = s.RGB(uint8(Height(ShapeButton, SizeMD)), 0, 0)
		icon = s.RGB(uint8(Icon(SizeMD)), 0, 0)
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if got := int(at21.R); got != 48 {
		t.Fatalf("字号 21 下的中按钮高 %d，应为 32×1.5", got)
	}
	if got := int(icon.R); got != 24 {
		t.Fatalf("字号 21 下的中图标 %d，应为 16×1.5", got)
	}
	_ = at14
}

// 圆角按偏移派生：基准变大时小圆角不会跟着变成大圆角，且顺序稳定。
func TestRadiusScaleIsOffset(t *testing.T) {
	defer Use(Default())
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		base := c.Theme().Radius
		if base <= 0 {
			t.Error("基色主题没有圆角，这一轮断言无意义")
			return
		}
		r := RadiiOf()
		if !(r.XS <= r.SM && r.SM < r.MD && r.MD < r.LG && r.LG < r.XL && r.XL < r.XXL) {
			t.Errorf("圆角刻度不单调：%+v", r)
		}
		if r.MD != base || r.SM != max(0, base-2) || r.LG != base+4 {
			t.Errorf("以基准 %g 派生的刻度不对：%+v", base, r)
		}
		if got := Radius(RadiusFull); got < 1e3 {
			t.Errorf("Full 档应当是一个足够大的值，得到 %g", got)
		}
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()

	// 设计语言里的基准优先于主题，而且小基准不会把小圆角顶大。
	if err := Use(Language{Metrics: MetricTokens{Radius: 2}}); err != nil {
		t.Fatal(err)
	}
	tt = ui.NewTesterWith(func() {
		if got := RadiiOf(); got.MD != 2 || got.SM != 0 || got.XS != 0 {
			t.Errorf("语言里的圆角基准没生效：%+v", got)
		}
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
}

// 同心圆角：内层要比外层小掉一个内衬；内衬大过外角时收成方角，不能交负数
// （负圆角画出来是一段翻面的弧）。回归现场：这一件事在库里曾有九种写法——
// t.Radius-2、max(2, t.Radius-2)、t.Radius-t.Space(0.5)——同一个容器三种圆角。
func TestInnerIsConcentric(t *testing.T) {
	for _, outer := range []float32{0, 2, 6, 14} {
		for _, pad := range []float32{0, 1, 20} {
			got := Inner(outer, pad)
			if got < 0 || got > outer {
				t.Fatalf("Inner(%g, %g) = %g，越出了 [0, %g]", outer, pad, got, outer)
			}
			if pad <= outer && got != outer-pad {
				t.Fatalf("Inner(%g, %g) = %g，同心差一个内衬应为 %g", outer, pad, got, outer-pad)
			}
		}
	}
	defer Use(Default())
	tt := ui.NewTesterWith(func() {
		base := Radius(RadiusMd)
		// 基准与 Radius(RadiusMd) 同源：写成定数或换了档，换主题时内外层就解开了。
		if got, want := InnerRadius(2), Inner(base, 2); got != want {
			t.Errorf("InnerRadius 没跟着主题基准走：基准 %g 得到 %g，要为 %g", base, got, want)
		}
		if base > 2 && InnerRadius(2) >= base {
			t.Errorf("内层圆角 %g 不比外层 %g 小，两圈弧线不同心", InnerRadius(2), base)
		}
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
}

// 重复 Apply 不能让派生值叠加： Selection、Focus 这类从强调色推出的
// 颜色必须帧帧相同，否则半透明层越装越深。主题内容由 For 决定，
// MyGo 自己会每帧重装基主题，所以不比指针。
func TestApplyIsIdempotent(t *testing.T) {
	accent := s.RGB(22, 119, 255)
	var first, last ui.Theme
	var rounds int
	var sameTheme, sameDerived bool
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		o := Options{Accent: &accent, ThinScrollbars: true}
		Apply(o)
		first = *c.Theme()
		Apply(o)
		last = *c.Theme()
		rounds = 2
		sameTheme = first == last
		sameDerived = first.Selection == last.Selection && first.Focus == last.Focus &&
			first.AccentHover == last.AccentHover && Palette().Selected == last.Accent.Alpha(Effects().SelectedAlpha)
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if rounds < 2 {
		t.Fatalf("没跑到第二轮，测不出幂等：rounds=%d", rounds)
	}
	if !sameTheme {
		t.Fatal("重复 Apply 改变了主题内容")
	}
	if !sameDerived {
		t.Fatalf("重复 Apply 让派生色叠加了：选中底 %v → %v", first.Selection, last.Selection)
	}
}

// 投影按层与明暗分开，返回值必须是副本：组件改颜色不能改到发布中的语言。
func TestShadowsArePerLayerCopies(t *testing.T) {
	defer Use(Default())
	tt := ui.NewTesterWith(func() {
		overlay := ShadowsOf(LayerOverlay)
		if len(overlay) < 2 {
			t.Fatalf("浮层投影只有 %d 层", len(overlay))
		}
		if ShadowsOf(LayerCard)[0].Y >= overlay[0].Y {
			t.Errorf("卡片阴影 %g 不比浮层更浅 %g", ShadowsOf(LayerCard)[0].Y, overlay[0].Y)
		}
		overlay[0].Color = s.RGB(255, 0, 0)
		if ShadowsOf(LayerOverlay)[0].Color == s.RGB(255, 0, 0) {
			t.Fatal("改动返回值污染了发布中的投影")
		}
		el := Paint(ui.Box(), LayerTooltip)
		if !el.Valid() {
			t.Fatal("Paint 弄丢了元素")
		}
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
}
