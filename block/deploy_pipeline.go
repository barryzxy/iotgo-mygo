package block

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/devtools"
	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stage 是流水线上的一段：叫什么、往哪个环境发、走到哪、花了多久。
// Run 留空即还没跑完，那一格就不显用时。
type Stage struct {
	Name  string
	Env   devtools.Stage
	State devtools.StepState
	Run   time.Duration
	Note  string
}

// DeployPipelineOptions 是文案。States 与 Envs 给四种状态和四个环境命名。
type DeployPipelineOptions struct {
	Title string
	// Total 跟在合计用时后面，吃一个时长。
	Total string
	// States 依次是 Pending、Running、Done、Failed。
	States [4]string
	// Envs 依次是 Development、Preview、Staging、Production。
	Envs [4]string
}

// DeployPipeline 是一条部署流水线：顶上一步一条连接线，底下一行一段，
// 每行带环境徽章与用时。点一行就把那一段的下标写回宿主的 selected；
// 步骤条因此跟着挪，因为它读的就是同一个数。
func DeployPipeline(stages []Stage, selected *int, o DeployPipelineOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("block: DeployPipeline needs a selection")
	}
	if len(stages) == 0 {
		panic("block: DeployPipeline needs stages")
	}
	if *selected < 0 || *selected >= len(stages) {
		panic(fmt.Sprintf("block: DeployPipeline stage %d of %d", *selected, len(stages)))
	}
	def(&o.Title, "Deploy pipeline")
	def(&o.Total, "%s in total")
	for i, name := range [...]string{"Pending", "Running", "Passed", "Failed"} {
		def(&o.States[i], name)
	}
	t := ui.Untrack(c.Theme)
	picked := host(selected)
	names, whole := make([]string, len(stages)), time.Duration(0)
	for i, st := range stages {
		if st.Name == "" || st.Env > devtools.StageProduction || st.State > devtools.StepFailed {
			panic(fmt.Sprintf("block: DeployPipeline stage %d needs a name and known marks", i))
		}
		names[i] = st.Name
		whole += st.Run
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if whole > 0 {
				kit.Muted(fmt.Sprintf(o.Total, spent(whole))).Style(s.NoShrink(true), s.FontSize(t.Rem(0.75)))
			}
		})
		// Children 的体只跑装配那一轮，所以把步骤条包在一座岛上：宿主的 selected
		// 一换，连线与圆点才跟着重做（那一下入场的弹跳也是）。用 DynamicOn 而不是
		// Dynamic——步骤条自己还要读量尺与光标，那些一并被追上去就会重做个不停。
		ui.DynamicOn(picked.Get, func(here int) {
			form.StepHeader(names, here)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleList).Label(o.Title).Children(func() {
			for i, st := range stages {
				pipelineRow(st, i, picked, o)
			}
		})
	})
	return root
}

// pipelineRow 画一段：状态记号、名字、一句备注、环境徽章、用时。整行可点。
func pipelineRow(st Stage, i int, picked *ui.Signal[int], o DeployPipelineOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	glyph, ink, said := "circle-dashed", s.Palette.TextMuted, o.States[devtools.StepPending]
	switch st.State {
	case devtools.StepRunning:
		glyph, ink, said = "loader-circle", s.Palette.Accent, o.States[devtools.StepRunning]
	case devtools.StepDone:
		glyph, ink, said = "circle-check", s.Palette.Success, o.States[devtools.StepDone]
	case devtools.StepFailed:
		glyph, ink, said = "circle-x", s.Palette.Danger, o.States[devtools.StepFailed]
	}
	// 选中那一格垫一层 Hover 色：底色走绑定，所以点一下只有颜色动，行不被重做。
	face := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Radius(t.Radius), s.Padding(t.Space(1), t.Space(1.5)), s.Cursor(s.CursorPointer))
	face.Style(s.Background(func() s.Color {
		if picked.Get() == i {
			return s.Palette.SurfaceHover
		}
		return s.Palette.Surface
	}))
	row := kit.Press(face)
	row = row.Focusable().Label(st.Name).Tooltip(said)
	row.OnClick(func() { picked.Set(i) })
	row.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(ink), s.NoShrink(true))
		ui.Text(st.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.SingleLine(true))
		if st.Note != "" {
			kit.Muted(st.Note).Style(s.Grow(1), s.MinWidth(0), s.FontSize(t.Rem(0.75)), s.SingleLine(true))
		} else {
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
		}
		devtools.EnvBadge(st.Env, devtools.EnvBadgeOptions{Stages: o.Envs})
		if st.Run > 0 {
			kit.Numeric(spent(st.Run)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
		}
	})
}
