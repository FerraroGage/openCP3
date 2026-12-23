package main

import "time"

func templates() []Layout {
	w := func(t, style string, x, y, wd, h float64, color string) Widget {
		return Widget{Type: t, Style: style, X: x, Y: y, W: wd, H: h, Color: color, Align: "center", Label: true}
	}
	at := func(x Widget, align string) Widget { x.Align = align; return x }
	bare := func(x Widget) Widget { x.Label = false; return x }
	gold := func(x Widget) Widget { x.NameC = "#d9b36c"; return x }
	box := func(x, y, wd, h, r, a float64, color string) Widget {
		return Widget{Type: "box", X: x, Y: y, W: wd, H: h, Radius: r, Alpha: a, Color: color}
	}
	text := func(s string, x, y, wd, h float64, color, align string) Widget {
		return Widget{Type: "text", Text: s, X: x, Y: y, W: wd, H: h, Color: color, Align: align}
	}
	l := func(starter bool, name, bg, c1, c2, a, a2, font string, ws ...Widget) Layout {
		return Layout{Starter: starter, Name: name, Bg: bg, C1: c1, C2: c2, Accent: a, Accent2: a2, Font: font, Fit: "fill", Zoom: 1, Widgets: ws}
	}
	out := []Layout{
		l(true, "Now playing", "album", "#26282b", "#26282b", "#ffffff", "#ffc400", "Bahnschrift",
			w("art", "", 0, 0, 240, 240, ""), at(w("media", "", 14, 250, 212, 60, ""), "left")),
		l(true, "Centered cover", "album", "#26282b", "#26282b", "#ffffff", "#ffc400", "Segoe UI",
			Widget{Type: "art", X: 28, Y: 22, W: 184, H: 184, Radius: 8, Align: "center", Label: true}, w("media", "", 20, 224, 200, 78, "")),
		l(true, "Record player", "album", "#7a3b1d", "#7a3b1d", "#ffffff", "#ffc400", "Georgia",
			w("art", "record", 6, 4, 228, 228, ""), w("media", "", 16, 244, 208, 64, "")),
		l(false, "Spinning CD", "album", "#26282b", "#26282b", "#ffffff", "#ffc400", "Bahnschrift",
			w("art", "disc", 14, 10, 212, 212, ""), at(w("media", "", 14, 238, 212, 68, ""), "left")),
		l(true, "Readout", "color", "#f2c14e", "#f2c14e", "#1b1a17", "#1b1a17", "Impact",
			text("GPU", 14, 10, 80, 30, "", "left"), at(bare(w("gpu", "number", 126, 10, 100, 30, "")), "right"),
			bare(w("gputemp", "number", 8, 44, 224, 150, "")), box(0, 206, 240, 114, 0, 1, "#1b1a17"),
			w("cpu", "number", 12, 222, 100, 82, "#f2c14e"), w("ram", "number", 128, 222, 100, 82, "#f2c14e")),
		l(true, "Columns", "color", "#1c2f40", "#1c2f40", "#e8e6df", "#e3b866", "Bahnschrift",
			w("cpu", "level", 0, 0, 79, 320, ""), w("gpu", "level", 81, 0, 78, 320, "@2"), w("ram", "level", 161, 0, 79, 320, "")),
		l(true, "Music and temps", "color", "#ecebe6", "#ecebe6", "#1b1b1b", "#1b1b1b", "Bahnschrift",
			w("art", "", 14, 14, 116, 116, ""), w("gputemp", "number", 142, 14, 84, 54, "@2"), w("cpu", "number", 142, 76, 84, 54, ""),
			at(w("media", "", 14, 144, 212, 74, ""), "left"), box(0, 236, 240, 84, 0, 1, "#1b1b1b"), w("clock", "", 14, 246, 212, 64, "#ecebe6")),
		l(true, "Tall clock", "color", "#8f2430", "#8f2430", "#fbf3ea", "#e8b9a6", "Bahnschrift",
			w("clock", "stacked", 14, 8, 212, 266, ""),
			at(w("date", "", 16, 284, 124, 24, ""), "left"), at(bare(w("gputemp", "number", 160, 282, 64, 28, "@2")), "right")),
		l(true, "Watch", "color", "#1f3d2b", "#1f3d2b", "#f4f1de", "#d9b36c", "Georgia",
			gold(w("clock", "analog", 6, 6, 228, 228, "")), w("date", "", 20, 246, 200, 26, ""),
			bare(w("gputemp", "number", 24, 280, 90, 30, "@2")), bare(w("cpu", "number", 126, 280, 90, 30, ""))),
		l(true, "Video", "video", "#000000", "#000000", "#ffffff", "#ffffff", "Bahnschrift",
			box(0, 256, 240, 64, 0, 1, "#000000"), at(w("clock", "", 12, 264, 120, 48, ""), "left"),
			at(bare(w("gputemp", "number", 146, 263, 82, 24, "@2")), "right"), at(bare(w("cpu", "number", 146, 290, 82, 22, "")), "right")),
		l(false, "List", "color", "#16302b", "#16302b", "#f2efe4", "#e0b27a", "Bahnschrift",
			at(w("clock", "", 16, 14, 208, 64, ""), "left"), at(w("date", "", 16, 82, 208, 20, "@2"), "left"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 111, W: 208, H: 12, Thick: 3, Color: "#f2efe4"},
			text("CPU", 16, 128, 90, 30, "", "left"), at(bare(w("cpu", "number", 116, 128, 108, 30, "")), "right"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 159, W: 208, H: 12, Thick: 2, Color: "#4d6660"},
			text("GPU", 16, 174, 90, 30, "", "left"), at(bare(w("gpu", "number", 116, 174, 108, 30, "")), "right"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 205, W: 208, H: 12, Thick: 2, Color: "#4d6660"},
			text("Temp", 16, 220, 90, 30, "@2", "left"), at(bare(w("gputemp", "number", 116, 220, 108, 30, "@2")), "right"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 251, W: 208, H: 12, Thick: 2, Color: "#4d6660"},
			text("RAM", 16, 268, 90, 30, "", "left"), at(bare(w("ram", "number", 116, 268, 108, 30, "")), "right")),
		l(false, "Tiles", "color", "#15181b", "#15181b", "#ffffff", "#ffffff", "Bahnschrift",
			box(0, 0, 240, 104, 0, 1, "#f3f1ea"), w("clock", "", 14, 16, 212, 72, "#111111"),
			box(0, 110, 117, 102, 0, 1, "#c96f4a"), w("gputemp", "number", 8, 118, 101, 86, "#ffffff"),
			box(123, 110, 117, 102, 0, 1, "#2a3036"), w("cpu", "number", 131, 118, 101, 86, "#ffffff"),
			box(0, 218, 117, 102, 0, 1, "#2a3036"), w("gpu", "number", 8, 226, 101, 86, "#ffffff"),
			box(123, 218, 117, 102, 0, 1, "#2a3036"), w("ram", "number", 131, 226, 101, 86, "#ffffff")),
		l(false, "Flip clock", "color", "#0b0b0b", "#0b0b0b", "#f4f4f2", "#f4f4f2", "Bahnschrift",
			box(18, 12, 204, 124, 12, 1, "#262627"), box(18, 144, 204, 124, 12, 1, "#262627"),
			w("clock", "stacked", 26, 18, 188, 244, ""), Widget{Type: "shape", Style: "line", X: 18, Y: 68, W: 204, H: 12, Thick: 4, Color: "#0b0b0b"}, Widget{Type: "shape", Style: "line", X: 18, Y: 200, W: 204, H: 12, Thick: 4, Color: "#0b0b0b"},
			at(w("date", "", 20, 283, 128, 22, ""), "left"), at(bare(w("gputemp", "number", 156, 281, 64, 26, "@2")), "right")),
		l(false, "Photo", "image", "#33383d", "#33383d", "#ffffff", "#c9ced2", "Segoe UI",
			box(0, 246, 240, 74, 0, 1, "#141414"), at(w("clock", "", 14, 252, 212, 38, ""), "left"), at(w("date", "", 14, 291, 212, 20, "@2"), "left")),
		l(false, "Bedside", "color", "#000000", "#000000", "#e03a2f", "#8f2a22", "Bahnschrift",
			w("clock", "", 10, 100, 220, 92, ""), w("date", "", 40, 200, 160, 24, "@2")),
		l(false, "Task list", "color", "#25292d", "#25292d", "#f0efeb", "#e3b866", "Bahnschrift",
			at(w("clock", "", 14, 10, 130, 36, "@2"), "left"), at(bare(w("cpu", "number", 150, 10, 76, 36, "")), "right"),
			w("procs", "", 14, 60, 212, 190, ""), w("ram", "bar", 14, 262, 212, 44, "@2")),
		l(false, "Network", "color", "#17404f", "#17404f", "#eef4f4", "#8cc7c4", "Bahnschrift",
			w("down", "graph", 14, 14, 212, 118, ""), w("up", "graph", 14, 146, 212, 90, "@2"), w("disk", "bar", 14, 260, 212, 46, "")),
		l(false, "Window or screen", "window", "#000000", "#000000", "#ffffff", "#ffffff", "Bahnschrift"),
	}
	out = append(out, moreTemplates()...)
	for i := range out {
		if g, ok := groups[out[i].Name]; ok {
			out[i].Group = g
		}
		if out[i].Widgets == nil {
			out[i].Widgets = []Widget{} // the editor needs a list, not null
		}
	}
	return out
}

var groups = map[string]string{
	"Now playing": "Music", "Centered cover": "Music", "Record player": "Music", "Spinning CD": "Music", "Music and temps": "Music",
	"Tall clock": "Clocks", "Watch": "Clocks", "Flip clock": "Clocks", "Bedside": "Clocks",
	"Readout": "Stats", "Columns": "Stats", "List": "Stats", "Tiles": "Stats", "Task list": "Stats", "Network": "Stats",
	"Video": "Pictures", "Photo": "Pictures", "Window or screen": "Pictures",
}

// opt changes one thing about a widget in the lists below.
type opt func(*Widget)

func moreTemplates() []Layout {
	w := func(t, style string, x, y, wd, h float64, color string, o ...opt) Widget {
		n := Widget{Type: t, Style: style, X: x, Y: y, W: wd, H: h, Color: color, Align: "center", Label: true}
		for _, f := range o {
			f(&n)
		}
		return n
	}
	left := func(w *Widget) { w.Align = "left" }
	right := func(w *Widget) { w.Align = "right" }
	bare := func(w *Widget) { w.Label = false }
	rgb := func(w *Widget) { w.RGB = true }
	says := func(s string) opt { return func(w *Widget) { w.Text = s } }
	warn := func(at float64, c string) opt { return func(w *Widget) { w.WarnAt, w.WarnC = at, c } }
	track := func(c string) opt { return func(w *Widget) { w.TrackC = c } }
	zone := func(z string) opt { return func(w *Widget) { w.Zone = z } }
	box := func(x, y, wd, h, r float64, color string) Widget {
		return Widget{Type: "box", X: x, Y: y, W: wd, H: h, Radius: r, Alpha: 1, Color: color}
	}
	shape := func(style string, x, y, wd, h, thick float64, color string, o ...opt) Widget {
		n := w("shape", style, x, y, wd, h, color, o...)
		n.Thick = thick
		return n
	}
	l := func(group, name, bg, c1, a, a2, font string, ws ...Widget) Layout {
		return Layout{Group: group, Name: name, Bg: bg, C1: c1, C2: c1, Accent: a, Accent2: a2, Font: font, Fit: "fill", Zoom: 1, Widgets: ws}
	}
	pat := func(x Layout, p, c string, size float64) Layout {
		x.Pattern, x.PatternC, x.PatternS = p, c, size
		return x
	}
	framed := func(x Layout, n float64, c string) Layout { x.Frame, x.FrameC = n, c; return x }
	shaded := func(x Layout) Layout { x.Shadow = true; return x }
	newYear := time.Now().AddDate(1, 0, 0).Format("2006") + "-01-01"
	return []Layout{
		// music
		l("Music", "Round cover", "album", "#26282b", "#ffffff", "#ffffff", "Segoe UI",
			w("art", "", 24, 18, 192, 192, "", func(w *Widget) { w.Radius = 120 }), w("media", "", 16, 230, 208, 74, "")),
		l("Music", "Music and clock", "album", "#26282b", "#ffffff", "#ffffff", "Bahnschrift",
			w("clock", "", 14, 14, 212, 74, "", left), w("art", "", 14, 106, 128, 128, "", func(w *Widget) { w.Radius = 6 }),
			w("gputemp", "number", 156, 108, 70, 56, ""), w("cpu", "number", 156, 176, 70, 56, ""), w("media", "", 14, 250, 212, 58, "", left)),
		l("Music", "Record sleeve", "album", "#26282b", "#ffffff", "#ffffff", "Segoe UI",
			w("art", "sleeve", 12, 28, 216, 170, ""), w("media", "", 16, 224, 208, 80, "", left)),
		l("Music", "Small cover", "album", "#26282b", "#ffffff", "#ffffff", "Segoe UI",
			w("art", "", 16, 18, 96, 96, "", func(w *Widget) { w.Radius = 6 }), w("clock", "", 124, 18, 102, 40, "", right), w("media", "", 16, 140, 208, 162, "", left)),
		l("Music", "Cover and stats", "album", "#26282b", "#ffffff", "#ffffff", "Bahnschrift",
			w("art", "", 0, 0, 240, 240, ""), w("cpu", "number", 8, 252, 72, 58, ""), w("gpu", "number", 84, 252, 72, 58, ""), w("gputemp", "number", 160, 252, 72, 58, "", says("TEMP"))),
		l("Music", "Paper sleeve", "color", "#ece8df", "#1d1c1a", "#b5532f", "Georgia",
			w("media", "", 18, 22, 204, 78, "", left), w("art", "sleeve", 12, 128, 216, 170, "")),
		// clocks
		l("Clocks", "Thin clock", "color", "#0e0f11", "#f3f2ee", "#8d9299", "Segoe UI Light",
			w("clock", "stacked", 24, 20, 192, 226, ""), w("date", "", 24, 272, 192, 24, "#8d9299")),
		l("Clocks", "Calendar", "color", "#f4f1ea", "#23211e", "#b5532f", "Segoe UI",
			w("date", "month", 14, 18, 212, 206, "", left), shape("line", 14, 232, 212, 8, 2, "#d5cfc2"), w("clock", "", 14, 250, 212, 56, "", left)),
		l("Clocks", "Big date", "color", "#24304a", "#f5f1e8", "#d9b36c", "Bahnschrift",
			w("date", "", 18, 24, 204, 32, "@2", left, func(w *Widget) { w.Format = "day" }), w("date", "", 12, 66, 216, 160, "", left, func(w *Widget) { w.Format = "num" }),
			w("clock", "", 18, 256, 204, 44, "", left)),
		l("Clocks", "Numerals", "color", "#ece8df", "#1d1c1a", "#b5532f", "Georgia",
			w("clock", "numerals", 10, 10, 220, 220, ""), w("date", "", 24, 258, 192, 28, "")),
		l("Clocks", "Orbit", "color", "#17191d", "#f0efeb", "#e2875a", "Segoe UI Light",
			w("clock", "orbit", 12, 24, 216, 216, ""), w("date", "", 30, 268, 180, 24, "#9a9fa6")),
		l("Clocks", "Departure board", "color", "#141414", "#f0cd5a", "#ffffff", "Bahnschrift",
			w("clock", "flip", 12, 16, 216, 116, ""), w("date", "", 14, 150, 212, 26, "#ffffff", func(w *Widget) { w.Format, w.Case = "long", "upper" }),
			shape("line", 14, 184, 212, 10, 2, "#3a3a3a"),
			w("text", "", 14, 202, 90, 26, "#9a9a9a", says("CPU"), left), w("cpu", "number", 126, 202, 100, 26, "", bare, right),
			w("text", "", 14, 240, 90, 26, "#9a9a9a", says("GPU"), left), w("gputemp", "number", 126, 240, 100, 26, "", bare, right),
			w("text", "", 14, 278, 90, 26, "#9a9a9a", says("RAM"), left), w("ram", "number", 126, 278, 100, 26, "", bare, right)),
		l("Clocks", "Word clock", "color", "#26364d", "#f4f1e8", "#d9b36c", "Georgia",
			w("clock", "words", 18, 34, 206, 200, "", left), w("date", "", 18, 268, 206, 24, "@2", left, func(w *Widget) { w.Format = "long" })),
		l("Clocks", "Two cities", "color", "#0f0f10", "#ffffff", "#ffffff", "Bahnschrift",
			box(0, 0, 240, 160, 0, "#e9e5da"), w("text", "", 16, 16, 208, 24, "#b0482f", says("New York"), left), w("clock", "", 14, 48, 212, 74, "#17181a", left, zone("America/New_York")),
			w("date", "", 16, 128, 208, 18, "#6a675f", left, zone("America/New_York")),
			w("text", "", 16, 176, 208, 24, "#e0876f", says("Tokyo"), left), w("clock", "", 14, 208, 212, 74, "", left, zone("Asia/Tokyo")),
			w("date", "", 16, 288, 208, 18, "#9a9a9a", left, zone("Asia/Tokyo"))),
		l("Clocks", "Countdown", "color", "#24304a", "#f5f1e8", "#d9b36c", "Segoe UI",
			w("text", "", 16, 26, 208, 28, "@2", says("New Year")), w("until", "", 16, 70, 208, 170, "", func(w *Widget) { w.Target = newYear }), w("clock", "", 60, 264, 120, 36, "@2")),
		l("Clocks", "Plain watch", "color", "#f2f0ea", "#141414", "#b0482f", "Segoe UI",
			w("clock", "analog", 14, 14, 212, 212, "", func(w *Widget) { w.NoTicks = true; w.Edge = 3; w.Round = 106 }), w("date", "", 20, 250, 200, 34, "", func(w *Widget) { w.Format = "day" }),
			w("date", "", 40, 288, 160, 18, "#77746c", func(w *Widget) { w.Format = "month" })),
		// stats
		l("Stats", "Dials", "color", "#1b1c1f", "#f2f2f0", "#e2705a", "Bahnschrift",
			w("gputemp", "dial", 26, 4, 188, 188, "", warn(80, "#e2705a")), w("cpu", "dial", 6, 200, 112, 112, ""), w("gpu", "dial", 122, 200, 112, 112, "")),
		l("Stats", "Dot matrix", "color", "#14191a", "#a9d3b8", "#a9d3b8", "Consolas",
			w("cpu", "dots", 16, 14, 208, 88, "", track("#263130")), w("gpu", "dots", 16, 116, 208, 88, "", track("#263130")), w("ram", "dots", 16, 218, 208, 88, "", track("#263130"))),
		l("Stats", "Three rings", "color", "#16191d", "#5fa8a0", "#e3b866", "Segoe UI",
			w("trio", "", 24, 10, 192, 192, ""), w("cpu", "number", 8, 222, 72, 76, "#5fa8a0"), w("gpu", "number", 84, 222, 72, 76, "#e3b866"), w("ram", "number", 160, 222, 72, 76, "#ffffff")),
		l("Stats", "Power draw", "color", "#e9e4d8", "#1d1c1a", "#b5532f", "Bahnschrift",
			w("text", "", 16, 16, 208, 26, "", says("GPU power"), left), w("gpupower", "number", 12, 48, 216, 90, "", bare, left), w("gpu", "graph", 16, 150, 208, 110, "@2", says("Load")),
			w("gpuclock", "number", 16, 276, 122, 30, "", bare, left), w("gputemp", "number", 150, 276, 74, 30, "", bare, right)),
		l("Stats", "Memory", "color", "#2d2a3d", "#ece8f5", "#a99fd0", "Segoe UI",
			w("ram", "ring", 30, 12, 180, 180, "", track("#433f59")), w("ramgb", "number", 14, 206, 104, 48, "", says("Memory")), w("vramgb", "number", 122, 206, 104, 48, "@2", says("Video")),
			w("vram", "bar", 18, 268, 204, 40, "@2", track("#433f59"))),
		l("Stats", "Half gauges", "color", "#1a1d20", "#f0efeb", "#e3b866", "Bahnschrift",
			w("gputemp", "half", 24, 10, 192, 120, "@2", track("#33373c"), says("GPU TEMP"), warn(80, "#e2705a")), w("gpu", "half", 10, 158, 104, 72, "", track("#33373c")), w("cpu", "half", 126, 158, 104, 72, "", track("#33373c")),
			w("ram", "half", 10, 240, 104, 72, "", track("#33373c")), w("vram", "half", 126, 240, 104, 72, "", track("#33373c"))),
		l("Stats", "Upright bars", "color", "#ece8df", "#1d1c1a", "#b5532f", "Bahnschrift",
			w("cpu", "column", 10, 18, 52, 284, "", track("#d6cfc0")), w("gpu", "column", 66, 18, 52, 284, "", track("#d6cfc0")), w("gputemp", "column", 122, 18, 52, 284, "@2", track("#d6cfc0"), says("TEMP")), w("ram", "column", 178, 18, 52, 284, "", track("#d6cfc0"))),
		l("Stats", "Trends", "color", "#15202b", "#eef2f5", "#7fb2d9", "Segoe UI",
			w("cpu", "trend", 18, 14, 204, 138, "", left), shape("line", 18, 156, 204, 8, 1.5, "#2c3b4a"), w("gpu", "trend", 18, 172, 204, 138, "", left)),
		l("Stats", "Temp trend", "color", "#7a2430", "#fbf3ea", "#e8b9a6", "Bahnschrift",
			w("gputemp", "trend", 16, 18, 208, 220, "", left, says("GPU temperature")), w("gpu", "number", 16, 256, 100, 46, "", left), w("gpufan", "number", 124, 256, 100, 46, "", left)),
		l("Stats", "Overview", "color", "#f4f1ea", "#23211e", "#23211e", "Segoe UI Light",
			w("cpu", "number", 16, 14, 98, 88, "", left), w("cputemp", "number", 128, 14, 98, 88, "", left, says("CPU temp")), shape("line", 16, 106, 208, 8, 1, "#c9c2b4"),
			w("gpu", "number", 16, 118, 98, 88, "", left), w("gputemp", "number", 128, 118, 98, 88, "", left, says("GPU temp")), shape("line", 16, 210, 208, 8, 1, "#c9c2b4"),
			w("ram", "number", 16, 222, 98, 88, "", left, says("Memory")), w("disk", "number", 128, 222, 98, 88, "", left, says("Disk"))),
		// gaming
		l("Gaming", "Side by side", "color", "#16191d", "#f0efeb", "#8cc7c4", "Bahnschrift",
			box(0, 0, 119, 320, 0, "#1f2429"), w("text", "", 14, 18, 92, 26, "", says("CPU")), w("cpu", "column", 14, 60, 92, 170, "", bare, track("#333a41")), w("cputemp", "number", 14, 250, 92, 50, "", bare),
			w("text", "", 134, 18, 92, 26, "@2", says("GPU")), w("gpu", "column", 134, 60, 92, 170, "@2", bare, track("#2a3036")), w("gputemp", "number", 134, 250, 92, 50, "@2", bare)),
		l("Gaming", "Session", "color", "#241f2e", "#f1edf7", "#b7a6dd", "Segoe UI",
			w("clock", "", 16, 16, 208, 74, "", left), w("text", "", 16, 98, 208, 22, "@2", says("PC on for {uptime}"), left), shape("line", 16, 134, 208, 8, 1.5, "#443b55"),
			w("gputemp", "trend", 16, 152, 208, 150, "", left, says("GPU temperature"))),
		l("Gaming", "Game stats", "color", "#12181c", "#dfe8ea", "#7fc4d1", "Bahnschrift",
			w("gputemp", "number", 14, 14, 212, 118, "", says("GPU temp"), left, warn(80, "#e2705a")),
			w("gpu", "bar", 14, 150, 212, 44, "@2", track("#25323a")), w("cpu", "bar", 14, 206, 212, 44, "@2", track("#25323a")), w("ram", "bar", 14, 262, 212, 44, "@2", track("#25323a"))),
		l("Gaming", "GPU gauge", "color", "#191a1c", "#f1efea", "#e3b866", "Bahnschrift",
			w("gputemp", "dial", 20, 10, 200, 200, "", warn(80, "#e2705a")), shape("line", 16, 220, 208, 8, 2, "#36383c"),
			w("gpu", "number", 8, 240, 72, 64, "", says("Load")), w("gpupower", "number", 84, 240, 72, 64, "", says("Power")), w("vramgb", "number", 160, 240, 72, 64, "", says("Memory"))),
		l("Gaming", "Temps", "color", "#1d2622", "#eef0ea", "#9cc3a5", "Segoe UI",
			w("cputemp", "number", 14, 16, 212, 124, "", says("CPU"), left, warn(85, "#e2705a")), shape("line", 14, 156, 212, 8, 2, "#3a4a42"),
			w("gputemp", "number", 14, 180, 212, 124, "@2", says("GPU"), left, warn(80, "#e2705a"))),
		// SignalRGB
		l("SignalRGB", "RGB underline", "color", "#0b0c0e", "#ffffff", "#8fb8ff", "Segoe UI Light",
			w("clock", "", 14, 84, 212, 96, ""), shape("line", 24, 190, 192, 10, 5, "@2", rgb), w("date", "", 24, 214, 192, 24, "#a4a9b0")),
		l("SignalRGB", "RGB columns", "color", "#0b0c0e", "#ffffff", "#8fb8ff", "Bahnschrift",
			w("cpu", "column", 12, 20, 68, 280, "@2", rgb), w("gpu", "column", 86, 20, 68, 280, "@2", rgb), w("ram", "column", 160, 20, 68, 280, "@2", rgb)),
		l("SignalRGB", "RGB frame", "color", "#000000", "#ffffff", "#8fb8ff", "Bahnschrift",
			shape("", 0, 0, 240, 320, 8, "@2", rgb), w("clock", "stacked", 40, 28, 160, 196, "", func(w *Widget) { w.Color = "#ffffff" }), w("gputemp", "number", 34, 240, 80, 54, ""), w("cpu", "number", 126, 240, 80, 54, "")),
		l("SignalRGB", "RGB clock", "color", "#000000", "#ffffff", "#8fb8ff", "Bahnschrift",
			w("clock", "stacked", 20, 14, 200, 238, "@2", rgb), w("date", "", 30, 274, 180, 26, "")),
		l("SignalRGB", "RGB ring", "color", "#0c0c0d", "#ffffff", "#8fb8ff", "Segoe UI",
			shape("ring", 14, 10, 212, 212, 8, "@2", rgb), w("cpu", "number", 60, 64, 120, 52, ""), w("gputemp", "number", 60, 124, 120, 52, ""),
			w("media", "", 16, 246, 208, 60, "")),
		// pictures
		framed(l("Pictures", "Polaroid", "image", "#8d9aa3", "#26282b", "#26282b", "Segoe UI",
			box(0, 246, 240, 74, 0, "#f7f5ef"), w("text", "", 20, 260, 200, 36, "", says("{day}"))), 14, "#f7f5ef"),
		shaded(l("Pictures", "Picture and clock", "image", "#3f5a63", "#ffffff", "#ffffff", "Bahnschrift",
			w("clock", "", 14, 226, 212, 62, "", left), w("date", "", 16, 290, 208, 18, "", left))),
		l("Pictures", "Just a picture", "image", "#4a4f55", "#ffffff", "#ffc400", "Segoe UI"),
		l("Pictures", "Video only", "video", "#000000", "#ffffff", "#ffc400", "Segoe UI"),
		shaded(l("Pictures", "Picture and song", "image", "#5b5148", "#ffffff", "#ffffff", "Segoe UI",
			w("media", "", 16, 224, 208, 80, "", left))),
		shaded(l("Pictures", "Picture and temps", "image", "#46525a", "#ffffff", "#ffffff", "Bahnschrift",
			w("cputemp", "number", 14, 238, 100, 68, "", left), w("gputemp", "number", 126, 238, 100, 68, "", right))),
		// simple
		l("Simple", "Thin number", "color", "#1f3d2b", "#f4f1de", "#9cc3a5", "Segoe UI Light",
			w("gputemp", "number", 10, 56, 220, 160, "", bare), w("text", "", 20, 236, 200, 26, "@2", says("GPU temperature"))),
		l("Simple", "Date and time", "color", "#e9e5da", "#23211e", "#23211e", "Segoe UI Light",
			w("clock", "", 14, 76, 212, 92, ""), w("date", "", 24, 184, 192, 26, "", func(w *Widget) { w.Format = "long" })),
		l("Simple", "Bottom line", "color", "#17404f", "#eef4f4", "#8cc7c4", "Segoe UI",
			w("clock", "", 16, 196, 208, 72, "", left), w("text", "", 16, 280, 208, 20, "@2", says("CPU {cpu}   GPU {gpu}   {gputemp}"), left)),
		l("Simple", "Greeting", "color", "#e8dfcf", "#2f2a24", "#a65f3d", "Georgia",
			w("text", "", 18, 30, 204, 40, "@2", says("{greeting}"), left), w("clock", "", 14, 196, 212, 80, "", left), w("date", "", 18, 286, 204, 20, "", left)),
		l("Simple", "One number", "color", "#2c4a6e", "#f3f1ea", "#a9bfd6", "Bahnschrift",
			w("cpu", "number", 10, 40, 220, 190, "", bare), w("text", "", 10, 246, 220, 34, "@2", says("CPU"))),
		pat(l("Simple", "Half and half", "color", "#c4674a", "#fff8ee", "#3a2d27", "Bahnschrift",
			w("clock", "", 14, 38, 212, 86, ""), w("gputemp", "number", 14, 188, 212, 104, "@2")), "half", "#f0e4d2", 24),
		l("Simple", "PC status", "color", "#2e2e30", "#efefec", "#b9c4a8", "Segoe UI",
			w("text", "", 16, 20, 208, 30, "", says("{greeting}"), left), w("text", "", 16, 66, 208, 22, "@2", says("On for {uptime}"), left),
			w("text", "", 16, 112, 208, 22, "", says("CPU at {cpu}"), left), w("text", "", 16, 144, 208, 22, "", says("GPU at {gpu}, {gputemp}"), left), w("text", "", 16, 176, 208, 22, "", says("Memory at {ram}"), left),
			w("clock", "", 14, 232, 212, 70, "", left)),
	}
}
