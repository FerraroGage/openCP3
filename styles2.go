package main

import (
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/fogleman/gg"
)

// half is a half-circle gauge with the number inside it.
func half(dc *gg.Context, l *Layout, w *Widget, name, val, unit, probe string, frac, ns float64, col, dimc color.NRGBA) {
	r := math.Min(w.W/2, w.H/1.12) - 1
	lw := r * 0.13
	if w.Thick > 0 {
		lw = math.Min(w.Thick, r*0.5)
	}
	cx, cy := w.X+w.W/2, w.Y+(w.H+r*0.9)/2
	dc.SetLineCapRound()
	if w.Square {
		dc.SetLineCapButt()
	}
	dc.SetLineWidth(lw)
	dc.SetColor(w.track(col, 0.18))
	dc.DrawArc(cx, cy, r-lw/2, math.Pi, 2*math.Pi)
	dc.Stroke()
	if frac > 0.004 {
		dc.SetColor(col)
		if w.Flip {
			dc.DrawArc(cx, cy, r-lw/2, 2*math.Pi-math.Pi*frac, 2*math.Pi)
		} else {
			dc.DrawArc(cx, cy, r-lw/2, math.Pi, math.Pi*(1+frac))
		}
		dc.Stroke()
	}
	in := (r - lw) * 0.82
	nh := 0.0
	if w.Label {
		nh = r * 0.2 * ns
		dc.SetColor(dimc)
		fitText(dc, l.Font, name, name, cx-in, cy-nh*0.72, in*2, nh, "center")
	}
	dc.SetColor(col)
	fitText(dc, l.Font, val+unit, probe, cx-in*0.86, cy-nh-r*0.5, in*1.72, r*0.46, "center")
}

// column is an upright bar with the number above and the name below.
func column(dc *gg.Context, l *Layout, w *Widget, name, val, unit, probe string, frac, ns float64, col, dimc color.NRGBA) {
	th, nh := math.Min(w.W*0.36, w.H*0.18), 0.0
	if w.Label {
		nh = math.Min(w.W*0.26, w.H*0.12) * ns
		dc.SetColor(dimc)
		fitText(dc, l.Font, name, name, w.X, w.Y+w.H-nh, w.W, nh, "center")
		nh += 6
	}
	dc.SetColor(col)
	fitText(dc, l.Font, val+unit, probe, w.X, w.Y, w.W, th, "center")
	bw := math.Min(w.W*0.3, 26)
	if w.Thick > 0 {
		bw = math.Min(w.Thick, w.W)
	}
	x, y, h := w.X+(w.W-bw)/2, w.Y+th+8, w.H-th-8-nh
	cr := bw / 2
	if w.Square {
		cr = 0
	}
	dc.SetColor(w.track(col, 0.18))
	dc.DrawRoundedRectangle(x, y, bw, h, cr)
	dc.Fill()
	f := math.Max(bw*math.Min(1, cr), h*frac)
	dc.SetColor(col)
	if w.Flip {
		dc.DrawRoundedRectangle(x, y, bw, f, cr)
	} else {
		dc.DrawRoundedRectangle(x, y+h-f, bw, f, cr)
	}
	dc.Fill()
}

// trend is a big number over a plain line of the last minute.
func trend(dc *gg.Context, c *Config, l *Layout, w *Widget, s *Snapshot, name, val, unit, probe string, ns float64, col, dimc color.NRGBA) {
	nh := 0.0
	if w.Label {
		nh = w.H * 0.15 * ns
		dc.SetColor(dimc)
		fitText(dc, l.Font, name, name, w.X, w.Y, w.W, nh, w.Align)
		nh += w.H * 0.03
	}
	vh := w.H * 0.44
	dc.SetColor(col)
	fitText(dc, l.Font, val+unit, probe, w.X, w.Y+nh, w.W, vh, w.Align)
	h := s.Hist[w.source()]
	span := 60
	if w.Span > 1 {
		span = min(60, w.Span)
	}
	h = h[max(0, len(h)-span):]
	if len(h) < 2 {
		return
	}
	h = smooth(h)
	// drawn against its own high and low, so small changes can be seen
	lo, hi := h[0], h[0]
	for _, v := range h {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	if room := math.Max(8, hi*0.15); hi-lo < room {
		mid := (hi + lo) / 2
		lo, hi = mid-room/2, mid+room/2
	}
	y, gh := w.Y+nh+vh+6, w.H-nh-vh-10
	lw := 3.0
	if w.Thick > 0 {
		lw = math.Min(w.Thick, 10)
	}
	step := w.W / float64(span-1)
	for i, v := range h {
		dc.LineTo(w.X+w.W-step*float64(len(h)-1-i), y+gh*(1-(v-lo)/(hi-lo)))
	}
	dc.SetLineCapRound()
	dc.SetLineJoinRound()
	dc.SetLineWidth(lw)
	dc.SetColor(hexc(w.TrackC, hexc(l.Accent2, col)))
	dc.Stroke()
}

// smooth averages each second with the two on either side.
func smooth(h []float64) []float64 {
	out := make([]float64, len(h))
	for i := range h {
		a, b := max(0, i-2), min(len(h), i+3)
		for _, v := range h[a:b] {
			out[i] += v / float64(b-a)
		}
	}
	return out
}

// numerals is a watch face with 12, 3, 6 and 9 instead of marks.
func numerals(dc *gg.Context, l *Layout, w *Widget, col color.NRGBA) {
	cx, cy, r := w.X+w.W/2, w.Y+w.H/2, math.Min(w.W, w.H)/2-2
	dc.SetColor(col)
	s := r * 0.3
	for i, t := range []string{"12", "3", "6", "9"} {
		a := float64(i)*math.Pi/2 - math.Pi/2
		x, y := cx+math.Cos(a)*(r-s*0.55), cy+math.Sin(a)*(r-s*0.55)
		fitText(dc, l.Font, t, "12", x-s, y-s/2, s*2, s, "center")
	}
	if !w.NoTicks {
		dc.SetColor(alpha(col, 0.5))
		for i := 0; i < 12; i++ {
			if i%3 != 0 {
				a := float64(i) * math.Pi / 6
				dc.DrawCircle(cx+math.Cos(a)*(r-s*0.5), cy+math.Sin(a)*(r-s*0.5), math.Max(1.2, r*0.018))
				dc.Fill()
			}
		}
	}
	t := w.now()
	m := float64(t.Minute()) + float64(t.Second())/60
	hand := func(turn, d, lw float64) {
		a := turn*2*math.Pi - math.Pi/2
		dc.SetLineWidth(lw)
		dc.DrawLine(cx, cy, cx+math.Cos(a)*d, cy+math.Sin(a)*d)
		dc.Stroke()
	}
	dc.SetLineCapRound()
	dc.SetColor(col)
	hand((float64(t.Hour()%12)+m/60)/12, r*0.42, r*0.06)
	hand(m/60, r*0.64, r*0.035)
	dc.SetColor(hexc(w.NameC, hexc(l.Accent2, col)))
	if !w.NoBar {
		hand(float64(t.Second())/60, r*0.68, r*0.014)
	}
	dc.DrawCircle(cx, cy, r*0.045)
	dc.Fill()
}

// orbit shows the time as two dots going around thin rings: hours inside, minutes outside.
func orbit(dc *gg.Context, c *Config, l *Layout, w *Widget, col color.NRGBA) {
	cx, cy, r := w.X+w.W/2, w.Y+w.H/2, math.Min(w.W, w.H)/2-2
	t := w.now()
	m := float64(t.Minute()) + float64(t.Second())/60
	dot := hexc(w.NameC, hexc(l.Accent2, col))
	for i, turn := range []float64{m / 60, (float64(t.Hour()%12) + m/60) / 12} {
		q, size := r*0.93, r*0.07
		if i == 1 {
			q, size = r*0.68, r*0.1
		}
		dc.SetColor(w.track(col, 0.25))
		dc.SetLineWidth(math.Max(1.5, r*0.015))
		dc.DrawCircle(cx, cy, q)
		dc.Stroke()
		a := turn*2*math.Pi - math.Pi/2
		dc.SetColor(dot)
		if i == 1 {
			dc.SetColor(col)
		}
		dc.DrawCircle(cx+math.Cos(a)*q, cy+math.Sin(a)*q, size)
		dc.Fill()
	}
	dc.SetColor(col)
	s, p := clockText(c, w, 0)
	fitText(dc, l.Font, s, p, cx-r*0.46, cy-r*0.2, r*0.92, r*0.4, "center")
}

// month draws this month as a grid, with today marked. Weeks start on Sunday, or Monday if w.Flip.
func month(dc *gg.Context, l *Layout, w *Widget, col color.NRGBA) {
	t := w.now()
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	days := first.AddDate(0, 1, -1).Day()
	off, names := int(first.Weekday()), "SMTWTFS"
	if w.Flip {
		off, names = (off+6)%7, "MTWTFSS"
	}
	rows := (off + days + 6) / 7
	head := 0.0
	if w.Label {
		head = w.H * 0.17
		n := w.cased(t.Format("January"))
		dc.SetColor(col)
		fitText(dc, l.Font, n, n, w.X+w.W*0.02, w.Y, w.W*0.96, head*0.78, w.Align)
	}
	cw, ch := w.W/7, (w.H-head)/float64(rows+1)
	size := math.Min(ch*0.58, cw*0.52)
	put := func(s string, i, row int, q color.NRGBA) {
		dc.SetColor(q)
		fitText(dc, l.Font, s, "00", w.X+float64(i)*cw, w.Y+head+float64(row)*ch+(ch-size)/2, cw, size, "center")
	}
	for i, r := range names {
		put(string(r), i, 0, alpha(col, 0.5))
	}
	mark := hexc(w.NameC, hexc(l.Accent2, col))
	for d := 1; d <= days; d++ {
		i, row := (off+d-1)%7, (off+d-1)/7+1
		q := col
		if d == t.Day() {
			dc.SetColor(mark)
			dc.DrawCircle(w.X+(float64(i)+0.5)*cw, w.Y+head+(float64(row)+0.5)*ch, math.Min(cw, ch)*0.48)
			dc.Fill()
			if q = (color.NRGBA{255, 255, 255, 255}); lumOf(mark) > 0.55 {
				q = color.NRGBA{20, 20, 20, 255}
			}
		}
		put(strings.TrimSpace(time.Date(2000, 1, d, 0, 0, 0, 0, time.UTC).Format("2")), i, row, q)
	}
}

// drawSleeve is the cover as a square sleeve with the record sliding out of it.
func drawSleeve(dc *gg.Context, w *Widget, s Song, bg, col color.NRGBA, x, y, W, H float64) {
	n := math.Min(H, W/1.42) // the cover; the rest of the width is record
	x, y = x+(W-n*1.42)/2, y+(H-n)/2
	rec := *w
	rec.NoNeedle, rec.Center = true, 0.42
	if w.Center > 0 {
		rec.Center = w.Center
	}
	d := n * 0.96
	// drawDisc keeps room for a needle around the record, so ask for a bit more
	drawDisc(dc, &rec, s, bg, col, x+n*1.42-d*1.011, y+(n-d)/2-d*0.1, d/0.9, d/0.9, true)
	drawArt(dc, s, col, x, y, n, n, w.Radius)
	if s.Art == nil {
		dc.SetColor(mix(bg, col, 0.2))
		dc.DrawRectangle(x, y, n, n)
		dc.Fill()
		drawArt(dc, s, col, x, y, n, n, w.Radius)
	}
}
