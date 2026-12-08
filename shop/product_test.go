package shop

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestProductCard(t *testing.T) {
	added := false
	tt := ui.NewTester(padded(func() { ProductCard(testProduct(), "USD", &added, ProductCardOptions{}) }), 300, 600)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add to cart")
	if !added {
		t.Error("product was not added")
	}
	cues(t, before, sound.Pop)
}

func TestProductGallery(t *testing.T) {
	p := testProduct()
	selected := 0
	tt := ui.NewTester(padded(func() {
		ProductGallery([]*ui.Bitmap{p.Image, p.Image}, &selected, ProductGalleryOptions{})
	}), 500, 450)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Image 2")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Select)
}

func TestProductPrice(t *testing.T) {
	tt := ui.NewTester(padded(func() { ProductPrice(80, 100, "USD", ProductPriceOptions{}) }), 400, 180)
	settles(t, tt)
	if !tt.HasText("20% off") || !tt.HasText("USD 80.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSaleBadge(t *testing.T) {
	tt := ui.NewTester(padded(func() { SaleBadge(20, SaleBadgeOptions{}) }), 200, 120)
	settles(t, tt)
	if !tt.HasText("-20%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAddToCart(t *testing.T) {
	added := false
	tt := ui.NewTester(padded(func() { AddToCart("Add", &added, AddToCartOptions{}) }), 400, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add")
	if !added {
		t.Error("item was not added")
	}
	cues(t, before, sound.Pop)
}

func TestAddToCartReplay(t *testing.T) {
	added := false
	tt := ui.NewTester(padded(func() { AddToCart("Add", &added, AddToCartOptions{}) }), 400, 180)
	settles(t, tt)
	r, ok := tt.Find("Add")
	if !ok {
		t.Fatal("add button missing")
	}
	x, y := int(r.X+r.W-4), int(r.Y+4)
	// The click leaves the pointer hovering, so compare hovered.
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt)
	before := tt.Image().RGBAAt(x, y)
	click(t, tt, "Add")
	tt.Advance(flightTime + time.Second)
	if got := tt.Image().RGBAAt(x, y); got != before {
		t.Errorf("flight remains after completion: got %v want %v", got, before)
	}
	click(t, tt, "Add")
	if !tt.Animating() {
		t.Error("second addition has no flight")
	}
}

func TestCartIcon(t *testing.T) {
	n := 3
	tt := ui.NewTester(padded(func() { CartIcon(&n, CartIconOptions{}) }), 200, 120)
	settles(t, tt)
	if !tt.HasText("3") {
		t.Errorf("texts %q", tt.Texts())
	}
}
