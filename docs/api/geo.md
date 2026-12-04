# geo

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddressLookup(c *ui.Context, query *string; addresses []Address; chosen *string; o AddressLookupOptions)`

AddressLookup suggests addresses as you type; picking cues Select.

### `Cluster(c *ui.Context, count int; o ClusterOptions)`

Cluster is grouped pins with their count.

### `Compass(c *ui.Context, heading float64; o CompassOptions)`

Compass is a dial; its needle turns the short way.

### `Coordinates(c *ui.Context, at *Point; o CoordinatesOptions)`

Coordinates edits a point as numbers; Copy cues Pop.

### `DeliveryTracker(c *ui.Context, route []Point; progress float64; o DeliveryTrackerOptions)`

DeliveryTracker moves a courier along a route by progress.

### `Directions(c *ui.Context, steps []Step; o DirectionsOptions)`

Directions lists a route's steps on a rail, with totals.

### `Distance(c *ui.Context, m float64; o DistanceOptions)`

Distance is a pill with distance and optional time.

### `Elevation(c *ui.Context, samples []float64; length float64; o ElevationOptions)`

Elevation is a route's height profile; hover reads a point.

### `Geofence(c *ui.Context, center Point; radius *float64; o GeofenceOptions)`

Geofence sizes a radius with a slider; cue Tick.

### `LocationSearch(c *ui.Context, query *string; places []Place; picked *string; o LocationSearchOptions)`

LocationSearch filters places by name or address; cue Select.

### `MapCanvas(c *ui.Context, view *View; pins []MapPin; o MapCanvasOptions)`

MapCanvas is a drawn map; drag pans; cue Tick.

### `Pin(c *ui.Context, label string; o PinOptions)`

Pin is a map pin that drops again; cue Drop.

### `PlaceCard(c *ui.Context, p Place; o PlaceCardOptions)`

PlaceCard shows a place with its photo, rating and hours.

### `RegionSelect(c *ui.Context, countries []Country; country *string; region *string; o RegionSelectOptions)`

RegionSelect picks a country, then a region; cue Select.

### `StoreLocator(c *ui.Context, stores []Store; picked *string; o StoreLocatorOptions)`

StoreLocator lists stores over a centering map; cue Select.

### `TileMap(c *ui.Context, view *View; pins []MapPin; o TileMapOptions)`

TileMap draws live map tiles with pins over them.

## 类型

### `type Address { Line, City string }`

### `type AddressLookupOptions { Placeholder, Empty, Join string }`

### `type ClusterOptions { Label, More string }`

### `type CompassOptions { Label, Degrees string; Points [8]string }`

### `type CoordinatesOptions { Lat, Lng, Invalid, Copy, Copied string; Sides [4]string }`

### `type Country { Name string; Regions []string }`

### `type DeliveryTrackerOptions { Courier, Role, ETA, Arrived string; Photo *ui.Bitmap; Minutes int }`

### `type DirectionsOptions { Title, Time, Hours, Arrive string; Imperial bool; Units Units }`

### `type DistanceOptions { Icon, Time, Hours string; Minutes int; Imperial bool; Units Units }`

### `type ElevationOptions { Title, High, Low, At string; Imperial bool; Units Units }`

### `type GeofenceOptions { Label string; Min, Max, Step float64; Imperial bool; Units Units }`

### `type LocationSearchOptions { Placeholder, Empty string; From *Point; Imperial bool; Units Units }`

### `type MapCanvasOptions { Label, ZoomIn, ZoomOut string; Height float32; MinZoom, MaxZoom float64; Units Units }`

### `type MapPin { Name string; At Point }`

### `type PinOptions { Tint int }`

### `type Place { Name, Address, Icon, Hours string; At Point; Rating float64; Reviews int; Open bool; Photo *ui.Bitmap }`

### `type PlaceCardOptions { Open, Closed, Reviews string }`

### `type Point { Lat, Lng float64 }`

### `type RegionSelectOptions { Country, Region string }`

### `type Step { Text, Turn string; Meters float64; Minutes int }`

### `type Store { Name, Address string; At Point; Open bool }`

### `type StoreLocatorOptions { Label, Open, Closed string; From *Point; Imperial bool; Units Units }`

### `type TileMapOptions { Label string; Width, Height float32 (Width and Height are the map viewport in pixels.); Zoom int (Zoom is the tile level, 1 to 19.); TileURL string (TileURL is a {z}/{x}/{y} template; OpenStreetMap by default.); TileSize int (TileSize is one tile's edge; 256 by default.) }`

### `type Units { Meters, Kilometers, Feet, Miles string }`

### `type View { Center Point; Zoom float64 }`

