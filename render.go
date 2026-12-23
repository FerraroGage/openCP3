package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
)

const LW, LH = 240, 320

var fontFiles = map[string]string{"Bahnschrift": "bahnschrift.ttf", "Segoe UI": "segoeuib.ttf", "Segoe UI Light": "segoeuil.ttf", "Consolas": "consolab.ttf", "Impact": "impact.ttf", "Georgia": "georgiab.ttf", "Comic Sans": "comicbd.ttf"}
var fonts = map[string]*truetype.Font{}
var faces = map[string]font.Face{}

func face(name string, size float64) font.Face {
	size = math.Max(6, math.Round(size*2)/2)
	key := fmt.Sprint(name, size)
	if f, ok := faces[key]; ok {
		return f
	}
	t, ok := fonts[name]
	if !ok {
		f, has := fontFiles[name]
		if !has {
			f, has = installedFonts()[name]
		}
		if has {
			if !filepath.IsAbs(f) {
				f = filepath.Join(os.Getenv("WINDIR"), "Fonts", f)
			}
			if b, err := os.ReadFile(f); err == nil {
				t, _ = truetype.Parse(b)
			}
		}
		if t == nil {
			t, _ = truetype.Parse(gobold.TTF)
		}
		fonts[name] = t
	}
	if len(faces) > 300 {
		faces = map[string]font.Face{}
	}
	f := truetype.NewFace(t, &truetype.Options{Size: size, DPI: 72})
	faces[key] = f
	return f
}

// fonts that cover other alphabets and symbols, tried when the chosen one lacks a letter
var spares = []string{"segoeuib.ttf", "yugothb.ttc", "malgunbd.ttf", "msyhbd.ttc", "seguisym.ttf"}

func missing(name, s string) int {
	face(name, 20) // loads it
	n := 0
	for _, r := range s {
		if r != ' ' && fonts[name].Index(r) == 0 {
			n++
		}
	}
	return n
}

// drawable picks a font that has every letter, or leaves out the odd symbol no font has, so a song
// title never shows an empty box.
func drawable(name, s string) (string, string) {
	lost := missing(name, s)
	if lost == 0 {
		return name, s
	}
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) && fonts[name].Index(r) == 0 {
			letters++
		}
	}
	if letters > 0 {
		for _, f := range spares {
			if _, ok := fontFiles["spare "+f]; !ok {
				fontFiles["spare "+f] = f
			}
			if n := missing("spare "+f, s); n < lost {
				name, lost = "spare "+f, n
			}
		}
	}
	s = strings.Map(func(r rune) rune {
		if r != ' ' && fonts[name].Index(r) == 0 {
			if unicode.IsLetter(r) {
				return r
			}
			return -1
		}
		return r
	}, s)
	return name, strings.Join(strings.Fields(s), " ")
}

var colorNone = color.NRGBA{A: 255}

func hexc(s string, def color.NRGBA) color.NRGBA {
	s = strings.TrimPrefix(s, "#")
	if n, err := strconv.ParseUint(s, 16, 32); err == nil && len(s) == 6 {
		return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
	}
	return def
}
func alpha(c color.NRGBA, a float64) color.NRGBA { c.A = uint8(a * 255); return c }

// ---- image / gif background cache
type picture struct {
	key    string
	frames []*image.RGBA
	delays []int
	total  int
}

var pics = map[string]*picture{}
var pic *picture = &picture{}

// place draws src over the screen: fitted or filling, then zoomed and shifted.
func place(src image.Image, l *Layout) *image.RGBA {
	return placeAt(src, l.Fit, l.Zoom, l.PanX, l.PanY)
}

func placeAt(src image.Image, fit string, zoom, panX, panY float64) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, LW, LH))
	b := src.Bounds()
	if b.Empty() {
		return dst
	}
	if zoom == 0 {
		zoom = 1
	}
	sx, sy := float64(LW)/float64(b.Dx()), float64(LH)/float64(b.Dy())
	s := math.Max(sx, sy)
	if fit == "fit" {
		s = math.Min(sx, sy)
	}
	s *= math.Max(0.2, math.Min(zoom, 6))
	w, h := int(math.Round(float64(b.Dx())*s)), int(math.Round(float64(b.Dy())*s))
	// pan 1 brings the far edge to the screen edge (or slides a smaller picture to the side)
	x := (LW-w)/2 - int(math.Round(panX*math.Abs(float64(w-LW))/2))
	y := (LH-h)/2 - int(math.Round(panY*math.Abs(float64(h-LH))/2))
	xdraw.BiLinear.Scale(dst, image.Rect(x, y, x+w, y+h), src, b, xdraw.Src, nil)
	return dst
}

// shrink keeps a copy that is sharp up to about 2x zoom without holding a full-size photo or GIF.
func shrink(src image.Image) *image.RGBA {
	b := src.Bounds()
	k := math.Min(1, math.Max(480/float64(b.Dx()), 640/float64(b.Dy())))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(b.Dx())*k)), max(1, int(float64(b.Dy())*k))))
	xdraw.BiLinear.Scale(dst, dst.Rect, src, b, xdraw.Src, nil)
	return dst
}

func loadPic(name string) {
	if p, ok := pics[name]; ok {
		pic = p
		return
	}
	if len(pics) > 5 {
		pics = map[string]*picture{}
	}
	pic = &picture{key: name}
	pics[name] = pic
	p := filepath.Join(dataDir(), "images", filepath.Base(name))
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	if strings.HasSuffix(strings.ToLower(name), ".gif") {
		g, err := gif.DecodeAll(f)
		if err != nil {
			return
		}
		canvas := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
		for i, fr := range g.Image {
			if i >= 300 {
				break
			}
			var prev *image.RGBA
			if g.Disposal[i] == gif.DisposalPrevious {
				prev = image.NewRGBA(canvas.Rect)
				copy(prev.Pix, canvas.Pix)
			}
			draw.Draw(canvas, fr.Bounds(), fr, fr.Bounds().Min, draw.Over)
			pic.frames = append(pic.frames, shrink(canvas))
			d := g.Delay[i]
			if d < 2 {
				d = 10
			}
			pic.delays = append(pic.delays, d*10)
			pic.total += d * 10
			if g.Disposal[i] == gif.DisposalBackground {
				draw.Draw(canvas, fr.Bounds(), image.Transparent, image.Point{}, draw.Src)
			} else if prev != nil {
				canvas = prev
			}
		}
		return
	}
	if im, _, err := image.Decode(f); err == nil {
		pic.frames = []*image.RGBA{shrink(im)}
	}
}

func (p *picture) now() *image.RGBA {
	if len(p.frames) == 0 {
		return nil
	}
	if len(p.frames) == 1 || p.total == 0 {
		return p.frames[0]
	}
	t := int(time.Now().UnixMilli() % int64(p.total))
	for i, d := range p.delays {
		if t < d {
			return p.frames[i]
		}
		t -= d
	}
	return p.frames[0]
}

var metricName = map[string]string{"cpu": "CPU", "cputemp": "CPU", "cpupower": "CPU", "cpuclock": "CPU", "gpu": "GPU", "gputemp": "GPU", "gpupower": "GPU", "gpuclock": "GPU", "gpufan": "GPU FAN",
	"ram": "RAM", "ramgb": "RAM", "vram": "VRAM", "vramgb": "VRAM", "disk": "DISK C", "down": "DOWN", "up": "UP", "pump": "PUMP", "fan": "FAN"}

// the widest text each unit needs, so numbers keep their size as they change
var probes = map[string]string{"MB/s": "88.8 MB/s", "KB/s": "88.8 KB/s", "GHz": "8.88 GHz", "MHz": "8888 MHz", "GB": "88.8 GB", "W": "888 W"}

// what a widget reads: pumps and fans can point at one chosen sensor
func (w *Widget) source() string {
	if (w.Type == "pump" || w.Type == "fan") && w.Sensor != "" {
		return "fan:" + w.Sensor
	}
	return w.Type
}

func fitText2(dc *gg.Context, s string) {
	dc.SetColor(color.White)
	fitText(dc, "Segoe UI", s, s, 16, 205, 208, 22, "center")
}

func metric(c *Config, s *Snapshot, t string) (val, unit string, frac float64) {
	v, ok := s.V[t]
	if !ok {
		return "--", "", 0
	}
	if t == "pump" || t == "fan" || strings.HasPrefix(t, "fan:") {
		return fmt.Sprintf("%.0f", v), "RPM", v / 3500
	}
	switch t {
	case "cpupower", "gpupower":
		most := 150.0
		if t == "gpupower" {
			most = 350
		}
		return fmt.Sprintf("%.0f", v), "W", v / most
	case "cpuclock":
		return fmt.Sprintf("%.2f", v/1000), "GHz", v / 5000
	case "gpuclock":
		return fmt.Sprintf("%.0f", v), "MHz", v / 2800
	case "ramgb", "vramgb":
		if all := s.V[strings.TrimSuffix(t, "gb")+"total"]; all > 0 {
			frac = v / all
		}
		return fmt.Sprintf("%.1f", v), "GB", frac
	case "cputemp", "gputemp":
		frac = v / 100
		if c.Fahrenheit {
			v = v*9/5 + 32
		}
		return fmt.Sprintf("%.0f", v), "°", frac
	case "down", "up": // bytes per second, on a log scale up to ~125 MB/s
		frac = math.Log10(1+v/1000) / 5.1
		if v >= 1e6 {
			return fmt.Sprintf("%.1f", v/1e6), "MB/s", frac
		}
		return fmt.Sprintf("%.0f", v/1e3), "KB/s", frac
	}
	return fmt.Sprintf("%.0f", v), "%", v / 100
}

var textShadow bool // drop shadow for text on busy backgrounds

// fitted text: as large as the box allows
func fitText(dc *gg.Context, fnt, s, probe string, x, y, w, h float64, align string) {
	same := s == probe
	if fnt, s = drawable(fnt, s); same {
		probe = s
	}
	size := h * 1.05
	dc.SetFontFace(face(fnt, size))
	if tw, _ := dc.MeasureString(probe); tw > w && tw > 0 {
		size *= w / tw
		dc.SetFontFace(face(fnt, size-0.5))
	}
	ax, px := 0.0, x
	if align == "center" {
		ax, px = 0.5, x+w/2
	} else if align == "right" {
		ax, px = 1, x+w
	}
	// centre on cap height so digits sit in the middle of the box
	if textShadow {
		dc.Push()
		dc.SetRGBA(0, 0, 0, 0.6)
		dc.DrawStringAnchored(s, px+1.5, y+h/2+size*0.36+1.5, ax, 0)
		dc.Pop()
	}
	if textEdge > 0 {
		dc.Push()
		dc.SetColor(textEdgeC)
		for i := 0; i < 16; i++ {
			a := float64(i) * math.Pi / 8
			dc.DrawStringAnchored(s, px+math.Cos(a)*textEdge, y+h/2+size*0.36+math.Sin(a)*textEdge, ax, 0)
		}
		dc.Pop()
	}
	dc.DrawStringAnchored(s, px, y+h/2+size*0.36, ax, 0)
}

var litBg color.RGBA // last background color taken from SignalRGB

func far(a, b color.RGBA, n int) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) > n || int(y)-int(x) > n }
	return d(a.R, b.R) || d(a.G, b.G) || d(a.B, b.B)
}

var renderMu sync.Mutex // guards the font, image and capture caches

func render(c *Config) *image.RGBA { return renderAs(c, false) }

func renderAs(c *Config, thumb bool) *image.RGBA {
	renderMu.Lock()
	defer renderMu.Unlock()
	l := &c.Layouts[c.Active]
	s := getSnap()
	if thumb && len(s.Procs) == 0 { // apps are only read while a layout that lists them is showing
		s.Procs = []Proc{{Name: "Fallout4", CPU: 31}, {Name: "chrome", CPU: 12}, {Name: "Discord", CPU: 5}, {Name: "Spotify", CPU: 3}, {Name: "explorer", CPU: 1}}
	}
	img := image.NewRGBA(image.Rect(0, 0, LW, LH))
	c1 := hexc(l.C1, color.NRGBA{0, 0, 0, 255})
	if !c.overlay {
		draw.Draw(img, img.Rect, image.NewUniform(c1), image.Point{}, draw.Src)
	}
	dc := gg.NewContextForRGBA(img)
	var base color.Color = c1
	textShadow = l.Shadow
	grid, live := rgbNow()
	bg := l.Bg
	if c.overlay {
		bg = ""
	}
	switch bg {
	case "rgb":
		if live {
			r, g, b := grid.mean()
			// small wobbles in the lighting would redraw the whole screen for nothing
			if q := (color.RGBA{uint8(r), uint8(g), uint8(b), 255}); far(q, litBg, 5) {
				litBg = q
			}
			base = litBg
			draw.Draw(img, img.Rect, image.NewUniform(base), image.Point{}, draw.Src)
		}
	case "album":
		if m := nowPlaying(); m.Art != nil {
			base = m.Color
			draw.Draw(img, img.Rect, image.NewUniform(base), image.Point{}, draw.Src)
		}
	case "image":
		loadPic(l.Image)
		if p := pic.now(); p != nil {
			draw.Draw(img, img.Rect, place(p, l), image.Point{}, draw.Over)
		}
	case "video":
		if v := videoFrame(l.Video, thumb); v != nil {
			draw.Draw(img, img.Rect, place(v, l), image.Point{}, draw.Over)
		} else {
			dc.SetColor(color.NRGBA{255, 255, 255, 60})
			dc.MoveTo(102, 130)
			dc.LineTo(102, 190)
			dc.LineTo(152, 160)
			dc.ClosePath()
			dc.Fill()
			if l.Video == "" && !thumb {
				fitText2(dc, "Paste a YouTube link")
			}
		}
	case "window":
		if thumb {
			break
		}
		if w := captureWindow(l.Window, l.WinExe); w != nil {
			draw.Draw(img, img.Rect, place(w, l), image.Point{}, draw.Over)
		} else {
			dc.SetColor(color.White)
			msg := "Pick a window"
			if l.Window != "" {
				msg = "Window is closed or minimized"
			}
			fitText(dc, "Segoe UI", msg, msg, 16, 145, 208, 22, "center")
		}
	}
	if l.Pattern != "" && (l.Bg == "color" || l.Bg == "album" || l.Bg == "rgb") {
		draw.Draw(img, img.Rect, pattern(l, base), image.Point{}, draw.Src)
	}
	if thumb && (l.Bg == "monitor" || l.Bg == "window") && len(l.Widgets) == 0 {
		dc.SetColor(color.NRGBA{120, 140, 170, 255})
		dc.SetLineWidth(8)
		dc.DrawRoundedRectangle(50, 95, 140, 100, 8)
		dc.Stroke()
		dc.DrawRectangle(50, 95, 140, 22)
		dc.Fill()
	}
	if l.Bg == "monitor" && !thumb {
		if m := captureMonitor(l.Monitor); m != nil {
			draw.Draw(img, img.Rect, place(m, l), image.Point{}, draw.Over)
		} else {
			fitText2(dc, "No extra screen yet")
		}
	}
	if !c.overlay && !thumb && c.Detail != 2 && (l.Bg == "video" || l.Bg == "window" || l.Bg == "monitor" || l.Bg == "image" && strings.HasSuffix(strings.ToLower(l.Image), ".gif")) {
		wide := 1
		if c.Detail == 1 {
			wide = 2
		}
		soften(img, wide, 2)
	}
	if !c.overlay {
		blur(img, int(l.Blur))
	}
	if l.Gray && !c.overlay {
		gray(img)
	}
	if l.Dim > 0 {
		dc.SetColor(color.NRGBA{0, 0, 0, uint8(math.Min(l.Dim, 1) * 255)})
		dc.DrawRectangle(0, 0, LW, LH)
		dc.Fill()
	}
	accent := hexc(l.Accent, color.NRGBA{255, 255, 255, 255})
	if l.Follow && live {
		r, g, b := grid.mean()
		// keep it readable: lift to full value
		if m := max(r, g, b); m > 0 {
			accent = color.NRGBA{uint8(r * 255 / m), uint8(g * 255 / m), uint8(b * 255 / m), 255}
		}
	}
	for i := range l.Widgets {
		g := &grid
		if !live {
			g = nil
		}
		drawItem(img, dc, c, l, &l.Widgets[i], &s, accent, g)
	}
	if l.Frame > 0 {
		dc.SetColor(hexc(l.FrameC, accent))
		dc.DrawRectangle(0, 0, LW, l.Frame)
		dc.DrawRectangle(0, LH-l.Frame, LW, l.Frame)
		dc.DrawRectangle(0, 0, l.Frame, LH)
		dc.DrawRectangle(LW-l.Frame, 0, l.Frame, LH)
		dc.Fill()
	}
	textShadow = false
	if t, ok := s.V["gputemp"]; ok && c.GpuWarn > 0 && t >= float64(c.GpuWarn) && !thumb {
		dc.SetColor(color.NRGBA{190, 20, 20, 255})
		dc.DrawRectangle(0, LH-44, LW, 44)
		dc.Fill()
		dc.SetColor(color.White)
		_, u, _ := metric(c, &s, "gputemp")
		v, _, _ := metric(c, &s, "gputemp")
		msg := "GPU hot: " + v + u
		fitText(dc, "Segoe UI", msg, msg, 10, LH-37, LW-20, 30, "center")
	}
	if c.Brightness < 1 && c.overlay {
		draw.Draw(img, img.Rect, image.NewUniform(color.NRGBA{A: uint8(255 * (1 - c.Brightness))}), image.Point{}, draw.Over)
	} else if c.Brightness < 1 {
		for i := range img.Pix {
			if i%4 != 3 {
				img.Pix[i] = uint8(float64(img.Pix[i]) * c.Brightness)
			}
		}
	}
	return img
}

func drawWidget(dc *gg.Context, c *Config, l *Layout, w *Widget, s *Snapshot, accent color.NRGBA) {
	if w.Font != "" {
		own := *l
		own.Font = w.Font
		l = &own
	}
	col := hexc(w.Color, accent)
	if w.Color == "@2" {
		col = hexc(l.Accent2, accent)
	}
	col = w.heat(c, s, col)
	if w.alert(c, s) {
		col = hexc(w.WarnC, color.NRGBA{230, 40, 40, 255})
	}
	x, y, W, H := w.X, w.Y, math.Max(w.W, 8), math.Max(w.H, 8)
	dc.SetColor(col)
	switch w.Type {
	case "shape":
		drawShape(dc, w, col, nil)
		return
	case "box":
		a := w.Alpha
		if a == 0 {
			a = 0.4
		}
		dc.SetColor(alpha(col, a))
		dc.DrawRoundedRectangle(x, y, W, H, math.Min(w.Radius, math.Min(W, H)/2))
		dc.Fill()
		return
	case "trio":
		r := math.Min(W, H) / 2
		lw := r * 0.17
		read := []string{"cpu", "gpu", "ram"}
		if w.Rings != "" {
			read = strings.Split(w.Rings, ",")
		}
		for i, t := range read[:min(3, len(read))] {
			_, _, f := metric(c, s, t)
			q := []color.NRGBA{col, hexc(l.Accent2, col), {255, 255, 255, 255}}[i]
			if i == 2 && lumOf(hexc(l.C1, color.NRGBA{})) > 0.6 {
				q = color.NRGBA{40, 40, 40, 255}
			}
			rr := r - lw/2 - float64(i)*lw*1.28
			dc.SetLineWidth(lw)
			dc.SetLineCapRound()
			dc.SetColor(w.track(q, 0.17))
			dc.DrawCircle(x+W/2, y+H/2, rr)
			dc.Stroke()
			if f = math.Min(f, 1); f > 0.004 {
				dc.SetColor(q)
				dc.DrawArc(x+W/2, y+H/2, rr, -math.Pi/2, -math.Pi/2+2*math.Pi*f)
				dc.Stroke()
			}
		}
		return
	case "clock":
		if w.Style == "stacked" {
			t, hh, gap := w.now(), "03", H*0.03
			if w.h24(c) {
				hh = "15"
			}
			n := 2.0
			if w.Seconds {
				n = 3
			}
			each := (H - gap*2*(n-1)) / n
			fitText(dc, l.Font, t.Format(hh), "00", x, y, W, each, w.Align)
			if w.Color == "" || w.Color == "@2" {
				dc.SetColor(hexc(l.Accent2, col))
			}
			fitText(dc, l.Font, t.Format("04"), "00", x, y+each+gap*2, W, each, w.Align)
			if w.Seconds {
				dc.SetColor(alpha(col, 0.6))
				fitText(dc, l.Font, t.Format("05"), "00", x, y+2*(each+gap*2), W, each, w.Align)
			}
			return
		}
		if w.Style == "analog" {
			analog(dc, w, x+W/2, y+H/2, math.Min(W, H)/2-2, col)
			return
		}
		if w.Style == "flip" {
			flipClock(dc, c, l, w, col)
			return
		}
		if w.Style == "numerals" {
			numerals(dc, l, w, col)
			return
		}
		if w.Style == "orbit" {
			orbit(dc, c, l, w, col)
			return
		}
		if w.Style == "words" {
			wordClock(dc, l, w, col)
			return
		}
		t, probe := clockText(c, w, W/H)
		fitText(dc, l.Font, t, probe, x, y, W, H, w.Align)
		return
	case "until":
		drawUntil(dc, l, w, col)
		return
	case "date":
		if w.Style == "month" {
			month(dc, l, w, col)
			return
		}
		f, ok := dateLayouts[w.Format]
		if !ok {
			f = dateLayouts[""]
		}
		fitText(dc, l.Font, w.cased(w.now().Format(f)), w.cased(dateProbes[w.Format]), x, y, W, H, w.Align)
		return
	case "text":
		t := w.cased(fillIn(c, s, w, w.Text))
		fitText(dc, l.Font, t, t, x, y, W, H, w.Align)
		return
	case "art":
		if w.Style == "sleeve" {
			drawSleeve(dc, w, nowPlaying(), hexc(l.C1, color.NRGBA{}), col, x, y, W, H)
			return
		}
		if w.Style == "record" || w.Style == "disc" {
			drawDisc(dc, w, nowPlaying(), hexc(l.C1, color.NRGBA{}), col, x, y, W, H, w.Style == "record")
			return
		}
		drawArt(dc, nowPlaying(), col, x, y, W, H, w.Radius)
		return
	case "media":
		drawMedia(dc, l, w, nowPlaying(), col, x, y, W, H)
		return
	case "procs":
		rows := max(1, int(H/27))
		if w.Rows > 0 {
			rows = w.Rows
		}
		rh := H / float64(rows)
		for i := 0; i < rows && i < len(s.Procs); i++ {
			p, ry := s.Procs[i], y+float64(i)*rh
			dc.SetColor(alpha(col, 0.16))
			if w.NoBar {
				dc.SetColor(color.Transparent)
			}
			dc.DrawRectangle(x, ry, math.Max(2, W*math.Min(1, p.CPU/100)), rh-4)
			dc.Fill()
			dc.SetColor(col)
			n := w.cased(strings.TrimSuffix(p.Name, ".exe"))
			dc.SetFontFace(face(l.Font, math.Min(rh*0.58, 18)))
			for len(n) > 3 {
				if tw, _ := dc.MeasureString(n); tw <= W*0.7 {
					break
				}
				r := []rune(n)
				n = string(r[:len(r)-1])
			}
			dc.DrawStringAnchored(n, x+5, ry+(rh-4)/2, 0, 0.36)
			dc.DrawStringAnchored(fmt.Sprintf("%.0f%%", p.CPU), x+W-5, ry+(rh-4)/2, 1, 0.36)
		}
		return
	}
	val, unit, frac := metric(c, s, w.source())
	full := unit
	val, unit, frac = adjust(c, s, w, val, unit, frac)
	frac = math.Max(0, math.Min(1, frac))
	name := metricName[w.Type]
	if w.Text != "" {
		name = w.Text
	}
	probe := "100" + unit
	if p, ok := probes[full]; ok {
		probe = p
		if w.NoUnit {
			probe = strings.TrimSuffix(p, " "+full)
		} else {
			unit = " " + unit
		}
	}
	if w.Digits > 0 {
		probe = "0" + strings.Repeat("0", w.Digits-1) + probe
	}
	if w.Type == "pump" || w.Type == "fan" {
		probe, unit = "8888", ""
		if w.Style == "bar" || w.Style == "graph" {
			probe, unit = "8888 RPM", " RPM"
		}
		if val == "--" {
			unit = ""
		}
	}
	name = w.cased(name)
	dimc := alpha(col, 0.72)
	if w.NameC != "" {
		dimc = hexc(w.NameC, dimc)
	}
	ns := w.NameSize
	if ns == 0 {
		ns = 1
	}
	switch w.Style {
	case "half":
		half(dc, l, w, name, val, unit, probe, frac, ns, col, dimc)
	case "column":
		column(dc, l, w, name, val, unit, probe, frac, ns, col, dimc)
	case "trend":
		trend(dc, c, l, w, s, name, val, unit, probe, ns, col, dimc)
	case "dial":
		dial(dc, l, w, c, name, val, unit, probe, frac, ns, col, dimc)
	case "level":
		if w.Type == "gputemp" || w.Type == "cputemp" {
			name = map[string]string{"gputemp": "GPU TEMP", "cputemp": "CPU TEMP"}[w.Type]
		}
		if w.Text != "" {
			name = w.Text
		}
		name = w.cased(name)
		// one solid block that fills up; the text flips color where the fill passes behind it
		bgc := hexc(l.C1, color.NRGBA{0, 0, 0, 255})
		tall := H > W*1.3
		fx, fy, fw, fh := x, y, W*frac, H
		if tall {
			fx, fy, fw, fh = x, y+H*(1-frac), W, H*frac
			if w.Flip {
				fy = y
			}
		} else if w.Flip {
			fx = x + W*(1-frac)
		}
		words := func(q color.NRGBA) {
			dc.SetColor(q)
			if tall {
				fitText(dc, l.Font, val+unit, probe, x+W*0.08, y+H-W*0.98, W*0.84, W*0.5, "center")
				fitText(dc, l.Font, name, name, x+W*0.12, y+H-W*0.4, W*0.76, W*0.26, "center")
			} else {
				fitText(dc, l.Font, name, name, x+H*0.14, y+H*0.3, W*0.36, H*0.4, "left")
				fitText(dc, l.Font, val+unit, probe, x+W*0.42, y+H*0.14, W*0.58-H*0.14, H*0.72, "right")
			}
		}
		words(col)
		dc.SetColor(col)
		dc.DrawRectangle(math.Round(fx), math.Round(fy), math.Round(fw), math.Round(fh))
		dc.Fill()
		dc.DrawRectangle(math.Round(fx), math.Round(fy), math.Round(fw), math.Round(fh))
		dc.Clip()
		words(bgc)
		dc.ResetClip()
	case "ring":
		r := math.Min(W, H)/2 - 1
		lw := r * 0.17
		if w.Thick > 0 {
			lw = math.Min(w.Thick, r*0.6)
		}
		sweep := w.Sweep
		if sweep == 0 {
			sweep = 280
		}
		cx, cy := x+W/2, y+H/2
		a0 := gg.Radians(270 - sweep/2)
		if sweep >= 360 {
			a0 = gg.Radians(270)
		}
		a1 := a0 + gg.Radians(sweep)
		dc.SetLineWidth(lw)
		dc.SetLineCapRound()
		if w.Square {
			dc.SetLineCapButt()
		}
		dc.SetColor(w.track(col, 0.18))
		dc.DrawArc(cx, cy, r-lw/2, a0, a1)
		dc.Stroke()
		if frac > 0.004 {
			dc.SetColor(col)
			if w.Flip {
				dc.DrawArc(cx, cy, r-lw/2, a1-(a1-a0)*frac, a1)
			} else {
				dc.DrawArc(cx, cy, r-lw/2, a0, a0+(a1-a0)*frac)
			}
			dc.Stroke()
		}
		dc.SetColor(col)
		fitText(dc, l.Font, val+unit, probe, cx-r*0.66, cy-r*0.36, r*1.32, r*0.68, "center")
		if w.Label {
			dc.SetColor(dimc)
			fitText(dc, l.Font, name, name, cx-r*0.5, cy+r*0.62-r*0.27*(ns-1)/2, r, r*0.27*ns, "center")
		}
	case "bar":
		bh := math.Max(5, H*0.26)
		if w.Thick > 0 {
			bh = math.Min(w.Thick, H*0.8)
		}
		cr := bh / 2
		if w.Square {
			cr = 0
		}
		th := H - bh - 4
		if w.Label {
			dc.SetColor(dimc)
			fitText(dc, l.Font, name, name, x, y, W*0.45, th*0.8*ns, "left")
		}
		dc.SetColor(col)
		fitText(dc, l.Font, val+unit, probe, x+W*0.45, y, W*0.55, th, "right")
		dc.SetColor(w.track(col, 0.2))
		dc.DrawRoundedRectangle(x, y+H-bh, W, bh, cr)
		dc.Fill()
		dc.SetColor(col)
		bw := math.Max(bh, W*frac)
		bx := x
		if w.Flip {
			bx = x + W - bw
		}
		dc.DrawRoundedRectangle(bx, y+H-bh, bw, bh, cr)
		dc.Fill()
	case "blocks", "dots":
		bh := H * 0.42
		if w.Style == "dots" {
			bh = math.Max(H*0.42, H-34)
		}
		th := H - bh - 5
		if w.Label {
			dc.SetColor(dimc)
			fitText(dc, l.Font, name, name, x, y, W*0.45, th*0.8*ns, "left")
		}
		dc.SetColor(col)
		fitText(dc, l.Font, val+unit, probe, x+W*0.45, y, W*0.55, th, "right")
		if w.Style == "dots" {
			dots(dc, w, x, y+H-bh, W, bh, frac, col)
			return
		}
		n := max(4, int(W/13))
		if w.Lights > 0 {
			n = w.Lights
		}
		step := W / float64(n)
		gp := 3.0
		if w.Gap > 0 {
			gp = math.Min(w.Gap, step*0.8)
		}
		on := int(math.Round(frac * float64(n)))
		for i := 0; i < n; i++ {
			dc.SetColor(w.track(col, 0.16))
			if !w.Flip && i < on || w.Flip && i >= n-on {
				dc.SetColor(col)
			}
			dc.DrawRectangle(x+float64(i)*step, y+H-bh, step-gp, bh)
			dc.Fill()
		}
	case "graph":
		th := math.Min(26, H*0.34)
		if w.Label {
			dc.SetColor(dimc)
			fitText(dc, l.Font, name, name, x, y, W*0.5, th*0.8*ns, "left")
		}
		dc.SetColor(col)
		fitText(dc, l.Font, val+unit, probe, x+W*0.45, y, W*0.55, th, "right")
		h := s.Hist[w.source()]
		gy, gh := y+th+4, H-th-4
		cc := *c
		if len(h) > 1 {
			span := 60
			if w.Span > 1 {
				span = min(60, w.Span)
			}
			h = h[max(0, len(h)-span):]
			step := W / float64(span-1)
			px := x + W - step*float64(len(h)-1)
			sx := px
			pts := make([][2]float64, len(h))
			for i, v := range h {
				at := &Snapshot{V: map[string]float64{w.source(): v, "ramtotal": s.V["ramtotal"], "vramtotal": s.V["vramtotal"]}}
				v1, u1, fr := metric(&cc, at, w.source())
				_, _, fr = adjust(&cc, at, w, v1, u1, fr)
				pts[i] = [2]float64{px, gy + gh - 1.5 - (gh-3)*math.Max(0, math.Min(1, fr))}
				px += step
			}
			dc.MoveTo(sx, gy+gh)
			for _, p := range pts {
				dc.LineTo(p[0], p[1])
			}
			dc.LineTo(x+W, gy+gh)
			dc.ClosePath()
			dc.SetColor(alpha(col, 0.2))
			if w.NoFill {
				dc.SetColor(color.Transparent)
			}
			dc.Fill()
			dc.SetLineWidth(2)
			if w.Thick > 0 {
				dc.SetLineWidth(math.Min(w.Thick, 10))
			}
			for _, p := range pts {
				dc.LineTo(p[0], p[1])
			}
			dc.SetColor(col)
			dc.Stroke()
		}
		dc.SetColor(alpha(col, 0.35))
		dc.DrawRectangle(x, gy+gh-1, W, 1)
		dc.Fill()
	default:
		lh := 0.0
		if w.Label {
			lh = math.Min(H*0.24*ns, H*0.6)
		}
		ny, vy := y, y+lh
		if w.NameLow {
			ny, vy = y+H-lh, y
		}
		if w.Label {
			dc.SetColor(dimc)
			fitText(dc, l.Font, name, name, x, ny+lh*0.05, W, lh*0.9, w.Align)
		}
		dc.SetColor(col)
		fitText(dc, l.Font, val+unit, probe, x, vy, W, H-lh, w.Align)
	}
}

func lumOf(c color.NRGBA) float64 {
	return (0.3*float64(c.R) + 0.59*float64(c.G) + 0.11*float64(c.B)) / 255
}

func analog(dc *gg.Context, w *Widget, cx, cy, r float64, col color.NRGBA) {
	at := func(turn, d float64) (float64, float64) {
		a := turn*2*math.Pi - math.Pi/2
		return cx + math.Cos(a)*d, cy + math.Sin(a)*d
	}
	dc.SetLineCapRound()
	for i := 0; i < 60 && !w.NoTicks; i++ {
		in, w, a := r*0.95, 1.2, 0.4
		if i%5 == 0 {
			in, w, a = r*0.86, 3.2, 0.95
		}
		x0, y0 := at(float64(i)/60, in)
		x1, y1 := at(float64(i)/60, r)
		dc.SetColor(alpha(col, a))
		dc.SetLineWidth(w)
		dc.DrawLine(x0, y0, x1, y1)
		dc.Stroke()
	}
	t := w.now()
	m := float64(t.Minute()) + float64(t.Second())/60
	hand := func(turn, d, w float64) {
		x1, y1 := at(turn, d)
		dc.SetLineWidth(w)
		dc.DrawLine(cx, cy, x1, y1)
		dc.Stroke()
	}
	dc.SetColor(col)
	hand((float64(t.Hour()%12)+m/60)/12, r*0.52, r*0.085)
	hand(m/60, r*0.8, r*0.05)
	dc.SetColor(hexc(w.NameC, color.NRGBA{217, 84, 60, 255}))
	if !w.NoBar {
		hand(float64(t.Second())/60, r*0.84, r*0.02)
	}
	dc.DrawCircle(cx, cy, r*0.055)
	dc.Fill()
}

// lines breaks a title over up to n lines, picking whatever gives the biggest letters in the box.
// It returns the lines and the size of one line.
func lines(dc *gg.Context, fnt, s string, w, h float64, n int) ([]string, float64) {
	fnt, s = drawable(fnt, s)
	dc.SetFontFace(face(fnt, 40))
	wide := func(t string) float64 { v, _ := dc.MeasureString(t); return v / 40 }
	words := strings.Fields(s)
	best, size := []string{s}, math.Min(h/1.08, w/math.Max(0.1, wide(s)))
	for k := 2; k <= min(n, len(words)); k++ {
		// narrowest column that still needs only k lines
		lo, hi := 0.0, wide(s)
		var got []string
		for i := 0; i < 14; i++ {
			mid := (lo + hi) / 2
			var out []string
			row, ok := "", true
			for _, q := range words {
				t := strings.TrimSpace(row + " " + q)
				if wide(t) > mid && row != "" {
					out, row = append(out, row), q
				} else {
					row = t
				}
				ok = ok && wide(row) <= mid
			}
			if out = append(out, row); ok && len(out) <= k {
				got, hi = out, mid
			} else {
				lo = mid
			}
		}
		if z := math.Min(h/(1.12*float64(k)), w/math.Max(0.1, hi)); got != nil && z > size*1.12 {
			best, size = got, z
		}
	}
	return best, size
}

type buf struct{ b []byte }

func (b *buf) Write(p []byte) (int, error) { b.b = append(b.b, p...); return len(p), nil }
