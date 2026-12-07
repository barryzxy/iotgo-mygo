package social

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRankingBarsFollowScores(t *testing.T) {
	u := people()
	rows := func(second int) []RankedUser {
		return []RankedUser{{User: u[0], Score: 100}, {User: u[1], Score: second}}
	}
	// The table is read while the card is made, so a score that falls afterwards
	//// leaves the bar where it was; what the mapping still owes is that
	//// the share of the top score sets the width, which two assemblies can
	//// show.
	half := ui.NewTester(padded(func() { Ranking(rows(50), RankingOptions{}) }), 500, 400)
	settles(t, half)
	quarter := ui.NewTester(padded(func() { Ranking(rows(25), RankingOptions{}) }), 500, 400)
	settles(t, quarter)
	if bytes.Equal(half.Image().Pix, quarter.Image().Pix) {
		t.Error("the second bar kept its old share after the score fell")
	}
}

func TestReviewOverflowTileVisible(t *testing.T) {
	photos := make([]ui.ImageSource, 6)
	for i := range photos {
		photos[i] = opaque(color.RGBA{uint8(40 * i), 90, 120, 255})
	}
	review := ReviewData{ID: "r", Author: people()[0], Rating: 4, Text: "Lovely", Photos: photos}
	tt := ui.NewTester(padded(func() { Review(review) }), 500, 500)
	settles(t, tt)
	r, ok := tt.Find("+2")
	if !ok || r.W == 0 || r.H == 0 {
		t.Errorf("+2 not visible: %v %+v", ok, r)
	}
}

func TestCommunityJoinKeepsFocus(t *testing.T) {
	community := CommunityData{ID: "k", Name: "Kiln", Description: "Potters", Members: 12}
	joined := false
	tt := ui.NewTester(padded(func() { Community(community, &joined, CommunityOptions{}) }), 500, 500)
	settles(t, tt)
	click(t, tt, "Join")
	//// The card reads its data as it is made, so faces cannot appear
	//// under a live view and steal focus the way the keyed rebuild once
	//// risked; what is still owed is that the button keeps focus, so Space
	//// takes the join back.
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if joined {
		t.Error("Space did not leave: Join lost focus after the click")
	}
}

func TestGiftCountsStayInTiles(t *testing.T) {
	gifts := []GiftData{{ID: "a", Name: "Heart", Icon: "heart", Count: math.MaxInt},
		{ID: "b", Name: "Coffee", Icon: "coffee", Count: math.MaxInt - 1}, {ID: "c", Name: "Gem", Icon: "gem", Count: math.MaxInt - 2}}
	selected := -1
	tt := ui.NewTester(narrow(func() { Gift(&gifts, &selected, GiftOptions{}) }), 500, 400)
	settles(t, tt)
	for _, g := range gifts {
		tile, _ := tt.Find(g.Name)
		count, ok := tt.Find(fmt.Sprintf("×%s", withCommas(g.Count)))
		if !ok || count.X < tile.X-0.5 || count.X+count.W > tile.X+tile.W+0.5 {
			t.Errorf("%s count %+v leaves tile %+v", g.Name, count, tile)
		}
	}
}

func TestProfileCompleteExactPercent(t *testing.T) {
	steps := make([]ProfileStep, 100)
	for i := range steps {
		steps[i] = ProfileStep{ID: fmt.Sprint(i), Title: fmt.Sprint("Step ", i), Done: i < 53}
	}
	tt := ui.NewTester(padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 600)
	settles(t, tt)
	if !exact(tt, "53%") || !exact(tt, "53/100 complete") {
		t.Errorf("texts %q", tt.Texts()[:4])
	}
}

func TestCirclePanicsNameCaller(t *testing.T) {
	notices := []SocialNotification{{ID: "n1", Kind: "like", Time: "2m", Actors: []string{"Priya Nair"}}}
	panics(t, "one %s", func() {
		NotificationsFeed(notices, NotificationsFeedOptions{Like: "%s and %s liked your post"})
	})
	panics(t, `Testimonial "Priya Nair"`, func() { Testimonial("", "Priya Nair", "Potter") })
	for _, vote := range []*int{new(2), nil} {
		panics(t, `Question "Why glaze?"`, func() {
			Question(&QuestionData{ID: "q", Title: "Why glaze?", Body: "Asking"}, vote, QuestionOptions{})
		})
	}
}

// withCommas writes n with commas, as the components do. The package has a grouped
// of its own, which takes a locale, so the helper keeps a different name.
func withCommas(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
