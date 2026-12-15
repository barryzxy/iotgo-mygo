package social

import (
	"image"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestRepost(t *testing.T) {
	action := ""
	tt := ui.NewTester(padded(func() { Repost(&action, RepostOptions{}) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Repost")
	if action != "" {
		t.Errorf("menu open reported %q as an action", action)
	}
	// Changed() is gone, so what the menu owes is visible instead: opening it keeps
	// the pick empty, and picking quotes closes it and writes the action.
	if _, ok := tt.Find("Quote"); !ok {
		t.Fatalf("menu did not open: %q", tt.Texts())
	}
	click(t, tt, "Quote")
	if _, ok := tt.Find("Quote"); ok {
		t.Errorf("menu stayed open after picking: %q", tt.Texts())
	}
	click(t, tt, "Repost")
	if action != "quote" {
		t.Errorf("action %q", action)
	}
	cues(t, before, sound.Pop, sound.Pop, sound.Pop)
	// The picked action shows as ink rather than words, so this one
	// compares pixels. Park the pointer first: resting on the trigger
	// would keep it lit whatever the action says.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	a := hush(t, tt)
	action = ""
	moved(t, tt, a)
}

func TestBookmark(t *testing.T) {
	saved := false
	tt := ui.NewTester(padded(func() { Bookmark(&saved, BookmarkOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Save")
	if !saved {
		t.Error("not saved")
	}
	cues(t, before, sound.Toggle)
}

func TestCommunity(t *testing.T) {
	joined := false
	community := CommunityData{ID: "ui", Name: "UI", Description: "Build", Members: 42}
	tt := ui.NewTester(padded(func() { Community(community, &joined, CommunityOptions{}) }), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Join")
	if !joined || !tt.HasText("42 members") {
		t.Errorf("joined %v texts %q", joined, tt.Texts())
	}
	cues(t, before, sound.Toggle)
}

func TestGroupCard(t *testing.T) {
	group := GroupData{ID: "ui", Name: "UI", Privacy: "Public", Members: 42}
	tt := ui.NewTester(padded(func() { GroupCard(group, GroupCardOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Public") || !tt.HasText("42 members") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestInvite(t *testing.T) {
	invited := map[string]bool{}
	link := "https://example.test/i"
	tt := ui.NewTester(padded(func() {
		Invite(link, []User{testUser()}, &invited, InviteOptions{})
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Copy link")
	if tt.Clipboard() != link || !tt.HasText("Copied") {
		t.Errorf("clipboard %q texts %q", tt.Clipboard(), tt.Texts())
	}
	click(t, tt, "Invite Ana")
	if !invited["ana"] {
		t.Errorf("invited %v", invited)
	}
	cues(t, before, sound.Pop, sound.Pop)
}

func TestRanking(t *testing.T) {
	rows := []RankedUser{{User: testUser(), Score: 100}}
	tt := ui.NewTester(padded(func() { Ranking(rows, RankingOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("100 pts") || !tt.HasText("Ana") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestReview(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	review := ReviewData{ID: "r1", Author: testUser(), Rating: 5, Text: "Great work", Photos: []ui.ImageSource{img}}
	tt := ui.NewTester(padded(func() { Review(review) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("Great work") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTestimonial(t *testing.T) {
	tt := ui.NewTester(padded(func() { Testimonial("Native feel", "Ana", "Designer") }), 500, 250)
	settles(t, tt)
	if !tt.HasText("Native feel") || !tt.HasText("Designer") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestQuestion(t *testing.T) {
	question := QuestionData{ID: "q1", Title: "Native?", Body: "How?", Answers: 2}
	vote := 0
	tt := ui.NewTester(padded(func() { Question(&question, &vote, QuestionOptions{}) }), 500, 350)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Upvote")
	if question.Votes != 1 || vote != 1 || !tt.HasText("2 answers") {
		t.Errorf("question %+v vote %d texts %q", question, vote, tt.Texts())
	}
	cues(t, before, sound.Tick)
}

func TestQuestionVoteCopy(t *testing.T) {
	question := QuestionData{ID: "q1", Title: "Native?", Body: "How?"}
	vote := 0
	tt := ui.NewTester(padded(func() {
		Question(&question, &vote, QuestionOptions{Up: "赞成", Down: "反对"})
	}), 500, 350)
	settles(t, tt)
	click(t, tt, "赞成")
	if question.Votes != 1 || !tt.HasText("反对") {
		t.Errorf("votes %d texts %q", question.Votes, tt.Texts())
	}
}

func TestVoteArrows(t *testing.T) {
	score, vote := 0, 0
	tt := ui.NewTester(padded(func() { VoteArrows(&score, &vote, VoteArrowsOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Upvote")
	click(t, tt, "Downvote")
	if score != -1 || vote != -1 {
		t.Errorf("score %d vote %d", score, vote)
	}
	cues(t, before, sound.Tick, sound.Tick)
	// A score the host moves elsewhere reaches the number: the mirror
	// polls the caller's ints instead of only writing them back.
	score, vote = 40, 0
	settles(t, tt)
	if !tt.HasExactText("40") || tt.Checked("Upvote") {
		t.Errorf("host score left texts %q", tt.Texts())
	}
}

func TestNotificationsFeed(t *testing.T) {
	notices := []SocialNotification{{ID: "n1", Kind: "like", Actors: []string{"Ana"}, Time: "now"}, {ID: "n2", Kind: "follow", Actors: []string{"Ben"}, Time: "1m"}}
	tt := ui.NewTester(padded(func() { NotificationsFeed(notices, NotificationsFeedOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Likes") || !tt.HasText("New followers") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestProfileComplete(t *testing.T) {
	steps := []ProfileStep{{ID: "photo", Title: "Add photo", Done: true}, {ID: "bio", Title: "Add bio"}}
	tt := ui.NewTester(padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("1/2 complete") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestVerified(t *testing.T) {
	tt := ui.NewTester(padded(func() { Verified("Verified", VerifiedOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Verified") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSocialLinks(t *testing.T) {
	opened := ""
	links := []SocialLink{{ID: "gh", Name: "GitHub", Icon: "link", URL: "https://github.com"}}
	tt := ui.NewTester(padded(func() { SocialLinks(links, &opened) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "GitHub")
	if opened != "https://github.com" {
		t.Errorf("opened %q", opened)
	}
	cues(t, before, sound.Tap)
}

func TestLive(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	live := LiveData{ID: "l1", Title: "UI review", Streamer: "Ana", Viewers: 42, Cover: img}
	tt := ui.NewTester(padded(func() { Live(live, LiveOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("42 watching") || !tt.HasText("LIVE") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestGift(t *testing.T) {
	gifts := []GiftData{{ID: "flower", Name: "Flower", Icon: "flower"}}
	selected := -1
	tt := ui.NewTester(padded(func() { Gift(&gifts, &selected, GiftOptions{}) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Flower")
	if selected != 0 || gifts[0].Count != 1 {
		t.Errorf("gifts %+v selected %d", gifts, selected)
	}
	cues(t, before, sound.Pop)
	// The tile mirrors the count inside the caller's slice, so a host
	// spending gifts elsewhere still turns the number it shows.
	gifts[0].Count = 7
	settles(t, tt)
	if !tt.HasText("×7") {
		t.Errorf("host count left texts %q", tt.Texts())
	}
}

func TestShareCount(t *testing.T) {
	tt := ui.NewTester(padded(func() { ShareCount(42, ShareCountOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("42 shares") {
		t.Errorf("texts %q", tt.Texts())
	}
}
