// Package brand embeds AI provider logos.
package brand

import (
	"embed"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed svg
var files embed.FS

// Brand names a provider and its docs.
type Brand struct {
	ID, Name, Docs string
}

// Known lists providers hosts may drop SVGs for.
var Known = []Brand{
	{"openai", "OpenAI", "https://platform.openai.com"},
	{"anthropic", "Anthropic", "https://docs.anthropic.com"},
	{"google", "Google Gemini", "https://ai.google.dev"},
	{"mistral", "Mistral", "https://docs.mistral.ai"},
	{"deepseek", "DeepSeek", "https://api-docs.deepseek.com"},
}

var (
	mu    sync.Mutex
	cache = map[string]*ui.SVG{}
	names = list()
)

// list returns the embedded svg ids, lowercased and sorted.
func list() []string {
	var out []string
	fs.WalkDir(files, "svg", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".svg") {
			out = append(out, strings.ToLower(strings.TrimSuffix(path.Base(p), ".svg")))
		}
		return err
	})
	slices.Sort(out)
	return out
}

// Names lists every bundled provider id.
func Names() []string {
	return slices.Clone(names)
}

// Has reports whether a logo is bundled for id.
func Has(id string) bool {
	_, ok := slices.BinarySearch(names, strings.ToLower(id))
	return ok
}

// Get parses the logo for id, or nil when absent.
func Get(id string) *ui.SVG {
	key := strings.ToLower(id)
	if !Has(key) {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	if s, ok := cache[key]; ok {
		return s
	}
	data, err := files.ReadFile("svg/" + key + ".svg")
	if err != nil {
		panic(err)
	}
	s := ui.MustParseSVG(data)
	cache[key] = s
	return s
}

// Lookup returns the metadata recorded for id.
func Lookup(id string) (Brand, bool) {
	for _, b := range Known {
		if b.ID == id {
			return b, true
		}
	}
	return Brand{}, false
}
