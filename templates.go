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
		l(true, "Readout", "color", "#ffc400", "#ffc400", "#141414", "#b3261e", "Impact",
			text("GPU", 14, 10, 80, 30, "", "left"), at(bare(w("gpu", "number", 126, 10, 100, 30, "@2")), "right"),
			bare(w("gputemp", "number", 8, 44, 224, 150, "")), box(0, 206, 240, 114, 0, 1, "#141414"),
			w("cpu", "number", 12, 222, 100, 82, "#ffc400"), w("ram", "number", 128, 222, 100, 82, "#ffffff")),
		l(true, "Tall clock", "color", "#b8141c", "#b8141c", "#ffffff", "#ffd23f", "Impact",
			w("clock", "stacked", 14, 8, 212, 266, ""),
			at(w("date", "", 16, 284, 124, 24, ""), "left"), at(bare(w("gputemp", "number", 160, 282, 64, 28, "@2")), "right")),
		l(true, "Split", "color", "#ecebe6", "#ecebe6", "#1b1b1b", "#c8102e", "Bahnschrift",
			box(0, 0, 240, 160, 0, 1, "#c8102e"),
			w("gputemp", "number", 12, 12, 124, 136, "#ffffff"), w("gpu", "number", 146, 12, 82, 136, "#ffffff"),
			w("cpu", "number", 12, 172, 124, 136, ""), w("ram", "number", 146, 172, 82, 136, "")),
		l(true, "Meters", "color", "#000000", "#000000", "#ffffff", "#ffc400", "Bahnschrift",
			w("cpu", "blocks", 14, 14, 212, 66, ""), w("gpu", "blocks", 14, 90, 212, 66, "@2"),
			w("ram", "blocks", 14, 166, 212, 66, ""), w("vram", "blocks", 14, 242, 212, 66, "@2")),
		l(true, "Now playing", "color", "#1f4d2b", "#1f4d2b", "#f4f1de", "#f2a541", "Georgia",
			at(w("clock", "", 16, 16, 208, 62, ""), "left"), box(16, 92, 208, 3, 0, 1, "#f4f1de"),
			w("media", "", 16, 112, 208, 128, ""), bare(w("cpu", "bar", 16, 264, 98, 40, "")), bare(w("gputemp", "bar", 126, 264, 98, 40, "@2"))),
		l(true, "Watch", "color", "#ecebe6", "#ecebe6", "#1b1b1b", "#c8102e", "Georgia",
			w("clock", "analog", 14, 12, 212, 212, ""), w("date", "", 20, 238, 200, 26, ""),
			bare(w("gputemp", "number", 24, 274, 90, 32, "@2")), bare(w("cpu", "number", 126, 274, 90, 32, ""))),
		l(true, "Video", "video", "#000000", "#000000", "#ffffff", "#ffc400", "Bahnschrift",
			box(0, 256, 240, 64, 0, 1, "#000000"), at(w("clock", "", 12, 264, 120, 48, ""), "left"),
			at(bare(w("gputemp", "number", 146, 263, 82, 24, "@2")), "right"), at(bare(w("cpu", "number", 146, 290, 82, 22, "")), "right")),
		l(false, "Photo", "image", "#33383d", "#33383d", "#ffffff", "#ffc400", "Segoe UI",
			box(0, 246, 240, 74, 0, 1, "#141414"), at(w("clock", "", 14, 252, 212, 38, ""), "left"), at(w("date", "", 14, 291, 212, 20, "@2"), "left")),
		l(false, "Graph paper", "color", "#ecebe6", "#ecebe6", "#1d3f72", "#c8102e", "Bahnschrift",
			w("cpu", "graph", 14, 14, 212, 90, ""), w("gpu", "graph", 14, 116, 212, 90, "@2"), w("down", "graph", 14, 218, 212, 88, "#2f6b3f")),
		l(false, "Bedside", "color", "#000000", "#000000", "#e03a2f", "#8f2a22", "Bahnschrift",
			w("clock", "", 14, 104, 212, 84, ""), w("date", "", 40, 196, 160, 24, "@2")),
		l(false, "Task list", "color", "#33383d", "#33383d", "#f3f3f1", "#ffc400", "Consolas",
			at(w("clock", "", 14, 10, 130, 36, "@2"), "left"), at(bare(w("cpu", "number", 150, 10, 76, 36, "")), "right"),
			w("procs", "", 14, 60, 212, 180, ""), w("ram", "bar", 14, 254, 212, 52, "@2")),
		l(false, "Network", "color", "#0b6e99", "#0b6e99", "#ffffff", "#ffe066", "Segoe UI",
			w("down", "graph", 14, 14, 212, 118, ""), w("up", "graph", 14, 146, 212, 90, "@2"), w("disk", "bar", 14, 252, 212, 54, "")),
		l(false, "Rings", "color", "#33383d", "#33383d", "#f3f3f1", "#ffc400", "Bahnschrift",
			w("cpu", "ring", 10, 10, 106, 106, ""), w("gpu", "ring", 124, 10, 106, 106, "@2"),
			w("gputemp", "ring", 10, 126, 106, 106, "@2"), w("ram", "ring", 124, 126, 106, 106, ""), w("clock", "", 14, 246, 212, 62, "")),
		l(false, "Match my RGB", "rgb", "#1d3f72", "#1d3f72", "#ffffff", "#ffffff", "Impact",
			w("clock", "stacked", 14, 8, 212, 230, ""), bare(w("cpu", "number", 20, 254, 94, 50, "")), bare(w("gputemp", "number", 126, 254, 94, 50, ""))),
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
