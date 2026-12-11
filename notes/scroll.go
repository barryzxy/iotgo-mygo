package notes

// 双栏那一态里，编辑那半按行走、预览那半按排版之后的 DIP 走，同一篇的两半内容高度
// 天然不等（一个标题在编辑那半是一行，在预览那半占一大块），所以同步只能按「这一篇
// 滚过全文的几分之一」来对。算术放这里，UI 层只把两边的位置递过来、把算出来的位置
// 写回去，这几条也就能不碰窗口地钉住。

// ScrollSide 是这一帧是谁在滚。跟随的那一半是程序写进去的位置，不该再反过来驱动
// 对面，否则一次滚动会在两半之间来回放大。
type ScrollSide uint8

const (
	ScrollSideNone ScrollSide = iota
	ScrollSideEditor
	ScrollSidePreview
)

// halfDIP 是「动了」的门槛：位置换算过去换算回来会在最后一位上抖，跟着抖就是一次
// 自我放大的循环，所以半 DIP 以内当作没动。
const halfDIP = 0.5

// ScrollMoved 比两半这一帧相对上一帧各动了多少，动过的那一半就是这一帧的驱动者；
// 两边都动时按动得多的那一半算——人在编辑那半按住滚轮快滚时，那一半自己的位移比
// 预览被写进去的那点大得多。
func ScrollMoved(edBefore, edNow, pvBefore, pvNow float64) ScrollSide {
	ed, pv := abs(edNow-edBefore), abs(pvNow-pvBefore)
	switch {
	case ed <= halfDIP && pv <= halfDIP:
		return ScrollSideNone
	case ed >= pv:
		return ScrollSideEditor
	default:
		return ScrollSidePreview
	}
}

// SyncScroll 把一边滚到的位置换成另一边该滚到的位置：from 是那一半已经滚出去的量，
// fromMax 是它总共还能滚多少，toMax 是另一边总共能滚多少。哪一边根本不用滚（总量不为
// 正）就给 0；比例越界按端点收，滚过顶与滚过头都不该把对面甩出它自己的范围。
func SyncScroll(from, fromMax, toMax float64) float64 {
	if fromMax <= 0 || toMax <= 0 {
		return 0
	}
	f := from / fromMax
	switch {
	case f < 0:
		return 0
	case f > 1:
		return toMax
	}
	return f * toMax
}

// EditorScrollMax 是编辑那半总共能滚多少：全文高度减去这一格看得见的高度。两个数
// 都是上一帧量出来的，所以刚换上去的一帧会给负数——那里没有可滚的量，收成 0。
func EditorScrollMax(contentHeight, viewportHeight float64) float64 {
	if m := contentHeight - viewportHeight; m > 0 {
		return m
	}
	return 0
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
