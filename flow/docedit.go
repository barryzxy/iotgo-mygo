package flow

import (
	"bytes"
	"encoding/json"
)

// DefaultHistory 是编辑器记忆的状态数。一状态即画面自有文件，比归档小得多，
// 但没人打算退一百步。
const DefaultHistory = 64

// ResetHistory 启动画面的撤销栈，以当前画面为种子。应用把画面接到编辑页时调用，
// 使首次撤销回到打开时而非空。
//
// 名称标明是哪种 Reset：FlowGraph.Reset 播种图，清空内容的 Doc 完全不同。
func (d *Doc) ResetHistory(limit int) {
	d.hist = NewHistory[[]byte](limit)
	d.hist.Push(d.snapshot())
}

// Commit 记录画面现状，供作者退回。应在变更之后调用，而非之前：
// 状态栈无法描述未发生的变更；先快照的应用在变更落空时须收回快照。
//
// 尚无栈的画面会得到仅含此状态的栈，忘记播种的应用仍应得到。
func (d *Doc) Commit() {
	if d.hist == nil {
		d.ResetHistory(DefaultHistory)
		return
	}
	next := d.snapshot()
	if len(next) == 0 || bytes.Equal(d.hist.Current(), next) {
		return
	}
	d.hist.Push(next)
}

// CanUndo 报告是否有更早的画面状态等待。
func (d *Doc) CanUndo() bool { return d.hist != nil && d.hist.CanUndo() }

// CanRedo 报告是否有作者刚退过的状态等待。
func (d *Doc) CanRedo() bool { return d.hist != nil && d.hist.CanRedo() }

// Undo 将画面回退一步并报告是否成功。
func (d *Doc) Undo() bool {
	if !d.CanUndo() {
		return false
	}
	state := d.hist.Undo()
	if !d.restore(state) {
		// 画面未动，栈亦须不动，否则下次 undo 会从无人查看的状态再退。
		d.hist.Redo()
		return false
	}
	return true
}

// Redo 重新应用一步回滚状态并报告是否成功。
func (d *Doc) Redo() bool {
	if !d.CanRedo() {
		return false
	}
	state := d.hist.Redo()
	if !d.restore(state) {
		d.hist.Undo()
		return false
	}
	return true
}

// snapshot 是画面自有文件，写不出则为空。写不出的画面没有可记状态，
// 作者在保存时发现，而非从半途 undo 得知。
func (d *Doc) snapshot() []byte {
	b, err := d.JSON()
	if err != nil {
		return nil
	}
	return b
}

// restore 将快照放回其来源画面，于应用持有的同一文档。故意跳过 Validate：
// 两编辑之间的画面常无效，经其退回正是 undo 用途。交换不动栈：栈是路而非路上一态。
func (d *Doc) restore(b []byte) bool {
	var f docFile
	if err := json.Unmarshal(b, &f); err != nil || f.Doc == nil {
		return false
	}
	hist := d.hist
	*d = *f.Doc
	d.hist = hist
	return true
}
