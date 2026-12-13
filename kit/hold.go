package kit

import "github.com/egoist/mygo/ui"

// trackEntry 是一趟装配里挂上的开合信号。重装配先建新后拆旧，靠 epoch 分得清
// 「同一个下拉重画了一遍」和「页面真走掉了」。
//
// c 是它属于的那扇窗口（layer、popup、dialog 都挂在同一个 Context 上，所以弹窗算在
// 自己那扇窗口里）。登记必须分窗口：进程级读数会让另一扇窗口的下拉——或者上一个测试
// 留下的那一扇——把这里冻住，页面就此不再反映 rev。
type trackEntry struct {
	c     *ui.Context
	open  *ui.Signal[bool]
	epoch int
}

var (
	tracks   []trackEntry
	trackSeq int
	// busyTick 在开合或登记变化时推一格，Hold 订它，弹层合上后 key 才会再跑。
	// 只留这一条：分账靠 trackEntry 上的 c 过滤，不给每扇窗口建一本再随手删掉——
	// 删了下次重建就是另一个信号，Hold 的键还订在旧的那条上，挡着期间积下的那一格
	// 便永不补装（页面卡在旧内容，比跨窗冻结更难查）。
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

// busy 报告 c 那扇窗口是否有登记的弹层开着；c 为 nil 看所有窗口。sub 为真时读一格
// busyTick 好订上变化，只在真要订阅时读——信号是窗口里的东西，图外连 tick() 都不该建。
func busy(c *ui.Context, sub bool) bool {
	if sub {
		tick().Get()
	}
	for _, e := range tracks {
		if c != nil && e.c != c {
			continue
		}
		if e.open.Peek() {
			return true
		}
	}
	return false
}

// Busy 报告本窗口是否还有经 TrackOpen 登记的弹层开着。在 Hold 的 key 里读它，
// 好订上变化；别处只问一声用 PeekBusy。
//
// 只算自己那扇：另一扇开着的下拉冻不住这里的重装。要在窗口里调（装配体、事件、
// 效果都算），图外的 ui.Current 会 panic。
func Busy() bool {
	return busy(ui.Current(), true)
}

// PeekBusy 是 Busy 的不订阅版，给 redraw / 日志这种不在装配体里的调用。
// 在窗口里问就答那扇窗口；问在窗口外（测试体、后台 goroutine）没有「本窗口」可认，
// 退回「任一窗口忙」。
func PeekBusy() bool {
	return busy(currentOrNil(), false)
}

// currentOrNil 是 ui.Current 的不 panic 版。MyGo 只给了会 panic 的那一个（图外直接
// 报错，没有 nil 变体），而 PeekBusy 承诺在图外也能问一声，只好把 panic 收回来。
func currentOrNil() (c *ui.Context) {
	defer func() {
		if recover() != nil {
			c = nil
		}
	}()
	return ui.Current()
}

// TrackOpen 把一根开合信号算进本窗口的 Busy。choice.Select、overlay 菜单在造出 open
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
	tracks = append(tracks, trackEntry{c: c, open: open, epoch: my})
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
//
// 挡住的是「这一扇窗口」的重装：别的窗口有弹层开着时这里照原样推 key。
//
// 建 Hold 的闭包要在它服务的那扇窗口里（装配体即可，与 ui.DynamicOn 同处），
// 这里当场记下窗口；键在后面会被别窗口的开合带动着重跑，那时 ui.Current 已是
// 别窗，不能现取。
func Hold[K comparable](get func() K) func() K {
	c := ui.Current()
	var shown K
	var init bool
	return func() K {
		held := busy(c, true)
		v := get()
		if !init {
			shown, init = v, true
			return shown
		}
		if held {
			return shown
		}
		shown = v
		return shown
	}
}
