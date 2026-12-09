// Package files holds file management components.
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
	// Path is the folder holding it, when shown.
	Path string
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// ptrValue mirrors a host *T in a signal so bound widgets stay reactive.
// The component keeps owning the signal: the host pointer is only a view of
// it, which is what 1.0 wants (a widget reads a signal, not a plain address).
//
// 本包的件多为「宿主给一个指针，界面跟着它变」，而 1.0 的视图体只跑一轮：直接读
// *ptr 只会被读一次，之后再变也不会重画。镜像成信号后，属性绑的是信号，写入信号
// 才会推动界面，同时把新值回灌宿主，让调用方仍能在回调之外看到自己的状态。
// 可比较的类型走这条；切片要另配判等，见 ptrIntSlice 那些。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("files: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	return sig
}

// ptrString mirrors a host *string in a signal.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool mirrors a host *bool in a signal.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrInt mirrors a host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrFloat64 mirrors a host *float64 in a signal.
func ptrFloat64(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float64") }

// ptrSlice mirrors a host *[]T in a signal, comparing by element. A slice is
// not comparable, so the signal needs its own equality; a host that replaces
// the backing array (append, slices.Delete) is then seen as a change, while a
// write through the old array is not - which is why the components here always
// clone before they set.
//
// 与 input/choice 里的 ptr* 同一用意，只是这里的多是「选中项集合」：宿主直接
// (*sel)[i] = j 就地改数组，信号看不见，所以件一律先克隆再 Set，回灌时整个换掉
// 宿主指针指向的切片。判等用 slices.Equal，让「填了个一样的值」不再白重画一轮。
func ptrSlice[T comparable](ptr *[]T, what string) *ui.Signal[[]T] {
	if ptr == nil {
		panic("files: nil " + what + " state")
	}
	// 判等要写成闭包：slices.Equal 还带着「任何切片元素类型」那一层泛型，直接传函数值
	// 时 Go 推不出接收的是 []T，包一层就把类型钉死了。
	sig := ui.NewSignalFunc(slices.Clone(*ptr), func(a, b []T) bool { return slices.Equal(a, b) })
	// 回灌也要按元素比：ui.Watch 只收可比较的类型，切片走 WatchFunc。
	ui.WatchFunc(sig.Get, func(v, _ []T) { *ptr = slices.Clone(v) }, func(a, b []T) bool { return slices.Equal(a, b) })
	return sig
}

// ptrIntSlice mirrors a host *[]int in a signal.
func ptrIntSlice(ptr *[]int) *ui.Signal[[]int] { return ptrSlice(ptr, "int slice") }

// ptrBoolSlice mirrors a host *[]bool in a signal.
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

// kindInk is the theme color of a file's kind.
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

// fileTile is a tinted square holding a file's icon.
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

// shortDate is the default date format of file rows.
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

// fileKey is a file's identity: its folder and name.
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
