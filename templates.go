package main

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
		l(true, "Orbit", "gradient", "#0b2a33", "#050b10", "#4fd8c4", "#ff9d5c", "Bahnschrift",
			w("trio", "", 24, 18, 192, 192, ""),
			bare(w("gputemp", "number", 78, 86, 84, 56, "#ffffff")),
			w("cpu", "number", 16, 228, 64, 60, ""), w("gpu", "number", 88, 228, 64, 60, "@2"), w("ram", "number", 160, 228, 64, 60, "#ffffff")),
		l(true, "Tall clock", "color", "#e4572e", "#e4572e", "#1b0f0a", "#fff1dc", "Impact",
			w("clock", "stacked", 14, 10, 212, 262, ""),
			at(w("date", "", 16, 282, 124, 24, ""), "left"), at(bare(w("gputemp", "number", 160, 280, 64, 28, "@2")), "right")),
		l(true, "Game day", "gradient", "#2a1147", "#0a0614", "#c79bff", "#5ef2d6", "Bahnschrift",
			w("gputemp", "ring", 12, 12, 136, 136, ""),
			w("gpu", "number", 156, 18, 72, 58, "@2"), w("cpu", "number", 156, 86, 72, 58, ""),
			w("gpu", "graph", 14, 160, 212, 82, "@2"), w("vram", "blocks", 14, 254, 212, 54, "")),
		l(true, "Now playing", "gradient", "#5a1f3d", "#1a0b22", "#ffd9c2", "#ff7d92", "Segoe UI",
			w("clock", "", 20, 30, 200, 72, ""), box(12, 132, 216, 124, 16, 0.25, "#000000"),
			w("media", "", 24, 144, 192, 100, ""), bare(w("cpu", "bar", 24, 268, 90, 36, "@2")), bare(w("gputemp", "bar", 126, 268, 90, 36, ""))),
		l(true, "Watch", "gradient", "#20352c", "#0c1511", "#f0e6c8", "#d98c5f", "Georgia",
			w("clock", "analog", 16, 14, 208, 208, ""), w("date", "", 20, 238, 200, 28, ""),
			bare(w("gputemp", "number", 24, 276, 90, 32, "@2")), bare(w("cpu", "number", 126, 276, 90, 32, "#8fc7a4"))),
		l(true, "Meters", "color", "#0f1a2e", "#0f1a2e", "#ffd166", "#ef476f", "Bahnschrift",
			w("cpu", "blocks", 14, 14, 212, 66, ""), w("gpu", "blocks", 14, 90, 212, 66, "@2"),
			w("ram", "blocks", 14, 166, 212, 66, "#4cc9f0"), w("vram", "blocks", 14, 242, 212, 66, "#80ed99")),
		l(true, "Video", "video", "#000000", "#101014", "#ffffff", "#7ee0ff", "Bahnschrift",
			box(0, 244, 240, 76, 0, 0.5, "#000000"), at(w("clock", "", 14, 254, 118, 54, ""), "left"),
			at(bare(w("gputemp", "number", 146, 254, 80, 26, "@2")), "right"), at(bare(w("cpu", "number", 146, 284, 80, 24, "")), "right")),
		l(false, "Photo", "image", "#1e2530", "#1e2530", "#ffffff", "#ffd166", "Segoe UI",
			box(12, 230, 216, 78, 18, 0.45, "#000000"), at(w("clock", "", 26, 238, 188, 40, ""), "left"), at(w("date", "", 26, 280, 188, 20, "@2"), "left")),
		l(false, "Big number", "color", "#f2c230", "#f2c230", "#171307", "#a8321a", "Impact",
			at(bare(w("gputemp", "number", 12, 50, 216, 170, "")), "center"), text("GPU", 16, 14, 90, 34, "", "left"),
			at(bare(w("gpu", "number", 134, 14, 90, 34, "@2")), "right"), bare(w("cpu", "blocks", 16, 238, 208, 66, ""))),
		l(false, "Graph paper", "color", "#e9e4da", "#e9e4da", "#233a5e", "#c2452d", "Bahnschrift",
			w("cpu", "graph", 14, 14, 212, 90, ""), w("gpu", "graph", 14, 116, 212, 90, "@2"), w("down", "graph", 14, 218, 212, 88, "#3f7d58")),
		l(false, "Bedside", "color", "#000000", "#000000", "#c23a22", "#7a2415", "Bahnschrift",
			w("clock", "", 14, 104, 212, 84, ""), w("date", "", 40, 196, 160, 24, "@2")),
		l(false, "Task list", "gradient", "#14261a", "#0a120c", "#b9f27c", "#f0f5e4", "Consolas",
			at(w("clock", "", 14, 10, 130, 36, "@2"), "left"), at(bare(w("cpu", "number", 150, 10, 76, 36, "")), "right"),
			w("procs", "", 14, 60, 212, 180, ""), w("ram", "bar", 14, 254, 212, 52, "@2")),
		l(false, "Network", "gradient", "#0a2540", "#061321", "#6fd3ff", "#ffb703", "Segoe UI",
			w("down", "graph", 14, 14, 212, 118, ""), w("up", "graph", 14, 146, 212, 90, "@2"), w("disk", "bar", 14, 252, 212, 54, "#ffffff")),
		l(false, "RGB glow", "rgb", "#38104f", "#0b2f6b", "#ffffff", "#ffffff", "Bahnschrift",
			w("clock", "stacked", 40, 24, 160, 200, ""), w("cpu", "number", 24, 244, 90, 60, ""), w("gputemp", "number", 126, 244, 90, 60, "")),
		l(false, "Window", "window", "#000000", "#000000", "#ffffff", "#ffffff", "Segoe UI"),
		l(false, "Extra screen", "monitor", "#000000", "#000000", "#ffffff", "#ffffff", "Segoe UI"),
	}
	for i := range out {
		if out[i].Widgets == nil {
			out[i].Widgets = []Widget{} // the editor needs a list, not null
		}
	}
	return out
}
