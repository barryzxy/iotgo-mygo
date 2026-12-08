package files

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropzoneOptions word the drop area.
type DropzoneOptions struct {
	Prompt, Detail string
	// One and Many word the dropped count, "%d" taking it.
	One, Many string
	Height    float32
}

// Dropzone takes dropped file paths; its border wakes; cue Drop.
func Dropzone(label string, paths *[]string, o DropzoneOptions) ui.Element {
	c := ui.Current()
	if label == "" || paths == nil {
		panic(fmt.Sprintf("files: Dropzone %q needs a label and paths", label))
	}
	def(&o.Prompt, "Drop files here")
	def(&o.Detail, "Files keep their full paths")
	def(&o.One, "%d file added")
	def(&o.Many, "%d files added")
	// 宿主仍拿着 *[]string，界面读的是它的镜像信号：丢进来的文件要能把计数那颗
	// 从「没有」点亮成「有」，而 1.0 的视图体只跑一轮，写切片本身推不动任何人。
	added := ptrSlice(paths, "paths")
	t := ui.Untrack(c.Theme)
	dimension("Dropzone", &o.Height, t.Space(36))
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Role(ui.RoleGroup).Label(label)
	// 拖入状态不再有逐帧轮询的 root.FileDragOver()：OnFileDragOver 把它写进信号，
	// over 跟着信号补间。底色与边框都读 over，拖进来才看得见那层唤醒。
	dragging := ui.NewSignal(false)
	root.OnFileDragOver(dragging.Set)
	over := ui.AnimateTo(func() float32 { return unit(dragging.Get()) }, ui.Snappy)
	// 混色一律用主题字段：s.Palette.* 是调色板里的引用，拿它做 Mix 会被当成黑色算。
	root.Style(s.Background(func() s.Color { return t.Surface.Mix(t.Accent.Alpha(0.08), over.Get()) }))
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := over.Peek()
		p.StrokeDashed(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, t.Border.Mix(t.Accent, k), t.Radius, 1+k)
	}))
	root.Children(func() {
		tile := ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
		// 起伏也不再是「元素上挂一个 loop」。ui.Loop 是一条会自己走相位的 Animated，
		// 抬升和缩放各绑一个读它的取值函数，图标才继续上下；ReduceMotion 下它停在 1，
		// 于是 1-2*abs(1-0.5) 归零，自动不bob。位移不能再写 s.Translate——那个件收死数，
		// 只有 s.X/s.Y/s.ScaleX 这类属性接受函数，绑得住后续的变化。
		bob := ui.Loop(900*time.Millisecond, ui.EaseInOut)
		lift := func() float32 {
			o := over.Get()
			if o <= 0 {
				return 0
			}
			return o * (1 - 2*abs(bob.Get()-0.5))
		}
		tile.Style(s.Y(func() float32 { return -t.Space(1) * lift() }),
			s.ScaleX(func() float32 { return 1 + 0.08*over.Get() }),
			s.ScaleY(func() float32 { return 1 + 0.08*over.Get() }))
		tile.Children(func() { ui.Icon(icon.Must("cloud-upload")).Style(s.Width(20), s.Height(20)) })
		ui.Text(o.Prompt).Style(s.FontWeight(s.Bold))
		kit.Muted(o.Detail).Style(s.FontSize(t.Rem(0.8)))
		// 计数那颗是「有文件才出现」的分支，所以整块交给 ui.Show；数字本身再绑一次
		// 取值函数，因为分支只在真假切换时重建，从 1 个变 2 个时它不会重跑。
		ui.Show(func() bool { return len(added.Get()) > 0 }, func() {
			kit.Chip(func() string {
				n := len(added.Get())
				format := o.Many
				if n == 1 {
					format = o.One
				}
				return fmt.Sprintf(format, n)
			}, s.Palette.Success).Key("count")
		})
	})
	root.OnFileDrop(func(dropped []string) { appendDrop(added, dropped) })
	return root
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// appendDrop 把丢进来的路径接在列表尾部。写的是信号而不是宿主切片：1.0 里
// root.SetChanged() 只通知元素自己的 OnChange，不再重渲染视图，计数因此永远不会
// 变——信号一改，绑着它的 ui.Show 与 Chip 才会跟上。
func appendDrop(paths *ui.Signal[[]string], dropped []string) {
	if len(dropped) == 0 {
		return
	}
	paths.Set(append(slices.Clone(paths.Get()), dropped...))
	sound.Play(sound.Drop)
	kit.Log("Dropzone", "dropped", "count", len(dropped))
}
