package data

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Dir is a folder, its count and subfolders.
type Dir struct {
	Name     string
	Count    int
	Children []Dir
}

// DirTreeOptions tune a DirTree.
type DirTreeOptions struct {
	// Expand names an arrow; it takes the name.
	Expand string
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// DirTree is a folder tree; paths join with "/". It is a Tree whose rows
// are all folders, named apart because asking "which folder" is one
// question and asking "which entry" another. The paths it hands back are
// built from the names it was given.
func DirTree(label string, dirs []Dir, open *ui.Selection[string], chosen *string, o DirTreeOptions) ui.Element {
	if label == "" || len(dirs) == 0 || open == nil || chosen == nil {
		panic(fmt.Sprintf("data: DirTree %q needs folders, open folders and a choice", label))
	}
	def(&o.Expand, "Expand %s")
	// KeepAccent because a chosen folder is the answer to the question this
	// control exists for: a dialog that loses the keys to a name field must
	// still show which folder was picked.
	return Tree(label, dirItems(dirs, "", label), open, chosen, TreeOptions{Expand: o.Expand, KeepAccent: true})
}

// dirItems turns one level of folders into Tree rows, naming each by the
// path it stands at. A Tree takes its keys from the host and builds none.
// So the path is assembled here: it is what DirTree has always handed back.
func dirItems(dirs []Dir, at, label string) []Item {
	var names []string
	for _, d := range dirs {
		if d.Count < 0 {
			panic(fmt.Sprintf("data: DirTree %q counts must not be negative", label))
		}
		names = append(names, d.Name)
	}
	named("DirTree", label, names)
	items := make([]Item, 0, len(dirs))
	for _, d := range dirs {
		path := at + d.Name
		items = append(items, Item{
			Key:       path,
			Name:      d.Name,
			Folder:    true,
			Count:     d.Count,
			ShowCount: true,
			Children:  dirItems(d.Children, path+"/", label),
		})
	}
	return items
}
