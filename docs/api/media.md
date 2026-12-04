# media

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AlbumCard(c *ui.Context, title string; artist string; art *ui.Bitmap; playing *bool; o AlbumCardOptions)`

AlbumCard is a cover whose play button rises.

### `AudioPlayer(c *ui.Context, label string; clip Clip; pos *time.Duration; playing *bool; o AudioPlayerOptions)`

AudioPlayer plays a synthesized clip with play, seek and time.

### `AvatarUpload(c *ui.Context, label string; image *ui.Bitmap; f *Framing; o AvatarUploadOptions)`

AvatarUpload frames an image in a circle; save plays Success.

### `Captions(c *ui.Context, label string; lines []Caption; pos time.Duration; o CaptionsOptions)`

Captions shows the caption at pos, fading between lines.

### `Carousel(c *ui.Context, label string; n int; at *int; slide func(i int); o CarouselOptions)`

Carousel springs between slides; arrows, dots, keys, drags.

### `Cassette(c *ui.Context, label string; title string; playing bool; o CassetteOptions)`

Cassette turns its reels while playing.

### `Chapters(c *ui.Context, label string; chapters []Chapter; pos *time.Duration; o ChaptersOptions)`

Chapters lists chapters; picking one moves pos to its start.

### `Collage(c *ui.Context, label string; images []*ui.Bitmap; o CollageOptions)`

Collage sets one large image beside the rest.

### `Compare(c *ui.Context, label string; before *ui.Bitmap; after *ui.Bitmap; split *float64; o CompareOptions)`

Compare splits before and after at a dragged divider.

### `CoverFlow(c *ui.Context, label string; covers []*ui.Bitmap; at *int; o CoverFlowOptions)`

CoverFlow turns covers in 3D around the chosen one.

### `Cropper(c *ui.Context, label string; image *ui.Bitmap; crop *Crop; o CropperOptions)`

Cropper drags and resizes a crop box over an image.

### `DrumPad(c *ui.Context, label string; pads []sound.Piece; hit *int; o DrumPadOptions)`

DrumPad pads play drums and flash; hit is the last.

### `Equalizer(c *ui.Context, label string; bands []string; gains []float64; o EqualizerOptions)`

Equalizer edits band gains; the curve follows.

### `Filmstrip(c *ui.Context, label string; frames []*ui.Bitmap; pos time.Duration; total time.Duration; o FilmstripOptions)`

Filmstrip shows frames on film under a playhead at pos.

### `Gallery(c *ui.Context, label string; images []*ui.Bitmap; open *int; o GalleryOptions)`

Gallery is an image grid; open shows one large.

### `ImageFilters(c *ui.Context, label string; image *ui.Bitmap; filter *Filter; o ImageFiltersOptions)`

ImageFilters previews filter presets on a thumbnail strip.

### `ImageStack(c *ui.Context, label string; images []*ui.Bitmap; top *int; o ImageStackOptions)`

ImageStack fans images; a click brings the next forward.

### `ImageView(c *ui.Context, label string; image *ui.Bitmap; o ImageViewOptions)`

ImageView fades an image in; nil shows a loading placeholder.

### `Lyrics(c *ui.Context, label string; lines []Line; pos time.Duration; o LyricsOptions)`

Lyrics lights the line at pos and scrolls to it.

### `MediaGrid(c *ui.Context, label string; items []MediaItem; picked *int; o MediaGridOptions)`

MediaGrid shows photos and clips with type badges.

### `Metronome(c *ui.Context, label string; bpm *float64; playing *bool; o MetronomeOptions)`

Metronome swings an arm at bpm and ticks each beat.

### `MiniBar(c *ui.Context, track Track; playing *bool; pos time.Duration; o MiniBarOptions)`

MiniBar is a compact player row with progress.

### `NetImage(c *ui.Context, label string; url string; o NetImageOptions)`

NetImage draws a remote image over a themed placeholder.

### `NowPlaying(c *ui.Context, track Track; pos time.Duration; o NowPlayingOptions)`

NowPlaying shows a track's cover, title, artist and progress.

### `PhotoGrid(c *ui.Context, label string; images []*ui.Bitmap; o PhotoGridOptions)`

PhotoGrid lays out mixed sizes; tiles lift.

### `Piano(c *ui.Context, label string; note *int; o PianoOptions)`

Piano keys play notes and press down.

### `PlayerControls(c *ui.Context, label string; playing *bool; shuffle *bool; repeat *Repeat; o PlayerControlsOptions)`

PlayerControls has previous, play, next, shuffle and repeat.

### `Playlist(c *ui.Context, label string; tracks []Track; playing *int; o PlaylistOptions)`

Playlist lists tracks; the playing one shows moving bars.

### `PodcastCard(c *ui.Context, episode Track; playing *bool; o PodcastCardOptions)`

PodcastCard shows an episode with its show, length and play.

### `Polaroids(c *ui.Context, label string; images []*ui.Bitmap; captions []string; o PolaroidsOptions)`

Polaroids stacks tilted prints; the top one lifts on hover.

### `QualityMenu(c *ui.Context, label string; names []string; at *int; open *bool; o QualityMenuOptions)`

QualityMenu picks a quality; the chosen one is checked.

### `Recorder(c *ui.Context, label string; state *Take; level float64; o RecorderOptions)`

Recorder records, pauses and stops with level and time.

### `Scrubber(c *ui.Context, label string; frames []*ui.Bitmap; pos *time.Duration; total time.Duration; o ScrubberOptions)`

Scrubber scrubs pos; a preview frame rides over the track.

### `SeekBar(c *ui.Context, label string; pos *time.Duration; buffered time.Duration; total time.Duration; o SeekBarOptions)`

SeekBar seeks pos, showing buffered and played parts.

### `Slideshow(c *ui.Context, label string; n int; at *int; slide func(i int); o SlideshowOptions)`

Slideshow advances slides on a timer under a progress bar.

### `Spectrum(c *ui.Context, label string; playing bool; o SpectrumOptions)`

Spectrum moves its bars like a spectrum while playing.

### `SpeedMenu(c *ui.Context, label string; speeds []float64; speed *float64; open *bool; o SpeedMenuOptions)`

SpeedMenu picks a playback speed from a list.

### `Stories(c *ui.Context, label string; n int; at *int; slide func(i int); o StoriesOptions)`

Stories advances slides under segment bars; a tap skips.

### `ThumbStrip(c *ui.Context, label string; images []*ui.Bitmap; at *int; o ThumbStripOptions)`

ThumbStrip shows the image at picked by its thumbnail.

### `Tuner(c *ui.Context, label string; freq *float64; lo float64; hi float64; o TunerOptions)`

Tuner is a dial over a sliding band.

### `Turntable(c *ui.Context, label string; art *ui.Bitmap; playing bool; o TurntableOptions)`

Turntable spins a record while playing; the arm swings on.

### `VideoFrame(c *ui.Context, label string; poster *ui.Bitmap; pos *time.Duration; total time.Duration; playing *bool; o VideoFrameOptions)`

VideoFrame is a poster with play and controls.

### `Visualizer(c *ui.Context, label string; art *ui.Bitmap; playing bool; o VisualizerOptions)`

Visualizer rings moving bars around a cover while playing.

### `Volume(c *ui.Context, label string; level *float64; o VolumeOptions)`

Volume is a mute speaker and a 0–100 slider.

### `Waveform(c *ui.Context, label string; levels []float64; played float64; o WaveformOptions)`

Waveform draws a clip's levels; the played part is tinted.

### `ZoomImage(c *ui.Context, label string; image *ui.Bitmap; zoom *float64; o ZoomImageOptions)`

ZoomImage zooms in quarter steps; drags pan.

## 类型

### `type AlbumCardOptions { Play string; Width float32 (Width of the card; zero gives the default.) }`

### `type AudioPlayerOptions { Play, Seek string }`

### `type AvatarUploadOptions { Max float64 (Max zoom; zero gives 3.); Size float32 (Size of the crop view; zero gives the default.); Zoom, Pan, Save string; Format string (Format writes the zoom; "%.1f×" when empty.) }`

### `type Caption { From, To time.Duration; Text string }`

### `type CaptionsOptions`

### `type CarouselOptions { Height float32 (Height of a slide; zero gives the default.); Slide, Back, Forth string (Slide names a dot by number; "Slide %d" by default.) }`

### `type CassetteOptions { Width float32 (Width of the tape; zero gives the default.) }`

### `type Chapter { Title string; At time.Duration }`

### `type ChaptersOptions`

### `type Clip { Notes []float64; Beat time.Duration }`

### `type CollageOptions { Gap float32 (Gap between images; zero gives the default.); Height float32 (Height of the collage; zero gives the default.) }`

### `type CompareOptions { Before, After string }`

### `type CoverFlowOptions { Size float32 (Size of a cover; zero gives the default.); Item string (Item names a cover by number; "Cover %d" by default.) }`

### `type Crop { X, Y, W, H float64 }`

### `type CropperOptions { Min float64 (Min side as a fraction; zero gives 0.1.); Move string (Move names the box; Corners its grips, top left first.); Corners [4]string }`

### `type DrumPadOptions { Names []string (Names label the pads; the piece names when empty.); Columns int (Columns per row; zero gives 3.) }`

### `type EqualizerOptions { Range float64 (Range bounds gains in dB; 12 by default.); Step float64 (Step snaps a gain; zero gives 1.); Height float32 (Height of a slider; zero gives the default.) }`

### `type FilmstripOptions { Height float32 (Height of a frame; zero gives the default.) }`

### `type Filter { uint8 }`

### `type Framing { Zoom, X, Y float64 }`

### `type GalleryOptions { Columns int (Columns per row; zero gives 3.); Item string (Item names a tile by number; "Photo %d" by default.); Back, Forth, Close string }`

### `type ImageFiltersOptions { Names []string (Names label the filters in order; English when empty.); Height float32 (Height of the preview; zero gives the default.) }`

### `type ImageStackOptions { Size float32 (Size is a card's width; zero gives the default.) }`

### `type ImageViewOptions { Ratio float32 (Ratio is width over height; zero gives 4:3.); Fit ui.Fit (Fit is Contain, Cover or FillBox.) }`

### `type Line { At time.Duration; Text string }`

### `type LyricsOptions { Height float32 (Height of the view; zero gives the default.) }`

### `type MediaGridOptions { Columns int (Columns per row; zero gives 3.); Photo, Clip string (Photo and Clip name the badges.) }`

### `type MediaItem { Name string; Image *ui.Bitmap; Length time.Duration }`

### `type MetronomeOptions { Min, Max float64 (Min and Max bound tempo; defaults 40, 220.); Tempo, Play string (Tempo names the stepper, Play the button.); Format string (Format writes the tempo; "%.0f BPM" when empty.) }`

### `type MiniBarOptions { Play string }`

### `type NetImageOptions { Ratio float32 (Ratio is width over height; zero gives square.); Fit ui.Fit (Fit is Contain, Cover or FillBox.); MaxSide int (MaxSide caps the decoded edge; zero uses the default.); NoFade bool (NoFade keeps the image from fading in.) }`

### `type NowPlayingOptions`

### `type PhotoGridOptions { Columns int (Columns per row; zero gives 3.) }`

### `type PianoOptions { From int (From is the lowest white MIDI key; zero gives C4.); Keys int (Keys counts white keys; zero gives 14.); Height float32 (Height of the keys; zero gives the default.) }`

### `type PlayerControlsOptions { Previous, Next, Shuffle, Repeat, Play string }`

### `type PlaylistOptions`

### `type PodcastCardOptions { Minutes, Play string (Minutes writes the length; "%d min" by default.) }`

### `type PolaroidsOptions { Size float32 (Size of a photo; zero gives the default.) }`

### `type QualityMenuOptions`

### `type RecorderOptions { Record, Pause, Resume, Stop string }`

### `type Repeat { uint8 }`

### `type ScrubberOptions { Step time.Duration (Step is a key's move; zero gives 1 s.) }`

### `type SeekBarOptions { Step time.Duration (Step is a key's seek; zero gives 5 s.) }`

### `type SlideshowOptions { Every time.Duration (Every is a slide's time; zero gives 4 s.); Height float32 (Height of a slide; zero gives the default.) }`

### `type SpectrumOptions { Bars int (Bars counts the bands; zero gives 24.); Height float32 (Height of the bars; zero gives the default.) }`

### `type SpeedMenuOptions { Format string (Format writes a speed; "%g×" when empty.) }`

### `type StoriesOptions { Every time.Duration (Every is a slide's time; zero gives 5 s.); Height float32 (Height of a slide; zero gives the default.) }`

### `type Take { uint8 }`

### `type ThumbStripOptions { Height float32 (Height of the main image; zero gives the default.); Item string (Item names a thumbnail by number; "Photo %d" by default.) }`

### `type Track { Title, Artist string; Length time.Duration; Cover *ui.Bitmap }`

### `type TunerOptions { Step float64 (Step is one detent; zero gives 0.1.); Format string (Format writes the frequency; "%.1f MHz" when empty.) }`

### `type TurntableOptions { Size float32 (Size is the record's width; zero gives the default.) }`

### `type VideoFrameOptions { Play, Seek string }`

### `type VisualizerOptions { Bars int (Bars counts the bands; zero gives 48.); Size float32 (Size is the ring's width; zero gives the default.) }`

### `type VolumeOptions { Mute, Unmute string }`

### `type WaveformOptions { Height float32 (Height of the bars; zero gives the default.) }`

### `type ZoomImageOptions { Max float64 (Max zoom; zero gives 4.); Height float32 (Height of the view; zero gives the default.); In, Out string }`

## 常量

### `Cool `

### `Faded `

### `Idle Take`

### `Mono `

### `Original Filter`

### `Paused `

### `Recording `

### `RepeatAll `

### `RepeatOff Repeat`

### `RepeatOne `

### `Soft `

### `Warm `

