package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/fogleman/gg"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// Song is what the current music player reports.
type Song struct {
	Title, Artist, App string
	Pos, End           time.Duration
	At                 time.Time // when Pos was right
	Playing            bool
	Art                *image.RGBA // square
	Color              color.RGBA  // dark color taken from the cover
}

var media struct {
	sync.Mutex
	song Song
	want time.Time // last time something needed it
	run  bool
}

func usesMedia(l *Layout) bool {
	for _, w := range l.Widgets {
		if strings.Contains(w.Text, "{song}") || strings.Contains(w.Text, "{artist}") || w.Type == "media" || w.Type == "art" {
			return true
		}
	}
	return l.Bg == "album"
}

// useMedia keeps the music reader going while a layout needs it.
func useMedia(l *Layout) {
	if usesMedia(l) {
		nowPlaying()
	}
}

func nowPlaying() Song {
	media.Lock()
	defer media.Unlock()
	media.want = time.Now()
	if !media.run {
		media.run = true
		go func() {
			readMedia(func() bool {
				media.Lock()
				defer media.Unlock()
				return time.Since(media.want) < 10*time.Second
			}, func(s Song) {
				if s.Title == "" {
					s = windowSong()
				}
				media.Lock()
				media.song = s
				media.Unlock()
			})
			media.Lock()
			media.run = false
			media.Unlock()
		}()
	}
	return media.song
}

// windowSong falls back to Spotify's window title ("Artist - Song").
func windowSong() (s Song) {
	for _, w := range listWindows() {
		if w.Exe == "spotify.exe" {
			if a, t, ok := strings.Cut(w.Title, " - "); ok {
				return Song{Title: t, Artist: a, Playing: true}
			}
		}
	}
	return
}

var extra = regexp.MustCompile(`(?i)\s*([(\[](feat|ft|with|official|lyric|audio|video|visuali[sz]er|hd|4k|[^)\]]*remaster|[^)\]]*official)[^)\]]*[)\]]|\s-\s[^-]*(remaster|official|single version|lyrics)[^-]*$)`)

func cleanTitle(t string) string {
	if c := strings.TrimSpace(extra.ReplaceAllString(t, "")); c != "" {
		return c
	}
	return t
}

// withoutArtist takes the artist out of titles like "Artist - Song" and "Song | Artist", since the
// name is shown under it anyway.
func withoutArtist(t, artist string) string {
	low, a := strings.ToLower(t), strings.ToLower(strings.TrimSuffix(artist, " - Topic"))
	if len(a) < 3 || len(low) != len(t) {
		return t
	}
	symbol := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }
	if strings.HasPrefix(low, a) {
		if rest := strings.TrimLeft(t[len(a):], " "); rest != "" && strings.ContainsRune("-–—|:•·~", []rune(rest)[0]) {
			return strings.TrimLeftFunc(rest, func(r rune) bool { return r == ' ' || strings.ContainsRune("-–—|:•·~", r) })
		}
	}
	if strings.HasSuffix(low, a) {
		rest := strings.TrimRight(t[:len(t)-len(a)], " ")
		if r := []rune(rest); len(r) > 3 && symbol(r[len(r)-1]) && !strings.ContainsRune("&,.()\"'", r[len(r)-1]) {
			return strings.TrimRight(strings.TrimRight(string(r[:len(r)-1]), " "), "-–—|:•·~ ")
		}
	}
	return t
}

func cover(src image.Image, app string) (*image.RGBA, color.RGBA) {
	b := src.Bounds()
	n := min(b.Dx(), b.Dy())
	if strings.Contains(strings.ToLower(app), "spotify") && b.Dx() == 300 && b.Dy() == 300 && plainEdge(src) {
		b = image.Rect(b.Min.X+33, b.Min.Y, b.Min.X+267, b.Min.Y+234) // Spotify frames its covers
		n = 234
	}
	x, y := b.Min.X+(b.Dx()-n)/2, b.Min.Y+(b.Dy()-n)/2
	out := image.NewRGBA(image.Rect(0, 0, 240, 240))
	xdraw.CatmullRom.Scale(out, out.Rect, src, image.Rect(x, y, x+n, y+n), xdraw.Src, nil)
	// average, with colorful pixels counting most, then darkened so white text stays readable
	var r, g, bl, t float64
	for i := 0; i < len(out.Pix); i += 28 {
		p, q, s := float64(out.Pix[i]), float64(out.Pix[i+1]), float64(out.Pix[i+2])
		w := math.Max(p, math.Max(q, s)) - math.Min(p, math.Min(q, s)) + 4
		r, g, bl, t = r+p*w, g+q*w, bl+s*w, t+w
	}
	r, g, bl = r/t, g/t, bl/t
	k := math.Min(1, 58/math.Max(1, 0.3*r+0.59*g+0.11*bl))
	return out, color.RGBA{uint8(r * k), uint8(g * k), uint8(bl * k), 255}
}

func plainEdge(m image.Image) bool {
	b := m.Bounds()
	r0, g0, b0, a0 := m.At(b.Min.X+10, b.Min.Y+20).RGBA()
	for y := 30; y < 220; y += 10 {
		r, g, bl, a := m.At(b.Min.X+10, b.Min.Y+y).RGBA()
		if r != r0 || g != g0 || bl != b0 || a != a0 {
			return false
		}
	}
	return true
}

type artKey struct {
	art    *image.RGBA
	n      int
	radius float64
}

var artCache = map[artKey]*image.RGBA{} // guarded by renderMu

// stamp puts a finished picture on the canvas. Without a tilt that is a plain copy, many times faster
// than the drawing library's own way.
func stamp(dc *gg.Context, m *image.RGBA, x, y int) {
	x0, y0 := dc.TransformPoint(0, 0)
	x1, y1 := dc.TransformPoint(1, 0)
	if to, ok := dc.Image().(*image.RGBA); ok && x0 == 0 && y0 == 0 && x1 == 1 && y1 == 0 {
		draw.Draw(to, m.Rect.Add(image.Pt(x, y)), m, image.Point{}, draw.Over)
		return
	}
	dc.DrawImage(m, x, y)
}

func drawArt(dc *gg.Context, s Song, col color.NRGBA, x, y, W, H, radius float64) {
	n := math.Min(W, H)
	x, y = math.Round(x+(W-n)/2), math.Round(y+(H-n)/2)
	if s.Art == nil { // a plain tile with a note
		dc.DrawRoundedRectangle(x, y, n, n, math.Min(radius, n/2))
		dc.SetColor(alpha(col, 0.14))
		dc.Fill()
		dc.SetColor(alpha(col, 0.6))
		u := n / 16
		dc.DrawEllipse(x+6*u, y+11*u, 1.7*u, 1.3*u)
		dc.DrawEllipse(x+10.6*u, y+10*u, 1.7*u, 1.3*u)
		dc.DrawRectangle(x+7*u, y+4.6*u, 0.7*u, 6.4*u)
		dc.DrawRectangle(x+11.6*u, y+3.8*u, 0.7*u, 6.2*u)
		dc.MoveTo(x+7*u, y+4.6*u)
		dc.LineTo(x+12.3*u, y+3.6*u)
		dc.LineTo(x+12.3*u, y+5.2*u)
		dc.LineTo(x+7*u, y+6.2*u)
		dc.ClosePath()
		dc.Fill()
		return
	}
	key := artKey{s.Art, int(n), math.Min(radius, n/2)}
	m := artCache[key]
	if m == nil { // scaled and cut to shape once per song and size
		if len(artCache) > 12 {
			clear(artCache)
		}
		k := int(n)
		full := image.NewRGBA(image.Rect(0, 0, k, k))
		xdraw.CatmullRom.Scale(full, full.Rect, s.Art, s.Art.Rect, xdraw.Src, nil)
		m = image.NewRGBA(full.Rect)
		e := gg.NewContextForRGBA(m)
		e.DrawRoundedRectangle(0, 0, float64(k), float64(k), key.radius)
		e.Clip()
		e.DrawImage(full, 0, 0)
		artCache[key] = m
	}
	stamp(dc, m, int(x), int(y))
}

func drawMedia(dc *gg.Context, l *Layout, w *Widget, s Song, col color.NRGBA, x, y, W, H float64) {
	title, artist := cleanTitle(s.Title), s.Artist
	if w.RawTitle {
		title = s.Title
	} else {
		title = withoutArtist(title, artist)
	}
	if title == "" {
		title, artist = "Nothing playing", "Play a song to see it here"
	}
	title, artist = w.cased(title), w.cased(artist)
	sub := alpha(col, 0.75)
	if w.NameC != "" {
		sub = hexc(w.NameC, sub)
	}
	th := H
	if s.End > 0 && !w.NoBar {
		bh := math.Round(math.Max(3, math.Min(6, H*0.06)))
		th = H - bh*2.6
		// moves in 2% steps, so the cooler isn't sent a new picture every second
		f := s.progress()
		dc.SetColor(alpha(col, 0.25))
		dc.DrawRectangle(x, y+H-bh, W, bh)
		dc.Fill()
		dc.SetColor(col)
		dc.DrawRectangle(x, y+H-bh, W*f, bh)
		dc.Fill()
	}
	room, below := th, 0.0
	if !w.NoArtist && artist != "" {
		below = math.Min(th*0.36, 24)
		room = th - below - th*0.03
	}
	rows, size := lines(dc, l.Font, title, W, room, 3)
	each := math.Min(room/float64(len(rows)), size*1.14)
	top := y
	if w.NoArtist { // nothing under it: sit in the middle
		top += (room - each*float64(len(rows))) / 2
	} else {
		top += room - each*float64(len(rows))
	}
	dc.SetColor(col)
	for i, t := range rows {
		fitText(dc, l.Font, t, t, x, top+float64(i)*each, W, size/1.05, w.Align)
	}
	if below > 0 {
		dc.SetColor(sub)
		fitText(dc, l.Font, artist, artist, x, y+th-below, W, below*0.94, w.Align)
	}
}

func songInfo() map[string]any {
	media.Lock()
	defer media.Unlock()
	s := media.song
	return map[string]any{"title": s.Title, "artist": s.Artist, "app": s.App, "cover": s.Art != nil, "playing": s.Playing, "length": s.End.Seconds()}
}

// progress is how far into the song it is, 0 to 1, in 2% steps.
func (s Song) progress() float64 {
	if s.End <= 0 {
		return 0
	}
	p := s.Pos
	if s.Playing {
		p += time.Since(s.At)
	}
	return math.Floor(math.Max(0, math.Min(1, float64(p)/float64(s.End)))*50) / 50
}

func spinning(l *Layout) bool {
	for _, w := range l.Widgets {
		if w.Type == "art" && (w.Style == "record" || w.Style == "disc" || w.Style == "sleeve") {
			return nowPlaying().Playing
		}
	}
	return false
}

// The disc turns slowly on purpose: the cooler shows about 4 pictures a second, and at a real
// record's speed that would look like random jumps.
var disc struct {
	sync.Mutex
	angle float64
	at    time.Time
}

func discAngle(playing bool, speed float64) float64 {
	disc.Lock()
	defer disc.Unlock()
	if d := time.Since(disc.at).Seconds(); playing && d < 2 {
		disc.angle = math.Mod(disc.angle+d*0.6*speed, 2*math.Pi)
	}
	disc.at = time.Now()
	return disc.angle
}

// drawDisc draws the cover as the label of a record with a needle, or as a whole disc.
func drawDisc(dc *gg.Context, w *Widget, s Song, bg, col color.NRGBA, x, y, W, H float64, record bool) {
	n := math.Min(W, H)
	x, y = x+(W-n)/2, y+(H-n)/2
	r := n / 2
	cx, cy := x+r, y+r
	if record {
		r = n * 0.45
		cx, cy = x+r+n*0.01, y+n-r-n*0.01
	}
	circle := func(q float64, c color.Color) {
		dc.SetColor(c)
		dc.DrawCircle(cx, cy, q)
		dc.Fill()
	}
	black := color.NRGBA{16, 16, 17, 255}
	vinyl := hexc(w.VinylC, black)
	line := color.NRGBA{vinyl.R/2 + 44, vinyl.G/2 + 44, vinyl.B/2 + 46, 255}
	label := r
	if record {
		circle(r, vinyl)
		dc.SetColor(line)
		dc.SetLineWidth(1)
		for _, k := range []float64{0.92, 0.79, 0.66} {
			dc.DrawCircle(cx, cy, r*k)
			dc.Stroke()
		}
		label = r * 0.56
		if w.Center > 0 {
			label = r * math.Min(w.Center, 0.92)
		}
	}
	speed := w.Speed
	if speed == 0 {
		speed = 1
	} else if speed < 0 {
		speed = 0
	}
	a := discAngle(s.Playing, speed)
	if s.Art != nil {
		d := int(math.Ceil(label * 2))
		m := image.NewRGBA(image.Rect(0, 0, d, d))
		k := float64(d) / float64(s.Art.Rect.Dx()) // source to disc
		sin, cos := math.Sincos(a)
		h, sh := float64(d)/2, float64(s.Art.Rect.Dx())/2
		xdraw.BiLinear.Transform(m, f64.Aff3{k * cos, -k * sin, h - k*(cos*sh-sin*sh), k * sin, k * cos, h - k*(sin*sh+cos*sh)}, s.Art, s.Art.Rect, xdraw.Src, nil)
		round(m, label)
		stamp(dc, m, int(math.Round(cx-h)), int(math.Round(cy-h)))
	} else {
		circle(label, color.NRGBA{200, 16, 46, 255})
		sin, cos := math.Sincos(a)
		dc.SetColor(color.White) // a mark, so it can be seen turning
		dc.DrawCircle(cx+cos*label*0.66, cy+sin*label*0.66, label*0.1)
		dc.Fill()
	}
	if !record {
		circle(label*0.2, color.NRGBA{225, 225, 225, 255})
		circle(label*0.1, bg)
		return
	}
	circle(r*0.035, color.NRGBA{235, 235, 235, 255})
	if w.NoNeedle {
		return
	}
	// the needle starts at the rim, moves in with the song, and rests off the record when paused
	px, py := x+n*0.93, y+n*0.09
	reach := r * 1.02
	if s.Playing {
		reach = r * (0.93 - 0.31*s.progress())
	}
	t := 0.42 // where on the record it lands, clockwise from the right
	tx, ty := cx+math.Cos(t)*reach, cy+math.Sin(t)*reach
	if !s.Playing {
		tx, ty = px+n*0.01, y+n*0.72
	}
	arm := color.NRGBA{232, 232, 230, 255}
	dc.SetColor(arm)
	dc.SetLineCapRound()
	dc.SetLineWidth(n * 0.02)
	dc.DrawLine(px, py, tx, ty)
	dc.Stroke()
	l := math.Hypot(tx-px, ty-py)
	ux, uy := (tx-px)/l, (ty-py)/l
	dc.SetLineCapButt()
	dc.SetLineWidth(n * 0.05)
	dc.DrawLine(tx-ux*n*0.05, ty-uy*n*0.05, tx+ux*n*0.04, ty+uy*n*0.04)
	dc.Stroke()
	dc.DrawCircle(px, py, n*0.055)
	dc.Fill()
	dc.SetColor(black)
	dc.DrawCircle(px, py, n*0.022)
	dc.Fill()
}

// round cuts a square picture to a circle with a smooth edge.
func round(m *image.RGBA, r float64) {
	h := float64(m.Rect.Dx()) / 2
	for y := 0; y < m.Rect.Dy(); y++ {
		for x := 0; x < m.Rect.Dx(); x++ {
			d := r - math.Hypot(float64(x)+0.5-h, float64(y)+0.5-h)
			if d >= 1 {
				continue
			}
			p := m.Pix[y*m.Stride+x*4:][:4]
			for i := range p {
				p[i] = uint8(float64(p[i]) * math.Max(0, d))
			}
		}
	}
}
