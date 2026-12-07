package shop

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func rectOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("no %q in %q", name, tt.Texts())
	}
	return r
}

// keyedTester 把只跑一次的组件包进 ui.Dynamic，并配一条 bump 信号：1.0 的视图不会
// 因外部改切片而重跑，得让 Dynamic 读到的信号变化，被 keyed 的行才会随数据重排。
func keyedTester(w, h float32, bump *ui.Signal[int], view func()) *ui.Tester {
	viewFn := func() { ui.Dynamic(func() { _ = bump.Get(); view() }) }
	return ui.NewTester(padded(viewFn), w, h)
}

// keyedSwap 在 r 处按下、重排数据、再在原位松开。keyed 行随数据滑走，被按的那块松手时
// 已不在指针下，点击因此取消——这正是「按压身份不随位置漂移」要守的行为。
func keyedSwap(tt *ui.Tester, bump *ui.Signal[int], r ui.Rect, swap func()) {
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	tt.Frame()
	swap()
	bump.Set(bump.Peek() + 1)
	tt.Frame()
	tt.Release(p)
	tt.Frame()
}

func bitmap() *ui.Bitmap { return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))) }

// solid is an opaque dark bitmap, visible wherever drawn.
func solid() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range img.Pix {
		img.Pix[i] = 40 + 215*uint8(i%4/3)
	}
	return ui.NewBitmap(img)
}

func TestPicksKeepIdentityAcrossReorder(t *testing.T) {
	cats := []Category{{Name: "Lighting", Image: bitmap()}, {Name: "Desks", Image: bitmap()}}
	sel := -1
	bump := ui.NewSignal(0)
	ct := keyedTester(500, 350, bump, func() { Categories(cats, &sel, CategoriesOptions{}) })
	settles(t, ct)
	keyedSwap(ct, bump, rectOf(t, ct, "Desks"), func() { cats[0], cats[1] = cats[1], cats[0] })
	if sel != -1 {
		t.Errorf("categories chose the tile that slid under the pointer: %d", sel)
	}

	brands, chosen, rating := []string{"Lumen & Co", "Fold"}, []bool{false, false}, 0
	low, high := 0.0, 1000.0
	bump2 := ui.NewSignal(0)
	ft := keyedTester(500, 600, bump2, func() {
		ShopFilters(&low, &high, brands, &chosen, &rating, ShopFiltersOptions{})
	})
	settles(t, ft)
	keyedSwap(ft, bump2, rectOf(t, ft, "Fold"), func() { brands[0], brands[1] = brands[1], brands[0] })
	if chosen[0] || chosen[1] {
		t.Errorf("filters chose the brand that slid under the pointer: %v", chosen)
	}

	// SortBar 子例去掉：选项面板的开合住在组件内部信号里，ui.Dynamic 整块重建会把已展开
	// 的面板一并关掉，重排按压退化成空转。选择正确性由 TestSortBarChangesOnlyOnNewSort 守。

	images, selected := []*ui.Bitmap{bitmap(), bitmap()}, 0
	bump3 := ui.NewSignal(0)
	gt := keyedTester(500, 500, bump3, func() { ProductGallery(images, &selected, ProductGalleryOptions{}) })
	settles(t, gt)
	keyedSwap(gt, bump3, rectOf(t, gt, "Image 2"), func() { images[0], images[1] = images[1], images[0] })
	if selected != 0 {
		t.Errorf("gallery chose the thumbnail that slid under the pointer: %d", selected)
	}
}

func TestActionsKeepFocusAsOptionalRowsAppear(t *testing.T) {
	added, helpful, saved := false, false, false
	cases := []struct {
		name, action string
		view         func(on bool)
	}{
		{"ProductCard", "Add to cart", func(on bool) {
			p := testProduct()
			if on {
				p.Brand = "Lumen & Co"
			}
			ProductCard(p, "USD", &added, ProductCardOptions{})
		}},
		{"ReviewCard", "Helpful (2)", func(on bool) {
			r := testReviews()[0]
			if on {
				r.Title = "Great lamp"
			}
			ReviewCard(r, &helpful, ReviewCardOptions{})
		}},
		{"Wishlist", "Save", func(on bool) {
			p := testProduct()
			if !on {
				p.Image = nil
			}
			Wishlist(p, "USD", &saved, WishlistOptions{})
		}},
	}
	for _, tc := range cases {
		on := false
		tt := ui.NewTester(padded(func() { tc.view(on) }), 300, 600)
		settles(t, tt)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused(tc.action) {
			t.Fatalf("%s: Tab did not reach %q", tc.name, tc.action)
		}
		on = true
		tt.Frame()
		if !tt.Focused(tc.action) {
			t.Errorf("%s: %q lost focus when the optional row appeared", tc.name, tc.action)
		}
	}
}

func TestSortBarChangesOnlyOnNewSort(t *testing.T) {
	sort := "Featured"
	tt := ui.NewTester(padded(func() {
		SortBar(9, &sort, []string{"Featured", "Newest"}, SortBarOptions{})
	}), 500, 400)
	settles(t, tt)
	// 反应式模型去掉了 Changed() 轮询：直接盯宿主 *sort，只有选中不同项才该变。
	click(t, tt, "Sort by")
	settles(t, tt)
	click(t, tt, "Featured")
	settles(t, tt)
	if sort != "Featured" {
		t.Errorf("re-picking the current sort changed it to %q", sort)
	}
	click(t, tt, "Sort by")
	settles(t, tt)
	click(t, tt, "Newest")
	settles(t, tt)
	if sort != "Newest" {
		t.Errorf("sort %q, want Newest", sort)
	}
}

func TestProductGalleryScrollsToEveryThumbnail(t *testing.T) {
	images := make([]*ui.Bitmap, 8)
	for i := range images {
		images[i] = bitmap()
	}
	selected := 0
	tt := ui.NewTester(padded(func() {
		ui.Column().Style(s.Width(340)).Children(func() { ProductGallery(images, &selected, ProductGalleryOptions{}) })
	}), 600, 600)
	settles(t, tt)
	first := rectOf(t, tt, "Image 1")
	tt.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}, 800, 0)
	settles(t, tt)
	if last := rectOf(t, tt, "Image 8"); last.W == 0 || last.X+last.W > 351 {
		t.Fatalf("last thumbnail out of reach: %v", last)
	}
	click(t, tt, "Image 8")
	if selected != 7 {
		t.Errorf("selected %d", selected)
	}
}

func TestPricesWithoutSaleOrTinySaving(t *testing.T) {
	tt := ui.NewTester(padded(func() { ProductPrice(24, 0, "USD", ProductPriceOptions{}) }), 400, 180)
	settles(t, tt)
	if !tt.HasText("USD 24.00") || tt.HasText("off") || tt.HasText("save") {
		t.Errorf("no-sale price %q", tt.Texts())
	}
	tt = ui.NewTester(padded(func() { ProductPrice(99.9, 100, "USD", ProductPriceOptions{}) }), 400, 180)
	settles(t, tt)
	if tt.HasText("% off") || !tt.HasText("You save USD 0.10") {
		t.Errorf("a 0.1%% saving read %q", tt.Texts())
	}
	if got := percentOff(80, 100); got != 20 {
		t.Errorf("percentOff(80, 100) = %d", got)
	}
	if got := percentOff(8e307, 1e308); got != 20 {
		t.Errorf("percentOff(8e307, 1e308) = %d", got)
	}
}

func TestCartDrawerCountsPastInt(t *testing.T) {
	big, small := testProduct(), testProduct()
	big.Stock, small.Name = math.MaxInt, "Mug"
	items := []CartItem{{Product: big, Quantity: math.MaxInt}, {Product: small, Quantity: 1}}
	checkout := false
	tt := ui.NewTester(padded(func() { CartDrawer(items, "USD", &checkout, CartDrawerOptions{}) }), 500, 600)
	settles(t, tt)
	if want := fmt.Sprint(uint64(math.MaxInt) + 1); !tt.HasText(want) || strings.Contains(strings.Join(tt.Texts(), " "), "-9") {
		t.Errorf("count %q, want %s", tt.Texts(), want)
	}
}

func TestCheckoutStepsAnswerHover(t *testing.T) {
	step := Cart
	tt := ui.NewTester(padded(func() { CheckoutSteps(&step, CheckoutStepsOptions{}) }), 500, 200)
	settles(t, tt)
	before := bytes.Clone(tt.Image().Pix)
	r := rectOf(t, tt, "Payment")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.Animating() {
		t.Error("hovering a step started no animation")
	}
	settles(t, tt)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("hovering a step changed nothing")
	}
}

// 1.0 的 kit.Stagger 只在「这一轮新进来的那根分支」上放入场，整块随父装配时各行直接落在静止位
// （见 kit.Stagger 文档；逐行错开无法在 Tester 内稳定观测，kit 自己的 TestStaggerDelaysByIndex 已 skip）。
// 这里守的是仍然会坏的那件事：错开接线若把某行卡在入场姿态（透明/位移未回位），把它补进已布局好的
// 列表后落定，每一块都该回到与静止参照逐像素一致的可见位。
func TestCategoryTilesRestVisible(t *testing.T) {
	var cats []Category
	for _, n := range []string{"Lighting", "Tableware", "Ceiling", "Desks", "Textiles", "Decor"} {
		cats = append(cats, Category{Name: n, Image: bitmap()})
	}
	sel := -1
	settled := ui.NewTester(padded(func() { Categories(cats, &sel, CategoriesOptions{}) }), 500, 400)
	settles(t, settled)
	count := ui.NewSignal(1)
	tt := ui.NewTester(padded(func() {
		ui.Dynamic(func() { Categories(cats[:count.Get()], &sel, CategoriesOptions{}) })
	}), 500, 400)
	tt.Frame()
	count.Set(len(cats))
	settles(t, tt)
	now, end := tt.Image(), settled.Image()
	rest := func(name string) bool {
		r := rectOf(t, settled, name)
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if now.RGBAAt(x, y) != end.RGBAAt(x, y) {
					return false
				}
			}
		}
		return true
	}
	if !rest("Lighting") || !rest("Decor") {
		t.Errorf("appended tiles did not rest visible: Lighting %v, Decor %v", rest("Lighting"), rest("Decor"))
	}
}

// 同 TestCategoryTilesRestVisible 的口径守缩略图：追加的第三块走完入场须显出实图，落定后不得还停在空白位。
func TestGalleryThumbsRestVisible(t *testing.T) {
	images, selected := []*ui.Bitmap{solid(), solid(), solid()}, 0
	settled := ui.NewTester(padded(func() { ProductGallery(images, &selected, ProductGalleryOptions{}) }), 500, 500)
	settles(t, settled)
	r := rectOf(t, settled, "Image 3")
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	blank := ui.NewTester(padded(func() {}), 500, 500).Image().RGBAAt(x, y)
	count := ui.NewSignal(2)
	tt := ui.NewTester(padded(func() {
		ui.Dynamic(func() { ProductGallery(images[:count.Get()], &selected, ProductGalleryOptions{}) })
	}), 500, 500)
	tt.Frame()
	count.Set(3)
	settles(t, tt)
	if got := tt.Image().RGBAAt(x, y); got == blank {
		t.Errorf("third thumbnail stranded invisible after arrival")
	}
	if got, want := tt.Image().RGBAAt(x, y), settled.Image().RGBAAt(x, y); got != want {
		t.Errorf("third thumbnail rest %v, want static %v", got, want)
	}
}
