package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 说明：triggerInput inserts a chosen item after its trigger。
func triggerInput(label string, value *string, items []string, trigger byte, component string) ui.Element {
	c := ui.Current()
	if value == nil || len(items) == 0 {
		panic("input: " + component + " needs a value and items")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	dismissed := ui.NewSignal[string]("")
	// mentionToken is the trigger token under the 光标, "" when the 插入符 is。
	// 说明：not writing one。
	mentionToken := func(text string) (token string, start int) {
		start = strings.LastIndexByte(text, trigger)
		if start < 0 || strings.ContainsAny(text[start+1:], " \n") {
			return "", 0
		}
		return text[start:], start
	}
	mentionMatches := func(text string) []string {
		token, _ := mentionToken(text)
		if token == "" {
			return nil
		}
		query := strings.ToLower(token[1:])
		var matches []string
		for _, item := range items {
			if query == "" || strings.Contains(strings.ToLower(item), query) {
				matches = append(matches, item)
			}
		}
		return matches
	}
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value)
		in.Label(label)
		in.Placeholder(label)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, nil)
		// Whether a mention is being written is state 字段 moves, so the。
		// 弹出 打开 from a 监视 on its text and not from the 视图 body,。
		// which 运行once。
		ui.Watch(func() string { token, _ := mentionToken(sig_value.Get()); return token }, func(token, before string) {
			if token == "" {
				open.Set(false)
				dismissed.Set("")
				return
			}
			if token != before {
				dismissed.Set("")
			}
			if len(mentionMatches(sig_value.Get())) > 0 && dismissed.Peek() != token {
				open.Set(true)
			}
		})
		// 说明：A dismissal of the popup without a choice must not reopen for the very。
		// 说明：same token。
		ui.Watch(open.Get, func(on, was bool) {
			if !on && was {
				token, _ := mentionToken(sig_value.Get())
				dismissed.Set(token)
			}
		})
		ui.Popover(in.Element, open, func(panel ui.Element) {
			ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
				ui.For(func() []string { return mentionMatches(sig_value.Get()) }, func(item string) string { return item }, func(item string) {
					row := ui.Button(item)
					row.Style(s.Width(s.Fill), s.Justify(s.Start))
					kit.Click(row, sound.Select, func() {
						text := sig_value.Get()
						_, start := mentionToken(text)
						sig_value.Set(text[:start] + string(trigger) + item + " ")
						open.Set(false)
						root.SetChanged()
						kit.Log(component, "selected", "item", item)
					})
				})
			})
		})
	})
}

// MentionInput 打开@ suggestions and inserts a mention。
func MentionInput(label string, value *string, people []string) ui.Element {
	return triggerInput(label, value, people, '@', "MentionInput")
}
