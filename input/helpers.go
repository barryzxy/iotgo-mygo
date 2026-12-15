package input

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ptrValue 用 signal 镜像宿主 *T，绑定控件保持响应。
// 组件持有 signal：宿主指针只是其视图，符合 1.0（控件读 signal 而非裸地址）。
//
// 这座桥是双向的：编辑落回指针，应用从外部写的值也要进视图——1.0 的视图只装配
// 一轮，指针被别处改了（取色器写好一串色号、重置按钮清空草稿）而这一格没有重装,
// 少了回写通道它就会一直显示装配那一刻的旧值。轮询与 form.ptrValue、data.host 同
// 一座桥，组件卸载即停；`v != last` 保证自己刚写回的那次不会反过来顶掉用户正在打的字。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("input: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	last, alive := *ptr, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *ptr, last = v, v })
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := *ptr; v != last && v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}

// ptrString 镜像宿主 *string。
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool 镜像宿主 *bool。
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrInt 镜像宿主 *int。
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrFloat64 镜像宿主 *float64。
func ptrFloat64(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float64") }

// ptrList 镜像宿主 *[]T：切片不可比较，所以信号按 slices.Equal 建。
//
// 与 ptrValue 同一座桥，只是两头都要克隆：宿主在原位 append / DeleteFunc 时
// 信号得见到一个新切片才会唤醒读数的人，而写回宿主也不能与信号共用底层数组，
// 否则下一笔就地改写会把上一帧读到的那个切片也改掉。
func ptrList[T comparable](ptr *[]T) *ui.Signal[[]T] {
	if ptr == nil {
		panic("input: nil list state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal[[]T])
	last, alive := slices.Clone(*ptr), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { last, *ptr = slices.Clone(v), slices.Clone(v) }, slices.Equal[[]T])
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := slices.Clone(*ptr); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
	})
	return sig
}

// flushPtr 把「用户一改就把信号里的值落回宿主指针」挂在件自己身上，排在宿主那条
// OnChange 之前。
//
// ptrValue 的写回走 ui.Watch，而信号是「一次变更批次醒一回」：Set 当场只把读它的人标脏，
// 回调要等这一批跑完才执行，OnChange 却是在输入事件里当场跑的。少了这条先落回，宿主在
// 自己的 OnChange 里读绑定的字段就读到上一键的草稿——换算、校验、联动统统慢半拍（在框里
// 把 2 改成 25，宿主算出来的还是 2 对应的那个数）。MyGo 写明同一件上两条 OnChange 都会跑、
// 先挂的先跑，所以这条挂在宿主之前而不是替掉它；写在 Watch 之前跑过一次是幂等的，两套
// 通道落的是同一个值。
func flushPtr[T comparable](el ui.Element, ptr *T, sig *ui.Signal[T]) {
	if ptr == nil || sig == nil {
		return
	}
	el.OnChange(func() { *ptr = sig.Peek() })
}

// draftEntry 是一格还没落回字段的文本，连同它当时对应的字段值。epoch 认的是
// 「这一条是哪一趟登记的」：重装配先建新后拆旧（与 kit.TrackOpen 同一个手法），
// 旧那一趟的收尾与新这一趟的接手撞在一起时，靠它才分得清页面真走掉了还是同一格又画了一遍。
type draftEntry struct {
	text  string
	seed  string
	epoch int
}

// drafts 按绑定的那个地址记着没落回的文本。键不是 label：文案可以重名也可以改，字段
// 地址才是这一格的身份，而把它当键也就保着对象不被回收、地址不会被复用。条目只在草稿
// 活着的那一会儿存在——文本与字段对上、失焦回读、或件真的走掉了都销掉它；留着长命的
// 缓存就会反过来在装配时拿旧值顶掉刚敲的草稿（本仓 intBox 的注释里撤掉的就是这一层）。
var (
	drafts   = map[any]draftEntry{}
	draftSeq int
)

// draftKeeper 是一格数字的文本信号与它的草稿登记：装配时先还上一趟没落回的草稿，没有
// 才按字段当时的值播种。框里的字可以长得不等于字段值（删空的、越界的）的那些件用它。
//
// 为什么不用 ui.Watch 盯着信号写登记：MyGo 的事件回调是 batched 的，一个键下去把「文本变了」
// 与「宿主推了整页的 key」都记上，到返场才一起跑；而 key 那个效果比件里的 Watch 先跑（它在
// 件之前登记），草稿就随旧树一起没了。所以登记得跟在写文本同一个回调里跑完。
type draftKeeper struct {
	bound any
	epoch int
	text  *ui.Signal[string]
	seed  func() string
}

// keepDraft 接住这一格的文本。草稿只在字段没动过时才还：e.seed 与 seed() 对不上，说明这一
// 一会儿宿主从别处写了新值，那一句得盖过上一个人敲坏了一半的草稿。必须在装配体里调用（要 OnCleanup）。
func keepDraft(bound any, seed func() string) *draftKeeper {
	draftSeq++
	k := &draftKeeper{bound: bound, epoch: draftSeq, seed: seed}
	settled := seed()
	if e, ok := drafts[bound]; ok && e.seed == settled {
		settled = e.text // 字段没动过：上一趟敲的那几个字还归这一格
	}
	k.text = ui.NewSignal(settled)
	// 当场把登记接过来：认了新趟的号，旧那一趟的失焦回读与清理就都碰不着它了。
	k.note()
	ui.OnCleanup(func() {
		if e, ok := drafts[bound]; ok && e.epoch == k.epoch {
			delete(drafts, bound)
		}
	})
	return k
}

// note 在文本落定之后叫一声：与字段对得上就没有草稿要留，对不上就把这几个字按绑定的地址
// 登记一拍。读文本用 Peek 而不是 Get：装配那一趟里 Get 会把这根信号订到宿主的动态上，每敲
// 一键整页就重跑一遍，而这里要的只是「此刻框里是什么」。
func (k *draftKeeper) note() {
	v, settled := k.text.Peek(), k.seed()
	if e, ok := drafts[k.bound]; ok && e.epoch > k.epoch {
		return // 已有更新的一趟接手，旧一趟别再动它
	}
	if v == settled {
		delete(drafts, k.bound)
		return
	}
	drafts[k.bound] = draftEntry{text: v, seed: settled, epoch: k.epoch}
}

// finite 报告 v 是否有限。
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// asciiDigits 只保留 ASCII 数字。
func asciiDigits(s string) string {
	var out strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// wireChanged 在控件上报变化时把 root 标记为已变，再运行 then。
// 0.11.1 在视图中轮询 input.Changed()，每帧运行；1.0 视图
// 只跑一趟，标志须挂在变更事件上。
//
//	input.OnChange(func() { root.SetChanged(); sound.Play(sound.Tick); then() })
//
// input 可以是普通元素或文本控件，两者的 OnChange 返回方式不同。
func wireChanged(root ui.Element, input any, then func()) {
	mark := func() {
		root.SetChanged()
		sound.Play(sound.Tick)
		if then != nil {
			then()
		}
	}
	switch e := input.(type) {
	case ui.Element:
		e.OnChange(mark)
	case *ui.TextInputElement:
		e.OnChange(mark)
	case *ui.TextAreaElement:
		e.OnChange(mark)
	default:
		panic("input: wireChanged needs a text input or text area")
	}
}

// numberBase 是容纳数字与箭头的行。
func numberBase() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background))
}

// wireStepper 在箭头点击或方向键时各跑一次 step。0.11.1 每帧轮询
// Clicked 找点击，1.0 单次构图视图做不到：
//
//	wireStepper(root, decrease, increase, func(dir int) { … })
//
// dir 为 -1 向下、1 向上，字段在 step 内钳制并上报。
func wireStepper[N int | float64](root ui.Element, decrease, increase ui.Element, step func(dir N)) {
	fire := func(dir N) { step(dir) }
	decrease.OnClick(func() { fire(-1) })
	increase.OnClick(func() { fire(1) })
	root.OnShortcut(0, ui.KeyDown, func() { fire(-1) })
	root.OnShortcut(0, ui.KeyUp, func() { fire(1) })
}

// every 每 d 重复 tick，直至返回 false 或分支结束。
// c.After 启动定时器并返回 cancel，倒计时可从上一次内部再启动：
//
//	every(time.Second, func() bool { left.Set(left.Peek() - 1); return left.Peek() > 0 })
//
// 在构建分支时调用，以便 cleanup 能取消定时器。
func every(d time.Duration, tick func() bool) {
	c := ui.Current()
	var cancel func()
	var step func()
	step = func() {
		cancel = c.After(d, func() {
			if tick() {
				step()
			}
		})
	}
	step()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}
