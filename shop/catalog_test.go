package shop

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestReviews(t *testing.T) {
	tt := ui.NewTester(padded(func() { Reviews(testReviews(), ReviewsOptions{}) }), 500, 450)
	settles(t, tt)
	if !tt.HasText("4.0") || !tt.HasText("2 reviews") || !tt.HasText("Great") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestReviewCard(t *testing.T) {
	helpful := false
	tt := ui.NewTester(padded(func() {
		ReviewCard(testReviews()[0], &helpful, ReviewCardOptions{})
	}), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Helpful (2)")
	if !helpful || !tt.HasText("Helpful (3)") {
		t.Errorf("helpful %v texts %q", helpful, tt.Texts())
	}
	cues(t, before, sound.Pop)
}

func TestReviewCardOverflow(t *testing.T) {
	helpful := false
	review := testReviews()[0]
	review.Helpful = math.MaxInt
	tt := ui.NewTester(padded(func() {
		ReviewCard(review, &helpful, ReviewCardOptions{})
	}), 500, 250)
	settles(t, tt)
	click(t, tt, fmt.Sprintf("Helpful (%d)", math.MaxInt))
	if helpful || !tt.HasText(fmt.Sprintf("Helpful (%d)", math.MaxInt)) {
		t.Errorf("helpful overflow %v texts %q", helpful, tt.Texts())
	}
}

func TestWishlist(t *testing.T) {
	saved := false
	tt := ui.NewTester(padded(func() { Wishlist(testProduct(), "USD", &saved, WishlistOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Save")
	if !saved {
		t.Error("product was not saved")
	}
	cues(t, before, sound.Toggle)
	// 宿主在别处取消收藏，按钮的文案得跟着退回去。
	saved = false
	settles(t, tt)
	if !tt.HasExactText("Save") {
		t.Errorf("the button kept the old word: %q", tt.Texts())
	}
}

func TestCompare(t *testing.T) {
	products := []Product{testProduct(), testProduct()}
	products[1].Name = "Floor lamp"
	specs := []CompareSpec{{Name: "Material", Values: []string{"Wood", "Metal"}}}
	tt := ui.NewTester(padded(func() { Compare(products, specs, "USD") }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Floor lamp") || !tt.HasText("Metal") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCategories(t *testing.T) {
	selected := -1
	p := testProduct()
	categories := []Category{{Name: "Lighting", Image: p.Image}, {Name: "Desks", Image: p.Image}}
	tt := ui.NewTester(padded(func() { Categories(categories, &selected, CategoriesOptions{}) }), 500, 350)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Desks")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Tap)
	// 宿主把选择改回另一块，高亮得跟着换。
	a := hush(t, tt)
	selected = 0
	moved(t, tt, a)
}

func TestShopFilters(t *testing.T) {
	low, high, rating := 0.0, 1000.0, 0
	chosen := []bool{false, false}
	tt := ui.NewTester(padded(func() {
		ShopFilters(&low, &high, []string{"A", "B"}, &chosen, &rating, ShopFiltersOptions{})
	}), 500, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "B")
	click(t, tt, "4 stars")
	if !chosen[1] || rating != 4 {
		t.Errorf("chosen %v rating %d", chosen, rating)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	// 宿主把两项都清掉，勾选与星级得跟着灭。
	a := hush(t, tt)
	chosen = []bool{false, false}
	rating = 0
	moved(t, tt, a)
}

func TestShopFiltersRatingVisible(t *testing.T) {
	low, high, rating := 0.0, 1000.0, 1
	chosen := []bool{false}
	tt := ui.NewTester(padded(func() {
		ShopFilters(&low, &high, []string{"A"}, &chosen, &rating, ShopFiltersOptions{})
	}), 500, 400)
	settles(t, tt)
	before := bytes.Clone(tt.Image().Pix)
	// 先经点击写回宿主，再单独验宿主那一头的写进得来。
	click(t, tt, "4 stars")
	settles(t, tt)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("rating selection is not visible")
	}
	if rating != 4 {
		t.Errorf("rating %d, want 4", rating)
	}
	a := hush(t, tt)
	rating = 1
	moved(t, tt, a)
}

func TestShopFiltersCopy(t *testing.T) {
	low, high, rating := 0.0, 1000.0, 0
	chosen := []bool{false}
	tt := ui.NewTester(padded(func() {
		ShopFilters(&low, &high, []string{"A"}, &chosen, &rating, ShopFiltersOptions{Stars: "%d stars minimum"})
	}), 500, 400)
	if !tt.HasText("4 stars minimum") {
		t.Errorf("custom rating label %q", tt.Texts())
	}
}

func TestSortBar(t *testing.T) {
	sort := "Featured"
	tt := ui.NewTester(padded(func() {
		SortBar(2, &sort, []string{"Featured", "Price"}, SortBarOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Sort by")
	settles(t, tt)
	click(t, tt, "Price")
	if sort != "Price" || !tt.HasText("2 products") {
		t.Errorf("sort %q texts %q", sort, tt.Texts())
	}
	cues(t, before, sound.Select)
	// 宿主换回另一种排序，触发按钮上的字得跟着换。
	sort = "Featured"
	settles(t, tt)
	if !tt.HasExactText("Featured") {
		t.Errorf("the trigger kept the old sort: %q", tt.Texts())
	}
}
