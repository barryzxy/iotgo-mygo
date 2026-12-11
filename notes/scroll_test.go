package notes

import "testing"

// 滚到全文的一半，对面也该在一半，哪怕两半能滚的总量差好几倍：一个标题在编辑那半
// 是一行，在预览那半占一大块，绝对位置对不上，只有比例对得上。
func TestSyncScrollMapsByFraction(t *testing.T) {
	if got := SyncScroll(500, 1000, 3000); got != 1500 {
		t.Fatalf("half of one side is %v of the other, not 1500", got)
	}
	if got := SyncScroll(1500, 3000, 1000); got != 500 {
		t.Fatalf("half the other way back is %v, not 500", got)
	}
}

// 哪一边根本不用滚就没有比例可言：硬算会把对面甩出它自己的范围，而一篇短笔记的两半
// 都该停在顶上。
func TestSyncScrollWithoutScrollableContent(t *testing.T) {
	if got := SyncScroll(120, 0, 900); got != 0 {
		t.Fatalf("a side that cannot scroll drove the other to %v", got)
	}
	if got := SyncScroll(120, 900, 0); got != 0 {
		t.Fatalf("the follower has no room, yet got %v", got)
	}
	if got := EditorScrollMax(300, 620); got != 0 {
		t.Fatalf("text shorter than the pane reports %v, not 0", got)
	}
	if got := EditorScrollMax(920, 620); got != 300 {
		t.Fatalf("the scrollable height is %v, not 300", got)
	}
}

// 滚过顶与滚过头都只该把对面带到它自己的端点：编辑器允许滚出末行之外一点
// （scroll past end），那多出来的一截不该变成预览的越界。
func TestSyncScrollClampsToEnds(t *testing.T) {
	if got := SyncScroll(-40, 1000, 3000); got != 0 {
		t.Fatalf("scrolling above the top drove the preview to %v", got)
	}
	if got := SyncScroll(1400, 1000, 3000); got != 3000 {
		t.Fatalf("scrolling past the end drove the preview to %v, not its end", got)
	}
}

// 这一帧是谁在滚，看谁动了：跟随的那一半是程序写进去的位置，再让它驱动对面就是一次
// 自我放大。两边都动时按动得多的那一半算。
func TestScrollMovedPicksTheDriver(t *testing.T) {
	if got := ScrollMoved(0, 0, 0, 0); got != ScrollSideNone {
		t.Fatalf("nothing moved, yet the driver is %v", got)
	}
	if got := ScrollMoved(0, 120, 0, 0); got != ScrollSideEditor {
		t.Fatalf("only the editor moved, yet the driver is %v", got)
	}
	if got := ScrollMoved(0, 0, 0, 120); got != ScrollSidePreview {
		t.Fatalf("only the preview moved, yet the driver is %v", got)
	}
	if got := ScrollMoved(0, 300, 0, 40); got != ScrollSideEditor {
		t.Fatalf("the side that moved further should drive, got %v", got)
	}
	if got := ScrollMoved(0, 40, 0, 300); got != ScrollSidePreview {
		t.Fatalf("the side that moved further should drive, got %v", got)
	}
}

// 位置换算过去换算回来会在最后一位上抖，跟着抖就是两边互相追着抖，所以半 DIP 以内
// 当作没动。
func TestScrollMovedIgnoresSubDIPJitter(t *testing.T) {
	if got := ScrollMoved(0, 0.4, 0, 0.3); got != ScrollSideNone {
		t.Fatalf("sub-DIP jitter should not drive anything, got %v", got)
	}
}
