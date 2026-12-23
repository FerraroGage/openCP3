package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/fogleman/gg"
)

// More looks for widgets, and patterns for the background.

var (
	textEdge  float64 // outline around text, in pixels
	textEdgeC color.NRGBA
)

func mix(a, b color.NRGBA, t float64) color.NRGBA {
	t = math.Max(0, math.Min(1, t))
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// track is the color of the empty part of bars, rings and dots.
func (w *Widget) track(col color.NRGBA, a float64) color.NRGBA {
	if w.TrackC != "" {
		return hexc(w.TrackC, col)
	}
	return alpha(col, a)
}

// heat moves a color toward a second one as the reading rises, in 10 steps.
func (w *Widget) heat(c *Config, s *Snapshot, col color.NRGBA) color.NRGBA {
	if w.HeatC == "" || !isMetric(w.Type) {
		return col
	}
	v, u, f := metric(c, s, w.source())
	_, _, f = adjust(c, s, w, v, u, f)
	if strings.HasSuffix(w.Type, "temp") && w.Max == 0 {
		f = (f - 0.35) / 0.5 // 35 to 85 degrees
	}
	return mix(col, hexc(w.HeatC, col), math.Round(f*10)/10)
}

// dial is a gauge with a needle.
func dial(dc *gg.Context, l *Layout, w *Widget, c *Config, name, val, unit, probe string, frac, ns float64, col, dimc color.NRGBA) {
	x, y, W, H := w.X, w.Y, w.W, w.H
	r := math.Min(W, H)/2 - 1
	cx, cy := x+W/2, y+H/2
	sweep := w.Sweep
	if sweep == 0 {
		sweep = 250
	}
	sweep = math.Min(sweep, 320)
	at := func(f, d float64) (float64, float64) {
		a := gg.Radians(270 - sweep/2 + sweep*f)
		return cx + math.Cos(a)*d, cy + math.Sin(a)*d
	}
	pos := func(f float64) float64 {
		if w.Flip {
			return 1 - f
		}
		return f
	}
	if w.WarnAt > 0 { // a colored end, like a rev counter
		at := &Snapshot{V: map[string]float64{w.source(): w.shownToRaw(c, w.WarnAt)}}
		v, u, f := metric(c, at, w.source())
		if _, _, f = adjust(c, at, w, v, u, f); f < 1 {
			a, b := pos(f), pos(1)
			dc.SetColor(hexc(w.WarnC, color.NRGBA{230, 40, 40, 255}))
			dc.SetLineCapButt()
			dc.SetLineWidth(r * 0.09)
			dc.DrawArc(cx, cy, r*0.95, gg.Radians(270-sweep/2+sweep*math.Min(a, b)), gg.Radians(270-sweep/2+sweep*math.Max(a, b)))
			dc.Stroke()
		}
	}
	dc.SetLineCapButt()
	for i := 0; i <= 20 && !w.NoTicks; i++ {
		in, lw, q := r*0.88, math.Max(1, r*0.018), w.track(col, 0.5)
		if i%4 == 0 {
			in, lw, q = r*0.79, math.Max(1.6, r*0.035), col
		}
		x0, y0 := at(float64(i)/20, in)
		x1, y1 := at(float64(i)/20, r)
		dc.SetColor(q)
		dc.SetLineWidth(lw)
		dc.DrawLine(x0, y0, x1, y1)
		dc.Stroke()
	}
	dc.SetColor(col)
	fitText(dc, l.Font, val+unit, probe, cx-r*0.5, cy+r*0.3, r, r*0.36, "center")
	if w.Label {
		dc.SetColor(dimc)
		fitText(dc, l.Font, name, name, cx-r*0.4, cy+r*0.7, r*0.8, r*0.2*ns, "center")
	}
	lw := r * 0.055
	if w.Thick > 0 {
		lw = math.Min(w.Thick, r*0.3)
	}
	dc.SetColor(hexc(w.NameC2, hexc(l.Accent2, col)))
	dc.SetLineCapRound()
	dc.SetLineWidth(lw)
	x0, y0 := at(pos(frac), -r*0.14)
	x1, y1 := at(pos(frac), r*0.72)
	dc.DrawLine(x0, y0, x1, y1)
	dc.Stroke()
	dc.DrawCircle(cx, cy, math.Max(r*0.08, lw*1.1))
	dc.Fill()
}

// dots is a field of dots that fills up.
func dots(dc *gg.Context, w *Widget, x, y, W, H, frac float64, col color.NRGBA) {
	cols := max(3, int(math.Round(W/14)))
	if w.Lights > 0 {
		cols = w.Lights
	}
	step := W / float64(cols)
	rows := max(1, int(H/step+0.1))
	gap := 3.0
	if w.Gap > 0 {
		gap = w.Gap
	}
	r := math.Max(1, (step-math.Min(gap, step*0.8))/2)
	n := cols * rows
	on := int(math.Round(frac * float64(n)))
	oy := y + (H-step*float64(rows))/2
	for i := 0; i < n; i++ {
		// column by column from the left, bottom up
		cx, cy := x+(float64(i/rows)+0.5)*step, oy+(float64(rows-1-i%rows)+0.5)*step
		if w.Flip {
			cx = 2*x + W - cx
		}
		if dc.SetColor(w.track(col, 0.16)); i < on {
			dc.SetColor(col)
		}
		if w.Square {
			dc.DrawRectangle(cx-r, cy-r, 2*r, 2*r)
		} else {
			dc.DrawCircle(cx, cy, r)
		}
		dc.Fill()
	}
}

// flipClock is a split-flap clock: side by side when there is room, stacked when the box is tall.
func flipClock(dc *gg.Context, c *Config, l *Layout, w *Widget, col color.NRGBA) {
	t, hh := w.now(), "3"
	if w.h24(c) {
		hh = "15"
	}
	parts := []string{t.Format(hh), t.Format("04")}
	if w.Seconds {
		parts = append(parts, t.Format("05"))
	}
	n := float64(len(parts))
	gap := math.Max(4, math.Min(w.W, w.H)*0.05)
	card, bg := hexc(w.TrackC, color.NRGBA{38, 38, 40, 255}), hexc(l.C1, color.NRGBA{A: 255})
	for i, p := range parts {
		x, y, W, H := w.X, w.Y, (w.W-gap*(n-1))/n, w.H
		if w.W < w.H*1.15 {
			W, H = w.W, (w.H-gap*(n-1))/n
			y += float64(i) * (H + gap)
		} else {
			x += float64(i) * (W + gap)
		}
		dc.SetColor(card)
		dc.DrawRoundedRectangle(x, y, W, H, math.Min(W, H)*0.1)
		dc.Fill()
		dc.SetColor(col)
		fitText(dc, l.Font, p, "00", x+W*0.08, y+H*0.1, W*0.84, H*0.8, "center")
		dc.SetColor(bg)
		dc.DrawRectangle(x, math.Round(y+H/2)-1, W, math.Max(2, math.Round(H*0.022)))
		dc.Fill()
	}
}

var hourWords = []string{"twelve", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven"}

// timeWords says the time to the nearest five minutes, as short lines.
func timeWords(t time.Time) []string {
	t = t.Add(150 * time.Second)
	h, m := t.Hour()%12, t.Minute()/5
	step := []string{"", "five", "ten", "quarter", "twenty", "twenty-five", "half"}
	switch {
	case m == 0:
		return []string{hourWords[h], "o'clock"}
	case m <= 6:
		return []string{step[m], "past", hourWords[h]}
	}
	return []string{step[12-m], "to", hourWords[(h+1)%12]}
}

func wordClock(dc *gg.Context, l *Layout, w *Widget, col color.NRGBA) {
	lines := timeWords(w.now())
	h := w.H / float64(len(lines))
	long := "quarter" // one size for the longest word, so lines match
	for _, s := range lines {
		if len(s) > len(long) {
			long = s
		}
	}
	for i, s := range lines {
		dc.SetColor(col)
		if i == 1 {
			dc.SetColor(hexc(w.NameC, hexc(l.Accent2, col)))
		}
		fitText(dc, l.Font, w.cased(s), w.cased(long), w.X, w.Y+float64(i)*h, w.W, h*0.86, w.Align)
	}
}

// daysUntil counts midnights from now to a date like 2026-12-25.
func daysUntil(now time.Time, date string) (int, bool) {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return 0, false
	}
	y, m, day := now.Date()
	return int(math.Round(d.Sub(time.Date(y, m, day, 0, 0, 0, 0, time.UTC)).Hours() / 24)), true
}

func drawUntil(dc *gg.Context, l *Layout, w *Widget, col color.NRGBA) {
	n, ok := daysUntil(w.now(), w.Target)
	val, name := "--", "Pick a date"
	if ok {
		val, name = fmt.Sprint(max(n, -n)), "days to go"
		if n == 1 || n == -1 {
			name = "day to go"
		}
		if n < 0 {
			name = strings.Replace(name, "to go", "ago", 1)
		}
		if n == 0 {
			val, name = "Today", ""
		}
		if w.Text != "" {
			name = w.Text
		}
	}
	ns := w.NameSize
	if ns == 0 {
		ns = 1
	}
	lh := 0.0
	if w.Label && name != "" {
		lh = math.Min(w.H*0.24*ns, w.H*0.6)
	}
	vy, ny := w.Y, w.Y+w.H-lh
	if w.NameLow { // for this one the usual place is under the number
		vy, ny = w.Y+lh, w.Y
	}
	probe := "00"
	if len(val) > 2 {
		probe = val
	}
	fitText(dc, l.Font, val, probe, w.X, vy, w.W, w.H-lh, w.Align)
	if lh > 0 {
		dc.SetColor(alpha(col, 0.75))
		if w.NameC != "" {
			dc.SetColor(hexc(w.NameC, col))
		}
		name = w.cased(name)
		fitText(dc, l.Font, name, name, w.X, ny+lh*0.05, w.W, lh*0.9, w.Align)
	}
}

func greeting(h int) string {
	switch {
	case h >= 5 && h < 12:
		return "Good morning"
	case h >= 12 && h < 18:
		return "Good afternoon"
	}
	return "Good evening"
}

func lasted(d time.Duration) string {
	h := int(d.Hours())
	if h >= 48 {
		return fmt.Sprintf("%dd %dh", h/24, h%24)
	}
	return fmt.Sprintf("%dh %dm", h, int(d.Minutes())%60)
}

var patKey string
var patImg *image.RGBA

// pattern draws flat shapes in a second color over the background color.
func pattern(l *Layout, base color.Color) *image.RGBA {
	r, g, b, _ := base.RGBA()
	bg := color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 255}
	lift := color.NRGBA{255, 255, 255, 255}
	if lumOf(bg) > 0.55 {
		lift = color.NRGBA{A: 255}
	}
	fg := hexc(l.PatternC, mix(bg, lift, 0.12))
	n := l.PatternS
	if n < 4 {
		n = 24
	}
	key := fmt.Sprint(l.Pattern, bg, fg, n)
	if key == patKey {
		return patImg
	}
	dc := gg.NewContext(LW, LH)
	dc.SetColor(bg)
	dc.Clear()
	dc.SetColor(fg)
	poly := func(p ...float64) {
		for i := 0; i < len(p); i += 2 {
			dc.LineTo(p[i], p[i+1])
		}
		dc.ClosePath()
		dc.Fill()
	}
	switch l.Pattern {
	case "stripes":
		for x := -float64(LH); x < LW; x += n * 2 {
			poly(x, LH, x+LH, 0, x+LH+n, 0, x+n, LH)
		}
	case "lines":
		for y := 0.0; y < LH; y += n {
			dc.DrawRectangle(0, y, LW, n/2)
		}
		dc.Fill()
	case "columns":
		for x := 0.0; x < LW; x += n {
			dc.DrawRectangle(x, 0, n/2, LH)
		}
		dc.Fill()
	case "dots":
		for j, y := 0, n/2; y < LH+n; j, y = j+1, y+n {
			for x := n/2 - float64(j%2)*n/2; x < LW+n; x += n {
				dc.DrawCircle(x, y, n*0.2)
			}
		}
		dc.Fill()
	case "grid":
		for x := n; x < LW; x += n {
			dc.DrawRectangle(math.Round(x), 0, 1, LH)
		}
		for y := n; y < LH; y += n {
			dc.DrawRectangle(0, math.Round(y), LW, 1)
		}
		dc.Fill()
	case "checks":
		for j := 0; float64(j)*n < LH; j++ {
			for i := j % 2; float64(i)*n < LW; i += 2 {
				dc.DrawRectangle(float64(i)*n, float64(j)*n, n, n)
			}
		}
		dc.Fill()
	case "half":
		dc.DrawRectangle(0, LH/2, LW, LH/2)
		dc.Fill()
	case "corner":
		poly(LW, 0, LW, LH, 0, LH)
	case "rays":
		k := max(4, int(480/n))
		for i := 0; i < k; i++ {
			a, b := 2*math.Pi*float64(i)/float64(k), 2*math.Pi*(float64(i)+0.5)/float64(k)
			poly(LW/2, LH/2, LW/2+400*math.Cos(a), LH/2+400*math.Sin(a), LW/2+400*math.Cos(b), LH/2+400*math.Sin(b))
		}
	case "circles":
		for r := 210.0 - math.Mod(210, n*2); r > 0; r -= n * 2 {
			dc.SetColor(fg)
			dc.DrawCircle(LW/2, LH/2, r)
			dc.Fill()
			dc.SetColor(bg)
			dc.DrawCircle(LW/2, LH/2, r-n)
			dc.Fill()
		}
	}
	patKey, patImg = key, dc.Image().(*image.RGBA)
	return patImg
}
