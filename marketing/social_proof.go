package marketing

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Face is one customer avatar.
type Face struct {
	Name  string
	Photo *ui.Bitmap
}

// SocialProofOptions: Text takes the count, zero Rating hides stars.
type SocialProofOptions struct {
	Text   string
	Rating float64
}

// SocialProof is overlapping avatars and a loved-by count.
func SocialProof(faces []Face, count int, o SocialProofOptions) ui.Element {
	c := ui.Current()
	def(&o.Text, "Loved by %s studios")
	if len(faces) == 0 || len(faces) > 8 || count < len(faces) || !(o.Rating >= 0 && o.Rating <= 5) || math.IsNaN(o.Rating) {
		panic(fmt.Sprintf("marketing: SocialProof needs 1 to 8 faces, a count of at least %d and a rating of 0 to 5", len(faces)))
	}
	names := make([]string, len(faces))
	for i, f := range faces {
		names[i] = f.Name
	}
	unique("SocialProof", names)
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
			for i, f := range faces {
				a := avatar(f.Name, f.Photo, 9).Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background)).Key(strconv.Quote(f.Name))
				if i > 0 {
					a.Style(s.MarginStart(-t.Space(2.5)))
				}
				kit.Arrive(a, s.Transform{Scale: 0.5}, time.Duration(i)*70*time.Millisecond)
			}
		})
		ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			if o.Rating > 0 {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					rating(o.Rating, 14)
					ui.Text(decimal(o.Rating, 1)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			}
			kit.Muted(fmt.Sprintf(o.Text, number(count))).Style(s.FontSize(t.Rem(0.84)), s.NoShrink(true), s.MaxWidth(t.Space(70)), s.Wrap(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
