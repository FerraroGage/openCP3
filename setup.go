package main

import (
	_ "embed"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// what the window shows: the editor, or the setup window of the installer
type hosted struct {
	Class, Title, URL string
	Dir               string // where the web engine keeps its files
	W, H              int32
	Fixed             bool   // no resizing, nothing remembered
	Failed            func() // there is no WebView2 on this PC
}

// The installer unpacks this program and runs it as "--setup <installer>". It shows the setup window,
// and hands the actual copying back to the installer, which runs a second time without a window.

//go:embed setup.html
var setupHTML []byte

func installedExe() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "openCP3", "openCP3.exe")
}

func setupHandler(installer string, install func(args ...string) error) http.Handler {
	m := http.NewServeMux()
	page := func(kind string, b []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", kind); w.Write(b) }
	}
	m.HandleFunc("GET /{$}", page("text/html; charset=utf-8", setupHTML))
	m.HandleFunc("GET /figtree.ttf", page("font/ttf", uiFont))
	m.HandleFunc("GET /icon.png", page("image/png", iconPNG))
	m.HandleFunc("GET /info", func(w http.ResponseWriter, r *http.Request) {
		_, err := os.Stat(installedExe())
		js(w, map[string]any{"version": version, "installed": err == nil, "folder": filepath.Dir(installedExe())})
	})
	post := func(path string, f func(r *http.Request) error) {
		m.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Cooler-Screen") == "" {
				http.Error(w, "not allowed", 403)
				return
			}
			if err := f(r); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			js(w, true)
		})
	}
	post("/install", func(r *http.Request) error {
		a := []string{"/S", "/window"}
		if r.URL.Query().Get("desktop") == "1" {
			a = append(a, "/desktop")
		}
		return install(a...)
	})
	post("/open", func(r *http.Request) error { return exec.Command(installedExe()).Start() })
	return m
}

func setupWindow(installer string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(2)
	}
	go http.Serve(ln, setupHandler(installer, func(a ...string) error {
		before := time.Now()
		if err := exec.Command(installer, a...).Run(); err != nil {
			return err
		}
		if s, err := os.Stat(installedExe()); err != nil || s.Size() == 0 {
			return os.ErrNotExist
		}
		time.Sleep(max(0, 900*time.Millisecond-time.Since(before)))
		return nil
	}))
	dir := filepath.Join(os.TempDir(), "openCP3-setup")
	// exit code 2 makes the installer fall back to its plain pages
	runHosted(hosted{Class: "openCP3Setup", Title: "openCP3 setup", URL: "http://" + ln.Addr().String() + "/", Dir: dir, W: 820, H: 520, Fixed: true, Failed: func() { os.Exit(2) }})
	time.Sleep(300 * time.Millisecond)
	os.RemoveAll(dir)
}
