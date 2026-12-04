// Package flag embeds country flags and metadata.
package flag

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

// Country holds ISO data for one flag.
type Country struct {
	Code, Name, Region string
}

// Countries lists flags hosts may drop SVGs for.
var Countries = []Country{
	{"CN", "China", "Asia"},
	{"US", "United States", "Americas"},
	{"JP", "Japan", "Asia"},
	{"DE", "Germany", "Europe"},
	{"GB", "United Kingdom", "Europe"},
	{"FR", "France", "Europe"},
	{"IT", "Italy", "Europe"},
	{"ES", "Spain", "Europe"},
	{"RU", "Russia", "Europe"},
	{"BR", "Brazil", "Americas"},
	{"IN", "India", "Asia"},
	{"AU", "Australia", "Oceania"},
	{"CA", "Canada", "Americas"},
	{"KR", "South Korea", "Asia"},
	{"SG", "Singapore", "Asia"},
	{"AE", "United Arab Emirates", "Asia"},
}

var (
	mu    sync.Mutex
	cache = map[string]*ui.SVG{}
	names = list()
)

// list returns the embedded svg codes, lowercased and sorted.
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

// Names lists every bundled country code.
func Names() []string {
	return slices.Clone(names)
}

// Has reports whether a flag is bundled for code.
func Has(code string) bool {
	_, ok := slices.BinarySearch(names, strings.ToLower(code))
	return ok
}

// Get parses the flag for code, or nil when absent.
func Get(code string) *ui.SVG {
	key := strings.ToLower(code)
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

// Lookup returns the metadata recorded for code.
func Lookup(code string) (Country, bool) {
	for _, ct := range Countries {
		if ct.Code == code {
			return ct, true
		}
	}
	return Country{}, false
}

// CodeByName maps a country name to its ISO code.
func CodeByName(name string) (string, bool) {
	for _, ct := range Countries {
		if ct.Name == name {
			return ct.Code, true
		}
	}
	return "", false
}
