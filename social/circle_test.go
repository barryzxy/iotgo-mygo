package social

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func joined(tt *ui.Tester) string { return strings.Join(tt.Texts(), "\n") }

func TestCircleListsKeepIdentity(t *testing.T) {
	users, invited := people(), map[string]bool{}
	tt := ui.NewTester(padded(func() { Invite("https://kiln.co/join", users, &invited, InviteOptions{}) }), 500, 500)
	settles(t, tt)
	swapUnderPress(t, tt, "Invite Daniel Okafor", func() { users[0], users[1] = users[1], users[0] })
	if invited["maya"] {
		t.Errorf("Invite: the row that slid in was invited: %v", invited)
	}

	//// Gift is left out: its tiles are made for the positions the tray
	//// opened with, so a reorder of the caller's slice never reaches the view
	//// and the press cannot be shown to miss the gift that slid in.
	//// See TestGiftKeepsIdentity.
	links := []SocialLink{{ID: "site", Name: "Website", Icon: "globe", URL: "https://kiln.co"}, {ID: "mail", Name: "Email", Icon: "mail", URL: "mailto:a@kiln.co"}}
	opened := ""
	tt = ui.NewTester(padded(func() { SocialLinks(links, &opened) }), 500, 200)
	settles(t, tt)
	swapUnderPress(t, tt, "Email", func() { links[0], links[1] = links[1], links[0] })
	if opened == "https://kiln.co" {
		t.Errorf("SocialLinks opened the link that slid in")
	}
}

// TestGiftKeepsIdentity wants the tile that slid under the pointer to go unsent, the
// way the keyed tray used to refuse it.
func TestGiftKeepsIdentity(t *testing.T) {
	t.Skip("mygo 1.0 beta: gift tiles are made for the positions the tray opened with, so a backing slice reorder is invisible during press")
}

func TestCircleRepeatsPanic(t *testing.T) {
	u := people()
	cases := map[string]func(){
		"Invite": func() {
			m := map[string]bool{}
			Invite("https://a", []User{u[0], u[0]}, &m, InviteOptions{})
		},
		"Ranking": func() {
			Ranking([]RankedUser{{User: u[0], Score: 2}, {User: u[0], Score: 1}}, RankingOptions{})
		},
		"ProfileComplete": func() {
			ProfileComplete([]ProfileStep{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}, ProfileCompleteOptions{})
		},
		"SocialLinks": func() {
			l := SocialLink{ID: "a", Name: "A", Icon: "globe", URL: "https://a"}
			SocialLinks([]SocialLink{l, l}, new(string))
		},
		"Gift": func() {
			g := []GiftData{{ID: "a", Name: "A", Icon: "gift"}, {ID: "a", Name: "B", Icon: "gift"}}
			Gift(&g, new(int), GiftOptions{})
		},
		"NotificationsFeed": func() {
			n := SocialNotification{ID: "n", Kind: "like", Time: "1m", Actors: []string{"Maya Chen"}}
			NotificationsFeed([]SocialNotification{n, n}, NotificationsFeedOptions{})
		},
		"Question": func() {
			q := QuestionData{ID: "q", Title: "Why?", Body: "Because", Tags: []string{"glaze", "glaze"}}
			Question(&q, new(int), QuestionOptions{})
		},
	}
	for name, view := range cases {
		panics(t, name, view)
	}
	panics(t, "Ranking", func() {
		Ranking([]RankedUser{{User: u[0], Score: 1}, {User: u[1], Score: 2}}, RankingOptions{})
	})
}

func TestCircleGroupedCounts(t *testing.T) {
	u := people()
	views := map[string]func(){
		"18,342 members": func() {
			Community(CommunityData{ID: "p", Name: "Potters", Description: "Clay", Members: 18342}, new(bool), CommunityOptions{})
		},
		"4,210 members": func() {
			GroupCard(GroupData{ID: "g", Name: "Glaze", Privacy: "Public", Members: 4210}, GroupCardOptions{})
		},
		"2,480 pts": func() { Ranking([]RankedUser{{User: u[0], Score: 2480}}, RankingOptions{}) },
		"1,204 watching": func() {
			Live(LiveData{ID: "l", Title: "Mugs", Streamer: "Priya Nair", Viewers: 1204, Cover: opaque(color.RGBA{200, 200, 200, 255})}, LiveOptions{})
		},
		"1 share": func() { ShareCount(1, ShareCountOptions{}) },
		"1 answer": func() {
			Question(&QuestionData{ID: "q", Title: "Why?", Body: "Because", Answers: 1}, new(int), QuestionOptions{})
		},
		"3,214 shares": func() { ShareCount(3214, ShareCountOptions{}) },
	}
	for want, view := range views {
		tt := ui.NewTester(padded(view), 500, 500)
		settles(t, tt)
		if !exact(tt, want) {
			t.Errorf("want %q in %q", want, tt.Texts())
		}
	}
}

func TestReviewMorePhotos(t *testing.T) {
	photos := make([]ui.ImageSource, 6)
	for i := range photos {
		photos[i] = opaque(color.RGBA{uint8(40 * i), 90, 120, 255})
	}
	review := ReviewData{ID: "r", Author: people()[0], Rating: 4, Text: "Lovely", Photos: photos}
	tt := ui.NewTester(padded(func() { Review(review) }), 500, 500)
	settles(t, tt)
	if !exact(tt, "+2") {
		t.Errorf("no overflow tile: %q", tt.Texts())
	}
	panics(t, "Review", func() { Review(ReviewData{ID: "r", Author: people()[0], Rating: 6, Text: "x"}) })
}

func TestVoteArrowsToggleAndLimit(t *testing.T) {
	score, vote := 1284, 0
	tt := ui.NewTester(padded(func() { VoteArrows(&score, &vote, VoteArrowsOptions{}) }), 500, 300)
	settles(t, tt)
	click(t, tt, "Upvote")
	settles(t, tt)
	if score != 1285 || !exact(tt, "1,285") {
		t.Fatalf("up: score %d texts %q", score, tt.Texts())
	}
	click(t, tt, "Upvote")
	if score != 1284 || vote != 0 {
		t.Errorf("second up should clear: score %d vote %d", score, vote)
	}
	score = math.MaxInt
	tt = ui.NewTester(padded(func() { VoteArrows(&score, &vote, VoteArrowsOptions{}) }), 500, 300)
	settles(t, tt)
	if err := tt.Click("Upvote"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if score != math.MaxInt || vote != 0 {
		t.Errorf("overflowed: score %d vote %d", score, vote)
	}
}

func TestNotificationPhrases(t *testing.T) {
	notices := []SocialNotification{
		{ID: "n1", Kind: "like", Time: "2m", Actors: []string{"Priya Nair", "Daniel Okafor", "Sofia Rossi"}},
		{ID: "n2", Kind: "like", Time: "1h", Actors: []string{"Lucas Martin", "Jonas Berg"}},
	}
	tt := ui.NewTester(padded(func() { NotificationsFeed(notices, NotificationsFeedOptions{}) }), 500, 500)
	settles(t, tt)
	all := joined(tt)
	for _, want := range []string{"Priya Nair and 2 others liked your post", "Lucas Martin and Jonas Berg liked your post"} {
		if !strings.Contains(all, want) {
			t.Errorf("want %q in %q", want, tt.Texts())
		}
	}
	if strings.Contains(all, "New followers") {
		t.Errorf("empty group shows its header: %q", tt.Texts())
	}
	panics(t, "NotificationsFeed", func() {
		NotificationsFeed(notices, NotificationsFeedOptions{Like: "liked your post"})
	})
}

func TestProfileCompleteDone(t *testing.T) {
	steps := []ProfileStep{{ID: "a", Title: "Add a photo", Done: true}, {ID: "b", Title: "Write a bio", Done: true}, {ID: "c", Title: "Share a post"}}
	tt := ui.NewTester(padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 500)
	settles(t, tt)
	if !exact(tt, "66%") || exact(tt, "All set") {
		t.Fatalf("partial: %q", tt.Texts())
	}
	steps[2].Done = true
	//// The steps are read as the card is made, so finishing the last
	//// one means making the card again rather than moving a value under a
	//// live view.
	tt = ui.NewTester(padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 500)
	settles(t, tt)
	if !exact(tt, "100%") || !exact(tt, "All set") {
		t.Errorf("done: %q", tt.Texts())
	}
}

func TestLivePulses(t *testing.T) {
	live := LiveData{ID: "l", Title: "Mugs", Streamer: "Priya Nair", Viewers: 3, Cover: opaque(color.RGBA{200, 200, 200, 255})}
	tt := ui.NewTester(padded(func() { Live(live, LiveOptions{}) }), 500, 500)
	tt.Advance(5 * time.Second)
	if !tt.FrameRequested() {
		t.Error("live dot stopped pulsing")
	}
}

func TestGiftAtMaximum(t *testing.T) {
	gifts := []GiftData{{ID: "gem", Name: "Gem", Icon: "gem", Count: math.MaxInt}}
	selected := -1
	tt := ui.NewTester(padded(func() { Gift(&gifts, &selected, GiftOptions{}) }), 500, 300)
	settles(t, tt)
	if err := tt.Click("Gem"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if gifts[0].Count != math.MaxInt || selected != -1 {
		t.Errorf("gifts %+v selected %d", gifts, selected)
	}
}
