package main

import (
	"errors"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"os/exec"
	"time"
)

// Test-only stand-ins so the app can run against a simulated cooler.

func openCooler() (io.ReadWriteCloser, error) {
	if p := os.Getenv("COOLER_PORT"); p != "" {
		return dialTest(p)
	}
	return nil, errors.New("Can't find the cooler screen.")
}
func readSystem(v map[string]float64) {
	t := float64(time.Now().UnixMilli()) / 1000
	for i, k := range []string{"cpu", "gpu", "ram", "vram", "disk"} {
		v[k] = 45 + 30*math.Sin(t/5+float64(i)*1.4)
	}
	v["down"], v["up"], v["gputemp"] = 4e6*(1+math.Sin(t/3)), 2e5, 61
	v["ramtotal"], v["ramgb"], v["vramtotal"], v["vramgb"] = 32, 14.2, 10, 3.4
	v["gpupower"], v["gpuclock"], v["gpufan"] = 182, 1905, 46
	if os.Getenv("NOTEMP") == "" {
		v["cputemp"] = 54
	}
}
func topProcs() []Proc {
	return []Proc{{"RDR2.exe", 41}, {"Discord.exe", 9}, {"SignalRgb.exe", 6}, {"steamwebhelper.exe", 4}, {"explorer.exe", 1}, {"a-very-long-process-name.exe", 0.4}}
}

type Win struct {
	Title string `json:"title"`
	Exe   string `json:"exe"`
}

func listWindows() []Win {
	return []Win{{"Khruangbin - People Everywhere (Still Alive)", "spotify.exe"}, {"Red Dead Redemption 2", "rdr2.exe"}}
}
func captureWindow(t, e string) image.Image {
	if t == "" {
		return nil
	}
	im := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for i := range im.Pix {
		im.Pix[i] = uint8(i / 9000)
	}
	im.Set(0, 0, color.White)
	return im
}

type Mon struct {
	Name string `json:"name"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Main bool   `json:"main"`
}

func listMonitors() []Mon                 { return []Mon{{"\\\\.\\DISPLAY1", 1920, 1080, true}} }
func captureMonitor(n string) *image.RGBA { return nil }
func runSetup([]byte) bool                { return true }
func runningApps() map[string]bool        { return map[string]bool{"rdr2.exe": os.Getenv("GAME") != ""} }
func setAutostart(bool)                   {}
func openEditor()                         {}
func runTray()                            { select {} }

var fakePlayer bool

func playerWindow() uintptr {
	if fakePlayer {
		return 1
	}
	return 0
}
func startPlayer() bool  { fakePlayer = true; return true }
func parkPlayer(uintptr) {}
func stopPlayer(uintptr) { fakePlayer = false }
func runInstaller(p string) error {
	if s := os.Getenv("INSTALL"); s != "" {
		return exec.Command("setsid", s, p).Start()
	}
	return nil
}
func grab(uintptr) image.Image {
	im := image.NewRGBA(image.Rect(0, 0, 640, 392))
	for y := 0; y < 392; y++ {
		for x := 0; x < 640; x++ {
			im.Set(x, y, color.RGBA{uint8(x / 3), uint8(y / 2), uint8(255 - x/3), 255})
		}
	}
	return im
}

func documentsDir() string { return "/tmp/openCP3/docs" }

func quiet(*exec.Cmd) {}

func init() { // lets tests point the updater at a stand-in for GitHub
	if u := os.Getenv("RELEASES"); u != "" {
		releasesURL, downloadPrefix = u+"/list", u+"/dl/"
	}
}

func installedFonts() map[string]string {
	return map[string]string{"Anton": "/tmp/gf/Anton.ttf", "Figtree": "/tmp/gf/Figtree.ttf", "Archivo": "/tmp/gf/Archivo.ttf"}
}

func runHosted(hosted)  {}
func runWindow()        {}
func editorShown() bool { return false }

func uptime() time.Duration { return 26*time.Hour + 14*time.Minute }
