package hotkey

import (
	"github.com/egoist/mygo/ui"
)

// Bindings 是一张动作表加用户的键位覆盖，也是全窗口快捷键的唯一派发口。
//
// 为什么要把派发收在一处：c.Shortcut 是消费式的，同一帧里轮询两次同一个组合键，
// 第二次就是 false（rt.register 命中后会把那条 delivered 删掉）。两个控件各自
// 轮询同一个键时，后画的那个永远拿不到，界面上看不出任何异常；轮询还会抢在
// OnWindowShortcut 回调之前。所以组件只查表显示，听键只此一处。
//
// 用法（宿主每帧一次，放在根视图末尾）：
//
//	if b.Dispatch(c) != "" {
//		a.changed()
//	}
//
// 它不是并发安全的：MyGo 只有一根主线程，动作表在启动时建好、运行期只改
// Enabled 闭包读到的宿主状态，键位覆盖只在设置页改。
type Bindings struct {
	order     []Action          // 注册顺序，也是同帧多键时的优先级
	index     map[string]int    // ID 到 order 下标
	overrides map[string]string // ID 到用户改的键串；有键即覆盖，含显式清空
}

// NewBindings 按给定顺序建表。同 ID 重复出现时后写的覆盖前写的。
func NewBindings(actions ...Action) *Bindings {
	b := &Bindings{index: make(map[string]int, len(actions)), overrides: map[string]string{}}
	b.Set(actions...)
	return b
}

// Set 重建动作表，保留已录的键位覆盖。宿主动态增删动作后调它。
func (b *Bindings) Set(actions ...Action) {
	if b.index == nil {
		b.index = map[string]int{}
	}
	if b.overrides == nil {
		b.overrides = map[string]string{}
	}
	b.order = b.order[:0]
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
}

// RestoreDefault 撤掉一个动作的覆盖，让它回到出厂键。
func (b *Bindings) RestoreDefault(id string) { delete(b.overrides, id) }

// RestoreDefaults 撤掉全部覆盖。
func (b *Bindings) RestoreDefaults() { b.overrides = map[string]string{} }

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

// Dispatch 在绘制轮里听一遍表，跑掉被按下的动作，返回它的 ID（没键则为空）。
//
// 三道守卫按 MyGo 的口径来：模态在后面时 Context.Shortcut 本就不应答，
// 所以根视图的派发会被对话框天然挡住；裸键在焦点吃文本时让路，否则输入
// 框里打 n 就成「新建」了，但功能键不在此列，见 EditsField；未开 Repeat 的
// 动作不吃自动重复，按住不会抖。
func (b *Bindings) Dispatch() string {
	c := ui.Current()
	fired := ""
	for _, a := range b.order {
		keys := b.KeysOf(a.ID)
		mods, key, ok := Binding(keys, Auto)
		if !ok || !a.Available() || a.Run == nil {
			continue
		}
		if mods == 0 && c.FocusTakesText() && EditsField(key) {
			continue
		}
		// TODO(mygo 1.0):  (left as it is: the if has an init, an else, or leaves the function)
		// TODO(mygo 1.0): c.Shortcut(mods, key) is gone: use ui.Shortcut(mods, key, func() { … })
		// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
		if c.Shortcut(mods, key) {
			if !a.Repeat && c.ShortcutRepeated() {
				continue
			}
			a.Run()
			fired = a.ID
		}
	}
	return fired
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
