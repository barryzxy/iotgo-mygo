package devtools

import (
	"fmt"
	"hash/fnv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Frame is one stack frame with its sample count.
type Frame struct {
	Name     string
	Value    int64
	Children []Frame
}

// FlameGraphOptions word the panel; Share takes name and percent.
type FlameGraphOptions struct{ Title, Samples, Share string }

// FlameGraph stacks frames by width; picks a name; cue Select.
func FlameGraph(root Frame, selected *string, o FlameGraphOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("devtools: FlameGraph needs a selection")
	}
	check(root)
	def(&o.Title, "CPU profile")
	def(&o.Samples, "%d samples")
	def(&o.Share, "%s · %.1f%% of samples")
	t := ui.Untrack(c.Theme)
	// 选中项照宿主指针镜像成信号：点哪帧由信号改，高亮与份额跟着它重建。
	sel := ptrString(selected)
	box := card().Role(ui.RoleGroup)
	choose := func(name string) {
		if sel.Peek() == name {
			return
		}
		sel.Set(name)
		box.SetChanged()
		sound.Play(sound.Select)
		kit.Log("FlameGraph", "selected")
	}
	box.Children(func() {
		kit.CardHead("flame", o.Title, func() { kit.Chip(fmt.Sprintf(o.Samples, root.Value), s.Palette.Accent) })
		// 选中的帧与份额都读信号：整棵树随选择重建。
		ui.Dynamic(func() {
			name := sel.Get()
			ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3))).Children(func() { flame(root, 0, name, choose) })
			if name == "" {
				return
			}
			var total int64
			sum(root, name, &total)
			share := float64(total) / float64(root.Value) * 100
			kit.Arrive(kit.Muted(fmt.Sprintf(o.Share, name, share)).Style(s.FontSize(t.Rem(0.78)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))), s.Transform{}, 0).Key(name)
		})
	})
	return box
}

// flame draws f over its children, sized by value.
func flame(f Frame, depth int, selected string, choose func(string)) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h := fnv.New32a()
	h.Write([]byte(f.Name))
	ink := t.Warning.Mix(t.Danger, float32(h.Sum32()%100)/100*0.7)
	on := f.Name == selected
	return ui.Column().Style(s.Grow(float32(f.Value)), s.Basis(0), s.MinWidth(0)).Children(func() {
		b := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(t.Space(6)), s.Padding(0, t.Space(1)), s.Radius(t.Radius*0.4), s.BorderWidth(1), s.BorderColor(s.Palette.
			Background)).Checked(on))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return ink.Alpha(0.3).Mix(ink.Alpha(0.5), unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.45), unit(on))
		}, ui.Snappy).Get))
		kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(depth)*60*time.Millisecond)
		b.Children(func() {
			ui.Text(f.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.65)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		})
		b.OnClick(func() { choose(f.Name) })
		if len(f.Children) == 0 {
			return
		}
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			rest := f.Value
			seen := map[string]int{}
			for _, k := range f.Children {
				// 同名兄弟按出现次序分 key：下一层重复的名字各占一格。
				flame(k, depth+1, selected, choose).Key(fmt.Sprintf("%q#%d", k.Name, seen[k.Name]))
				seen[k.Name]++
				rest -= k.Value
			}
			if rest > 0 {
				ui.Box().Style(s.Grow(float32(rest)), s.Basis(0)).Key("rest")
			}
		})
	})
}

// check panics on frames that cannot be drawn.
func check(f Frame) {
	if f.Name == "" || f.Value <= 0 {
		panic(fmt.Sprintf("devtools: FlameGraph frame %q needs a name and a positive value", f.Name))
	}
	var kids int64
	for _, k := range f.Children {
		check(k)
		kids += k.Value
		if kids > f.Value || kids < 0 {
			panic(fmt.Sprintf("devtools: FlameGraph frame %q has children over its value", f.Name))
		}
	}
}

// sum adds the samples of every frame named name, once per path.
func sum(f Frame, name string, total *int64) int64 {
	var got int64
	var walk func(Frame)
	walk = func(n Frame) {
		if n.Name == name {
			got += n.Value
			return
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(f)
	*total = got
	return got
}
