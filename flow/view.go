package flow

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// zoomEase 为画面过渡到操作员所求尺寸所用时长：够看见从哪来，又不太久挡后面的内容。
const zoomEase = 180 * time.Millisecond

// View 保存操作员对画面的掌控：绘制倍率、滚动位置与选中项。应用持有它，
// 重建、换页或同屏新 Doc 时状态不丢。零值整屏适配且不选中任何节点。
type View struct {
	// Zoom 为一画面单位占多少窗口 DIP。0 表示一次显示整屏，直至操作员放大。
	Zoom float32
	// Scroll 为画布滚动量。滚动容器与拖拽平移均写入；首次建屏时创建，零值 View 仍可滚动。
	Scroll *ui.ScrollState
	// Selected 为操作员所选节点 ID，Hovered 为指针所在节点 ID。空串表示无。
	Selected string
	Hovered  string

	// fit 为在上次画布尺寸下显示整屏的倍率，at 为上次实际绘制倍率。构建只知已有尺寸，
	// 不知即将尺寸，故首帧及每次 resize 后首帧滞后一帧。
	fit, at float32
	// want 为操作员所求倍率，easeFrom 为缓动起点，easeStart 为起点时刻。绘制倍率读时钟不写时钟，构建只读当前进度。
	want, easeFrom float32
	easeStart      time.Time
	// reveal 为请求滚入视口的节点，reveals 为请求次数，同一节点问两次听两次。
	reveal  string
	reveals int
	// pan 为进行中的拖拽：指针抓住画布处及当时内容滚动量。
	pan      *Point
	panStart Point
	// press 为画布抓住指针处（画布 DIP），该处释放为选管，滑移释放为拖结束。
	press *Point
	// look 为按住总览：移动跟随指针而非掠过，直至松开。
	look bool
	// keys 为画面自身元素，焦点在屏内时缩放与适配快捷键挂其上。
	keys ui.Element
	// moved 计数画面自行变更。1.0 视图建一次，跟相机、选中与指针的部件挂此计数，任一变化则重建它们。
	moved *ui.Signal[int]
	// loop 为缓动缩放尚在途中时所要的帧循环，到位后为 nil。
	loop *ui.FrameLoop
	// pending 表示尚有未展示的变更，用于唤醒已安静的 loop。
	pending bool
}

// scroll 为画面滚动状态，首次需要时创建，零值 View 也有写入处。
func (v *View) scroll() *ui.ScrollState {
	if v.Scroll == nil {
		v.Scroll = ui.NewScrollState()
	}
	return v.Scroll
}

// tick 为屏各部跟随的变更计数。
func (v *View) tick() *ui.Signal[int] {
	if v.moved == nil {
		v.moved = ui.NewSignal[int](0)
	}
	return v.moved
}

// changed 声明画面因操作员而非应用而移动：覆层重建；缓动缩放途中持续要帧展示进度。
func (v *View) changed() {
	v.pending = true
	v.bump()
	if v.loop != nil {
		v.loop.Start()
	}
}

// Refresh 声明应用数据已变：重建画面并再问 Resolver。1.0 视图只建一次，函数式值须在此通知才上画布。
func (v *View) Refresh() { v.bump() }

// bump 再次构建画面，使 1.0 视图跟随应用移动的相机而非其持有的 signal。
func (v *View) bump() {
	t := v.tick()
	t.Set(t.Peek() + 1)
}

// chase 为缓动缩放索要帧循环，建屏时创建一次并绑组件：屏销毁则停，Start 为下次请求唤醒。
func (v *View) chase() {
	if v.loop != nil {
		return
	}
	v.loop = ui.OnFrame(func(ui.Frame) bool {
		if !v.pending && !v.easing() {
			return false
		}
		v.pending = false
		v.bump()
		return true
	})
}

// RevealTo 请求将节点滚入视口，例如未读报警。画面跟随请求滚动对应节点，重复请求计次累计。
func (v *View) RevealTo(id string) {
	v.reveal, v.reveals = id, v.reveals+1
	v.changed()
}

// Fit 再次整屏显示，不论当前缩放到哪。
func (v *View) Fit() {
	v.Zoom = 0
	v.changed()
}

// Select 记住所选节点，覆盖此前选择。
func (v *View) Select(id string) {
	v.Selected = id
	v.changed()
}

// SetZoom 按所求倍率绘制，0 则再次适配整屏。跟随请求而非监视字段，结构体字段本身不驱动 UI。
func (v *View) SetZoom(z float32) {
	v.Zoom = z
	v.changed()
}

// ZoomBy 按 Options 步进放大（dir 1）或缩小（dir -1），基于当前绘制倍率而非上次请求，适配状态下同样有效。
func (v *View) ZoomBy(dir float32, o ViewOptions) {
	v.Zoom = clampViewZoom(v.at*float32(math.Pow(float64(o.step()), float64(dir))), o)
	v.changed()
}

// scaleBy 按实时因子（捏合、触控板）乘缩放，使适配状态失效。
func (v *View) scaleBy(k float32, o ViewOptions) {
	if k <= 0 {
		return
	}
	if v.Zoom == 0 {
		v.Zoom = v.at
	}
	v.Zoom = clampViewZoom(v.Zoom*k, o)
	v.changed()
}

// setZoom 根据画布尺寸返回绘制倍率并记住 fit。新请求从屏上倍率缓动，故读帧时钟而非请求本身。
func (v *View) setZoom(d *Doc, avail ui.Rect, o ViewOptions, now time.Time) float32 {
	if fitZoom(d, avail) == 0 && v.at > 0 {
		// 画布还没量到尺寸——一帧都没有的地方，或刚从重装配里出来。这时候量不
		// 出整屏的倍率，wantZoom 会退到 1，把整屏按 1:1 画一帧再缩回整屏，
		// 每一次重建都闪这一下。上一次画在哪儿就还画在哪儿，等尺寸到了再算；
		// 一面都没画过（第一次装配）才照旧退到 1。
		return v.at
	}
	v.fit = fitZoom(d, avail)
	want := v.wantZoom(o)
	if want != v.want {
		// 仅操作员明确请求才值得缓动：因容器尺寸变或首次量测导致的 fit 变化直接显示，
		// 否则屏会一直要时钟永远送不到的缓动帧。
		if v.Zoom != 0 && v.at > 0 && v.want > 0 {
			v.easeFrom, v.easeStart = v.at, now
		} else {
			// 屏上尚无起点的可移动倍率：首次绘制尺寸，或窗口过小量不出时，直接显示。
			v.easeStart = time.Time{}
		}
		v.want = want
	}
	if v.easeStart.IsZero() {
		v.at = want
		return v.at
	}
	p := float64(now.Sub(v.easeStart)) / float64(zoomEase)
	if p >= 1 {
		v.easeStart = time.Time{}
		v.at = want
		return v.at
	}
	// 缩放按缓动曲线：剩余路程同比例时间走完，放大与缩小观感一致。
	p = 1 - math.Pow(1-p, 3)
	v.at = v.easeFrom * float32(math.Pow(float64(want/v.easeFrom), p))
	return v.at
}

// wantZoom 为应绘制倍率：操作员所求，或无特指时整屏。
func (v *View) wantZoom(o ViewOptions) float32 {
	switch {
	case v.Zoom != 0:
		return clampViewZoom(v.Zoom, o)
	case v.fit > 0:
		return v.fit
	}
	return 1
}

// easing 报告画面仍在向所求尺寸过渡，构建据此持续要帧。
func (v *View) easing() bool { return !v.easeStart.IsZero() }

// fitZoom 为在 r 内显示整屏的倍率，无可量尺寸则为 0。
func fitZoom(d *Doc, r ui.Rect) float32 {
	if d.Width <= 0 || d.Height <= 0 || r.W <= 0 || r.H <= 0 {
		return 0
	}
	return min(r.W/d.Width, r.H/d.Height)
}

// clampViewZoom 将缩放限制在操作员允许范围内。
func clampViewZoom(z float32, o ViewOptions) float32 {
	return min(max(z, o.min()), o.max())
}

// nodeRect 为节点在画布上的矩形（窗口 DIP）。
func nodeRect(b Box, zoom float32) ui.Rect {
	return ui.Rect{X: b.X * zoom, Y: b.Y * zoom, W: b.W * zoom, H: b.H * zoom}
}

// round 将尺寸对齐像素，避免灯或文字跨半像素。
func round(v float32) float32 { return float32(math.Round(float64(v))) }
