package notebook

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// noteDrag 是一行被拖起来时带上那个值。用类型而不是裸 ID 串：库的 Drop 收到的是 any，
// 而同一扇窗口里另有落点（正文那两列收的是从文件管理器拖进来的图片），认类型比认字符串稳。
// 记的是库 ID 而不是行键——一篇只有一行，而拖出去的到底是哪一层目录，落点那一头要拿它去
// 库里问父链。folder 说的是「拖的是目录那一行」，它决定落点是改父层还是改目录。
type noteDrag struct {
	id     string
	folder bool
}

// noteRowDrag 让笔记与目录两种行可拖：一篇挪进另一层、一层换到另一个父层下面，都是「拖
// 过去」比「按菜单」顺手的事。分区那一行不拖：它身上没有可挪的东西（档是盘上那一段路径的
// 投影，不是库里一个能被搬的节点）。
func (nw *Window) noteRowDrag(key string) any {
	row, ok := nw.treeRows[key]
	if !ok || row.IsPartition() {
		return nil
	}
	return noteDrag{id: row.ID, folder: row.Folder}
}

// noteRowTakes 认的是「这一行收得下这一拖」。四种形状各有一句：
//   - 篇拖到分区那一行：换档，那一篇还没站在这一档上才算数；
//   - 篇拖到目录那一行：换层，顺带按那一行站在哪一档把档也改过去（同层同档就是原地）；
//   - 层拖到目录那一行：改父层，但不认自己、也不认塞进自己的子孙；
//   - 层拖到分区那一行：没有这回事——一层目录不属于任何一档，档是它里面那些篇在盘上
//     那一段路径算出来的。
//
// 判据与 notes 那几式同源（SetPartition 认 chainHead，MoveFolder 认环与子孙），先在这里
// 问一次是为了不给一行永远不会答应的描边——亮了又落不下去，比不亮更让人以为是程序没反应。
// 拿不到某一篇所在那一行（被筛走或那一档塌着看不见）时放行，让落盘那一头去判：拖放的输入
// 是磁盘上的路径，视图这一帧只是它的投影。
//
// 搜索态整棵都不收：那时 Flatten 把每一层都摊开、把命中的父链补齐，屏幕上挨着的两行在树
// 里未必真相邻，而库那两式一律拒带筛选的一拖。
func (nw *Window) noteRowTakes(key string, v any) bool {
	d, ok := v.(noteDrag)
	if !ok || d.id == "" || nw.view.Query != "" {
		return false
	}
	row, ok := nw.treeRows[key]
	if !ok || !row.Folder {
		return false
	}
	if d.folder {
		if row.IsPartition() || row.ID == d.id {
			return false
		}
		f, ok := nw.a.noteLib.FolderByID(d.id)
		return ok && f.Parent != row.ID && !slices.Contains(notes.DescendantFolders(nw.a.noteLib, d.id), row.ID)
	}
	if row.IsPartition() {
		if from, here := nw.noteRowOf(d.id); here {
			return from.Partition != row.Partition
		}
		return true
	}
	n, ok := nw.a.noteLib.NoteByID(d.id)
	if !ok {
		return true
	}
	if n.Folder != row.ID {
		return true
	}
	// 已经在那一层里：只有档不一样才值得动一笔（同层里换个次序落的是那一篇自己的行，
	// 这一批还没接那个落点）。
	if from, here := nw.noteRowOf(d.id); !here || from.Partition == row.Partition {
		return false
	}
	return true
}

// noteRowDrop 是一次拖放的落地：改库、落盘，然后把目标那一行展开。不展开的话刚拖过去的
// 东西就藏在一档塌着的行里，人只看见它从眼前消失了——那与没拖成看不出区别。
func (nw *Window) noteRowDrop(key string, v any) {
	d, ok := v.(noteDrag)
	row, known := nw.treeRows[key]
	if !ok || !known || !row.Folder || nw.view.Query != "" {
		return
	}
	// Takes 已经问过一遍，可这一帧与那一帧之间库可能被另一扇窗口动过：落盘那一头认的是
	// 此刻的库，所以这里再认一次行不行，行不通就连那一笔展开也不写。
	var moved bool
	switch {
	case row.IsPartition():
		moved = nw.a.noteSetPartition(d.id, row.Partition)
	case d.folder:
		moved = nw.a.noteMoveFolder(d.id, row.ID)
	default:
		moved = nw.a.noteMoveNote(d.id, row.ID, row.Partition)
	}
	if !moved {
		return
	}
	// 两份都写：展开态在这一帧里有两个真相（见 syncOpen/keepOpen），而一次写入只喂得到其中
	// 一头的顺序——只写名单，紧跟在树后面那一趟 keepOpen 会按着 treeOpen 把它覆回「还塌着」
	// （拖完那一篇就藏在落点里出不来，看着像拖丢了）；只写 treeOpen，万一这一拖是在画之前
	// 收到的，syncOpen 又按名单里没有它把它删掉。两处各写一次是幂等的：铺与抄互为反向，谁
	// 先到都剩下同一个形状。
	nw.openSet().Add(row.Key)
	nw.view.Expanded = noteExpand(nw.view.Expanded, row.Key, true)
	nw.viewChanged()
}

// foldRowAt 只翻 treeOpen 那一份，不写 settings 里的名单：树画完那一趟 keepOpen 会把
// treeOpen 整个抄回 view.Expanded，两处各写一次反而打架（见 enterFolder 末尾）。
func (nw *Window) foldRowAt(key string, open bool) {
	if open {
		nw.openSet().Add(key)
	} else {
		nw.openSet().Delete(key)
	}
	nw.viewChanged()
}

// folderFolded 是库的箭头翻了一挡：集合它自己改了，名单得跟着同步，再借
// viewChanged 推那一格让重装配重摊一次 Flatten——箭头不走 Tap，宿主不接这一声
// 就永远看不见新露出的行（TreeOptions.Folded 存在的原因）。
func (nw *Window) folderFolded(key string, open bool) {
	nw.view.setExpanded(key, open)
	nw.viewChanged()
}
