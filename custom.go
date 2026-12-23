package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // so other cities' clocks work on every PC

	"github.com/fogleman/gg"
)

// Extra holds the options every widget has on top of the basics. Zero always means "as usual".
type Extra struct {
	Hide     bool    `json:"hide,omitempty"`
	Fade     float64 `json:"fade,omitempty"` // 0 solid, 0.9 almost invisible
	Turn     float64 `json:"turn,omitempty"` // degrees
	Back     string  `json:"back,omitempty"` // color of a box behind it
	BackA    float64 `json:"backA,omitempty"`
	Pad      float64 `json:"pad,omitempty"`
	Round    float64 `json:"round,omitempty"`
	Edge     float64 `json:"edge,omitempty"` // border width
	EdgeC    string  `json:"edgeC,omitempty"`
	Case     string  `json:"case,omitempty"` // upper, lower
	NameC    string  `json:"nameC,omitempty"`
	NameSize float64 `json:"nameSize,omitempty"` // 1 = usual
	NameLow  bool    `json:"nameLow,omitempty"`  // name under the number

	NoUnit bool    `json:"noUnit,omitempty"`
	Digits int     `json:"digits,omitempty"` // decimals: 0 automatic, 1 or 2, -1 none
	Max    float64 `json:"max,omitempty"`    // reading that counts as full
	WarnAt float64 `json:"warnAt,omitempty"`
	WarnC  string  `json:"warnC,omitempty"`
	Square bool    `json:"square,omitempty"` // bars and rings with square ends
	Sweep  float64 `json:"sweep,omitempty"`  // ring: degrees of circle used
	Span   int     `json:"span,omitempty"`   // graph: seconds shown
	NoFill bool    `json:"noFill,omitempty"`
	Flip   bool    `json:"flip,omitempty"` // fill from the other end

	Hours    string `json:"hours,omitempty"` // 12, 24
	Seconds  bool   `json:"seconds,omitempty"`
	Zone     string `json:"zone,omitempty"`
	NoTicks  bool   `json:"noTicks,omitempty"`
	Format   string `json:"format,omitempty"` // date
	NoArtist bool   `json:"noArtist,omitempty"`
	NoBar    bool   `json:"noBar,omitempty"`
	RawTitle bool   `json:"rawTitle,omitempty"`

	Speed    float64 `json:"speed,omitempty"` // record: 1 = usual, -1 = still
	NoNeedle bool    `json:"noNeedle,omitempty"`
	VinylC   string  `json:"vinylC,omitempty"`
	Center   float64 `json:"center,omitempty"` // record: size of the cover in the middle
	Rows     int     `json:"rows,omitempty"`
	TrackC   string  `json:"trackC,omitempty"`  // empty part of a bar or ring, or the cards of a flip clock
	HeatC    string  `json:"heatC,omitempty"`   // color it turns into as the reading rises
	NameC2   string  `json:"needleC,omitempty"` // needle of a dial
	Outline  float64 `json:"outline,omitempty"` // around text
	OutlineC string  `json:"outlineC,omitempty"`
	Rings    string  `json:"rings,omitempty"`  // triple ring: which readings, "cpu,gpu,ram"
	Target   string  `json:"target,omitempty"` // countdown date
	Gap      float64 `json:"gap,omitempty"`    // shape and blocks: space between lights
}

func isMetric(t string) bool { _, ok := metricName[t]; return ok }

func (w *Widget) now() time.Time {
	if w.Zone != "" {
		if z, err := time.LoadLocation(w.Zone); err == nil {
			return time.Now().In(z)
		}
	}
	return time.Now()
}

func (w *Widget) h24(c *Config) bool { return w.Hours == "24" || w.Hours == "" && c.H24 }

func (w *Widget) cased(s string) string {
	switch w.Case {
	case "upper":
		return strings.ToUpper(s)
	case "lower":
		return strings.ToLower(s)
	}
	return s
}

func clockText(c *Config, w *Widget, ratio float64) (text, probe string) {
	f, probe := "3:04", "10:08"
	if w.h24(c) {
		f, probe = "15:04", "20:08"
	}
	if w.Seconds {
		f, probe = f+":05", probe+":08"
	}
	if !w.h24(c) && ratio > 3.4 && !w.NoUnit {
		f, probe = f+" PM", probe+" PM"
	}
	return w.now().Format(f), probe
}

var dateLayouts = map[string]string{"": "Mon, Jan 2", "long": "Monday, January 2", "day": "Monday", "month": "January 2", "us": "1/2/2006", "eu": "2.1.2006", "iso": "2006-01-02", "num": "2", "year": "January 2, 2006"}
var dateProbes = map[string]string{"": "Wed, Nov 28", "long": "Wednesday, September 28", "day": "Wednesday", "month": "September 28", "us": "12/28/2026", "eu": "28.12.2026", "iso": "2026-12-28", "num": "28", "year": "September 28, 2026"}

var slots = regexp.MustCompile(`\{([a-z]+)\}`)

// fillIn puts live readings into text: "GPU {gputemp}" becomes "GPU 61°".
func fillIn(c *Config, s *Snapshot, w *Widget, t string) string {
	if !strings.Contains(t, "{") {
		return t
	}
	return slots.ReplaceAllStringFunc(t, func(m string) string {
		k := m[1 : len(m)-1]
		switch k {
		case "time":
			x, _ := clockText(c, w, 0)
			return x
		case "date":
			return w.now().Format("Jan 2")
		case "day":
			return w.now().Format("Monday")
		case "greeting":
			return greeting(w.now().Hour())
		case "uptime":
			return lasted(uptime())
		case "song":
			return cleanTitle(nowPlaying().Title)
		case "artist":
			return nowPlaying().Artist
		}
		if !isMetric(k) {
			return m
		}
		v, u, _ := metric(c, s, k)
		if _, spaced := probes[u]; spaced {
			u = " " + u
		}
		return v + u
	})
}

// adjust applies a widget's own number options to a reading.
func adjust(c *Config, s *Snapshot, w *Widget, val, unit string, frac float64) (string, string, float64) {
	v, ok := s.V[w.source()]
	if !ok {
		return val, unit, frac
	}
	if w.Digits != 0 {
		shown := v
		switch unit {
		case "°":
			if c.Fahrenheit {
				shown = v*9/5 + 32
			}
		case "GHz":
			shown = v / 1000
		case "MB/s":
			shown = v / 1e6
		case "KB/s":
			shown = v / 1e3
		}
		val = strconv.FormatFloat(shown, 'f', max(0, w.Digits), 64)
	}
	if w.Max > 0 {
		frac = v / w.shownToRaw(c, w.Max)
	}
	if w.NoUnit && val != "--" {
		unit = ""
	}
	return val, unit, frac
}

// shownToRaw turns a number the user typed, in the unit they see, into the reading's own unit.
func (w *Widget) shownToRaw(c *Config, x float64) float64 {
	switch w.Type {
	case "cputemp", "gputemp":
		if c.Fahrenheit {
			return (x - 32) * 5 / 9
		}
	case "cpuclock":
		return x * 1000
	case "down", "up":
		return x * 1e6
	}
	return x
}

func (w *Widget) alert(c *Config, s *Snapshot) bool {
	v, ok := s.V[w.source()]
	return ok && w.WarnAt > 0 && isMetric(w.Type) && v >= w.shownToRaw(c, w.WarnAt)
}

// drawItem draws one widget with its box, border, tilt and see-through setting.
func drawItem(img *image.RGBA, dc *gg.Context, c *Config, l *Layout, w *Widget, s *Snapshot, accent color.NRGBA, grid *Grid) {
	if w.Hide {
		return
	}
	body := func(d *gg.Context, onto *image.RGBA) {
		inner := func(e *gg.Context) {
			e.Push()
			if w.Turn != 0 {
				e.RotateAbout(gg.Radians(w.Turn), w.X+w.W/2, w.Y+w.H/2)
			}
			textEdge, textEdgeC = w.Outline, hexc(w.OutlineC, color.NRGBA{A: 255})
			defer func() { textEdge = 0 }()
			switch {
			case w.Type == "shape" && w.RGB && grid != nil:
				drawShape(e, w, nil, grid)
			case w.RGB && grid != nil && w.Type != "art":
				plain := *w
				plain.Color, plain.WarnAt, plain.HeatC, plain.TrackC = "#ffffff", 0, "", ""
				drawWidget(e, c, l, &plain, s, accent)
			default:
				drawWidget(e, c, l, w, s, accent)
			}
			e.Pop()
		}
		if w.Back != "" || w.Edge > 0 {
			d.Push()
			if w.Turn != 0 {
				d.RotateAbout(gg.Radians(w.Turn), w.X+w.W/2, w.Y+w.H/2)
			}
			x, y, W, H := w.X-w.Pad, w.Y-w.Pad, w.W+2*w.Pad, w.H+2*w.Pad
			if w.Back != "" {
				a := w.BackA
				if a == 0 {
					a = 1
				}
				d.SetColor(alpha(hexc(w.Back, color.NRGBA{A: 255}), a))
				d.DrawRoundedRectangle(x, y, W, H, math.Min(w.Round, math.Min(W, H)/2))
				d.Fill()
			}
			if w.Edge > 0 {
				d.SetColor(hexc(w.EdgeC, accent))
				d.SetLineWidth(w.Edge)
				d.DrawRoundedRectangle(x+w.Edge/2, y+w.Edge/2, W-w.Edge, H-w.Edge, math.Min(w.Round, math.Min(W, H)/2))
				d.Stroke()
			}
			d.Pop()
		}
		if w.RGB && grid != nil && w.Type != "art" && w.Type != "shape" {
			passthrough(onto, *grid, inner)
			return
		}
		inner(d)
	}
	if w.Fade <= 0 {
		body(dc, img)
		return
	}
	sheet := gg.NewContext(LW, LH)
	m := sheet.Image().(*image.RGBA)
	body(sheet, m)
	draw.DrawMask(img, img.Rect, m, image.Point{}, image.NewUniform(color.Alpha{uint8(255 * math.Max(0.03, 1-w.Fade))}), image.Point{}, draw.Over)
}

// blur is a quick box blur, run twice.
func blur(img *image.RGBA, r int) {
	if r < 1 {
		return
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	pass := func(n, step, lines, lstep int) {
		line := make([][3]int, n)
		for q := 0; q < lines; q++ {
			o := q * lstep
			for i := range line {
				p := o + i*step
				line[i] = [3]int{int(img.Pix[p]), int(img.Pix[p+1]), int(img.Pix[p+2])}
			}
			var s [3]int
			at := func(i int) [3]int { return line[max(0, min(i, n-1))] }
			for i := -r; i <= r; i++ {
				for k := range s {
					s[k] += at(i)[k]
				}
			}
			for i := 0; i < n; i++ {
				p := o + i*step
				for k := range s {
					img.Pix[p+k] = uint8(s[k] / (2*r + 1))
					s[k] += at(i + r + 1)[k] - at(i - r)[k]
				}
			}
		}
	}
	for n := 0; n < 2; n++ {
		pass(w, 4, h, img.Stride)
		pass(h, img.Stride, w, 4)
	}
}

func gray(img *image.RGBA) {
	for i := 0; i < len(img.Pix); i += 4 {
		v := uint8((30*int(img.Pix[i]) + 59*int(img.Pix[i+1]) + 11*int(img.Pix[i+2])) / 100)
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = v, v, v
	}
}
