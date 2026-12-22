package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Widget struct {
	Type   string  `json:"type"`  // cpu cputemp gpu gputemp ram vram down up disk pump fan | clock date text procs
	Style  string  `json:"style"` // number bar ring graph
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	H      float64 `json:"h"`
	Color  string  `json:"color"` // "" = accent
	Text   string  `json:"text"`
	Align  string  `json:"align"`
	Label  bool    `json:"label"`
	Sensor string  `json:"sensor"` // pump and fan: which motherboard reading, "" = automatic
}

type Layout struct {
	Name    string   `json:"name"`
	Bg      string   `json:"bg"` // color gradient image window rgb
	C1      string   `json:"c1"`
	C2      string   `json:"c2"`
	Image   string   `json:"image"`
	Window  string   `json:"window"`
	WinExe  string   `json:"winExe"`
	Monitor string   `json:"monitor"`
	Fit     string   `json:"fit"` // fill fit
	Dim     float64  `json:"dim"`
	Accent  string   `json:"accent"`
	Follow  bool     `json:"follow"` // accent follows SignalRGB
	Shadow  bool     `json:"shadow"`
	Skip    bool     `json:"skip"` // leave out when cycling
	Font    string   `json:"font"`
	Widgets []Widget `json:"widgets"`
}

// Rule shows a layout while a program is running.
type Rule struct {
	Exe    string `json:"exe"`
	Layout string `json:"layout"`
}

type Config struct {
	Layouts    []Layout `json:"layouts"`
	Active     int      `json:"active"`
	FPS        int      `json:"fps"`
	Rotate     bool     `json:"rotate"`
	Brightness float64  `json:"brightness"`
	H24        bool     `json:"h24"`
	Fahrenheit bool     `json:"fahrenheit"`
	Autostart  bool     `json:"autostart"`
	Paused     bool     `json:"paused"`
	Cycle      int      `json:"cycle"` // seconds per layout, 0 = off
	Rules      []Rule   `json:"rules"`
	Night      bool     `json:"night"`
	NightFrom  int      `json:"nightFrom"` // hour 0-23
	NightTo    int      `json:"nightTo"`
	NightLevel float64  `json:"nightLevel"`
	GpuWarn    int      `json:"gpuWarn"` // degrees C, 0 = off
	Added      int      `json:"added"`   // newer starter layouts already offered
}

func defaults() Config {
	return Config{FPS: 5, Brightness: 1, Autostart: true, Rules: []Rule{}, NightFrom: 23, NightTo: 7, NightLevel: 0.3, GpuWarn: 85, Added: 3, Layouts: []Layout{
		{Name: "Coolant", Bg: "gradient", C1: "#08222b", C2: "#04090c", Accent: "#4fd8c4", Font: "Bahnschrift", Fit: "fill", Widgets: []Widget{
			{Type: "cpu", Style: "ring", X: 45, Y: 14, W: 150, H: 150, Label: true},
			{Type: "gputemp", Style: "ring", X: 14, Y: 178, W: 100, H: 100, Color: "#ff9d5c", Label: true},
			{Type: "ram", Style: "ring", X: 126, Y: 178, W: 100, H: 100, Color: "#e9e4d4", Label: true},
			{Type: "clock", X: 14, Y: 286, W: 212, H: 26, Align: "center", Color: "#9fb6b8"},
		}},
		{Name: "Big clock", Bg: "color", C1: "#f2c230", C2: "#f2c230", Accent: "#171307", Font: "Impact", Fit: "fill", Widgets: []Widget{
			{Type: "clock", X: 10, Y: 74, W: 220, H: 104, Align: "center"},
			{Type: "date", X: 10, Y: 184, W: 220, H: 28, Align: "center"},
			{Type: "cpu", Style: "bar", X: 20, Y: 256, W: 200, H: 40, Label: true},
		}},
		{Name: "Load graphs", Bg: "color", C1: "#0d1016", C2: "#0d1016", Accent: "#8ab4ff", Font: "Segoe UI", Fit: "fill", Widgets: []Widget{
			{Type: "cpu", Style: "graph", X: 10, Y: 10, W: 220, H: 92, Label: true},
			{Type: "gpu", Style: "graph", X: 10, Y: 112, W: 220, H: 92, Color: "#ff7a90", Label: true},
			{Type: "down", Style: "graph", X: 10, Y: 214, W: 220, H: 96, Color: "#9be36b", Label: true},
		}},
		{Name: "Processes", Bg: "color", C1: "#101410", C2: "#101410", Accent: "#b9f27c", Font: "Consolas", Fit: "fill", Widgets: []Widget{
			{Type: "clock", X: 12, Y: 8, W: 216, H: 38, Align: "left"},
			{Type: "procs", X: 12, Y: 56, W: 216, H: 176, Label: true},
			{Type: "ram", Style: "bar", X: 12, Y: 248, W: 216, H: 54, Label: true},
		}},
		{Name: "RGB glow", Bg: "rgb", C1: "#38104f", C2: "#0b2f6b", Accent: "#ffffff", Font: "Bahnschrift", Fit: "fill", Dim: 0.15, Widgets: []Widget{
			{Type: "cpu", Style: "number", X: 10, Y: 70, W: 220, H: 96, Align: "center", Label: true},
			{Type: "gputemp", Style: "number", X: 10, Y: 186, W: 220, H: 72, Align: "center", Label: true},
		}},
		{Name: "PC health", Bg: "gradient", C1: "#1b1230", C2: "#07050d", Accent: "#c79bff", Font: "Bahnschrift", Fit: "fill", Widgets: []Widget{
			{Type: "gputemp", Style: "ring", X: 45, Y: 12, W: 150, H: 150, Label: true},
			{Type: "cpu", Style: "bar", X: 16, Y: 176, W: 208, H: 58, Label: true},
			{Type: "ram", Style: "bar", X: 16, Y: 246, W: 208, H: 58, Color: "#e9e4f2", Label: true},
		}},
		{Name: "Watch face", Bg: "gradient", C1: "#20352c", C2: "#0c1511", Accent: "#f0e6c8", Font: "Georgia", Fit: "fill", Widgets: []Widget{
			{Type: "clock", Style: "analog", X: 20, Y: 20, W: 200, H: 200},
			{Type: "date", X: 20, Y: 236, W: 200, H: 28, Align: "center"},
			{Type: "gputemp", Style: "number", X: 20, Y: 274, W: 95, H: 34, Align: "center", Color: "#d98c5f"},
			{Type: "cpu", Style: "number", X: 125, Y: 274, W: 95, H: 34, Align: "center", Color: "#8fc7a4"},
		}},
		{Name: "Meter stack", Bg: "color", C1: "#0f1a2e", C2: "#0f1a2e", Accent: "#ffd166", Font: "Bahnschrift", Fit: "fill", Widgets: []Widget{
			{Type: "cpu", Style: "blocks", X: 14, Y: 14, W: 212, H: 66, Label: true},
			{Type: "gpu", Style: "blocks", X: 14, Y: 90, W: 212, H: 66, Color: "#ef476f", Label: true},
			{Type: "ram", Style: "blocks", X: 14, Y: 166, W: 212, H: 66, Color: "#4cc9f0", Label: true},
			{Type: "vram", Style: "blocks", X: 14, Y: 242, W: 212, H: 66, Color: "#80ed99", Label: true},
		}},
		{Name: "Now playing", Bg: "gradient", C1: "#5a1f3d", C2: "#1a0b22", Accent: "#ffd9c2", Font: "Segoe UI", Fit: "fill", Widgets: []Widget{
			{Type: "clock", X: 20, Y: 36, W: 200, H: 80, Align: "center"},
			{Type: "media", X: 14, Y: 150, W: 212, H: 104, Align: "center"},
			{Type: "gputemp", Style: "bar", X: 24, Y: 270, W: 192, H: 38, Label: true, Color: "#ff9fb2"},
		}},
		{Name: "Extra screen", Bg: "monitor", C1: "#000000", C2: "#000000", Accent: "#ffffff", Font: "Segoe UI", Fit: "fit", Widgets: []Widget{}},
		{Name: "Window", Bg: "window", C1: "#000000", C2: "#000000", Accent: "#ffffff", Font: "Segoe UI", Fit: "fit", Widgets: []Widget{}},
	}}
}

var (
	cfgMu sync.RWMutex
	cfg   Config
)

func getCfg() Config { cfgMu.RLock(); defer cfgMu.RUnlock(); return cfg }

func setCfg(c Config) error {
	if len(c.Layouts) == 0 {
		c.Layouts = defaults().Layouts
	}
	c.Active = max(0, min(c.Active, len(c.Layouts)-1))
	c.FPS = max(1, min(c.FPS, 15))
	if c.Cycle != 0 {
		c.Cycle = max(5, min(c.Cycle, 3600))
	}
	c.NightFrom, c.NightTo = ((c.NightFrom%24)+24)%24, ((c.NightTo%24)+24)%24
	c.NightLevel = max(0.05, min(c.NightLevel, 1))
	if len(c.Rules) > 40 {
		c.Rules = c.Rules[:40]
	}
	c.Brightness = max(0.1, min(c.Brightness, 1))
	cfgMu.Lock()
	cfg = c
	cfgMu.Unlock()
	b, _ := json.MarshalIndent(c, "", " ")
	p := filepath.Join(dataDir(), "settings.json")
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func loadCfg() {
	c := defaults()
	if b, err := os.ReadFile(filepath.Join(dataDir(), "settings.json")); err == nil {
		d := defaults()
		d.Layouts = nil
		if json.Unmarshal(b, &d) == nil && len(d.Layouts) > 0 {
			c = d
			if !strings.Contains(string(b), `"added"`) {
				c.Added = 0
			}
		}
	}
	if c.Added < 2 {
		c.Added = 2
		// "Cooler health" needed sensors that are no longer set up: replace it in place
		for i := range c.Layouts {
			if c.Layouts[i].Name == "Cooler health" {
				for _, l := range defaults().Layouts {
					if l.Name == "PC health" {
						c.Layouts[i] = l
					}
				}
			}
		}
	}
	if c.Added < 3 {
		c.Added = 3
		have := map[string]bool{}
		for _, l := range c.Layouts {
			have[l.Name] = true
		}
		for _, l := range defaults().Layouts {
			if (l.Name == "Watch face" || l.Name == "Meter stack" || l.Name == "Now playing") && !have[l.Name] {
				c.Layouts = append(c.Layouts, l)
			}
		}
	}
	setCfg(c)
}

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "openCP3")
	if _, err := os.Stat(d); err != nil {
		if old := filepath.Join(base, "CoolerScreen", "v2"); fileExists(filepath.Join(old, "settings.json")) {
			os.CopyFS(d, os.DirFS(old)) // bring layouts over from the app's earlier name
		}
	}
	os.MkdirAll(filepath.Join(d, "images"), 0o755)
	return d
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
