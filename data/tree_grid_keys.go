package data

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// keys 接层级、勾选与复制那几个键。它挂在列表的 OnKey 上，内核把后注册的排在
// 列表自己那一份之前，所以接得下的才回 true；接不下的一律回 false，把键原样
// 还给上下、翻页与 typeAhead——光标怎么走路归列表，件只借这几下。
func (v *treeGridView[Item, Key]) keys(ev ui.KeyEvent) bool {
	spot := v.cur.Peek()
	// 自动重复时不接：按住方向键会连着翻好几枝，读不出人想要哪一个。
	// 加载与失败那两条不是宿主的行，也没有身份，键落在它们身上什么也不该做。
	if ev.Repeat || spot.kind != treeGridRow {
		return false
	}
	return v.foldKey(ev, spot.key) || v.checkKey(ev, spot.key) || v.copyKey(ev)
}

// foldKey 是左右键：右摊开、左合上，而且只接「还没成」的那一下——已经是要的
// 样子就把键还给列表，否则在最里层的叶子上按左会什么也不动却吃掉一次按键。
// 这与 Tree 同一口径：进不出子行、不回父行，光标移动从来不是折叠的事。
// 按住 Shift 就连这一枝下面每一层一起动，深树里省得一层层点箭头。
func (v *treeGridView[Item, Key]) foldKey(ev ui.KeyEvent, k Key) bool {
	if ev.Mods&^ui.Shift != 0 || (ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight) {
		return false
	}
	if !v.m.branch(k) {
		return false
	}
	want := ev.Key == ui.KeyRight
	if v.o.Expanded.PeekHas(k) == want {
		return false
	}
	ks := []Key{k}
	if ev.Mods&ui.Shift != 0 {
		// 只挑真是分支的：给一片叶子记上「摊开着」是往宿主的集合里塞废名字。
		for _, x := range v.m.subtree(k) {
			if v.m.branch(x) {
				ks = append(ks, x)
			}
		}
	}
	moved := false
	for _, x := range ks {
		// 走 fold 而不是直接改集合：取消在途的取子与 Folded 汇报都在它里面。
		if v.m.fold(x, want) {
			moved = true
		}
	}
	if !moved {
		return false
	}
	v.root.SetChanged()
	sound.Play(sound.Toggle)
	kit.Log("TreeGrid", "folded", "key", k, "open", want)
	return true
}

// checkKey 是空格：勾一行连同它下面已知的那些，父行的位由 pick 自己补算。
// 没有勾选列就不接——那一列不在这张表上，键该回列表去做它别的事。
func (v *treeGridView[Item, Key]) checkKey(ev ui.KeyEvent, k Key) bool {
	if v.o.Selected == nil || ev.Key != ui.KeySpace || ev.Mods != 0 {
		return false
	}
	on := !v.o.Selected.PeekHas(k)
	v.m.pick(k, on)
	v.root.SetChanged()
	sound.Play(sound.Toggle)
	kit.Log("TreeGrid", "checked", "key", k, "on", on)
	if v.o.Checked != nil {
		v.o.Checked()
	}
	return true
}

// copyKey 抄走当前勾着的行。抄不出东西（没勾着、或宿主认为不该有文字）就回
// false：宿主自己那条「复制」快捷键还在列表之外等着，件不该把它吃掉。
func (v *treeGridView[Item, Key]) copyKey(ev ui.KeyEvent) bool {
	if v.o.CopyText == nil || ev.Key != ui.KeyC || ev.Mods&ui.Cmd == 0 {
		return false
	}
	items := v.m.chosen()
	if len(items) == 0 {
		return false
	}
	text := v.o.CopyText(items)
	if text == "" {
		return false
	}
	v.c.WriteClipboard(text)
	sound.Play(sound.Pop)
	kit.Log("TreeGrid", "copied", "rows", len(items))
	return true
}
