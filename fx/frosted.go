package fx

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// frost tints the blurred backdrop by Tint.
var frost = shader.MustCompile(`package main

var Tint vec4

func Fragment(dst vec4, pos vec2) vec4 {
	b := backdropSample(pos)
	return mix(b, vec4(Tint.rgb, 1), Tint.a)
}
`)

// Frosted is a panel that blurs what lies behind it.
func Frosted(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: Frosted needs content")
	}
	t := ui.Untrack(c.Theme)
	o := shader.Options{BackdropBlur: t.Space(3), Radius: t.Radius, Uniforms: map[string]any{"Tint": s.Palette.Surface.Alpha(0.6)}}
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Draw(func(p *ui.Painter, r ui.Rect) { frost.Draw(p, r, o) })
	return kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(content)
}
