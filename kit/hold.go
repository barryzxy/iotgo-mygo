package kit

import "github.com/egoist/mygo/ui"

// trackEntry 是一趟装配里挂上的开合信号。重装配先建新后拆旧，靠 epoch 分得清
// 「同一个下拉重画了一遍」和「页面真走掉了」。
type trackEntry struct {
	open  *ui.Signal[bool]
	epoch int
}

var (
	tracks   []trackEntry
	trackSeq int
	// busyTick 在开合或登记变化时推一格，Hold 订它，弹层合上后 key 才会再跑。
	// OwnedWrite：登记与合上会从别的作用域写它，不能绑死在第一次 Track 的那一趟。
	busyTick *ui.Signal[int]
)

func tick() *ui.Signal[int] {
	if busyTick == nil {
		busyTick = ui.NewSignal(0).OwnedWrite()
	}
	return busyTick
}

func bumpBusy() {
	t := tick()
	t.Set(t.Peek() + 1)
}

// Busy 报告是否还有经 TrackOpen 登记的弹层开着。在 Hold 的 key 里读它，
// 好订上变化；别处只问一声用 PeekBusy。
func Busy() bool {
	tick().Get()
	for _, e := range tracks {
		if e.open.Peek() {
			return true
		}
	}
	return false
}

// PeekBusy 是 Busy 的不订阅版，给 redraw / 日志这种不在装配体里的调用。
func PeekBusy() bool {
	for _, e := range tracks {
		if e.open.Peek() {
			return true
		}
	}
	return false
}

// TrackOpen 把一根开合信号算进 Busy。choice.Select、overlay 菜单在造出 open
// 之后都要叫一次：宿主整页包在 DynamicOn 里重装配时，弹层随旧作用域拆掉再建
// 会闪；Hold 靠这里才知道「现在有弹层开着，先别重装」。
//
// 必须在装配体里调用（要 OnCleanup）。同一根信号在重装配里再 Track 一次也安全：
// 新趟领号，旧趟清理空过。
func TrackOpen(open *ui.Signal[bool]) {
	if open == nil {
		return
	}
	c := ui.Current()
	trackSeq++
	my := trackSeq
	tracks = append(tracks, trackEntry{open: open, epoch: my})
	WhenMoved(open.Get, func(on, _ bool) {
		if on {
			bumpBusy()
			return
		}
		// 合上延到下一帧再放行 Hold：同一轮里 Select 还要把选中写回宿主，
		// 立刻重装会把旧 Select 拆掉，那一笔写回跟着丢。
		c.After(0, bumpBusy)
	})
	if open.Peek() {
		bumpBusy()
	}
	ui.OnCleanup(func() {
		n := tracks[:0]
		for _, e := range tracks {
			if e.epoch != my {
				n = append(n, e)
			}
		}
		tracks = n
		bumpBusy()
	})
}

// Hold 包住 DynamicOn 的 key：弹层开着时一直交回上一格的值，Memo 认为没变，
// 整页就不会拆；合上之后 Busy 落下，key 再跑，把挡着期间积下的那一格补装上。
//
//	ui.DynamicOn(kit.Hold(rev.Get), func(int) { page() })
//
// 通信口每来一帧就推 rev 的宿主用它，代替自己闸 redraw——闸在 key 上，弹层
// 的层不会被拆再建，也就不会闪。
func Hold[K comparable](get func() K) func() K {
	var shown K
	var init bool
	return func() K {
		busy := Busy()
		v := get()
		if !init {
			shown, init = v, true
			return shown
		}
		if busy {
			return shown
		}
		shown = v
		return shown
	}
}
