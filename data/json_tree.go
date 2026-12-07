package data

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONTreeOptions tune a JSONTree.
type JSONTreeOptions struct {
	// Expand names an arrow; it takes the key.
	Expand string
}

// pointer escapes a key as a JSON Pointer token.
var pointer = strings.NewReplacer("~", "~0", "/", "~1")

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// JSONTree shows decoded JSON colored by type; open holds pointers.
func JSONTree(label string, value any, open *ui.Selection[string], o JSONTreeOptions) ui.Element {
	c := ui.Current()
	if label == "" || open == nil {
		panic(fmt.Sprintf("data: JSONTree %q needs open paths", label))
	}
	def(&o.Expand, "Expand %s")
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleTree).Label(label)
	var node func(key string, v any, path string, depth int)
	node = func(key string, v any, path string, depth int) {
		var keys []string
		var at func(k string) any
		switch v := v.(type) {
		case map[string]any:
			for k := range v {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			at = func(k string) any { return v[k] }
		case []any:
			for i := range v {
				keys = append(keys, strconv.Itoa(i))
			}
			at = func(k string) any { i, _ := strconv.Atoi(k); return v[i] }
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(path)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			branch(root, "JSONTree", fmt.Sprintf(o.Expand, key), path, depth, at != nil, open, nil, func() {
				ui.Text(key).Style(s.FontWeight(s.Bold), s.SingleLine(true))
				shown, ink := scalar(t, v)
				if at != nil {
					shown, ink = fmt.Sprintf("{%d}", len(keys)), s.Palette.TextMuted
					if _, ok := v.([]any); ok {
						shown = fmt.Sprintf("[%d]", len(keys))
					}
				}
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(shown).Style(s.TextColor(ink), s.SingleLine(true))
			})
			if at != nil {
				kids(open.Has(path), func() {
					for _, k := range keys {
						node(k, at(k), path+"/"+pointer.Replace(k), depth+1)
					}
				})
			}
		})
	}
	root.Children(func() { node("$", value, "$", 0) })
	return root
}
