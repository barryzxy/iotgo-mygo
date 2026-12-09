# home

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AirQuality(aqi int; o AirQualityOptions) ui.Element`

AirQuality shows the air quality index on a ring.

### `Automation(r Rule; on *bool; o AutomationOptions) ui.Element`

Automation shows a when-then rule with a switch; cue Toggle.

### `Blinds(name string; open *float64; o BlindsOptions) ui.Element`

Blinds slides blinds open and shut; cue Tick.

### `Camera(name string; frame *ui.Bitmap; at time.Time; o CameraOptions) ui.Element`

Camera shows a live frame; nil frame is offline.

### `Device(name string; mark string; on *bool; o DeviceOptions) ui.Element`

Device is a tile that switches one device; cue Toggle.

### `Energy(use []float64; o EnergyOptions) ui.Element`

Energy charts energy use per period; hover reads a bar.

### `Fan(name string; speed *int; o FanOptions) ui.Element`

Fan sets speed; its blades spin to match; cue Tick.

### `Garage(name string; open *bool; o GarageOptions) ui.Element`

Garage opens and closes a garage door; cue Toggle.

### `HomeSummary(s HomeStatus; o HomeSummaryOptions) ui.Element`

HomeSummary is an overview of the home's state. The status arrives by value, so

### `Humidity(percent float64; o HumidityOptions) ui.Element`

Humidity gauges relative humidity against a comfort band.

### `Light(name string; on *bool; level *float64; tone *int; o LightOptions) ui.Element`

Light switches a lamp, dims and tints it; cue Toggle.

### `Lock(name string; locked *bool; o LockOptions) ui.Element`

Lock locks and unlocks after a held press; cue Success.

### `Plug(name string; on *bool; watts float64; o PlugOptions) ui.Element`

Plug switches an outlet, showing its draw; cue Toggle.

### `Rooms(rooms []Room; picked *string; o RoomsOptions) ui.Element`

Rooms picks a room from a tab strip; cue Select.

### `Scene(scenes []SceneItem; active *string; o SceneOptions) ui.Element`

Scene runs one of the home's scenes; cue Tap.

### `Sensors(sensors []Sensor; o SensorsOptions) ui.Element`

Sensors lists door and window sensors with their state.

### `Speaker(name string; tr Track; playing *bool; volume *float64; o SpeakerOptions) ui.Element`

Speaker plays a track and sets volume; cue Tick.

### `Sprinklers(zones []Zone; running *string; o SprinklersOptions) ui.Element`

Sprinklers runs one zone with a countdown; cue Toggle.

### `Thermostat(name string; target *float64; current float64; o ThermostatOptions) ui.Element`

Thermostat dials a target temperature; cue Tick.

### `Vacuum(name string; state *VacuumState; battery float64; o VacuumOptions) ui.Element`

Vacuum starts and docks a robot vacuum; cue Tap.

## 类型

### `type AirQualityOptions { Title, Index string; Bands [4]string; Pollutants []Pollutant }`

### `type AutomationOptions { When, Then, Switch string }`

### `type BlindsOptions { Room, Open, Closed, Level, Position string }`

### `type CameraOptions { Room, Live, Offline, Format string }`

### `type DeviceOptions { Room, On, Off, Switch string }`

### `type EnergyOptions { Title, Unit, Peak string; Labels []string }`

### `type FanOptions { Room string; Speeds [4]string }`

### `type GarageOptions { Open, Closed, Opening, Closing, OpenDoor, CloseDoor string }`

### `type HomeStatus { Name string; Inside, Energy float64; Lights, On int; Locked bool; Alerts int }`

### `type HomeSummaryOptions { Inside, Lights, Devices, Energy, Degrees, Usage, Locked, Unlocked, Alerts string }`

### `type HumidityOptions { Title, Room, Unit, Dry, Comfortable, Humid string; Low, High float64 }`

### `type LightOptions { Room, Off, Level, Brightness, Switch string; Tones [3]string }`

### `type LockOptions { Hold time.Duration; Locked, Unlocked, Lock, Unlock, HoldLock, HoldOpen string }`

### `type PlugOptions { Room, Watts, Used, Switch string; Today float64 }`

### `type Pollutant { Name, Value, Unit string }`

### `type Room { Name, Icon string; On int }`

### `type RoomsOptions { Label, On string }`

### `type Rule { Name, When, Then, WhenIcon, ThenIcon, Last string }`

### `type SceneItem { Name, Icon string }`

### `type SceneOptions { Title string; Runs *int }`

### `type Sensor { Name, Room, Since string; Kind SensorKind; Open bool }`

### `type SensorKind { int }`

### `type SensorsOptions { Title, Open, Closed, AllClosed, Count, Empty string }`

### `type SpeakerOptions { Room, Play, Pause, Volume string }`

### `type SprinklersOptions { Title, Run, Stop, Length, Left string }`

### `type ThermostatOptions { Min, Max, Step float64; Unit, Now, Heating, Cooling, Idle, Warmer, Cooler string }`

### `type Track { Title, Artist string; Art *ui.Bitmap }`

### `type VacuumOptions { Room, Start, Dock, Battery string; States [3]string }`

### `type VacuumState { int }`

### `type Zone { Name string; Minutes int }`

## 常量

### `Cleaning `

### `Docked VacuumState`

### `DoorSensor SensorKind`

### `Returning `

### `WindowSensor `

