package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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
	Alpha  float64 `json:"alpha"`  // box
	Radius float64 `json:"radius"` // box
	RGB    bool    `json:"rgb"`    // colors come from SignalRGB
	Lights int     `json:"lights"` // shape: split into this many lights, 0 = one line
	Thick  float64 `json:"thick"`  // shape: line width
	Font   string  `json:"font"`   // "" = the layout's font
	Sensor string  `json:"sensor"` // pump and fan: which motherboard reading, "" = automatic
	Extra
}

type Layout struct {
	Name     string   `json:"name"`
	Bg       string   `json:"bg"` // color gradient image window rgb
	C1       string   `json:"c1"`
	C2       string   `json:"c2"`
	Image    string   `json:"image"`
	Window   string   `json:"window"`
	WinExe   string   `json:"winExe"`
	Monitor  string   `json:"monitor"`
	Video    string   `json:"video"`   // "yt:<id>" or a file in the images folder
	Accent2  string   `json:"accent2"` // widgets coloured "@2" use this
	Zoom     float64  `json:"zoom"`    // background zoom, 1 = as fitted
	PanX     float64  `json:"panX"`    // background position, -1 to 1
	PanY     float64  `json:"panY"`
	Starter  bool     `json:"-"`
	Fit      string   `json:"fit"` // fill fit
	Dim      float64  `json:"dim"`
	Accent   string   `json:"accent"`
	Smooth   bool     `json:"smooth,omitempty"` // the cooler plays the video or GIF itself
	Follow   bool     `json:"follow"`           // accent follows SignalRGB
	Shadow   bool     `json:"shadow"`
	Skip     bool     `json:"skip"` // leave out when cycling
	Font     string   `json:"font"`
	Blur     float64  `json:"blur"` // background
	Gray     bool     `json:"gray"`
	Frame    float64  `json:"frame"` // border around the screen
	FrameC   string   `json:"frameC"`
	Widgets  []Widget `json:"widgets"`
	Pattern  string   `json:"pattern,omitempty"` // drawn over a plain background
	PatternC string   `json:"patternC,omitempty"`
	PatternS float64  `json:"patternS,omitempty"`
	Group    string   `json:"group,omitempty"` // which kind of template it is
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
	Fixed      bool     `json:"fixedSpeed,omitempty"` // use FPS instead of finding the best speed
	Rotate     bool     `json:"rotate"`
	Brightness float64  `json:"brightness"`
	H24        bool     `json:"h24"`
	Fahrenheit bool     `json:"fahrenheit"`
	Autostart  bool     `json:"autostart"`
	Paused     bool     `json:"paused"`
	Look       string   `json:"look"` // editor: "" menus on top, "studio" menus on the left
	Mode       string   `json:"mode"` // light, dark, auto, or "" for the usual one of that look
	LightTheme string   `json:"lightTheme"`
	UIColor    string   `json:"uiColor"` // own accent color for the editor
	UIScale    float64  `json:"uiScale"`
	NoSnap     bool     `json:"noSnap"`
	Grid       int      `json:"grid"` // editor: move in steps of this many pixels
	DarkTheme  string   `json:"darkTheme"`
	Detail     int      `json:"detail"` // picture detail: 0 normal, 1 low, 2 high
	AutoUpdate bool     `json:"autoUpdate"`
	Cycle      int      `json:"cycle"` // seconds per layout, 0 = off
	Rules      []Rule   `json:"rules"`
	Saved      []Layout `json:"saved,omitempty"` // the user's own templates
	Night      bool     `json:"night"`
	NightFrom  int      `json:"nightFrom"` // hour 0-23
	NightTo    int      `json:"nightTo"`
	NightLevel float64  `json:"nightLevel"`
	GpuWarn    int      `json:"gpuWarn"` // degrees C, 0 = off
	Welcome    bool     `json:"welcome"` // show the first-run guide
	overlay    bool     // drawing only what goes over a clip the cooler plays
	Added      int      `json:"added"` // newer starter layouts already offered
}

func defaults() Config {
	c := Config{FPS: 5, Brightness: 1, Autostart: true, AutoUpdate: true, Rules: []Rule{}, NightFrom: 23, NightTo: 7, NightLevel: 0.3, GpuWarn: 85, Added: 6}
	for _, l := range templates() {
		if l.Starter {
			c.Layouts = append(c.Layouts, l)
		}
	}
	return c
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
	c.Welcome = true
	if b, err := os.ReadFile(filepath.Join(dataDir(), "settings.json")); err == nil {
		c.Welcome = false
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
	if c.Added < 5 {
		c.Added = 5
		// swap starter layouts nobody has edited for the new set, and keep everything else
		var old []Layout
		json.Unmarshal(oldStarters, &old)
		was := c.Layouts[max(0, min(c.Active, len(c.Layouts)-1))].Name
		keep := c.Layouts[:0:0]
		names := map[string]bool{}
		for _, l := range c.Layouts {
			same := false
			for _, o := range old {
				same = same || reflect.DeepEqual(l, o)
			}
			// two-color fades are gone, and windows and extra screens share one layout now
			if l.Bg == "gradient" {
				l.Bg = "color"
			}
			if len(l.Widgets) == 0 && (strings.HasPrefix(l.Name, "Window") || strings.HasPrefix(l.Name, "Extra screen")) && l.Image == "" && l.Video == "" {
				same = true
			}
			if l.Name == "Now playing" && !same {
				l.Name = "Now playing (old)"
			}
			if !same {
				keep = append(keep, l)
				names[l.Name] = true
			}
		}
		for _, l := range defaults().Layouts {
			if !names[l.Name] {
				l.Starter = false
				keep = append(keep, l)
			}
		}
		c.Layouts, c.Active = keep, 0
		for i, l := range keep {
			if l.Name == was {
				c.Active = i
			}
		}
	}
	if c.Added < 6 { // the new music layouts
		c.Added = 6
		have := map[string]bool{}
		for _, l := range c.Layouts {
			have[l.Name] = true
		}
		for _, l := range templates() {
			if (l.Name == "Record player" || l.Name == "Centered cover") && !have[l.Name] {
				c.Layouts = append(c.Layouts, l)
			}
		}
	}
	setCfg(c)
}

//go:embed old_starters.json
var oldStarters []byte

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
