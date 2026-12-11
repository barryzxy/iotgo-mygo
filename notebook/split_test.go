package notebook

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 份额说的是「占几成」，而窗口改大小之后那一格的总宽跟着变：同一份份额在宽窗口里就该拿
// 到更宽的编辑那一半，不然存下来的偏好只在存它的那一帧成立。越界的份额（老数据里的零与
// 负、手工改出来的大于百）一律钳进两半的下限之内：预览那一半不会被挤成零宽，而零宽那一半
// 连滚量都量不出来，双栏就成了单向门。
func TestNoteSplitWidthScalesAndClamps(t *testing.T) {
	if got := noteSplitWidth(50, 900, 8); got != 446 {
		t.Fatalf("half of 892 is %v, not 446", got)
	}
	if got := noteSplitWidth(50, 600, 8); got != 296 {
		t.Fatalf("the same share in a narrower room is %v, not 296", got)
	}
	if got := noteSplitWidth(0, 900, 8); got != noteSplitMin {
		t.Fatalf("an empty share leaves the editor %v wide, not its minimum", got)
	}
	if got := noteSplitWidth(100, 900, 8); got != 852 {
		t.Fatalf("a full share is %v, not the room minus both minima", got)
	}
	if got := noteSplitWidth(-30, 900, 8); got != noteSplitMin {
		t.Fatalf("a negative share is %v, not the minimum", got)
	}
	if got := noteSplitWidth(240, 900, 8); got != 852 {
		t.Fatalf("a share past one hundred is %v, not the far end", got)
	}
}

// 窄到放不下两半各自的下限时对半分，而不是硬把下限塞进去：交出去一个比整格还宽的数，预览
// 那一半就是零宽，而库里那条把手也没地方可拖。那一格只剩把手、甚至没有把手时给 0——库要的
// 是有限且非负的宽度，递个负数过去它是会当场炸的。
func TestNoteSplitWidthWithoutRoom(t *testing.T) {
	if got := noteSplitWidth(90, 70, 8); got != 31 {
		t.Fatalf("a room that fits neither minimum gives %v, not half", got)
	}
	if got := noteSplitWidth(50, 8, 8); got != 0 {
		t.Fatalf("a room that is only the divider gives %v, not 0", got)
	}
	if got := noteSplitWidth(50, 4, 8); got != 0 {
		t.Fatalf("no room at all should give 0, got %v", got)
	}
}

// 拖完再换回份额，下一帧由份额换回的得是同一个宽度：换算是双程的，任何一程偏了都会在每一
// 帧上重画一次分割线，人按下去的把手就会往回跳。那一格窄到放不下两半时不做换算，留着上一
// 帧的份额——除出来的数是钳位的产物，存进 settings 会让人下次打开窗口时偏到一边。
func TestNoteSplitShareRoundTrip(t *testing.T) {
	for _, share := range []float32{12, 35, 50, 65, 88} {
		const room, grip = 900, 8
		size := noteSplitWidth(share, room, grip)
		back := noteSplitShare(size, room, grip, 50)
		if d := back - share; d < -0.01 || d > 0.01 {
			t.Fatalf("%v%% became %v DIP, which reads back as %v%%", share, size, back)
		}
	}
	if got := noteSplitShare(40, 70, 8, 62); got != 62 {
		t.Fatalf("a room too narrow to divide rewrote the share to %v", got)
	}
	if got := noteSplitShare(40, 8, 8, 62); got != 62 {
		t.Fatalf("no room at all rewrote the share to %v", got)
	}
	// 库只在被拖那一帧钳宽度，窗口变形那一帧交回来的数可能已经越过了那一格：直接除会写出
	// 一个大于百的份额，而 settings 里那句认份额的话就不是 0~100 了。
	if got := noteSplitShare(1400, 900, 8, 50); got != 100 {
		t.Fatalf("a width past the room reads as %v, not a full share", got)
	}
	if got := noteSplitShare(-20, 900, 8, 50); got != 0 {
		t.Fatalf("a negative width reads as %v, not an empty share", got)
	}
}

// 双栏那一态存的是「编辑那一半占几成」，而库的 SplitPane 收的是 DIP：换算错了（把份额
// 当成宽度直接交出去），两半都会挤在正文那一格的左边几十 DIP 里，剩下的全是预览——把手
// 往哪儿拖都挪不动多少。这里不比绝对坐标（那一格有多宽取决于树与大纲给不给），只比两成
// 与八成之间把手走了多远：按份额分是一大截，按 DIP 分只有六十。
func TestNoteSplitSharesTheRoomByPercent(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "双栏的一篇", now)
	lib = noteTestBody(lib, one.ID, "一句话\n")
	openNoteStore(t, a, lib)

	dividerX := func(percent float32) float32 {
		nw := newNoteWindow(a, View{Selected: one.ID, Mode: noteModeSplit, Percent: percent})
		tt := ui.NewTester(nw.notesView, 1200, 700)
		// 两帧：第一帧还没量到那一格有多宽，拿的是名义宽度，换算要到第二帧才落定。
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessNamed("Divider")
		if !ok {
			t.Fatal("the two panes have no divider to measure by")
		}
		if nw.view.Percent != percent {
			t.Fatalf("nobody dragged the divider, yet the share became %v", nw.view.Percent)
		}
		return info.Bounds.X
	}
	if gap := dividerX(80) - dividerX(20); gap < 150 {
		t.Fatalf("the share moved the divider by only %v DIP: the room is not split by share", gap)
	}
}

// 那一颗要交出去的是库的根目录，不是正文那一层：人要在那一层里既能看到 notes/ 那些 .md，
// 也能看到 library.json 与 .trash——给它 notes/ 就看不到索引，给它上一级又混进别的应用的
// 数据。成没成那句话只断言到「开的是哪个目录」为止，措辞本身不进断言。
func TestNoteOpenStoreFolderRevealsTheRoot(t *testing.T) {
	got := ""
	old := openNotesFolder
	openNotesFolder = func(path string) error { got = path; return nil }
	t.Cleanup(func() { openNotesFolder = old })

	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "存在盘上的一篇", now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	if err := tt.Click("Open Notebook Folder"); err != nil {
		t.Fatalf("the button to open the notebook folder is not reachable: %v", err)
	}
	if got != a.noteStoreRoot() {
		t.Errorf("it opened %q, want the library root %q", got, a.noteStoreRoot())
	}
}

// 库还没绑上（notesBind 失败那一路）时这一下只能不动：起一个指向空串的命令会让资源管理器
// 跳到自己的默认目录，看上去像「打开了，里面什么都没有」。这一态走不到 UI 上（画每一帧都
// 会先试一次绑定），所以直接叫那一层。
func TestNoteOpenStoreFolderWaitsForTheStore(t *testing.T) {
	calls := 0
	old := openNotesFolder
	openNotesFolder = func(path string) error { calls++; return nil }
	t.Cleanup(func() { openNotesFolder = old })

	a := newTestApp(t)
	if got := a.noteStoreRoot(); got != "" {
		t.Fatalf("this app is already bound to %q; the test needs the unbound one", got)
	}
	nw := newNoteWindow(a, View{})
	nw.openStoreFolder()
	if calls != 0 {
		t.Errorf("an unbound notebook still asked the system to open %d folder(s)", calls)
	}
	// 不锁那句话的字面，只要求它开口：按下去既不开目录又不说为什么，就是「按钮坏了」。
	if nw.toast == "" {
		t.Error("the window stayed silent about why nothing was opened")
	}
}
