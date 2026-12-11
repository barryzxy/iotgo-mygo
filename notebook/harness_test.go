package notebook

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// testAppName 是这一本测试笔记的来源标签。宿主那边它是 appDirName；本包不认得任何一支
// 应用，所以由测试自己定一个。断言里要提到它，是因为「谁写的」会被当成树顶那一档分区的
// 名字（见 TestNoteTreeShowsDiskPartitionsWithoutSourceFilter）。
const testAppName = "iotgo-test"

// newTestApp 建一本只在内存里活着的笔记：不开窗口外壳（那要真的 mygo 运行时），只把
// Book 与它的 Options 搭起来，测试随后 newNoteWindow 拿那一块内容去喂 ui.Tester。
//
// Dir 交空串而不是 t.TempDir()：生产里宿主也是「还没解析出数据目录」时交空串，notes 那
// 一头把空根读成只在内存里算。测试要的正是这一态——好几条要验「库还没绑上就别动」，而
// 每一帧都会先试一次绑定，给一个真目录就等于替测试把库绑好了。要落盘的用例自己走
// openNoteStore，那里才 t.TempDir()。
func newTestApp(t *testing.T) *Book {
	t.Helper()
	// rev 与 Redraw/Bump 这一头自备：窗口那一整块内容包在 ui.DynamicOn(rev.Get,…) 里，
	// 弹窗关掉之后那句「把没人应答的目标收掉」要靠推一格才会重装配（生产里 Bump 是「下一
	// 帧再说」，测试里当场推就行——ui.Tester 只在帧推进时才会重跑一次）。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	return New(Options{
		App:    testAppName,
		Dir:    func() string { return "" },
		Rev:    rev,
		Redraw: bump,
		Bump:   bump,
		// 视图的存与取接一张表：库里那份 View 本是宿主设置的替身，接上它才走得通
		// 「拖完换回份额」那一路，而不必让每条测试自己 newNoteWindow 时把上一帧的 View 抄一遍。
		LoadView: func() (View, bool) { return testStoredView, testStoredViewFound },
		SaveView: func(v View) error { testStoredView, testStoredViewFound = v, true; return nil },
		KV:       &testKV{m: map[string][]byte{}},
		Ago:      testAgo,
		// Theme 接一份固定的亮色：本包有几条测试路（格式化之后聚焦那一块）是在画帧之外直接
		// 叫的，那里 ui.Current 会 panic；颜色从来不是这些断言的对象，但不能让它在半路倒。
		Theme: func() *ui.Theme { return testTheme },
	})
}

// testAgo 是 Options.Ago 的替身：只把「几前」那几档说得出来，够树上那一行与底栏那句用。
// 本包不管那本口径（宿主跨年要换说法、中文折「1.2 万」），所以这里不抄一份完整的。
func testAgo(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(d.Hours()))
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24))
}

// testTheme 是上面那一句返的那一份。只建一次：每帧 new 一个主题既不必要，也会让「主题
// 指针能用来比 identity」那类写法变得靠不住。
var testTheme = ui.LightTheme()

// testStoredView 是上面那一张表，Found 说的是「宿主那一份设置里到底存过没有」。
// 只有一格，因为一条测试只建一本；测试之间靠 t.TempDir() 各自干净，这一格留个残值
// 不影响（newNoteWindow 拿的是调用点那份 View，不读设置）。
var testStoredView View
var testStoredViewFound bool

// testKV 是 Options.KV 的内存替身：旧库那一条迁移路径要读写它，测试不该碰真盘。
type testKV struct{ m map[string][]byte }

func (k *testKV) Get(key string) ([]byte, bool, error) {
	raw, ok := k.m[key]
	return raw, ok, nil
}

func (k *testKV) Put(key string, payload []byte) error {
	k.m[key] = append([]byte(nil), payload...)
	return nil
}

// timedTester 建一个「表拨到此刻」的 Tester，并把每帧的 c.Now() 抄进返回的指针。
// 1.0 起 NewTester 的虚拟时钟固定从 1970 起走（只被 Advance 推动），而本包有几行文案
// 拿 c.Now() 算相对时间：若不把两把钟对齐，三天前的戳在它眼里是「未来」，Ago 会
// 落进 just now 那一挡。
func timedTester(view func(), width, height float32) (*ui.Tester, *time.Time) {
	now := new(time.Time)
	tt := ui.NewTesterWith(func() {
		*now = ui.Current().Now()
		view()
	}, width, height, ui.TesterOptions{Now: time.Now()})
	return tt, now
}

// noteTestImage 是一张能过 notes.SniffImage 的图：真实编码出来的 PNG，而不是随手写的
// 几个字节——那一头认的是魔数与 IHDR，伪造的头只会换来一个 ErrBadImage。
func noteTestImage(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 12, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			img.Set(x, y, color.NRGBA{R: uint8(x * 8), G: uint8(y * 8), B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode a test png: %v", err)
	}
	return buf.Bytes()
}

// openNoteStore 给这一扇窗口一个真的共享库目录：正文与附件都要落盘，而 t.TempDir()
// 就是那个目录（旧的写法是把库绑在 localstore 上，现在那一条只是迁移源）。
func openNoteStore(t *testing.T, a *Book, lib notes.Library) notes.Library {
	t.Helper()
	a.noteStore = notes.NewStore(t.TempDir(), testAppName)
	if _, err := a.noteStore.Load(notes.Migration{}); err != nil {
		t.Fatalf("load the shared library: %v", err)
	}
	saved, err := a.noteStore.Save(lib)
	if err != nil {
		t.Fatalf("save the shared library: %v", err)
	}
	a.noteLib = saved
	a.noteReady = true
	a.noteDrafts = map[string]*noteDraft{}
	// 索引要跟着建：生产里 notesBind 落盘之后必然重算一次，缺了这一步 a.noteLinks 是 nil，
	// RenderLinks 把每一句双链都当成断链，测出来的就不是「点跳过去」那一条路了。
	a.noteReindex()
	return saved
}

// noteTestBody 给一篇填正文。走 SetBody 而不是手改结构体：正文要随库落盘，而草稿是
// noteDraftOf 从库里那一篇读出来的——绕开这一步就等于测的是另一条建草稿的路。
func noteTestBody(lib notes.Library, id, body string) notes.Library {
	return notes.SetBody(lib, id, body, time.Now())
}

// counted 数这一帧里有几个可访问名等于 name 的元素。它存在的理由只有一条：工具条与斜杠
// 菜单都有「代码块」，而菜单开没开只能从「多出来一颗」看出来。
func counted(tt *ui.Tester, name string) int {
	n := 0
	for _, one := range tt.AccessAll() {
		if one.Name == name {
			n++
		}
	}
	return n
}

// clickLink 点正文里那条叫 name 的链接。1.0 里一条链接是段落里的一个 run，测试器按元素
// 标签找不到它（Spans run 不挂自己的 texts），但它在无障碍树里是一条 RoleLink：按那一格的
// 框点下去，也就是用户点下去的那一下。
func clickLink(tt *ui.Tester, name string) bool {
	info, ok := tt.AccessByRole(ui.RoleLink, name)
	if !ok {
		return false
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	return true
}

// clickedBelow 点同名元素里最靠下那一个。斜杠菜单那一行一定画在工具条下面（工具条贴着窗口
// 顶，菜单跟着光标），所以按位置认比按角色认稳：菜单项的角色由那一份控件给，换个 Onevra
// 版本就可能不是那一个。
func clickedBelow(tt *ui.Tester, name string) bool {
	var best ui.AccessInfo
	found := false
	for _, one := range tt.AccessAll() {
		if one.Name != name {
			continue
		}
		if !found || one.Bounds.Y > best.Bounds.Y {
			best, found = one, true
		}
	}
	if !found {
		return false
	}
	tt.ClickAt(ui.Point{X: best.Bounds.X + best.Bounds.W/2, Y: best.Bounds.Y + best.Bounds.H/2})
	return true
}

// outlineRowInfo 找大纲上那一条。只认按钮：阅读态的正文里画着同一句标题，可那是一段文字，
// 按名字点会点错地方。
func outlineRowInfo(tt *ui.Tester, name string) (ui.AccessInfo, bool) {
	for _, info := range tt.AccessAll() {
		if info.Name == name && info.Role == ui.RoleButton {
			return info, true
		}
	}
	return ui.AccessInfo{}, false
}

// outlineChecked 问大纲上那一条这一帧是不是「当前」那一条。高亮是颜色与字重，测试看不见，
// 但同一件事也说给了读屏（Checked），读它比抠像素稳。
func outlineChecked(tt *ui.Tester, name string) bool {
	info, ok := outlineRowInfo(tt, name)
	return ok && info.Checked
}

// clickedOutlineRow 按坐标点大纲上那一条的脸。
func clickedOutlineRow(tt *ui.Tester, name string) bool {
	info, ok := outlineRowInfo(tt, name)
	if !ok {
		return false
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	return true
}

// noteDragTo 把指针从一行按住拖到另一行再松手。一步到位的 Move 不算拖：MyGo 要看见按点
// 与松点之间那一段路（库的 data 包测拖放也是这么走的，见 boards_test 的 drag）。
func noteDragTo(tt *ui.Tester, from, to ui.Rect) {
	x0, y0 := from.X+from.W/2, from.Y+from.H/2
	x1, y1 := to.X+to.W/2, to.Y+to.H/2
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*float32(i)/8, Y: y0 + (y1-y0)*float32(i)/8})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: x1, Y: y1})
	tt.Frame()
}
