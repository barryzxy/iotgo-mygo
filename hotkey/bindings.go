package hotkey

import (
	"github.com/egoist/mygo/ui"
)

// Bindings 是一张动作表加用户的键位覆盖，也是全窗口快捷键的唯一注册口。
//
// 为什么要把听键收在一处：1.0 的 ui.Shortcut 是注册式的，同一个组合键被两处注册
// 就会跑两遍——旧版是消费式轮询，抢不到键的那一处只是静默不应答，两处注册则是两
// 处都应答。所以组件只查表显示，听键只此一处。
//
// 用法（宿主放在根视图里，与它同生命周期）：
//
//	b.Dispatch()
//
// 注册读的是当一次的键位表，设置页改了覆盖不会自己换键；Dispatch 读 b.rev 这个
// 版本信号，改表的五个口各自 +1，包住它的组件因此重跑一遍、重新注册。
//
// 它不是并发安全的：MyGo 只有一根主线程，动作表在启动时建好、运行期只改
// Enabled 闭包读到的宿主状态，键位覆盖只在设置页改。
type Bindings struct {
	order     []Action          // 注册顺序，也是同帧多键时的优先级
	index     map[string]int    // ID 到 order 下标
	overrides map[string]string // ID 到用户改的键串；有键即覆盖，含显式清空
	// rev 是键位表的版本号，只为让注册它的组件在键位变更后重跑。1.0 的组件只在读到
	// 的信号变化时才重建，不读信号就一直挂着旧的注册——改了键按旧键走，界面上看不出来。
	rev *ui.Signal[int]
}

// NewBindings 按给定顺序建表。同 ID 重复出现时后写的覆盖前写的。
// 初建不 bump：宿主常在视图体里 NewBindings+Dispatch，装配期写 rev 会触发
// 「body 里写信号」告警；真正改表仍走 Set / SetKeys 等会 bump 的口。
func NewBindings(actions ...Action) *Bindings {
	b := &Bindings{index: make(map[string]int, len(actions)), overrides: map[string]string{}}
	b.replace(actions...)
	return b
}

// revision 取回版本信号，顺手接住零值的 Bindings（测试与宿主偶尔直接 &Bindings{}）。
func (b *Bindings) revision() *ui.Signal[int] {
	if b.rev == nil {
		b.rev = ui.NewSignal(0)
	}
	return b.rev
}

// bump 记下一次键位表变更。Dispatch 读过这个信号，所以挂着注册的组件会重建，
// 旧的注册随组件的重跑被 ui.Shortcut 的清理撤掉，新的按当下的键串重新注册。
func (b *Bindings) bump() { b.revision().Set(b.revision().Peek() + 1) }

// Revision 是键位表的第几次改动：Set、SetKeys、ApplyOverrides 与两个 restore
// 各让它加一。在绑定里（tooltip、ui.Show、ui.Dynamic 的闭包）读它，录一次键
// 就让那段重建；在视图体里读只是一次的数字，改键不会回头。
func (b *Bindings) Revision() int { return b.revision().Get() }

// Set 重建动作表，保留已录的键位覆盖。宿主动态增删动作后调它。
func (b *Bindings) Set(actions ...Action) {
	b.replace(actions...)
	b.bump()
}

// replace 只改内存里的动作表，不推 rev。NewBindings 初建走这一条。
func (b *Bindings) replace(actions ...Action) {
	if b.index == nil {
		b.index = map[string]int{}
	}
	if b.overrides == nil {
		b.overrides = map[string]string{}
	}
	b.order = b.order[:0]
	clear(b.index)
	for i, a := range actions {
		if a.ID == "" {
			continue
		}
		if _, dup := b.index[a.ID]; dup {
			b.order[b.index[a.ID]] = actions[i]
			continue
		}
		b.index[a.ID] = len(b.order)
		b.order = append(b.order, actions[i])
	}
}

// Actions 按注册顺序返回动作表，给清单与设置页遍历。
func (b *Bindings) Actions() []Action { return append([]Action(nil), b.order...) }

// Get 按 ID 取回动作，第二个返回值报告它存在。
func (b *Bindings) Get(id string) (Action, bool) {
	i, ok := b.index[id]
	if !ok {
		return Action{}, false
	}
	return b.order[i], true
}

// KeysOf 是动作当前生效的键串：录过用录的（含清成空），否则用出厂值。
// 显示端一律调它，别再把键串抄第二遍。
func (b *Bindings) KeysOf(id string) string {
	i, ok := b.index[id]
	if !ok {
		return ""
	}
	if v, recorded := b.overrides[id]; recorded {
		return v
	}
	return b.order[i].Default
}

// SetKeys 记下用户录的键串；传空串是显式解绑，不会被出厂值盖回来。
// 键串解析不出来或与别的动作撞车时返回 false 且不写。
func (b *Bindings) SetKeys(id, keys string) bool {
	if _, ok := b.index[id]; !ok {
		return false
	}
	if keys != "" {
		if _, _, ok := Binding(keys, Auto); !ok {
			return false
		}
		if len(b.Conflicts(id, keys)) > 0 {
			return false
		}
	}
	b.overrides[id] = keys
	b.bump()
	return true
}

// Overrides 是录下的键位覆盖表副本，宿主原样存进设置文件。
func (b *Bindings) Overrides() map[string]string {
	out := make(map[string]string, len(b.overrides))
	for k, v := range b.overrides {
		out[k] = v
	}
	return out
}

// ApplyOverrides 读回覆盖表，忽略表里不认得的 ID：动作改名后旧文件应让位，
// 而不是把已删动作的键留在盘上。
func (b *Bindings) ApplyOverrides(m map[string]string) {
	for id, keys := range m {
		if _, ok := b.index[id]; ok {
			b.overrides[id] = keys
		}
	}
	b.bump()
}

// RestoreDefault 撤掉一个动作的覆盖，让它回到出厂键。
func (b *Bindings) RestoreDefault(id string) {
	delete(b.overrides, id)
	b.bump()
}

// RestoreDefaults 撤掉全部覆盖。
func (b *Bindings) RestoreDefaults() {
	b.overrides = map[string]string{}
	b.bump()
}

// Conflicts 返回除 skip 之外还占着这组键的动作 ID。录制与设置页用它拦重复。
func (b *Bindings) Conflicts(id, keys string) []string {
	var out []string
	if keys == "" {
		return out
	}
	for _, a := range b.order {
		if a.ID != id && sameChord(b.KeysOf(a.ID), keys) {
			out = append(out, a.ID)
		}
	}
	return out
}

// Dispatch 把表里每个动作注册成窗口快捷键，注册随包住它的组件一起失效。
//
// 它不再返回「这一轮跑掉了哪个动作」：1.0 的键是在输入事件里回调的，不在绘制轮里，
// 派发的那一刻根视图早就画完了，没有值可回。要观察动作跑没跑，就在 Action.Run 里通知自己。
//
// 三道守卫按 MyGo 的口径来，都挪到回调里（按下时才判，注册时判会锁死当次的状态）：
// 模态在后面时 1.0 本就不让外面的注册应答；裸键在焦点吃文本时让路，否则输入框里打
// n 就成「新建」了，但功能键不在此列，见 EditsField；未开 Repeat 的动作不吃自动重复，
// 按住不会抖——c.ShortcutRepeated 只在快捷键的回调里读才有意义。
func (b *Bindings) Dispatch() {
	// 键位一改就要把注册换新：订阅只认 Dynamic 体里的读，装配期直接读只会读一次，
	// 旧注册会一直挂到别的信号碰巧触发重建为止，改了键还按旧键走，界面上查不出来。
	ui.Dynamic(func() {
		b.revision().Get()
		for _, a := range b.order {
			mods, key, ok := Binding(b.KeysOf(a.ID), Auto)
			if !ok || a.Run == nil {
				continue
			}
			ui.Shortcut(mods, key, func() {
				c := ui.Current()
				if !a.Available() {
					return
				}
				if mods == 0 && c.FocusTakesText() && EditsField(key) {
					return
				}
				if !a.Repeat && c.ShortcutRepeated() {
					return
				}
				a.Run()
			})
		}
	})
}

// Caps 渲染某个动作当前生效键串的键帽行。空串或未注册的 ID 画不出东西，
// 返回的是零宽的行，调用方可无条件嵌进自己的布局里。
func (b *Bindings) Caps(id string, p Options) ui.Element {
	return Caps(b.KeysOf(id), p)
}

// Tip 是动作的 tooltip 文案：「动作名 (Ctrl+S)」。没录键时只给动作名，
// 组合键不再靠调用方自己重写一遍键串。
func (b *Bindings) Tip(id string) string {
	a, ok := b.Get(id)
	if !ok {
		return ""
	}
	return Tip(a.Label, b.KeysOf(id), Auto)
}
