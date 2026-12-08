package diagram

import (
	"errors"
	"fmt"
	"strconv"

	pele "github.com/Broderick-Westrope/pele-go"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MermaidOptions tune a Mermaid.
type MermaidOptions struct {
	// Label names the diagram; empty takes the source's title.
	Label string
	// Failed heads the error box; empty is English.
	Failed string
}

// inputs are what a scene is made from.
type inputs struct {
	source, font string
	pal          palette
	size         float32
}

// drawn is a scene, or its error, and their inputs.
type drawn struct {
	in  inputs
	sc  *scene
	err error
}

// Mermaid draws Mermaid source in theme colors, shrunk to fit.
func Mermaid(source string, o MermaidOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill))
	cache := ui.NewMemoFunc(func() drawn {
		t := c.Theme()
		in := inputs{source: source, font: t.Font, pal: themed(t), size: t.Rem(1)}
		sc, err := render(source, in.pal, in.size, in.font)
		d := drawn{in: in, sc: sc, err: err}
		report(&d, len(source))
		return d
	}, func(a, b drawn) bool { return a.in == b.in })
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root.Children(func() {
		ui.DynamicOn(func() string {
			t := c.Theme()
			p := c.Preferences()
			return source + "|" + strconv.FormatBool(t.Dark) + "|" + strconv.FormatFloat(float64(p.TextScale), 'g', -1, 32)
		}, func(string) {
			// 换页由上面那个 key 决定：这一轮里 memo 已经算好，体内 peek 就够。
			d := cache.Peek()
			if d.err != nil {
				failed(d.err, o.Failed)
				return
			}
			sc := d.sc
			label := o.Label
			if label == "" {
				label = sc.title
			}
			if label == "" {
				label = "Diagram"
			}
			// TODO(mygo 1.0): .MaxWidth(sc.w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .AspectRatio(sc.w / sc.h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.AspectRatio(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(s.Fill), s.MaxWidth(sc.w), s.AspectRatio(sc.w/sc.h)).Role(ui.RoleImage).Label(label).
				Draw(kit.Inside(0, sc.paint))
		})
	}), s.Transform{Y: 6}, 0)
}

// themed maps Pele's tokens to the theme.
func themed(t *ui.Theme) palette {
	return palette{bg: t.Background, fg: t.Text, muted: t.TextMuted, line: t.Text, surface: t.Surface,
		alt: t.SurfaceHover, border: t.Border, accent: t.Accent, critical: t.Danger, radius: t.Radius,
		series: [8]s.Color{t.Accent, t.Success, t.Warning, t.Danger, t.Accent.Mix(t.Success, 0.5),
			t.Warning.Mix(t.Danger, 0.5), t.Accent.Mix(t.Danger, 0.5), t.TextMuted}}
}

// report logs one render, never the source.
func report(d *drawn, bytes int) {
	var pe *pele.Error
	switch {
	case d.err == nil:
		kit.Log("Mermaid", "drew", "bytes", bytes, "runs", len(d.sc.runs), "width", d.sc.w, "height", d.sc.h)
	case errors.As(d.err, &pe):
		kit.Log("Mermaid", "failed", "bytes", bytes, "code", pe.Code, "line", pe.Line, "column", pe.Column)
	default:
		kit.Log("Mermaid", "failed", "bytes", bytes, "code", "walk")
	}
}

// failed shows the error; Pele's gets its line and column.
func failed(err error, title string) {
	if title == "" {
		title = "Diagram failed"
	}
	body := err.Error()
	var pe *pele.Error
	if errors.As(err, &pe) && pe.Line > 0 {
		body = fmt.Sprintf("%d:%d %s", pe.Line, pe.Column, body)
	}
	feedback.Alert(feedback.ToneDanger, title, body)
}

// halo is where an outlined text's stroke is stamped.
var halo = [8][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-0.7, -0.7}, {0.7, -0.7}, {-0.7, 0.7}, {0.7, 0.7}}

// paint draws the scene scaled to r's width.
func (sc *scene) paint(p *ui.Painter, r ui.Rect) {
	k := r.W / sc.w
	view := ui.Scaling(k, k).Then(ui.Translation(r.X, r.Y))
	for _, run := range sc.runs {
		p.Transform(run.t.Then(view).Around(0, 0), func() {
			for _, m := range run.marks {
				switch {
				case len(m.spans) > 0 && m.halo > 0:
					l := ui.ShapeRichText(m.spans, s.Of(), 0)
					for _, at := range halo {
						p.Text(l, m.x+at[0]*m.halo, m.y+at[1]*m.halo, m.fill)
					}
				case len(m.spans) > 0:
					p.Text(ui.ShapeRichText(m.spans, s.Of(), 0), m.x, m.y, m.fill)
				default:
					if m.fill.A > 0 {
						p.FillPath(m.path, m.fill)
					}
					if m.stroke.A > 0 {
						p.StrokePath(m.path, m.width, m.stroke)
					}
				}
			}
		})
	}
}
