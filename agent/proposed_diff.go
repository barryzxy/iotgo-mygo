package agent

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProposedDiffOptions name the buttons and outcomes.
type ProposedDiffOptions struct {
	Apply, Reject, Applied, Rejected string
}

// ProposedDiff shows a diff with Apply and Reject.
func ProposedDiff(path, diff string, decision *Decision, o ProposedDiffOptions) (root, apply, reject ui.Element) {
	c := ui.Current()
	if path == "" || diff == "" || decision == nil || *decision > Denied {
		panic(fmt.Sprintf("agent: ProposedDiff %q needs a path, a diff and a decision", path))
	}
	def(&o.Apply, "Apply")
	def(&o.Reject, "Reject")
	def(&o.Applied, "Applied")
	def(&o.Rejected, "Rejected")
	lines := strings.Split(strings.TrimRight(diff, "\n"), "\n")
	kinds := diffKinds(lines)
	added, removed := 0, 0
	for _, k := range kinds {
		switch k {
		case '+':
			added++
		case '-':
			removed++
		}
	}
	t := ui.Untrack(c.Theme)
	dgen := extGen(func() Decision { return *decision })
	root = kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(path)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("file-code")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(path).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric("+"+strconv.Itoa(added)).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Success))
			kit.Numeric("−"+strconv.Itoa(removed)).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger))
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			for i, line := range lines {
				bg, ink := s.Color{}, s.Palette.TextMuted
				switch kinds[i] {
				case '+':
					bg, ink = s.Palette.Success.Alpha(0.1), s.Palette.Text
				case '-':
					bg, ink = s.Palette.Danger.Alpha(0.1), s.Palette.Text
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(0, t.Space(3)), s.Background(bg)).Children(func() {
					kit.Numeric(strconv.Itoa(i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(5)), s.NoShrink(true))
					ui.Text(line).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.Grow(1), s.MinWidth(0))
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.End), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.DynamicOn(dgen.Get, func(int) {
				if *decision != Undecided {
					text, glyph, ink := o.Applied, "circle-check", s.Palette.Success
					if *decision == Denied {
						text, glyph, ink = o.Rejected, "circle-x", s.Palette.Danger
					}
					done := ui.Row().Key(*decision).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink))
					kit.Arrive(done, s.Transform{Y: t.Space(1)}, 0).Children(func() {
						ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						ui.Text(text).Style(s.FontWeight(s.Bold))
					})
					return
				}
				reject = kit.Press(ui.ButtonBase().Label(o.Reject).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
				rejectHot := wireHover(reject)
				reject.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(rejectHot.Get())) }, ui.Snappy).Get)).
					Children(func() { ui.Text(o.Reject).Style(s.NoShrink(true)) })
				apply = kit.Press(ui.ButtonBase().Label(o.Apply).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(t.Radius)))
				applyHot := wireHover(apply)
				apply.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(applyHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() { ui.Text(o.Apply).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
				apply.OnClick(func() {
					*decision = Allowed
					bumpList(dgen)
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("ProposedDiff", "applied", "added", added, "removed", removed)
				})
				reject.OnClick(func() {
					*decision = Denied
					bumpList(dgen)
					root.SetChanged()
					sound.Play(sound.Close)
					kit.Log("ProposedDiff", "rejected")
				})
			})
		})
	})
	return root, apply, reject
}

// diffKinds marks added and removed lines; file headers stay plain.
func diffKinds(lines []string) []byte {
	out, inHunk := make([]byte, len(lines)), false
	for i, l := range lines {
		out[i] = ' '
		switch {
		case strings.HasPrefix(l, "@@"):
			inHunk = true
		case !inHunk && (strings.HasPrefix(l, "+++") || strings.HasPrefix(l, "---")):
		case strings.HasPrefix(l, "+"):
			out[i] = '+'
		case strings.HasPrefix(l, "-"):
			out[i] = '-'
		}
	}
	return out
}
