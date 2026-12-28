package code

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// DiffTextOptions 调整 DiffText。
type DiffTextOptions struct {
	// Height 是这一块的高；留空按默认，与 DiffView 同一档。
	Height float32
	// NoSplit 让正文从上下并排（unified）起步而不是左右分栏。存反一格是故意的：
	// 分栏才是默认，而零值必须正好落在要给人的那一个答案上。
	NoSplit bool
	// Copy 是栏尾那颗复制补丁按钮的文案；留空按 "Copy patch"。
	Copy string
	// NoCopy 不收那颗按钮：补丁另有去处（贴进评论、宿主自己写剪贴板）时用。
	NoCopy bool
	// Split 与 Unified 是切换开关上的两段文案。
	Split, Unified string
	// State 是要复用的那份 DiffState。留空就由件自造，于是展开的行与滚到的位置
	// 随每一次重新装配丢掉：要保住它们，宿主自己存一份传进来（两份文本仍由参数给）。
	State *editor.DiffState
}

// DiffText 比较两段文本，宿主不必先备一份编辑器状态：拿到 git diff 的两端、固件配置
// 前后、agent 提议的补丁，画出来就能看，不需要先有一个 buffer 与一个 *bool。
//
// 骨架与 DiffView 是同一份（见 diffFrame），所以文件栏、增删统计、分栏开关与正文都
// 长一样；差别只在布局标志住在件自己身上，外加栏尾多一颗复制补丁的按钮——那份补丁
// 走 editor.DiffPatch 现算，与屏幕上比的这两端永远一致。文本一模一样时补丁是空的，
// 那颗按钮也就不摆出来：一把复制不到东西的按钮是死控件。
//
// Usage:
//
//	code.DiffText("main.go", before, after, code.DiffTextOptions{State: a.st})
func DiffText(name, oldText, newText string, o DiffTextOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size("DiffText", &o.Height, t.Space(80))
	def(&name, "Changes")
	def(&o.Copy, "Copy patch")
	def(&o.Split, "Split")
	def(&o.Unified, "Unified")
	st := o.State
	if st == nil {
		st = &editor.DiffState{}
	}
	// 状态记的是「看到哪儿」，这两串才是内容：所以文本原样进来，而展开与滚动留在状态里。
	st.Old, st.New = keepBuf(st.Old, oldText), keepBuf(st.New, newText)
	// 布局标志没有宿主可住，就住在件自己身上：切换那颗按钮写的就是这个局部量的地址。
	split := !o.NoSplit
	sh := diffShell{Name: name, Height: o.Height, Split: o.Split, Unified: o.Unified}
	if patch := editor.DiffPatch(name, name, oldText, newText).Format(); patch != "" && !o.NoCopy {
		sh.Extra = func() {
			button.CopyButton(o.Copy, func() string {
				return editor.DiffPatch(name, name, st.Old.String(), st.New.String()).Format()
			})
		}
	}
	return diffFrame(st, &split, "DiffText", sh)
}

// keepBuf 让缓冲装着这一屏该比的文本：件自造的缓冲直接新建，宿主那一份则只在文本
// 真变了时才换——换一次 diff 会重算，而展开的行与滚动位还留在状态里。
func keepBuf(b *editor.Buffer, text string) *editor.Buffer {
	if b == nil {
		return editor.NewBuffer(text)
	}
	if b.String() != text {
		b.Set(text)
	}
	return b
}
