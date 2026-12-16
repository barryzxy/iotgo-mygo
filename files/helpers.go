// Package files 放文件管理相关的组件。
package files

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileItem describes one file or folder.
type FileItem struct {
	Name     string
	Size     int64
	Modified time.Time
	Dir      bool
	// Path 是装着它的文件夹，在有路径可展示时给出。
	Path string
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// ptrValue 把宿主的 *T 镜像成一根信号，绑上去的控件因此保持反应。信号归件自己
// 持有，宿主指针只是它的一个视图——1.0 要的就是这个：控件读信号，不读普通地址。
//
// 桥得是双向的：排序从工具条另一头拨过来、选中项从存档里恢复、缩放跟着快捷键换档，
// 这些都不会重装已经装配好的那一格；少了轮询那一头，行序、高亮与瓦片宽度就一直停在
// 装配那一刻，这正是本包原先的病。轮询与写回本是一套固定搭配，在包里各抄一遍就会
// 抄出不带轮询的那半，所以桥收在 kit.MirrorPtr，与 overlay.hostValue 同一写法；
// 本包只留下带包名的那句 panic。可比较的类型走这条；切片要另配判等，见 ptrSlice。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("files: nil " + what + " state")
	}
	return kit.MirrorPtr(ptr)
}

// ptrString 把宿主的 *string 镜像成一根信号。
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool 把宿主的 *bool 镜像成一根信号。
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrInt 把宿主的 *int 镜像成一根信号。
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrFloat64 把宿主的 *float64 镜像成一根信号。
func ptrFloat64(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float64") }

// ptrSlice 把宿主的 *[]T 镜像成一根信号，按元素判等。切片不可比较，信号得自带
// 判等；宿主换掉底层数组（append、slices.Delete）因此算一次变更，穿过旧数组就地
// 改不算——这正是下面那些件先克隆再 Set 的理由。
//
// 轮询那一头不能省：上传队列由后台 goroutine 往里 append，路径栏由宿主整段换掉，
// 这些都不重装已经画好的那一棵。轮询与回灌都用 slices.Equal，所以「宿主重填了一个
// 一样的列表」既不会白重画一轮，也不会反过来把信号里的值再灌一遍。这座桥交不给
// kit.MirrorPtr，那里的泛型约束是 comparable，切片进不去；轮询本体仍是 kit.EveryTick。
func ptrSlice[T comparable](ptr *[]T, what string) *ui.Signal[[]T] {
	if ptr == nil {
		panic("files: nil " + what + " state")
	}
	// 判等要写成闭包：slices.Equal 还带着「任何切片元素类型」那一层泛型，直接传函数值
	// 时 Go 推不出接收的是 []T，包一层就把类型钉死了。
	sig := ui.NewSignalFunc(slices.Clone(*ptr), func(a, b []T) bool { return slices.Equal(a, b) })
	kit.EveryTick(func() { sig.Set(slices.Clone(*ptr)) })
	// 回灌也要按元素比：ui.Watch 只收可比较的类型，切片走 WatchFunc。
	ui.WatchFunc(sig.Get, func(v, _ []T) { *ptr = slices.Clone(v) }, func(a, b []T) bool { return slices.Equal(a, b) })
	return sig
}

// ptrIntSlice 把宿主的 *[]int 镜像成一根信号。
func ptrIntSlice(ptr *[]int) *ui.Signal[[]int] { return ptrSlice(ptr, "int slice") }

// ptrBoolSlice 把宿主的 *[]bool 镜像成一根信号。
func ptrBoolSlice(ptr *[]bool) *ui.Signal[[]bool] { return ptrSlice(ptr, "bool slice") }

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func dimension(component string, v *float32, d float32) {
	if *v < 0 || math.IsNaN(float64(*v)) || math.IsInf(float64(*v), 0) {
		panic(fmt.Sprintf("files: %s size must be finite and nonnegative", component))
	}
	if *v == 0 {
		*v = d
	}
}

func validFiles(component, label string, list []FileItem) {
	if label == "" || len(list) == 0 {
		panic(fmt.Sprintf("files: %s needs a label and files", component))
	}
	for _, f := range list {
		validFile(component, f)
	}
}

func validFile(component string, f FileItem) {
	if f.Name == "" || f.Size < 0 {
		panic(fmt.Sprintf("files: %s needs a name and nonnegative size", component))
	}
}

func glyph(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".json", ".log", ".pdf", ".doc", ".docx":
		return "file-text"
	case ".csv", ".xlsx", ".numbers":
		return "file-spreadsheet"
	case ".go", ".js", ".ts", ".css", ".html":
		return "file-code"
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp":
		return "image"
	case ".zip", ".tar", ".gz":
		return "file-archive"
	case ".mp3", ".wav":
		return "file-audio"
	case ".mp4", ".mov":
		return "file-video"
	default:
		return "file"
	}
}

func itemGlyph(f FileItem) string {
	if f.Dir {
		return "folder"
	}
	return glyph(f.Name)
}

// kindInk 取一种文件类型对应的主题色。
func kindInk(t *ui.Theme, f FileItem) style.Color {
	switch itemGlyph(f) {
	case "folder", "file-archive":
		return t.Warning
	case "file-code":
		return t.Accent
	case "image", "file-spreadsheet":
		return t.Success
	case "file-audio", "file-video":
		return t.Danger
	}
	if strings.EqualFold(filepath.Ext(f.Name), ".pdf") {
		return t.Danger
	}
	return t.TextMuted
}

// fileTile 是一块染色方格，中间放着文件的图标。
func fileTile(f FileItem, side float32) ui.Element {
	return fileTileOf(f, func() float32 { return side })
}

// fileTileOf is fileTile whose side follows a signal, as Thumbs' zoom does: the
// view runs once, so the tile can only resize through a bound function.
//
// 尺寸走函数而不是数字，是为了让滑块能推动缩略图：件在装配那一轮只拿一次数字，
// 之后信号再变也没人重画它；绑成函数后，宽高与图标都随 side 每一帧重算。
func fileTileOf(f FileItem, side func() float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := kindInk(t, f)
	tile := ui.Box().Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.14)), style.TextColor(ink))
	half := func() float32 { return side() / 2 }
	return tile.Children(func() {
		ui.Icon(icon.Must(itemGlyph(f))).Style(style.Width(half), style.Height(half)).ContentTransition(ui.ContentTransition{})
	})
}

// shortDate 是文件行默认的日期格式。
func shortDate(t time.Time) string { return t.Format("Jan 2, 2006") }

// rowExit 让一行淡出退场。1.0 的退场不再是元素上的 Transition(...)，而是 s.Exit 说它
// 往哪儿去、ui.Animate 说这段路怎么走，两个属性叠成一个 style.Attr 交给 .Style。这里只
// 点名退场不点名进场：行的进场归 kit.Stagger 管，同一元素上叠两份 Enter 会互相覆盖。
var rowExit = style.Of(
	style.Exit(style.Opacity(0)),
	ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
		Opacity:   true,
	}),
)

// fileKey 是一个文件的身份：所在文件夹加文件名。
func fileKey(f FileItem) string { return fmt.Sprintf("%q %q", f.Path, f.Name) }

// unique panics when two files share a folder and name.
func unique(component, label string, list []FileItem) {
	seen := map[string]bool{}
	for _, f := range list {
		if seen[fileKey(f)] {
			panic(fmt.Sprintf("files: %s %q has two files named %q in %q", component, label, f.Name, f.Path))
		}
		seen[fileKey(f)] = true
	}
}

func sizeText(size int64) ui.Element {
	c := ui.Current()
	return typography.Bytes(size).Style(style.FontSize(ui.Untrack(c.Theme).Rem(0.8)), style.TextColor(style.Palette.TextMuted))
}

// progressBar 画一条进度槽。收的是取值函数而不是数值：1.0 的视图只跑一轮，「会变的进度」
// 只能由信号交付，补间才有目标可追。调用点手上若只有个快照，传 func() float64 { return v }
// 就行，槽直接落在快照上——旧的元素级 AnimateTo 在这种情形下本来也无处可动。
//
// 颜色同理收成取值函数：它会随「已升级」这类状态换色，装配时读一次就冻住了。
//
// 绘制里读的是 Peek / Untrack：补间自己会索要帧，绘制只需要拿当下这一帧的值，若在 Draw 里
// Get 就变成「绘制订阅样式绑定」，那是 mygo vet 判错的形状。
func progressBar(value func() float64, color func() style.Color) ui.Element {
	c := ui.Current()
	// 校验只问这一次，取它走 Untrack：装配体里直接调用会被 1.0 记成「读一次就再也不跟」。
	v0 := ui.Untrack(value)
	if v0 < 0 || v0 > 1 || math.IsNaN(v0) || math.IsInf(v0, 0) {
		panic("files: progress must be in [0,1]")
	}
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1)), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover))
	w := ui.AnimateTo(func() float32 { return float32(value()) }, ui.Smooth)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w.Peek(), H: r.H}, ui.Untrack(color), 999)
	}))
	return bar
}
