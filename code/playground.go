package code

import (
	"fmt"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// PlaygroundOptions tune a Playground.
type PlaygroundOptions struct {
	Run, Empty, Output string
	// Heights of the editor and output; zero gives defaults.
	Height, OutputHeight float32
}

// Playground is an editor, Run and output; cue Tap.
func Playground(label string, st *editor.State, output *string, onRun func(code string), o PlaygroundOptions) (root, run ui.Element) {
	c := ui.Current()
	if label == "" || st == nil || output == nil || onRun == nil {
		panic(fmt.Sprintf("code: Playground %q needs an editor, output and run callback", label))
	}
	def(&o.Run, "Run")
	def(&o.Empty, "Run to see output")
	def(&o.Output, "Output")
	size("Playground", &o.Height, t40()*1.6)
	size("Playground", &o.OutputHeight, t40())
	t := ui.Untrack(c.Theme)
	bg, fg := inversePair(t)
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// 输出归宿主：live 把宿主自己的写入搬进来，Run 之后的文字才会换。
	out := live(func() string { return *output })
	root.Children(func() {
		codeHeader(label, "", func() { run = action(o.Run, "play", true) })
		editor.View(st).Style(s.Height(o.Height), s.Width(s.Fill))
		watchEditor(st, "Playground")
		ui.Column().Style(s.Width(s.Fill), s.Height(o.OutputHeight), s.Background(bg), s.TextColor(fg), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Text(o.Output).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(fg.Alpha(0.6)))
			})
			// 空态与输出两支只在有没有输出时切换，内容由 DynamicOn 按文本重建；
			// 条件必须 Get 才订阅得上，Peek 的话 signal 变了也没人叫它重选。
			ui.Show(func() bool { return out.Get() == "" }, func() {
				ui.Text(o.Empty).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(fg.Alpha(0.5)), s.Padding(t.Space(2), t.Space(3)))
			}, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Padding(t.Space(2), t.Space(3))).Children(func() {
					ui.DynamicOn(out.Get, func(text string) {
						// Keyed by output: a new run fades in.
						line := ui.Text(text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(fg)).Key(text)
						kit.Arrive(line, s.Transform{Y: t.Space(1)}, 0)
					})
				})
			})
		}).Key("output").Key("view")

	})
	run.OnClick(func() {
		src := st.Buffer.String()
		sound.Play(sound.Tap)
		kit.Log("Playground", "run", "runes", utf8.RuneCountInString(src))
		onRun(src)
	})
	return root, run
}
