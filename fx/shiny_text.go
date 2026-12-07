package fx

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// shine lifts Base to Glint in a band at At.
var shine = shader.MustCompile(`package main

var Base vec4
var Glint vec4
var At float

func Fragment(dst vec4, pos vec2) vec4 {
	x := pos.x / rectSize().x
	c := mix(Base, Glint, smoothstep(0.15, 0, abs(x-At)))
	return vec4(c.rgb*c.a, c.a)
}
`)

// ShinyText passes a sheen over muted text in a loop.
func ShinyText(text string) ui.Element {
	s := headline(text)

	e := filled(s)
	start := mounted()
	// uniform 每帧不同，所以 Options 建在 Draw 回调里（docs/ui/shaders.md）：在只运行一次的
	// 组件体里建一次，会把这条 sheen 钉死在挂载的那一帧上。
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		at := -0.2 + 1.4*phase(p, start, 2500*time.Millisecond)
		o := shader.Options{Uniforms: map[string]any{"Base": style.Palette.TextMuted, "Glint": style.Palette.Text, "At": at}}
		shine.Fill(p, r, o, func() { p.RichText(r.X, r.Y, 0, s) })
	})
}
