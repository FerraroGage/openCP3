package main

import "time"

func templates() []Layout {
	w := func(t, style string, x, y, wd, h float64, color string) Widget {
		return Widget{Type: t, Style: style, X: x, Y: y, W: wd, H: h, Color: color, Align: "center", Label: true}
	}
	at := func(x Widget, align string) Widget { x.Align = align; return x }
	bare := func(x Widget) Widget { x.Label = false; return x }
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
		l(true, "Readout", "color", "#ffc400", "#ffc400", "#141414", "#b3261e", "Impact",
			text("GPU", 14, 10, 80, 30, "", "left"), at(bare(w("gpu", "number", 126, 10, 100, 30, "@2")), "right"),
			bare(w("gputemp", "number", 8, 44, 224, 150, "")), box(0, 206, 240, 114, 0, 1, "#141414"),
			w("cpu", "number", 12, 222, 100, 82, "#ffc400"), w("ram", "number", 128, 222, 100, 82, "#ffffff")),
		l(true, "Levels", "color", "#141414", "#141414", "#f3f3f1", "#ff5a1f", "Bahnschrift",
			w("cpu", "level", 0, 0, 240, 78, ""), w("gpu", "level", 0, 81, 240, 78, "@2"),
			w("gputemp", "level", 0, 162, 240, 78, "@2"), w("ram", "level", 0, 243, 240, 77, "")),
		l(true, "Columns", "color", "#12304a", "#12304a", "#ffffff", "#ffd23f", "Impact",
			w("cpu", "level", 0, 0, 79, 320, ""), w("gpu", "level", 81, 0, 78, 320, "@2"), w("ram", "level", 161, 0, 79, 320, "")),
		l(true, "Music and temps", "color", "#ecebe6", "#ecebe6", "#1b1b1b", "#c8102e", "Bahnschrift",
			w("art", "", 14, 14, 116, 116, ""), w("gputemp", "number", 142, 14, 84, 54, "@2"), w("cpu", "number", 142, 76, 84, 54, ""),
			at(w("media", "", 14, 144, 212, 74, ""), "left"), box(0, 236, 240, 84, 0, 1, "#1b1b1b"), w("clock", "", 14, 246, 212, 64, "#ecebe6")),
		l(true, "Tall clock", "color", "#b8141c", "#b8141c", "#ffffff", "#ffd23f", "Impact",
			w("clock", "stacked", 14, 8, 212, 266, ""),
			at(w("date", "", 16, 284, 124, 24, ""), "left"), at(bare(w("gputemp", "number", 160, 282, 64, 28, "@2")), "right")),
		l(true, "Watch", "color", "#1f4d2b", "#1f4d2b", "#f4f1de", "#f2a541", "Georgia",
			w("clock", "analog", 6, 6, 228, 228, ""), w("date", "", 20, 246, 200, 26, ""),
			bare(w("gputemp", "number", 24, 280, 90, 30, "@2")), bare(w("cpu", "number", 126, 280, 90, 30, ""))),
		l(true, "Video", "video", "#000000", "#000000", "#ffffff", "#ffc400", "Bahnschrift",
			box(0, 256, 240, 64, 0, 1, "#000000"), at(w("clock", "", 12, 264, 120, 48, ""), "left"),
			at(bare(w("gputemp", "number", 146, 263, 82, 24, "@2")), "right"), at(bare(w("cpu", "number", 146, 290, 82, 22, "")), "right")),
		l(false, "List", "color", "#16302b", "#16302b", "#f2efe4", "#f29e4c", "Bahnschrift",
			at(w("clock", "", 16, 14, 208, 64, ""), "left"), at(w("date", "", 16, 82, 208, 20, "@2"), "left"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 111, W: 208, H: 12, Thick: 3, Color: "#f2efe4"},
			text("CPU", 16, 128, 90, 30, "", "left"), at(bare(w("cpu", "number", 116, 128, 108, 30, "")), "right"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 159, W: 208, H: 12, Thick: 2, Color: "#4d6660"},
			text("GPU", 16, 174, 90, 30, "", "left"), at(bare(w("gpu", "number", 116, 174, 108, 30, "")), "right"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 205, W: 208, H: 12, Thick: 2, Color: "#4d6660"},
			text("Temp", 16, 220, 90, 30, "@2", "left"), at(bare(w("gputemp", "number", 116, 220, 108, 30, "@2")), "right"),
			Widget{Type: "shape", Style: "line", X: 16, Y: 251, W: 208, H: 12, Thick: 2, Color: "#4d6660"},
			text("RAM", 16, 268, 90, 30, "", "left"), at(bare(w("ram", "number", 116, 268, 108, 30, "")), "right")),
		l(false, "Tiles", "color", "#111111", "#111111", "#ffffff", "#ffffff", "Bahnschrift",
			box(0, 0, 240, 104, 0, 1, "#f3f1ea"), w("clock", "", 14, 16, 212, 72, "#111111"),
			box(0, 110, 117, 102, 0, 1, "#d8352a"), w("gputemp", "number", 8, 118, 101, 86, "#ffffff"),
			box(123, 110, 117, 102, 0, 1, "#f5b700"), w("cpu", "number", 131, 118, 101, 86, "#111111"),
			box(0, 218, 117, 102, 0, 1, "#1d4e9e"), w("gpu", "number", 8, 226, 101, 86, "#ffffff"),
			box(123, 218, 117, 102, 0, 1, "#f3f1ea"), w("ram", "number", 131, 226, 101, 86, "#111111")),
		l(false, "Flip clock", "color", "#0b0b0b", "#0b0b0b", "#f4f4f2", "#ff9f1c", "Bahnschrift",
			box(18, 12, 204, 124, 12, 1, "#262627"), box(18, 144, 204, 124, 12, 1, "#262627"),
			w("clock", "stacked", 26, 18, 188, 244, ""), Widget{Type: "shape", Style: "line", X: 18, Y: 68, W: 204, H: 12, Thick: 4, Color: "#0b0b0b"}, Widget{Type: "shape", Style: "line", X: 18, Y: 200, W: 204, H: 12, Thick: 4, Color: "#0b0b0b"},
			at(w("date", "", 20, 283, 128, 22, ""), "left"), at(bare(w("gputemp", "number", 156, 281, 64, 26, "@2")), "right")),
		l(false, "Photo", "image", "#33383d", "#33383d", "#ffffff", "#ffc400", "Segoe UI",
			box(0, 246, 240, 74, 0, 1, "#141414"), at(w("clock", "", 14, 252, 212, 38, ""), "left"), at(w("date", "", 14, 291, 212, 20, "@2"), "left")),
		l(false, "RGB frame", "color", "#000000", "#000000", "#ffffff", "#ffc400", "Bahnschrift",
			Widget{Type: "shape", W: 240, H: 320, Thick: 12, Lights: 44, RGB: true, Color: "@2", Label: true, Align: "center"},
			w("clock", "stacked", 40, 30, 160, 190, ""), w("cpu", "number", 34, 232, 80, 56, ""), w("gputemp", "number", 126, 232, 80, 56, "")),
		l(false, "RGB hexagon", "color", "#141414", "#141414", "#ffffff", "#ffc400", "Bahnschrift",
			Widget{Type: "shape", Style: "hexagon", X: 12, Y: 8, W: 216, H: 232, Thick: 14, RGB: true, Color: "@2", Label: true, Align: "center"},
			bare(w("gputemp", "number", 58, 76, 124, 72, "")), text("GPU", 90, 156, 60, 24, "", "center"),
			Widget{Type: "shape", Style: "line", X: 14, Y: 304, W: 212, H: 10, Thick: 10, Lights: 14, RGB: true, Color: "@2", Label: true, Align: "center"},
			w("cpu", "number", 20, 246, 92, 50, ""), w("ram", "number", 128, 246, 92, 50, "")),
		l(false, "Bedside", "color", "#000000", "#000000", "#e03a2f", "#8f2a22", "Bahnschrift",
			w("clock", "", 10, 100, 220, 92, ""), w("date", "", 40, 200, 160, 24, "@2")),
		l(false, "Task list", "color", "#33383d", "#33383d", "#f3f3f1", "#ffc400", "Bahnschrift",
			at(w("clock", "", 14, 10, 130, 36, "@2"), "left"), at(bare(w("cpu", "number", 150, 10, 76, 36, "")), "right"),
			w("procs", "", 14, 60, 212, 190, ""), w("ram", "level", 0, 262, 240, 58, "@2")),
		l(false, "Network", "color", "#0b6e99", "#0b6e99", "#ffffff", "#ffe066", "Bahnschrift",
			w("down", "graph", 14, 14, 212, 118, ""), w("up", "graph", 14, 146, 212, 90, "@2"), w("disk", "level", 0, 256, 240, 64, "")),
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
	"Readout": "Stats", "Levels": "Stats", "Columns": "Stats", "List": "Stats", "Tiles": "Stats", "Task list": "Stats", "Network": "Stats",
	"Video": "Pictures", "Photo": "Pictures", "Window or screen": "Pictures",
	"RGB frame": "SignalRGB", "RGB hexagon": "SignalRGB",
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
	upper := func(w *Widget) { w.Case = "upper" }
	says := func(s string) opt { return func(w *Widget) { w.Text = s } }
	warn := func(at float64, c string) opt { return func(w *Widget) { w.WarnAt, w.WarnC = at, c } }
	heat := func(c string) opt { return func(w *Widget) { w.HeatC = c } }
	track := func(c string) opt { return func(w *Widget) { w.TrackC = c } }
	outline := func(n float64, c string) opt { return func(w *Widget) { w.Outline, w.OutlineC = n, c } }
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
	newYear := time.Now().AddDate(1, 0, 0).Format("2006") + "-01-01"
	return []Layout{
		// music
		l("Music", "Round cover", "color", "#f2c230", "#1a1a1a", "#1a1a1a", "Segoe UI",
			w("art", "", 24, 18, 192, 192, "", func(w *Widget) { w.Radius = 120 }), w("media", "", 16, 230, 208, 74, "")),
		l("Music", "Cassette", "color", "#d9d2c0", "#1f1f1f", "#c8402f", "Bahnschrift",
			box(12, 40, 216, 146, 10, "#2b2b2d"), box(26, 54, 188, 92, 5, "#f4f0e4"), box(26, 54, 188, 16, 0, "#c8402f"),
			box(58, 100, 124, 36, 18, "#2b2b2d"), shape("ring", 64, 104, 28, 28, 5, "#f4f0e4"), shape("ring", 148, 104, 28, 28, 5, "#f4f0e4"),
			box(56, 160, 128, 26, 4, "#454548"), w("text", "", 34, 76, 172, 17, "#2b2b2d", says("{song}"), left),
			w("media", "", 14, 208, 212, 80, "", left)),
		pat(l("Music", "Music and clock", "album", "#26282b", "#ffffff", "#ffffff", "Bahnschrift",
			w("clock", "", 14, 14, 212, 74, "", left), w("art", "", 14, 106, 128, 128, "", func(w *Widget) { w.Radius = 6 }),
			w("gputemp", "number", 156, 108, 70, 56, ""), w("cpu", "number", 156, 176, 70, 56, ""), w("media", "", 14, 250, 212, 58, "", left)), "stripes", "", 12),
		// clocks
		l("Clocks", "Departure board", "color", "#101010", "#f7d117", "#ffffff", "Bahnschrift",
			w("clock", "flip", 12, 16, 216, 116, ""), w("date", "", 14, 150, 212, 26, "#ffffff", func(w *Widget) { w.Format, w.Case = "long", "upper" }),
			shape("line", 14, 184, 212, 10, 2, "#3a3a3a"),
			w("text", "", 14, 202, 90, 26, "#9a9a9a", says("CPU"), left), w("cpu", "number", 126, 202, 100, 26, "", bare, right),
			w("text", "", 14, 240, 90, 26, "#9a9a9a", says("GPU"), left), w("gputemp", "number", 126, 240, 100, 26, "", bare, right),
			w("text", "", 14, 278, 90, 26, "#9a9a9a", says("RAM"), left), w("ram", "number", 126, 278, 100, 26, "", bare, right)),
		l("Clocks", "Word clock", "color", "#23395b", "#f4f1e8", "#f2a65a", "Georgia",
			w("clock", "words", 18, 34, 206, 200, "", left), w("date", "", 18, 268, 206, 24, "@2", left, func(w *Widget) { w.Format = "long" })),
		l("Clocks", "Two cities", "color", "#0f0f10", "#ffffff", "#ffffff", "Bahnschrift",
			box(0, 0, 240, 160, 0, "#e9e5da"), w("text", "", 16, 16, 208, 24, "#d1442e", says("New York"), left), w("clock", "", 14, 48, 212, 74, "#17181a", left, zone("America/New_York")),
			w("date", "", 16, 128, 208, 18, "#6a675f", left, zone("America/New_York")),
			w("text", "", 16, 176, 208, 24, "#ff7a5c", says("Tokyo"), left), w("clock", "", 14, 208, 212, 74, "", left, zone("Asia/Tokyo")),
			w("date", "", 16, 288, 208, 18, "#9a9a9a", left, zone("Asia/Tokyo"))),
		pat(l("Clocks", "Countdown", "color", "#7b1e2b", "#fff4e0", "#f5c04a", "Segoe UI",
			w("text", "", 16, 26, 208, 28, "@2", says("New Year")), w("until", "", 16, 70, 208, 170, "", func(w *Widget) { w.Target = newYear }), w("clock", "", 60, 264, 120, 36, "@2")), "dots", "#8a2836", 30),
		l("Clocks", "Plain watch", "color", "#f2f0ea", "#141414", "#d1442e", "Segoe UI",
			w("clock", "analog", 14, 14, 212, 212, "", func(w *Widget) { w.NoTicks = true; w.Edge = 3; w.Round = 106 }), w("date", "", 20, 250, 200, 34, "", func(w *Widget) { w.Format = "day" }),
			w("date", "", 40, 288, 160, 18, "#77746c", func(w *Widget) { w.Format = "month" })),
		// stats
		l("Stats", "Dials", "color", "#1b1c1f", "#f2f2f0", "#ff4d2e", "Bahnschrift",
			w("gputemp", "dial", 26, 4, 188, 188, "", warn(80, "#ff4d2e")), w("cpu", "dial", 6, 200, 112, 112, ""), w("gpu", "dial", 122, 200, 112, 112, "")),
		l("Stats", "Dot matrix", "color", "#0e1a12", "#7dff9b", "#7dff9b", "Consolas",
			w("cpu", "dots", 16, 14, 208, 88, "", track("#1c3323")), w("gpu", "dots", 16, 116, 208, 88, "", track("#1c3323")), w("ram", "dots", 16, 218, 208, 88, "", track("#1c3323"))),
		l("Stats", "Three rings", "color", "#121212", "#ff3b5c", "#a6e22e", "Segoe UI",
			w("trio", "", 24, 10, 192, 192, ""), w("cpu", "number", 8, 222, 72, 76, "#ff3b5c"), w("gpu", "number", 84, 222, 72, 76, "#a6e22e"), w("ram", "number", 160, 222, 72, 76, "#ffffff")),
		l("Stats", "Heat", "color", "#1a1614", "#ffd166", "#ffd166", "Impact",
			w("gputemp", "number", 12, 12, 216, 146, "", heat("#ff2a1f"), says("GPU temp"), left), shape("line", 12, 160, 216, 8, 3, "#4a403a"),
			w("gpu", "number", 12, 178, 216, 60, "", heat("#ff2a1f"), says("GPU load"), left), w("cpu", "number", 12, 248, 216, 60, "", heat("#ff2a1f"), says("CPU load"), left)),
		l("Stats", "Power draw", "color", "#ffdd33", "#161616", "#161616", "Bahnschrift",
			w("text", "", 16, 16, 208, 26, "", says("GPU power"), left), w("gpupower", "number", 12, 48, 216, 90, "", bare, left), w("gpu", "graph", 16, 150, 208, 110, "", says("Load"), func(w *Widget) { w.Thick = 4 }),
			w("gpuclock", "number", 16, 276, 122, 30, "", bare, left), w("gputemp", "number", 150, 276, 74, 30, "", bare, right)),
		l("Stats", "Memory", "color", "#3b2a4a", "#f6eefc", "#ffb86b", "Segoe UI",
			w("ram", "ring", 30, 12, 180, 180, "", track("#533d66")), w("ramgb", "number", 14, 206, 104, 48, "", says("Memory")), w("vramgb", "number", 122, 206, 104, 48, "@2", says("Video")),
			w("vram", "bar", 18, 268, 204, 40, "@2", track("#533d66"))),
		// gaming
		l("Gaming", "HUD", "color", "#0a1216", "#8fe3ff", "#ffb03a", "Bahnschrift",
			shape("corners", 6, 6, 228, 308, 4, ""), w("gputemp", "number", 30, 26, 180, 104, "@2", says("GPU temp"), warn(80, "#ff4530")),
			w("gpu", "blocks", 26, 144, 188, 46, "", track("#17303a")), w("cpu", "blocks", 26, 200, 188, 46, "", track("#17303a")), w("ram", "blocks", 26, 256, 188, 46, "", track("#17303a"))),
		pat(l("Gaming", "Race day", "color", "#f4f4f4", "#ffffff", "#ffffff", "Impact",
			box(0, 48, 240, 272, 0, "#c4161c"), w("gputemp", "dial", 30, 58, 180, 180, "", warn(75, "#111111")),
			w("cpu", "number", 12, 246, 104, 62, ""), w("gpu", "number", 124, 246, 104, 62, "")), "checks", "#111111", 24),
		l("Gaming", "Health bars", "color", "#2c4a3e", "#ffffff", "#ffffff", "Impact",
			w("text", "", 16, 14, 130, 30, "", says("Player 1"), left, outline(2, "")), w("clock", "", 150, 14, 74, 30, "#ffe45c", right, outline(2, "")),
			w("cpu", "bar", 16, 62, 208, 70, "#ff5a4d", thicker, track("#1d2f28"), outline(2, "")), w("gpu", "bar", 16, 146, 208, 70, "#5cb8ff", thicker, track("#1d2f28"), outline(2, "")),
			w("ram", "bar", 16, 230, 208, 70, "#ffe45c", thicker, track("#1d2f28"), outline(2, ""))),
		pat(l("Gaming", "Arcade", "color", "#1a1446", "#ffffff", "#ff4fa3", "Consolas",
			w("text", "", 16, 20, 208, 26, "@2", says("High score")), w("gpu", "number", 12, 54, 216, 100, "#ffe600", bare, outline(3, "#d4145a")),
			w("text", "", 20, 178, 100, 26, "", says("CPU"), left), w("cpu", "number", 130, 178, 90, 26, "", bare, right), w("text", "", 20, 216, 100, 26, "", says("Temp"), left), w("gputemp", "number", 130, 216, 90, 26, "", bare, right),
			w("text", "", 16, 272, 208, 24, "#5ce1ff", says("Press start"), upper)), "grid", "#2c2468", 20),
		// SignalRGB
		l("SignalRGB", "RGB clock", "color", "#000000", "#ffffff", "#ffc400", "Bahnschrift",
			w("clock", "stacked", 20, 14, 200, 238, "@2", rgb), w("date", "", 30, 274, 180, 26, "")),
		l("SignalRGB", "RGB ring", "color", "#0c0c0d", "#ffffff", "#ffc400", "Segoe UI",
			shape("ring", 10, 10, 220, 220, 16, "@2", rgb, func(w *Widget) { w.Lights = 24; w.Gap = 4 }), w("cpu", "number", 60, 64, 120, 52, ""), w("gputemp", "number", 60, 124, 120, 52, ""),
			w("media", "", 16, 246, 208, 60, "")),
		l("SignalRGB", "RGB stripes", "color", "#000000", "#ffffff", "#ffc400", "Impact",
			shape("line", 0, 20, 240, 20, 20, "@2", rgb), shape("line", 0, 52, 240, 12, 12, "@2", rgb), shape("line", 0, 74, 240, 6, 6, "@2", rgb),
			w("gputemp", "number", 14, 98, 212, 124, "", bare), shape("line", 0, 240, 240, 6, 6, "@2", rgb), shape("line", 0, 256, 240, 12, 12, "@2", rgb), shape("line", 0, 280, 240, 20, 20, "@2", rgb)),
		// pictures
		framed(l("Pictures", "Polaroid", "image", "#8d9aa3", "#26282b", "#26282b", "Comic Sans",
			box(0, 246, 240, 74, 0, "#f7f5ef"), w("text", "", 20, 260, 200, 36, "", says("{day}"))), 14, "#f7f5ef"),
		l("Pictures", "Picture and clock", "image", "#3f6f7d", "#ffffff", "#ffffff", "Impact",
			w("clock", "", 10, 18, 220, 86, "", outline(3, "")), w("gputemp", "number", 14, 276, 70, 32, "", bare, left, outline(2, "")), w("cpu", "number", 156, 276, 70, 32, "", bare, right, outline(2, ""))),
		l("Pictures", "Just a picture", "image", "#4a4f55", "#ffffff", "#ffc400", "Segoe UI"),
		l("Pictures", "Video only", "video", "#000000", "#ffffff", "#ffc400", "Segoe UI"),
		// simple
		pat(l("Simple", "Greeting", "color", "#f3a712", "#2b1a05", "#2b1a05", "Georgia",
			w("text", "", 18, 30, 204, 40, "", says("{greeting}"), left), w("clock", "", 14, 206, 212, 80, "", left), w("date", "", 18, 292, 204, 18, "", left)), "rays", "#f6b63c", 40),
		l("Simple", "One number", "color", "#0057b8", "#ffffff", "#ffd100", "Impact",
			w("cpu", "number", 10, 40, 220, 190, "", bare), w("text", "", 10, 246, 220, 34, "@2", says("CPU"))),
		pat(l("Simple", "Half and half", "color", "#ef6f53", "#ffffff", "#1f2d3d", "Bahnschrift",
			w("clock", "", 14, 38, 212, 86, ""), w("gputemp", "number", 14, 188, 212, 104, "@2")), "half", "#f7e3c4", 24),
		pat(l("Simple", "Corner", "color", "#0f4c5c", "#ffffff", "#0f4c5c", "Bahnschrift",
			w("clock", "stacked", 16, 14, 110, 140, "#ffffff", left), w("gputemp", "number", 118, 226, 106, 78, "@2", right)), "corner", "#e8dcc4", 24),
		l("Simple", "PC status", "color", "#2e2e30", "#efefec", "#9ccc65", "Segoe UI",
			w("text", "", 16, 20, 208, 30, "", says("{greeting}"), left), w("text", "", 16, 66, 208, 22, "@2", says("On for {uptime}"), left),
			w("text", "", 16, 112, 208, 22, "", says("CPU at {cpu}"), left), w("text", "", 16, 144, 208, 22, "", says("GPU at {gpu}, {gputemp}"), left), w("text", "", 16, 176, 208, 22, "", says("Memory at {ram}"), left),
			w("clock", "", 14, 232, 212, 70, "", left)),
	}
}

func thicker(w *Widget) { w.Thick, w.Square = 28, true }
