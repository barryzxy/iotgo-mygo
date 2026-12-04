# shop

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddToCart(c *ui.Context, label string; added *bool; o AddToCartOptions)`

AddToCart adds with a flying dot and check; cue Pop.

### `Bundle(c *ui.Context, items []Product; selected *[]bool; currency string; o BundleOptions)`

Bundle picks items for a bundle price; cue Toggle.

### `CartDrawer(c *ui.Context, items []CartItem; currency string; checkout *bool; o CartDrawerOptions)`

CartDrawer shows cart items, the subtotal and checkout; cue Open.

### `CartIcon(c *ui.Context, count int; o CartIconOptions)`

CartIcon is a bag whose count badge rolls and bumps.

### `CartRow(c *ui.Context, item *CartItem; currency string; removed *bool; o CartRowOptions)`

CartRow edits a line's quantity or collapses out; cue Delete.

### `Categories(c *ui.Context, categories []Category; selected *int; o CategoriesOptions)`

Categories shows image tiles that zoom on hover; cue Tap.

### `CheckoutSteps(c *ui.Context, current *CheckoutStep; o CheckoutStepsOptions)`

CheckoutSteps steps through checkout, done stages checked; cue Tick.

### `Compare(c *ui.Context, products []Product; specs []CompareSpec; currency string)`

Compare shows products side by side; differing specs are bold.

### `Coupon(c *ui.Context, code *string; codes []string; applied *string; o CouponOptions)`

Coupon applies a valid code or shakes; cue Success, Error.

### `Delivery(c *ui.Context, label string; choices []DeliveryOption; currency string; selected *int; o DeliveryOptions)`

Delivery picks a speed from priced radio cards; cue Select.

### `FlashSale(c *ui.Context, title string; ends time.Time; o FlashSaleOptions)`

FlashSale is a sale banner counting down in rolling tiles.

### `FreeShipping(c *ui.Context, amount float64; threshold float64; currency string; o FreeShippingOptions)`

FreeShipping fills a bar toward free shipping, green when reached.

### `GiftCard(c *ui.Context, amount float64; currency string; message string; o GiftCardOptions)`

GiftCard is a card face: amount, message, sender, code.

### `Loyalty(c *ui.Context, points int; tier string; next int; o LoyaltyOptions)`

Loyalty shows points, the tier and progress to the next.

### `MiniCart(c *ui.Context, items []CartItem; currency string; open *bool; o MiniCartOptions)`

MiniCart is a counted bag opening the cart; cue Open.

### `OrderCard(c *ui.Context, number string; when time.Time; total float64; currency string; status OrderStage; opened *bool; o OrderCardOptions)`

OrderCard shows number, date, total and status; cue Tap.

### `OrderStatus(c *ui.Context, current OrderStage; o OrderStatusOptions)`

OrderStatus tracks an order through icon steps and filling lines.

### `OrderSummary(c *ui.Context, lines []SummaryLine; currency string; o OrderSummaryOptions)`

OrderSummary shows lines, green discounts and a rolling total.

### `ProductCard(c *ui.Context, p Product; currency string; added *bool; o ProductCardOptions)`

ProductCard shows image, price, rating and add; cue Pop.

### `ProductGallery(c *ui.Context, images []*ui.Bitmap; selected *int; o ProductGalleryOptions)`

ProductGallery shows a main image over thumbnails; cue Select.

### `ProductPrice(c *ui.Context, current float64; old float64; currency string; o ProductPriceOptions)`

ProductPrice shows a price, the struck old price, the saving.

### `QandA(c *ui.Context, questions *[]Question; draft *string; o QandAOptions)`

QandA lists answered questions and asks new ones; cue Send.

### `Receipt(c *ui.Context, number string; items []CartItem; currency string; o ReceiptOptions)`

Receipt is an itemized slip with dashed rules and total.

### `Recently(c *ui.Context, label string; products []Product; currency string)`

Recently is a scrolling strip of recently viewed products.

### `Returns(c *ui.Context, items []Product; currency string; reasons []string; selected *int; reason *string; o ReturnsOptions)`

Returns picks an item and a reason chip; cue Select.

### `ReviewCard(c *ui.Context, review Review; helpful *bool; o ReviewCardOptions)`

ReviewCard shows a review and a helpful vote; cue Pop.

### `Reviews(c *ui.Context, reviews []Review; o ReviewsOptions)`

Reviews shows the average, bars per star and the reviews.

### `SaleBadge(c *ui.Context, percent int; o SaleBadgeOptions)`

SaleBadge is a tagged discount badge that wobbles in.

### `Seller(c *ui.Context, name string; rating float64; followed *bool; o SellerOptions)`

Seller shows avatar, rating and a follow pill; cue Toggle.

### `ShopFilters(c *ui.Context, low *float64; high *float64; brands []string; chosen *[]bool; rating *int; o ShopFiltersOptions)`

ShopFilters edits price, brands and a minimum rating; cue Toggle.

### `SizeGuide(c *ui.Context, rows []SizeRow; open *bool; o SizeGuideOptions)`

SizeGuide opens a striped size table popover; cue Open.

### `SortBar(c *ui.Context, count int; sort *string; choices []string; o SortBarOptions)`

SortBar shows the count and a sort menu; cue Select.

### `Specs(c *ui.Context, groups []SpecGroup)`

Specs shows specification rows under group headings.

### `Stock(c *ui.Context, count int; o StockOptions)`

Stock is a colored pill: in stock, low or out.

### `StoreHours(c *ui.Context, now time.Time; hours []DayHours; o StoreHoursOptions)`

StoreHours shows open now, the next change and the week.

### `ThankYou(c *ui.Context, number string; o ThankYouOptions)`

ThankYou confirms an order with check and confetti; cue Success.

### `Tracking(c *ui.Context, events []TrackEvent; o TrackingOptions)`

Tracking shows carrier events on a rail, latest done ringed.

### `Upsell(c *ui.Context, label string; products []Product; currency string; added *[]bool; o UpsellOptions)`

Upsell is a row of related products; cue Pop.

### `Variants(c *ui.Context, colors []VariantStock; sizes []VariantStock; color *int; size *int; o VariantsOptions)`

Variants picks a swatch and size, sold-out struck; cue Select.

### `Wishlist(c *ui.Context, p Product; currency string; saved *bool; o WishlistOptions)`

Wishlist is a product row with a heart; cue Toggle.

## 类型

### `type AddToCartOptions { Label, Added string }`

### `type BundleOptions { Title, Total, Save string; Off float64 }`

### `type CartDrawerOptions { Title, Empty, Subtotal, Checkout, Note string }`

### `type CartIconOptions { Label, Items string }`

### `type CartItem { Product Product; Quantity int }`

### `type CartRowOptions { Decrease, Increase, Remove, Each string }`

### `type CategoriesOptions { Item, Items string }`

### `type Category { Name string; Image *ui.Bitmap; Count int }`

### `type CheckoutStep { uint8 }`

### `type CheckoutStepsOptions { Cart, Shipping, Payment, Done string }`

### `type CompareSpec { Name string; Values []string }`

### `type CouponOptions { Placeholder, Apply, Invalid, Applied string }`

### `type DayHours { Day, Open, Close string }`

### `type DeliveryOption { Name, Date string; Price float64 }`

### `type DeliveryOptions { Free string }`

### `type FlashSaleOptions { Subtitle, Ended string; Hours, Minutes, Seconds string }`

### `type FreeShippingOptions { Remaining, Free string }`

### `type GiftCardOptions { Title, From, Code string }`

### `type LoyaltyOptions { Next, NextTier, Top, Points string }`

### `type MiniCartOptions { Cart, Empty, Subtotal, Each, More string }`

### `type OrderCardOptions { Open string; Placed, Packed, Shipped, Delivered string; Date, More string (Date lays out the order date; More counts hidden images.); Images []*ui.Bitmap }`

### `type OrderStage { uint8 }`

### `type OrderStatusOptions { Placed, Packed, Shipped, Delivered string; Dates [4]string }`

### `type OrderSummaryOptions { Title, Total string }`

### `type Product { Name, Brand string; Price float64; OldPrice float64 (OldPrice is the price before a sale, 0 without one.); Stock int; Image *ui.Bitmap; Rating float64 (Rating is the mean of Reviews ratings, 0 with none.); Reviews int }`

### `type ProductCardOptions { Add, Added, SoldOut string; Sale string (Sale words the badge, "%d" taking the percent off.) }`

### `type ProductGalleryOptions { Item, Previous, Next string }`

### `type ProductPriceOptions { Save, Saving string }`

### `type QandAOptions { Placeholder, Ask, Empty, None, Q, A string }`

### `type Question { Text, Answer string }`

### `type ReceiptOptions { Title, Total, Each, Meta string }`

### `type ReturnsOptions { Reason string }`

### `type Review { Rating int; Author, Title string; Text string; Helpful int }`

### `type ReviewCardOptions { Helpful string }`

### `type ReviewsOptions { Count string }`

### `type SaleBadgeOptions { Format string }`

### `type SellerOptions { Follow, Following, Meta string; Verified bool; Image *ui.Bitmap }`

### `type ShopFiltersOptions { Title, Price, Brands, Rating string; Stars, Up string (Stars names a rating row; Up follows its stars.); Currency string; Min, Max, Step float64 }`

### `type SizeGuideOptions { Guide, Size, Chest, Waist string }`

### `type SizeRow { Size, Chest, Waist string }`

### `type SortBarOptions { Count, Sort string }`

### `type SpecGroup { Name, Icon string; Rows []SpecRow }`

### `type SpecRow { Name, Value string }`

### `type StockOptions { In, Low, Out string }`

### `type StoreHoursOptions { Title, Open, Closed, Shut, Closes, Opens string }`

### `type SummaryLine { Label string; Amount float64 }`

### `type ThankYouOptions { Title, Order, Note string }`

### `type TrackEvent { Label, Location string; Time time.Time; Done bool }`

### `type TrackingOptions { Time string }`

### `type UpsellOptions { Add, Added string }`

### `type VariantStock { Name string; Stock int; Swatch ui.Color }`

### `type VariantsOptions { Color, Size, Stock string }`

### `type WishlistOptions { Save, Saved string }`

## 常量

### `Cart CheckoutStep`

### `Delivered `

### `Done `

### `Packed `

### `Payment `

### `Placed OrderStage`

### `Shipped `

### `Shipping `

