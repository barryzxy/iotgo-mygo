package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// field colors Cell-sized cells A, B, C by three sines.
var field = shader.MustCompile(`package main

var A vec4
var B vec4
var C vec4
var T float
var Cell float

func Fragment(dst vec4, pos vec2) vec4 {
	u := (floor(pos/Cell) + 0.5) * Cell / rectSize()
	v := sin(6.2832*(1.5*u.x+T)) + sin(6.2832*(2*u.y-T)) + sin(6.2832*(u.x+u.y+2*T))
	f := v/6 + 0.5
	c := mix(mix(A, B, smoothstep(0, 0.5, f)), C, smoothstep(0.5, 1, f))
	return vec4(c.rgb*c.a, c.a)
}
`)

// Plasma colors cells by moving sine fields behind content.
func Plasma(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	mute := func(col s.Color) s.Color { return col.Mix(t.Surface, 0.55) }
	start := mounted()
	// T 是每帧的相位，Options 因此建在 Draw 回调里（docs/ui/shaders.md）。
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		o := shader.Options{Radius: t.Radius, Uniforms: map[string]any{"A": mute(s.Palette.Accent), "B": mute(s.Palette.Success),
			"C": mute(s.Palette.Warning), "T": phase(p, start, 10*time.Second), "Cell": t.Space(2)}}
		field.Draw(p, r, o)
	}).Children(content)
}
