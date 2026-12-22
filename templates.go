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
	for i := range out {
		if out[i].Widgets == nil {
			out[i].Widgets = []Widget{} // the editor needs a list, not null
		}
	}
	return out
}
