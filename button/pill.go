package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pill is a fully rounded solid button.
func Pill(label string) ui.Element {
	return Solid(label).Style(s.Radius(999))
}
