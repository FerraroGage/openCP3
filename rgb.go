package main

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fogleman/gg"
)

// Colors arriving from SignalRGB: the screen as a small grid of lights.
var rgbIn struct {
	sync.Mutex
	g  Grid
	at time.Time
}

type Grid struct {
	W, H int
	Pix  []byte
}

// at gives the light behind a spot on the screen.
func (g Grid) at(x, y float64) color.RGBA {
	i := max(0, min(int(x*float64(g.W)/LW), g.W-1))
	j := max(0, min(int(y*float64(g.H)/LH), g.H-1))
	p := g.Pix[(j*g.W+i)*3:]
	return color.RGBA{p[0], p[1], p[2], 255}
}

func (g Grid) mean() (r, gr, b int) {
	n := len(g.Pix) / 3
	for i := 0; i < n*3; i += 3 {
		r, gr, b = r+int(g.Pix[i]), gr+int(g.Pix[i+1]), b+int(g.Pix[i+2])
	}
	return r / n, gr / n, b / n
}

func rgbNow() (Grid, bool) {
	rgbIn.Lock()
	defer rgbIn.Unlock()
	return rgbIn.g, len(rgbIn.g.Pix) > 0 && time.Since(rgbIn.at) < 5*time.Second
}

// parseRGB reads a packet: "CS2", width, height, then red green blue for each light.
// The first add-on sent "CS1" and always 6 x 8.
func parseRGB(b []byte) (g Grid, ok bool) {
	if len(b) == 147 && string(b[:3]) == "CS1" {
		return Grid{6, 8, append([]byte{}, b[3:]...)}, true
	}
	if len(b) > 5 && string(b[:3]) == "CS2" {
		w, h := int(b[3]), int(b[4])
		if w > 0 && h > 0 && len(b) == 5+w*h*3 {
			return Grid{w, h, append([]byte{}, b[5:]...)}, true
		}
	}
	return
}

func rgbListen() {
	pc, err := net.ListenPacket("udp", "127.0.0.1:17631")
	if err != nil {
		logf("SignalRGB listener: %v", err)
		return
	}
	b := make([]byte, 65536)
	for {
		n, _, err := pc.ReadFrom(b)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		if g, ok := parseRGB(b[:n]); ok {
			rgbIn.Lock()
			rgbIn.g, rgbIn.at = g, time.Now()
			rgbIn.Unlock()
		}
	}
}

func usesRGB(l *Layout) bool {
	if _, live := rgbNow(); !live {
		return false
	}
	for _, w := range l.Widgets {
		if w.RGB {
			return true
		}
	}
	return l.Bg == "rgb" || l.Follow
}

// passthrough draws a widget in white on its own sheet, then lets the lights show through it.
// It works for every widget, because only the shape of what was drawn matters.
func passthrough(img *image.RGBA, g Grid, draw func(*gg.Context)) {
	sheet := gg.NewContext(LW, LH)
	draw(sheet)
	m := sheet.Image().(*image.RGBA)
	for y := 0; y < LH; y++ {
		for x := 0; x < LW; x++ {
			i := m.PixOffset(x, y)
			a := int(m.Pix[i+3])
			if a == 0 {
				continue
			}
			c, o := g.at(float64(x), float64(y)), img.Pix[img.PixOffset(x, y):]
			o[0] = uint8((int(c.R)*a + int(o[0])*(255-a)) / 255)
			o[1] = uint8((int(c.G)*a + int(o[1])*(255-a)) / 255)
			o[2] = uint8((int(c.B)*a + int(o[2])*(255-a)) / 255)
		}
	}
}

type pt struct{ x, y float64 }

// outline gives the line a shape is drawn along. Each inner list is one unbroken piece.
func outline(style string, x, y, w, h, r float64) [][]pt {
	poly := func(n int, turn float64) [][]pt {
		var p []pt
		for i := 0; i <= n; i++ {
			a := turn + 2*math.Pi*float64(i)/float64(n)
			p = append(p, pt{x + w/2 + math.Cos(a)*w/2, y + h/2 + math.Sin(a)*h/2})
		}
		return [][]pt{p}
	}
	switch style {
	case "ring":
		return poly(120, -math.Pi/2)
	case "triangle":
		return [][]pt{{{x + w/2, y}, {x + w, y + h}, {x, y + h}, {x + w/2, y}}}
	case "hexagon":
		return poly(6, -math.Pi/2)
	case "diamond":
		return poly(4, -math.Pi/2)
	case "line":
		if h > w {
			return [][]pt{{{x + w/2, y}, {x + w/2, y + h}}}
		}
		return [][]pt{{{x, y + h/2}, {x + w, y + h/2}}}
	case "corners":
		k := math.Min(w, h) * 0.28
		return [][]pt{{{x, y + k}, {x, y}, {x + k, y}}, {{x + w - k, y}, {x + w, y}, {x + w, y + k}},
			{{x + w, y + h - k}, {x + w, y + h}, {x + w - k, y + h}}, {{x + k, y + h}, {x, y + h}, {x, y + h - k}}}
	}
	r = math.Min(r, math.Min(w, h)/2)
	if r < 1 {
		return [][]pt{{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}, {x, y}}}
	}
	var p []pt
	for _, c := range [][3]float64{{x + w - r, y + r, -90}, {x + w - r, y + h - r, 0}, {x + r, y + h - r, 90}, {x + r, y + r, 180}} {
		for d := 0.0; d <= 90; d += 7.5 {
			a := gg.Radians(c[2] + d)
			p = append(p, pt{c[0] + math.Cos(a)*r, c[1] + math.Sin(a)*r})
		}
	}
	return [][]pt{append(p, p[0])}
}

// cut takes the part of a line between two distances along it.
func cut(p []pt, from, to float64) (out []pt) {
	d := 0.0
	for i := 1; i < len(p); i++ {
		a, b := p[i-1], p[i]
		n := math.Hypot(b.x-a.x, b.y-a.y)
		if n > 0 && d+n >= from && d <= to {
			s, e := math.Max(0, (from-d)/n), math.Min(1, (to-d)/n)
			if len(out) == 0 {
				out = append(out, pt{a.x + (b.x-a.x)*s, a.y + (b.y-a.y)*s})
			}
			out = append(out, pt{a.x + (b.x-a.x)*e, a.y + (b.y-a.y)*e})
		}
		d += n
	}
	return
}

func length(p []pt) (d float64) {
	for i := 1; i < len(p); i++ {
		d += math.Hypot(p[i].x-p[i-1].x, p[i].y-p[i-1].y)
	}
	return
}

// drawShape strokes a shape, whole or split into separate lights. With SignalRGB on, every light takes
// the one color at its own middle, like a real LED strip.
func drawShape(dc *gg.Context, w *Widget, col color.Color, g *Grid) {
	t := math.Max(2, w.Thick)
	if w.Thick == 0 {
		t = 10
	}
	x, y, W, H := w.X+t/2, w.Y+t/2, math.Max(1, w.W-t), math.Max(1, w.H-t)
	pieces := outline(w.Style, x, y, W, H, w.Radius)
	all := 0.0
	for _, p := range pieces {
		all += length(p)
	}
	stroke := func(p []pt, c color.Color) {
		if len(p) < 2 {
			return
		}
		dc.SetColor(c)
		dc.SetLineWidth(t)
		dc.SetLineCapButt()
		dc.SetLineJoinRound()
		for _, q := range p {
			dc.LineTo(q.x, q.y)
		}
		dc.Stroke()
	}
	n := w.Lights
	gap := math.Max(2, t*0.3)
	if w.Gap > 0 {
		gap = w.Gap
	}
	if n == 0 { // one unbroken line; still cut finely enough for the colors to move along it
		if g == nil {
			for _, p := range pieces {
				if p[0] == p[len(p)-1] && len(p) > 2 { // run past the start so the corner closes
					p = append(append([]pt{}, p...), p[1])
				}
				stroke(p, col)
			}
			return
		}
		n, gap = int(all/12), -1
	}
	for _, p := range pieces {
		l := length(p)
		k := max(1, int(math.Round(float64(n)*l/all)))
		step, shift := l/float64(k), 0.0
		if len(p) > 2 && p[0] == p[len(p)-1] { // closed: start in the middle of a light, so the first corner is lit too
			p, shift = append(append([]pt{}, p...), p[1:]...), step/2
		}
		for i := 0; i < k; i++ {
			a, b := shift+float64(i)*step, shift+float64(i+1)*step
			from, to := a+gap/2, b-gap/2
			if to <= from {
				from, to = a, b
			}
			c := col
			if g != nil {
				if m := cut(p, (from+to)/2, (from+to)/2+0.5); len(m) > 0 {
					c = g.at(m[0].x, m[0].y)
				}
			}
			stroke(cut(p, math.Max(0, from), to), c)
		}
	}
}

//go:embed extras/openCP3.js
var addonJS []byte

//go:embed extras/openCP3.qml
var addonQML []byte

func addonDir() string { return filepath.Join(documentsDir(), "WhirlwindFX", "Plugins") }

func addonState() string {
	b, err := os.ReadFile(filepath.Join(addonDir(), "openCP3.js"))
	switch {
	case err != nil:
		return ""
	case string(b) != string(addonJS):
		return "old"
	}
	return "ok"
}

func installAddon(w http.ResponseWriter, r *http.Request) {
	d := addonDir()
	err := os.MkdirAll(d, 0o755)
	if err == nil {
		err = os.WriteFile(filepath.Join(d, "openCP3.qml"), addonQML, 0o644)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(d, "openCP3.js"), addonJS, 0o644)
	}
	if err != nil {
		http.Error(w, "Couldn't write to "+d+".", 500)
		return
	}
	js(w, d)
}
