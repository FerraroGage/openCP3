package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var uiHTML []byte

//go:embed figtree.ttf
var uiFont []byte

//go:embed icon.png
var iconPNG []byte

//go:embed setup-display.ps1
var displayPS []byte

const addr = "127.0.0.1:17630"

var (
	liveMu  sync.RWMutex
	preview []byte
	status  = "Starting"
	online  bool
	sentN   int
	sendMs  int64
)

var (
	editorAt time.Time // last time the open editor asked for status
	showing  string
	appsMu   sync.Mutex
	apps     map[string]bool
	appsAt   time.Time
)

// choose picks what the cooler shows: the edited layout while the editor is open,
// then a layout tied to a running program, then the cycle, then the chosen one.
func choose(c *Config) {
	liveMu.RLock()
	editing := time.Since(editorAt) < 4*time.Second
	liveMu.RUnlock()
	why := ""
	if !editing {
		if len(c.Rules) > 0 {
			appsMu.Lock()
			if time.Since(appsAt) > 3*time.Second {
				apps, appsAt = runningApps(), time.Now()
			}
		rules:
			for _, r := range c.Rules {
				if r.Exe != "" && apps[strings.ToLower(r.Exe)] {
					for i := range c.Layouts {
						if c.Layouts[i].Name == r.Layout {
							c.Active, why = i, "app"
							break rules
						}
					}
				}
			}
			appsMu.Unlock()
		}
		if why == "" && c.Cycle > 0 {
			var ids []int
			for i := range c.Layouts {
				if !c.Layouts[i].Skip {
					ids = append(ids, i)
				}
			}
			if len(ids) > 0 {
				c.Active = ids[int(time.Now().Unix()/int64(c.Cycle))%len(ids)]
			}
		}
	}
	if h := time.Now().Hour(); c.Night && !editing && c.NightFrom != c.NightTo {
		in := h >= c.NightFrom && h < c.NightTo
		if c.NightFrom > c.NightTo {
			in = h >= c.NightFrom || h < c.NightTo
		}
		if in {
			c.Brightness = min(c.Brightness, c.NightLevel)
		}
	}
	liveMu.Lock()
	showing = c.Layouts[c.Active].Name
	liveMu.Unlock()
}

func setStatus(on bool, s string) {
	liveMu.Lock()
	if s != status {
		logf("%s", s)
	}
	online, status = on, s
	liveMu.Unlock()
}

var logMu sync.Mutex

func logf(f string, a ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	p := filepath.Join(dataDir(), "log.txt")
	if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
		os.Rename(p, p+".old")
	}
	if h, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(h, time.Now().Format("2006-01-02 15:04:05 ")+f+"\n", a...)
		h.Close()
	}
}

func renderLoop() {
	var dev *Cooler
	var lastHash uint64
	var lastSent, retryAt time.Time
	fails, stuck := 0, 0
	var data, lastPix []byte
	lastLimit, lastTurn, sinceStall := 0, false, 0
	flux, step, settled := 0.0, 5, true
	lastOver := false
	pace := newPacer()
	var careful time.Time
	var slow time.Duration // extra rest between pictures, grows when the cooler stops answering
	drop := func() {
		if dev != nil {
			dev.port.Close()
			dev = nil
		}
	}
	for {
		start := time.Now()
		if leaving.Load() { // an update is replacing this copy: let go of the cooler first
			drop()
			os.Exit(0)
		}
		c := getCfg()
		choose(&c)
		wp := false
		for _, w := range c.Layouts[c.Active].Widgets {
			wp = wp || w.Type == "procs"
		}
		statMu.Lock()
		wantProcs = wp
		statMu.Unlock()
		lay := &c.Layouts[c.Active]
		want := ""
		play := wantClip(&c, lay)
		if c.Paused {
			play = ""
		}
		liveMu.RLock()
		watched := time.Since(editorAt) < 4*time.Second
		liveMu.RUnlock()
		if lay.Bg == "video" && !c.Paused && (play == "" || watched) { // while the cooler plays it, only the editor needs it here
			want = lay.Video
		}
		keepPlayer(want)
		spin := spinning(lay)
		lit := usesRGB(lay)
		c.overlay = play != "" && dev != nil && dev.clip == play
		img := render(&c)
		diff := changed(img.Pix, lastPix)
		flux = flux*0.8 + diff*0.2         // how much has been changing lately
		detail := max(0, min(c.Detail, 2)) // normal, low, high
		limit := []int{36, 26, 70}[detail] << 10
		if flux > 0.15 {
			limit = []int{24, 16, 45}[detail] << 10
			if !c.Fixed {
				limit = min(limit, int(pace.size))
			}
		}
		if time.Now().Before(careful) { // it choked on a big one recently
			limit = min(limit, 36<<10)
		}
		// most pictures are the same as the last one: don't pack those again
		if c.overlay != lastOver {
			data, lastOver = nil, c.overlay
		}
		if data == nil || (limit != lastLimit && flux <= 0.15) || c.Rotate != lastTurn || diff > 0 || !settled && flux < 0.05 {
			if c.overlay {
				data, settled = encodeOverlay(img, c.Rotate, limit), true
			} else if flux > 0.15 {
				data, settled = encodeMoving(img, c.Rotate, limit, &step), false
			} else {
				data, settled = encodeSmall(img, c.Rotate, limit), true
			}
			lastPix, lastLimit, lastTurn = img.Pix, limit, c.Rotate
		}
		useMedia(&c.Layouts[c.Active])
		gap := time.Second / time.Duration(c.FPS)
		if !c.Fixed {
			gap = pace.every
		} else if lit || spin {
			gap = max(gap, 200*time.Millisecond)
		}
		if lay.Bg == "window" || lay.Bg == "monitor" {
			gap = max(gap, 200*time.Millisecond)
		}
		pace.report(limit)
		liveMu.Lock()
		if preview = data; c.overlay && watched { // the editor shows the video too
			full := c
			full.overlay = false
			preview = encode(render(&full), c.Rotate, 256)
		}
		liveMu.Unlock()
		if c.Paused {
			drop()
			setStatus(false, "Paused. The official app can use the screen now.")
		} else if dev == nil && time.Now().After(retryAt) {
			retryAt = time.Now().Add(time.Duration(min(4+4*stuck, 30)) * time.Second)
			stuck++
			p, err := openCooler()
			if err != nil {
				setStatus(false, err.Error())
			} else {
				dev = &Cooler{port: p}
				if err = dev.Connect(); err != nil {
					drop()
					msg := "Found the cooler, but it isn't answering. Retrying."
					if stuck > 3 {
						msg = "The cooler's screen has stopped answering. Shut down the PC, switch off the power supply for 10 seconds, then start it again."
					}
					setStatus(false, msg+" ("+err.Error()+")")
				} else {
					logf("cooler info %v", dev.Info)
					lastHash, fails, stuck = 0, 0, 0
				}
			}
		}
		if dev != nil && dev.clip != play && fails == 0 {
			t := time.Now()
			name, body, err := "openCP3.png", blankPNG(), error(nil)
			if play != "" {
				dev.flip = !dev.flip
				name = map[bool]string{true: "openCP3-a.mp4", false: "openCP3-b.mp4"}[dev.flip]
				body, err = os.ReadFile(clipPath(play))
			}
			if err == nil {
				err = dev.sendClip(name, body)
			}
			logf("background %s, %d KB, %d ms: %v", name, len(body)>>10, time.Since(t).Milliseconds(), err)
			if play != "" && !errors.Is(err, errBusy) {
				clipDone(play, err)
			}
			if err == nil || errors.Is(err, errBusy) && play == "" {
				dev.clip = play
			}
			if err != nil && !errors.Is(err, errBusy) {
				drop() // start clean
			}
			lastHash = 0
			continue
		}
		if dev != nil {
			h := fnv.New64a()
			h.Write(data)
			if h.Sum64() != lastHash || time.Since(lastSent) > 15*time.Second {
				t := time.Now()
				err := dev.SendFrame(data)
				// give the cooler some time to draw it
				took := time.Since(t)
				gap = max(gap, min(took*3/2, 2*time.Second)) + slow
				if err != nil {
					fails++
					// Every few minutes the cooler stops to do something of its own and answers nothing, whatever
					// is sent. Only slow down when it gave up on a picture it had already accepted.
					if !errors.Is(err, errBusy) {
						slow = min(slow+400*time.Millisecond, 2*time.Second)
						pace.failed()
						if len(data) > 45<<10 {
							careful = time.Now().Add(15 * time.Minute)
						}
					}
					logf("send failed (%d): %v, %d KB, %d pictures since the last one", fails, err, len(data)>>10, sinceStall)
					sinceStall = 0
					if fails >= 3 {
						drop()
						setStatus(false, "Lost the cooler screen. Reconnecting.")
					}
				} else {
					slow = slow * 9 / 10
					pace.sent(took, len(data), flux > 0.15)
					sinceStall++
					fails, lastHash, lastSent = 0, h.Sum64(), time.Now()
					liveMu.Lock()
					sentN++
					sendMs = time.Since(t).Milliseconds()
					liveMu.Unlock()
					setStatus(true, "Connected")
				}
			}
		}
		if d := gap - time.Since(start); d > 0 {
			time.Sleep(d)
		} else {
			time.Sleep(5 * time.Millisecond)
		}
	}
}

// Packets from the SignalRGB add-on: "CS1" + 48 RGB triplets.
func js(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)

func imageList() []string {
	out := []string{}
	es, _ := os.ReadDir(filepath.Join(dataDir(), "images"))
	for _, e := range es {
		if strings.HasSuffix(e.Name(), ".part") {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

func handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})
	m.HandleFunc("GET /frame.png", func(w http.ResponseWriter, r *http.Request) {
		c := getCfg()
		liveMu.RLock()
		b := preview
		liveMu.RUnlock()
		if c.Rotate { // the editor always shows the design upright
			b = encode(render(&c), false, 0)
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	})
	m.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) { js(w, getCfg()) })
	m.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		_, live := rgbNow()
		liveMu.Lock()
		editorAt = time.Now()
		liveMu.Unlock()
		liveMu.RLock()
		defer liveMu.RUnlock()
		js(w, map[string]any{"video": videoProblem(), "clip": clipNow(), "song": songInfo(), "kb": float64(len(preview)) / 1024, "online": online, "status": status, "sent": sentN, "ms": sendMs, "rgb": live, "addon": addonState(), "update": updateInfo(), "argus": argusState(), "sensors": getSnap().V, "images": imageList(), "fans": fanList(), "monitors": listMonitors()})
	})
	m.HandleFunc("GET /figtree.ttf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "font/ttf")
		w.Write(uiFont)
	})
	m.HandleFunc("GET /icon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(iconPNG)
	})
	m.HandleFunc("GET /thumb.png", func(w http.ResponseWriter, r *http.Request) {
		c := getCfg()
		i, err := strconv.Atoi(r.URL.Query().Get("i"))
		if err != nil || i < 0 || i >= len(c.Layouts) {
			http.Error(w, "no such layout", 404)
			return
		}
		c.Active, c.Brightness = i, 1
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(encode(renderAs(&c, true), false, 0))
	})
	m.HandleFunc("GET /api/fonts", func(w http.ResponseWriter, r *http.Request) {
		names := []string{}
		for n := range installedFonts() {
			names = append(names, n)
		}
		sort.Strings(names)
		js(w, names)
	})
	m.HandleFunc("GET /api/templates", func(w http.ResponseWriter, r *http.Request) { js(w, templates()) })
	m.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		c := getCfg()
		var l Layout
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<18)).Decode(&l); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		c.Layouts, c.Active, c.Brightness = []Layout{l}, 0, 1
		w.Header().Set("Content-Type", "image/png")
		w.Write(encode(renderAs(&c, true), false, 0))
	})
	playerRoutes(m)
	clipRoutes(m)
	m.HandleFunc("POST /api/window", func(w http.ResponseWriter, r *http.Request) { openEditor(); js(w, true) })
	m.HandleFunc("GET /api/update", func(w http.ResponseWriter, r *http.Request) { js(w, updateInfo()) })
	m.HandleFunc("POST /api/update", func(w http.ResponseWriter, r *http.Request) {
		if err := checkUpdate(r.URL.Query().Get("install") == "1"); err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		js(w, updateInfo())
	})
	m.HandleFunc("GET /api/apps", func(w http.ResponseWriter, r *http.Request) {
		seen, out := map[string]bool{}, []Win{}
		for _, x := range listWindows() {
			if x.Exe != "" && !seen[x.Exe] {
				seen[x.Exe] = true
				out = append(out, x)
			}
		}
		js(w, out)
	})
	m.HandleFunc("GET /api/windows", func(w http.ResponseWriter, r *http.Request) { js(w, listWindows()) })
	m.HandleFunc("GET /api/defaults", func(w http.ResponseWriter, r *http.Request) { js(w, defaults()) })
	m.HandleFunc("POST /api/config", func(w http.ResponseWriter, r *http.Request) {
		var c Config
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&c); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		old := getCfg()
		if err := setCfg(c); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if old.Autostart != c.Autostart {
			setAutostart(c.Autostart)
		}
		js(w, true)
	})
	m.HandleFunc("POST /api/signalrgb", installAddon)
	m.HandleFunc("POST /api/setup", func(w http.ResponseWriter, r *http.Request) {
		s := map[string][]byte{"display": displayPS}[r.URL.Query().Get("what")]
		if s == nil || !runSetup(s) {
			http.Error(w, "Setup was cancelled or could not start.", 400)
			return
		}
		js(w, true)
	})
	m.HandleFunc("POST /api/image", func(w http.ResponseWriter, r *http.Request) {
		n := unsafeName.ReplaceAllString(filepath.Base(r.URL.Query().Get("name")), "_")
		switch strings.ToLower(filepath.Ext(n)) {
		case ".png", ".jpg", ".jpeg", ".gif", ".mp4", ".webm":
		default:
			http.Error(w, "Use a PNG, JPG, GIF, MP4 or WebM.", 400)
			return
		}
		p := filepath.Join(dataDir(), "images", n)
		f, err := os.Create(p + ".part")
		if err == nil {
			_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 1<<30))
			f.Close()
		}
		if err == nil {
			err = os.Rename(p+".part", p)
		}
		if err != nil {
			os.Remove(p + ".part")
			http.Error(w, err.Error(), 400)
			return
		}
		renderMu.Lock()
		pics = map[string]*picture{}
		renderMu.Unlock()
		js(w, n)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only this PC's own editor page may talk to the app: block other websites (DNS rebinding, cross-site posts).
		if r.Host != addr || (r.Method != "GET" && r.Header.Get("X-Cooler-Screen") != "1") {
			http.Error(w, "forbidden", 403)
			return
		}
		m.ServeHTTP(w, r)
	})
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--window" {
		runWindow()
		return
	}
	if len(os.Args) > 2 && os.Args[1] == "--setup" {
		setupWindow(os.Args[2])
		return
	}
	auto := len(os.Args) > 1 && os.Args[1] == "--autostart"
	ln, err := net.Listen("tcp", addr)
	for i := 0; err != nil && i < 60; i++ { // after an update the old copy can take a while to go
		if running() { // already open: just show the editor
			if !auto {
				openEditor()
			}
			return
		}
		time.Sleep(time.Second)
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil {
		return
	}
	loadCfg()
	go cleanOld()
	setAutostart(getCfg().Autostart)
	go http.Serve(ln, handler())
	go statLoop()
	go rgbListen()
	go updateLoop()
	go argusLoop()
	go renderLoop()
	again := filepath.Join(dataDir(), "reopen") // the window was open when an update closed it
	if _, err := os.Stat(again); err == nil || !auto {
		os.Remove(again)
		openEditor()
	}
	runTray()
}
