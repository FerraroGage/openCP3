package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
)

// The editor's own window. The page draws the title bar itself, so there is no Windows caption to
// clash with the theme. It uses WebView2, the web engine that comes with Windows 11, and runs as a
// second copy of the program ("openCP3.exe --window"). Without WebView2 it opens in Edge instead.

const windowClass = "openCP3Window"

type rect struct{ L, T, R, B int32 }

type placement struct {
	Size, Flags, Show uint32
	Min, Max          [2]int32
	Normal            rect
}

type windowState struct {
	Rect rect   `json:"rect"`
	Max  bool   `json:"max"`
	Bg   string `json:"bg"`
	Dark bool   `json:"dark"`
}

func findWindow() uintptr { return findClass(windowClass) }

func findClass(name string) uintptr {
	h, _, _ := u32.NewProc("FindWindowW").Call(up(u16(name)), 0)
	return h
}

func openEditor() {
	if h := findWindow(); h != 0 {
		raise(h)
		return
	}
	if exe, err := os.Executable(); err != nil || !shell(exe, "--window") {
		openInEdge()
	}
}

func openInEdge() {
	if !shell("msedge.exe", "--app=http://"+addr+"/ --window-size=1320,900") {
		shell("http://"+addr+"/", "")
	}
}

func raise(h uintptr) {
	if m, _, _ := u32.NewProc("IsIconic").Call(h); m != 0 {
		u32.NewProc("ShowWindow").Call(h, 9)
	}
	u32.NewProc("SetForegroundWindow").Call(h)
}

func editorShown() bool {
	h := findWindow()
	if h == 0 {
		return false
	}
	m, _, _ := u32.NewProc("IsIconic").Call(h)
	return m == 0
}

func closeEditor() {
	if h := findWindow(); h != 0 {
		u32.NewProc("PostMessageW").Call(h, 0x10, 0, 0)
	}
}

func colorref(hex string) uintptr {
	c := hexc(hex, hexc("#f7f8f8", hexc("", colorNone)))
	return uintptr(c.R) | uintptr(c.G)<<8 | uintptr(c.B)<<16
}

func runWindow() {
	runHosted(hosted{Class: windowClass, Title: "openCP3", URL: "http://" + addr + "/", Dir: filepath.Join(dataDir(), "window"), W: 1320, H: 880, Failed: func() {
		openInEdge()
		os.Exit(1)
	}})
}

func runHosted(o hosted) {
	runtime.LockOSThread()
	if h := findClass(o.Class); h != 0 {
		raise(h)
		return
	}
	log.SetOutput(io.Discard)
	stateFile := filepath.Join(dataDir(), "window.json")
	st := windowState{Bg: "#f7f8f8"}
	if b, err := os.ReadFile(stateFile); err == nil && !o.Fixed {
		json.Unmarshal(b, &st)
	}
	syscall.NewLazyDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID").Call(up(u16(o.Class)))
	inst, _, _ := k32.NewProc("GetModuleHandleW").Call(0)
	os.MkdirAll(o.Dir, 0o755)
	ico := filepath.Join(o.Dir, "app.ico")
	os.WriteFile(ico, icoFile, 0o644)
	icon := func(n uintptr) uintptr {
		h, _, _ := u32.NewProc("LoadImageW").Call(0, up(u16(ico)), 1, n, n, 0x10)
		return h
	}
	cursor, _, _ := u32.NewProc("LoadCursorW").Call(0, 32512)
	call := func(name string, a ...uintptr) uintptr { r, _, _ := u32.NewProc(name).Call(a...); return r }

	web := edge.NewChromium()
	ready := false
	web.SetErrorCallback(func(err error) {
		logf("window: %v", err)
		if !ready { // no WebView2 here
			o.Failed()
		}
	})
	def := u32.NewProc("DefWindowProcW")
	scale := func(h uintptr, n int32) int32 { return n * int32(max(96, call("GetDpiForWindow", h))) / 96 }
	zoomed := func(h uintptr) bool { return call("IsZoomed", h) != 0 }
	paint := func(h uintptr) {
		dark := int32(0)
		if st.Dark {
			dark = 1
		}
		c := uint32(colorref(st.Bg))
		set := dwm.NewProc("DwmSetWindowAttribute")
		set.Call(h, 20, uintptr(unsafe.Pointer(&dark)), 4)
		set.Call(h, 35, uintptr(unsafe.Pointer(&c)), 4)
	}
	tell := func(h uintptr) {
		if ready {
			web.Eval(fmt.Sprintf("window.onWindow&&onWindow(%v,%v)", zoomed(h), call("GetForegroundWindow") == h))
		}
	}
	keep := func(h uintptr) {
		if o.Fixed {
			return
		}
		p := placement{Size: uint32(unsafe.Sizeof(placement{}))}
		if call("GetWindowPlacement", h, uintptr(unsafe.Pointer(&p))) != 0 {
			st.Rect, st.Max = p.Normal, zoomed(h) || p.Flags&2 != 0
		}
		b, _ := json.Marshal(st)
		os.WriteFile(stateFile, b, 0o644)
	}
	proc := syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		switch m {
		case 0x83: // WM_NCCALCSIZE: keep the invisible side borders for resizing, drop the title bar
			if w != 0 {
				r := (*rect)(unsafe.Pointer(l))
				top := r.T
				def.Call(h, m, w, l)
				r.T = top
				if zoomed(h) {
					dpi := max(96, call("GetDpiForWindow", h))
					r.T += int32(call("GetSystemMetricsForDpi", 33, dpi) + call("GetSystemMetricsForDpi", 92, dpi))
				}
				return 0
			}
		case 0x24: // WM_GETMINMAXINFO
			mm := (*[10]int32)(unsafe.Pointer(l))
			if !o.Fixed {
				mm[6], mm[7] = scale(h, 760), scale(h, 620)
			}
			return 0
		case 0x05: // WM_SIZE
			if ready && w == 1 { // minimized: the page goes to sleep
				web.Hide()
			} else if ready {
				web.Show()
				web.Resize()
				tell(h)
			}
			return 0
		case 0x03: // WM_MOVE
			if ready {
				web.NotifyParentWindowPositionChanged()
			}
		case 0x06: // WM_ACTIVATE
			tell(h)
			if ready && w&0xffff != 0 {
				web.Focus()
			}
		case 0x07: // WM_SETFOCUS
			if ready {
				web.Focus()
			}
		case 0x14: // WM_ERASEBKGND
			var r rect
			call("GetClientRect", h, uintptr(unsafe.Pointer(&r)))
			br, _, _ := g32.NewProc("CreateSolidBrush").Call(colorref(st.Bg))
			call("FillRect", w, uintptr(unsafe.Pointer(&r)), br)
			g32.NewProc("DeleteObject").Call(br)
			return 1
		case 0x2e0: // WM_DPICHANGED
			r := (*rect)(unsafe.Pointer(l))
			call("SetWindowPos", h, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x14)
			return 0
		case 0x10: // WM_CLOSE
			keep(h)
			call("DestroyWindow", h)
			return 0
		case 0x02:
			call("PostQuitMessage", 0)
			return 0
		}
		r, _, _ := def.Call(h, m, w, l)
		return r
	})
	type wndClass struct {
		Size, Style                        uint32
		Proc                               uintptr
		ClsExtra, WndExtra                 int32
		Inst, Icon, Cursor, Bg, Menu, Name uintptr
		IconSm                             uintptr
	}
	wc := wndClass{Proc: proc, Inst: inst, Icon: icon(48), IconSm: icon(20), Cursor: cursor, Name: up(u16(o.Class))}
	wc.Size = uint32(unsafe.Sizeof(wc))
	call("RegisterClassExW", uintptr(unsafe.Pointer(&wc)))
	style := uintptr(0x00CF0000)
	if o.Fixed {
		style = 0x00CA0000 // no sizing border, no maximize
	}
	useDefault := uintptr(0x80000000)
	h := call("CreateWindowExW", 0, up(u16(o.Class)), up(u16(o.Title)), style, useDefault, useDefault, uintptr(o.W), uintptr(o.H), 0, 0, inst, 0)
	if h == 0 {
		o.Failed()
		return
	}
	paint(h)
	first := false
	if r := st.Rect; r.R > r.L && call("MonitorFromRect", uintptr(unsafe.Pointer(&r)), 0) != 0 {
		p := placement{Size: uint32(unsafe.Sizeof(placement{})), Normal: r}
		call("SetWindowPlacement", h, uintptr(unsafe.Pointer(&p)))
	} else {
		first = true
	}
	if o.Fixed || first { // in the middle of the screen, and never larger than it
		var r rect
		call("SystemParametersInfoW", 0x30, 0, uintptr(unsafe.Pointer(&r)), 0)
		w, t := min(scale(h, o.W), r.R-r.L), min(scale(h, o.H), r.B-r.T)
		call("SetWindowPos", h, 0, uintptr(r.L+(r.R-r.L-w)/2), uintptr(r.T+(r.B-r.T-t)/2), uintptr(w), uintptr(t), 0x14)
	}
	call("SetWindowPos", h, 0, 0, 0, 0, 0, 0x37) // apply the new frame

	drag := func(where uintptr) {
		call("ReleaseCapture")
		call("PostMessageW", h, 0xa1, where, 0)
	}
	web.MessageCallback = func(msg string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		what, arg, _ := strings.Cut(msg, " ")
		switch what {
		case "drag":
			drag(2)
		case "size": // 12 top, 13 and 14 the top corners
			if n, _ := strconv.Atoi(arg); n >= 12 && n <= 14 {
				drag(uintptr(n))
			}
		case "min":
			call("ShowWindow", h, 6)
		case "max":
			if zoomed(h) {
				call("ShowWindow", h, 9)
			} else {
				call("ShowWindow", h, 3)
			}
		case "close":
			call("PostMessageW", h, 0x10, 0, 0)
		case "pin":
			z := ^uintptr(1) // not on top
			if arg == "1" {
				z = ^uintptr(0)
			}
			call("SetWindowPos", h, z, 0, 0, 0, 0, 0x13)
		case "theme":
			bg, mode, _ := strings.Cut(arg, " ")
			st.Bg, st.Dark = bg, mode == "dark"
			paint(h)
			keep(h)
		}
	}
	shown := false
	show := func() {
		if shown {
			return
		}
		shown = true
		how := uintptr(5)
		if st.Max {
			how = 3
		}
		call("ShowWindow", h, how)
		call("SetForegroundWindow", h)
		web.Resize()
		web.Show()
		web.Focus()
	}
	web.NavigationCompletedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2NavigationCompletedEventArgs) { show(); tell(h) }
	web.DataPath = o.Dir
	web.Embed(h)
	ready = true
	bg := hexc(st.Bg, colorNone)
	web.SetBackgroundColour(bg.R, bg.G, bg.B, 255)
	if s, err := web.GetSettings(); err == nil {
		s.PutAreDefaultContextMenusEnabled(false)
		s.PutIsStatusBarEnabled(false)
		s.PutAreDevToolsEnabled(false)
		s.PutIsZoomControlEnabled(false)
		s.PutAreBrowserAcceleratorKeysEnabled(false)
		s.PutIsSwipeNavigationEnabled(false)
	}
	web.Resize()
	web.Navigate(o.URL)
	var msg [8]uintptr
	for int32(call("GetMessageW", uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)) > 0 {
		call("TranslateMessage", uintptr(unsafe.Pointer(&msg[0])))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&msg[0])))
	}
}
