package main

import (
	_ "embed"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed app.ico
var icoFile []byte

var (
	k32   = syscall.NewLazyDLL("kernel32.dll")
	u32   = syscall.NewLazyDLL("user32.dll")
	g32   = syscall.NewLazyDLL("gdi32.dll")
	sh32  = syscall.NewLazyDLL("shell32.dll")
	adv   = syscall.NewLazyDLL("advapi32.dll")
	iph   = syscall.NewLazyDLL("iphlpapi.dll")
	nvDLL = syscall.NewLazyDLL(filepath.Join(os.Getenv("WINDIR"), "System32", "nvml.dll"))
)

// Strings handed to Windows are kept alive here, so the garbage collector can't free one mid-call.
var (
	strMu  sync.Mutex
	strMap = map[string]*uint16{}
)

func u16(s string) *uint16 {
	strMu.Lock()
	defer strMu.Unlock()
	p, ok := strMap[s]
	if !ok {
		p, _ = syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
		strMap[s] = p
	}
	return p
}
func up(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }

func regKeys(root syscall.Handle, path string) []string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(root, u16(path), 0, syscall.KEY_READ, &h) != nil {
		return nil
	}
	defer syscall.RegCloseKey(h)
	var out []string
	for i := uint32(0); ; i++ {
		var b [512]uint16
		n := uint32(len(b))
		if syscall.RegEnumKeyEx(h, i, &b[0], &n, nil, nil, nil, nil) != nil {
			return out
		}
		out = append(out, syscall.UTF16ToString(b[:n]))
	}
}

func regString(root syscall.Handle, path, name string) string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(root, u16(path), 0, syscall.KEY_READ, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	var b [1024]uint16
	n, t := uint32(len(b)*2), uint32(0)
	if syscall.RegQueryValueEx(h, u16(name), nil, &t, (*byte)(unsafe.Pointer(&b[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(b[:])
}

var fontOnce sync.Once
var fontList map[string]string

// installedFonts lists the TrueType fonts Windows has, by name.
func installedFonts() map[string]string {
	fontOnce.Do(func() {
		fontList = map[string]string{}
		for _, root := range []syscall.Handle{syscall.HKEY_LOCAL_MACHINE, syscall.HKEY_CURRENT_USER} {
			var h syscall.Handle
			if syscall.RegOpenKeyEx(root, u16(`SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`), 0, syscall.KEY_READ, &h) != nil {
				continue
			}
			for i := 0; ; i++ {
				name, val := make([]uint16, 512), make([]uint16, 1024)
				n, m := uint32(len(name)), uint32(len(val)*2)
				r, _, _ := adv.NewProc("RegEnumValueW").Call(uintptr(h), uintptr(i), uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&n)), 0, 0, uintptr(unsafe.Pointer(&val[0])), uintptr(unsafe.Pointer(&m)))
				if r != 0 {
					break
				}
				f := syscall.UTF16ToString(val)
				if strings.HasSuffix(strings.ToLower(f), ".ttf") {
					fontList[strings.TrimSpace(strings.TrimSuffix(syscall.UTF16ToString(name), "(TrueType)"))] = f
				}
			}
			syscall.RegCloseKey(h)
		}
	})
	return fontList
}

func setAutostart(on bool) {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, u16(`Software\Microsoft\Windows\CurrentVersion\Run`), 0, syscall.KEY_SET_VALUE, &h) != nil {
		return
	}
	defer syscall.RegCloseKey(h)
	adv.NewProc("RegDeleteValueW").Call(uintptr(h), up(u16("CoolerScreen"))) // name used before 2.1
	if !on {
		adv.NewProc("RegDeleteValueW").Call(uintptr(h), up(u16("openCP3")))
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	v, _ := syscall.UTF16FromString(`"` + exe + `" --autostart`)
	adv.NewProc("RegSetValueExW").Call(uintptr(h), up(u16("openCP3")), 0, 1, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
}

type serialPort struct{ h syscall.Handle }

func (s serialPort) Read(b []byte) (int, error) {
	var n uint32
	err := syscall.ReadFile(s.h, b, &n, nil)
	return int(n), err
}
func (s serialPort) Write(b []byte) (int, error) {
	t := 0
	for t < len(b) {
		var n uint32
		if err := syscall.WriteFile(s.h, b[t:], &n, nil); err != nil {
			return t, err
		}
		if n == 0 {
			return t, errors.New("writing to the cooler timed out")
		}
		t += int(n)
	}
	return t, nil
}
func (s serialPort) Close() error { return syscall.CloseHandle(s.h) }

type dcb struct {
	Len, Baud, Flags        uint32
	_, XonLim, XoffLim      uint16
	Size, Parity, Stop      byte
	Xon, Xoff, Err, Eof, Ev byte
	_                       uint16
}

func openCooler() (io.ReadWriteCloser, error) {
	var ports []string
	for _, id := range []string{"VID_1D6B&PID_0112&MI_00", "VID_1D6B&PID_0112"} {
		base := `SYSTEM\CurrentControlSet\Enum\USB\` + id
		for _, k := range regKeys(syscall.HKEY_LOCAL_MACHINE, base) {
			if p := regString(syscall.HKEY_LOCAL_MACHINE, base+`\`+k+`\Device Parameters`, "PortName"); strings.HasPrefix(p, "COM") {
				ports = append(ports, p)
			}
		}
	}
	busy := false
	for _, p := range ports {
		h, err := syscall.CreateFile(u16(`\\.\`+p), syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
		if err == syscall.ERROR_ACCESS_DENIED {
			busy = true
		}
		if err != nil {
			continue
		}
		var d dcb
		d.Len = uint32(unsafe.Sizeof(d))
		k32.NewProc("GetCommState").Call(uintptr(h), uintptr(unsafe.Pointer(&d)))
		d.Baud, d.Size, d.Parity, d.Stop = 115200, 8, 0, 0
		d.Flags = 1 | 1<<4 | 1<<12 // binary, DTR on, RTS on, no flow control
		if r, _, e := k32.NewProc("SetCommState").Call(uintptr(h), uintptr(unsafe.Pointer(&d))); r == 0 {
			syscall.CloseHandle(h)
			return nil, fmt.Errorf("Can't set up %s: %v", p, e)
		}
		to := [5]uint32{0xffffffff, 0xffffffff, 20, 0, 3000}
		k32.NewProc("SetCommTimeouts").Call(uintptr(h), uintptr(unsafe.Pointer(&to)))
		k32.NewProc("PurgeComm").Call(uintptr(h), 0xf)
		return serialPort{h}, nil
	}
	if busy {
		return nil, errors.New("Another app is using the cooler screen. Quit the official CPS app from its tray icon.")
	}
	return nil, errors.New("Can't find the cooler screen. Check its USB cable inside the PC.")
}

var (
	pIdle, pKern, pUser uint64
	netPrev             = map[uint32][2]uint32{}
	netAt               time.Time
	nvState             int
	nvDev               uintptr
)

func ft(f syscall.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

func readSystem(v map[string]float64) {
	var i, k, u syscall.Filetime
	k32.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	di, dt := ft(i)-pIdle, ft(k)+ft(u)-pKern-pUser
	if pKern > 0 && dt > 0 {
		v["cpu"] = 100 * (1 - float64(di)/float64(dt))
	}
	pIdle, pKern, pUser = ft(i), ft(k), ft(u)

	ms := struct {
		Len, Load    uint32
		Total, Avail uint64
		_            [5]uint64
	}{}
	ms.Len = uint32(unsafe.Sizeof(ms))
	if r, _, _ := k32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&ms))); r != 0 {
		v["ram"] = float64(ms.Load)
		v["ramtotal"] = float64(ms.Total) / (1 << 30)
		v["ramgb"] = float64(ms.Total-ms.Avail) / (1 << 30)
	}
	var free, total, tf uint64
	if r, _, _ := k32.NewProc("GetDiskFreeSpaceExW").Call(up(u16(`C:\`)), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&tf))); r != 0 && total > 0 {
		v["disk"] = 100 * (1 - float64(tf)/float64(total))
	}
	readNet(v)
	readNvidia(v)
}

func readNet(v map[string]float64) {
	const row = 860
	var n uint32
	get := iph.NewProc("GetIfTable")
	get.Call(0, uintptr(unsafe.Pointer(&n)), 0)
	if n == 0 {
		return
	}
	n += row * 4
	b := make([]byte, n)
	if r, _, _ := get.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)), 0); r != 0 {
		return
	}
	at := func(o int) uint32 { return uint32(b[o]) | uint32(b[o+1])<<8 | uint32(b[o+2])<<16 | uint32(b[o+3])<<24 }
	dt := time.Since(netAt).Seconds()
	first := netAt.IsZero()
	netAt = time.Now()
	var down, upl float64
	for i := 0; i < int(at(0)); i++ {
		o := 4 + i*row
		if o+row > len(b) {
			break
		}
		idx, in, out := at(o+512), at(o+552), at(o+576)
		if at(o+516) == 24 { // loopback
			continue
		}
		if p, ok := netPrev[idx]; ok && !first && dt > 0 {
			// the same traffic shows up on several stacked adapters, so take the busiest instead of the sum
			down = max(down, float64(in-p[0])/dt)
			upl = max(upl, float64(out-p[1])/dt)
		}
		netPrev[idx] = [2]uint32{in, out}
	}
	if !first {
		v["down"], v["up"] = down, upl
	}
}

func readNvidia(v map[string]float64) {
	if nvState == 2 {
		return
	}
	if nvState == 0 {
		nvState = 2
		if nvDLL.Load() != nil {
			return
		}
		if r, _, _ := nvDLL.NewProc("nvmlInit_v2").Call(); r != 0 {
			return
		}
		if r, _, _ := nvDLL.NewProc("nvmlDeviceGetHandleByIndex_v2").Call(0, uintptr(unsafe.Pointer(&nvDev))); r != 0 {
			return
		}
		nvState = 1
	}
	var ut [2]uint32
	if r, _, _ := nvDLL.NewProc("nvmlDeviceGetUtilizationRates").Call(nvDev, uintptr(unsafe.Pointer(&ut))); r == 0 {
		v["gpu"] = float64(ut[0])
	}
	var t uint32
	if r, _, _ := nvDLL.NewProc("nvmlDeviceGetTemperature").Call(nvDev, 0, uintptr(unsafe.Pointer(&t))); r == 0 {
		v["gputemp"] = float64(t)
	}
	var m [3]uint64
	if r, _, _ := nvDLL.NewProc("nvmlDeviceGetMemoryInfo").Call(nvDev, uintptr(unsafe.Pointer(&m))); r == 0 && m[0] > 0 {
		v["vram"] = 100 * float64(m[2]) / float64(m[0])
		v["vramtotal"], v["vramgb"] = float64(m[0])/(1<<30), float64(m[2])/(1<<30)
	}
	var x uint32
	if r, _, _ := nvDLL.NewProc("nvmlDeviceGetPowerUsage").Call(nvDev, uintptr(unsafe.Pointer(&x))); r == 0 {
		v["gpupower"] = float64(x) / 1000
	}
	if r, _, _ := nvDLL.NewProc("nvmlDeviceGetClockInfo").Call(nvDev, 0, uintptr(unsafe.Pointer(&x))); r == 0 {
		v["gpuclock"] = float64(x)
	}
	if r, _, _ := nvDLL.NewProc("nvmlDeviceGetFanSpeed").Call(nvDev, uintptr(unsafe.Pointer(&x))); r == 0 {
		v["gpufan"] = float64(x)
	}
}

var (
	procPrev = map[uint32]uint64{}
	procAt   time.Time
)

func topProcs() []Proc {
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(h)
	el := time.Since(procAt).Seconds() * 1e7 * float64(runtime.NumCPU())
	procAt = time.Now()
	now, use := map[uint32]uint64{}, map[string]float64{}
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(h, &e); err == nil; err = syscall.Process32Next(h, &e) {
		if e.ProcessID == 0 {
			continue
		}
		p, err := syscall.OpenProcess(0x1000, false, e.ProcessID)
		if err != nil {
			continue
		}
		var c, x, k, u syscall.Filetime
		if syscall.GetProcessTimes(p, &c, &x, &k, &u) == nil {
			t := ft(k) + ft(u)
			now[e.ProcessID] = t
			if o, ok := procPrev[e.ProcessID]; ok && t >= o && el > 0 {
				use[syscall.UTF16ToString(e.ExeFile[:])] += 100 * float64(t-o) / el
			}
		}
		syscall.CloseHandle(p)
	}
	procPrev = now
	out := make([]Proc, 0, len(use))
	for n, c := range use {
		out = append(out, Proc{n, c})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CPU > out[j].CPU || out[i].CPU == out[j].CPU && out[i].Name < out[j].Name
	})
	return out[:min(len(out), 12)]
}

func runningApps() map[string]bool {
	out := map[string]bool{}
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer syscall.CloseHandle(h)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(h, &e); err == nil; err = syscall.Process32Next(h, &e) {
		out[strings.ToLower(syscall.UTF16ToString(e.ExeFile[:]))] = true
	}
	return out
}

type Win struct {
	Title string  `json:"title"`
	Exe   string  `json:"exe"`
	h     uintptr `json:"-"`
}

var (
	enumOut []Win
	enumCB  = syscall.NewCallback(func(h, _ uintptr) uintptr {
		if r, _, _ := u32.NewProc("IsWindowVisible").Call(h); r == 0 {
			return 1
		}
		var b [300]uint16
		if n, _, _ := u32.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&b[0])), 300); n == 0 {
			return 1
		}
		var cl uint32 // skip hidden store-app shells
		dwm.NewProc("DwmGetWindowAttribute").Call(h, 14, uintptr(unsafe.Pointer(&cl)), 4)
		if cl != 0 {
			return 1
		}
		w := Win{Title: syscall.UTF16ToString(b[:]), h: h}
		var pid uint32
		u32.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
		if p, err := syscall.OpenProcess(0x1000, false, pid); err == nil {
			var f [600]uint16
			n := uint32(len(f))
			if r, _, _ := k32.NewProc("QueryFullProcessImageNameW").Call(uintptr(p), 0, uintptr(unsafe.Pointer(&f[0])), uintptr(unsafe.Pointer(&n))); r != 0 {
				w.Exe = strings.ToLower(filepath.Base(syscall.UTF16ToString(f[:])))
			}
			syscall.CloseHandle(p)
		}
		enumOut = append(enumOut, w)
		return 1
	})
	dwm    = syscall.NewLazyDLL("dwmapi.dll")
	enumMu = make(chan bool, 1)
)

func listWindows() []Win {
	enumMu <- true
	defer func() { <-enumMu }()
	enumOut = []Win{}
	u32.NewProc("EnumWindows").Call(enumCB, 0)
	return enumOut
}

func dib(mem uintptr, w, h int) (unsafe.Pointer, uintptr) {
	bi := struct {
		Size                uint32
		W, H                int32
		Planes, Bits        uint16
		Comp, SizeImg       uint32
		XP, YP              int32
		Used, Important, Cl uint32
	}{Size: 40, W: int32(w), H: -int32(h), Planes: 1, Bits: 32}
	var bits unsafe.Pointer
	bm, _, _ := g32.NewProc("CreateDIBSection").Call(mem, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bits == nil {
		return nil, 0
	}
	return bits, bm
}

func copyBGR(img *image.RGBA, bits unsafe.Pointer) {
	src := unsafe.Slice((*byte)(bits), len(img.Pix))
	for i := 0; i < len(src); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = src[i+2], src[i+1], src[i], 255
	}
}

var capHwnd uintptr
var capKey string

func captureWindow(title, exe string) image.Image {
	if title == "" {
		return nil
	}
	if ok, _, _ := u32.NewProc("IsWindow").Call(capHwnd); ok == 0 || capKey != title {
		capHwnd, capKey = 0, title
		for _, w := range listWindows() { // titles change (songs, tabs), so fall back to the same program
			if w.Title == title && (exe == "" || w.Exe == exe) {
				capHwnd = w.h
				break
			}
			if exe != "" && w.Exe == exe && capHwnd == 0 {
				capHwnd = w.h
			}
		}
	}
	if capHwnd == 0 {
		return nil
	}
	return grab(capHwnd)
}

func grab(hwnd uintptr) image.Image {
	if m, _, _ := u32.NewProc("IsIconic").Call(hwnd); m != 0 {
		return nil
	}
	if hung, _, _ := u32.NewProc("IsHungAppWindow").Call(hwnd); hung != 0 {
		return nil // PrintWindow would block on a frozen app
	}
	var r [4]int32
	u32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := int(r[2]), int(r[3])
	if w < 8 || h < 8 || w > 10000 || h > 10000 {
		return nil
	}
	dc, _, _ := u32.NewProc("GetDC").Call(0)
	defer u32.NewProc("ReleaseDC").Call(0, dc)
	mem, _, _ := g32.NewProc("CreateCompatibleDC").Call(dc)
	defer g32.NewProc("DeleteDC").Call(mem)
	bits, bm := dib(mem, w, h)
	if bm == 0 {
		return nil
	}
	defer g32.NewProc("DeleteObject").Call(bm)
	old, _, _ := g32.NewProc("SelectObject").Call(mem, bm)
	ok, _, _ := u32.NewProc("PrintWindow").Call(hwnd, mem, 3) // client area, including GPU-drawn content
	g32.NewProc("GdiFlush").Call()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	copyBGR(img, bits)
	g32.NewProc("SelectObject").Call(mem, old)
	if ok == 0 {
		return nil
	}
	return img
}

type Mon struct {
	Name string `json:"name"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Main bool   `json:"main"`
	x, y int
}

var (
	monMu  sync.Mutex
	monOut []Mon
	monCB  = syscall.NewCallback(func(h, _, _, _ uintptr) uintptr {
		mi := struct {
			Size      uint32
			Mon, Work [4]int32
			Flags     uint32
			Dev       [32]uint16
		}{}
		mi.Size = uint32(unsafe.Sizeof(mi))
		if r, _, _ := u32.NewProc("GetMonitorInfoW").Call(h, uintptr(unsafe.Pointer(&mi))); r != 0 {
			m := mi.Mon
			monOut = append(monOut, Mon{syscall.UTF16ToString(mi.Dev[:]), int(m[2] - m[0]), int(m[3] - m[1]), mi.Flags&1 != 0, int(m[0]), int(m[1])})
		}
		return 1
	})
)

func listMonitors() []Mon {
	monMu.Lock()
	defer monMu.Unlock()
	monOut = []Mon{}
	u32.NewProc("EnumDisplayMonitors").Call(0, 0, monCB, 0)
	return monOut
}

// captureMonitor copies one monitor, at most 640 pixels on its long side, with the mouse pointer drawn in.
func captureMonitor(name string) *image.RGBA {
	var m *Mon
	ms := listMonitors()
	for i := range ms {
		c := &ms[i]
		if name != "" {
			if c.Name == name {
				m = c
			}
		} else if !c.Main && (m == nil || c.W*c.H < m.W*m.H) {
			m = c
		}
	}
	if m == nil || m.W < 1 || m.H < 1 {
		return nil
	}
	s := min(1, 640/float64(max(m.W, m.H)))
	w, h := max(1, int(float64(m.W)*s)), max(1, int(float64(m.H)*s))
	ox, oy := 0, 0
	dc, _, _ := u32.NewProc("GetDC").Call(0)
	defer u32.NewProc("ReleaseDC").Call(0, dc)
	mem, _, _ := g32.NewProc("CreateCompatibleDC").Call(dc)
	defer g32.NewProc("DeleteDC").Call(mem)
	bits, bm := dib(mem, w, h)
	if bm == 0 {
		return nil
	}
	defer g32.NewProc("DeleteObject").Call(bm)
	old, _, _ := g32.NewProc("SelectObject").Call(mem, bm)
	defer g32.NewProc("SelectObject").Call(mem, old)
	g32.NewProc("SetStretchBltMode").Call(mem, 4)
	g32.NewProc("SetBrushOrgEx").Call(mem, 0, 0, 0)
	ok, _, _ := g32.NewProc("StretchBlt").Call(mem, uintptr(ox), uintptr(oy), uintptr(w), uintptr(h), dc, uintptr(m.x), uintptr(m.y), uintptr(m.W), uintptr(m.H), 0x00CC0020)
	if ok == 0 {
		return nil
	}
	ci := struct {
		Size, Flags uint32
		Cur         uintptr
		X, Y        int32
	}{}
	ci.Size = uint32(unsafe.Sizeof(ci))
	if r, _, _ := u32.NewProc("GetCursorInfo").Call(uintptr(unsafe.Pointer(&ci))); r != 0 && ci.Flags == 1 {
		cx, cy := int(ci.X)-m.x, int(ci.Y)-m.y
		if cx >= 0 && cy >= 0 && cx < m.W && cy < m.H {
			u32.NewProc("DrawIconEx").Call(mem, uintptr(ox+int(float64(cx)*s)), uintptr(oy+int(float64(cy)*s)), ci.Cur, 20, 20, 0, 0, 3)
		}
	}
	g32.NewProc("GdiFlush").Call()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	copyBGR(img, bits)
	return img
}

const playerTitle = "openCP3 video"

func playerWindow() uintptr {
	for _, x := range listWindows() {
		if strings.HasPrefix(x.Title, playerTitle) && x.Exe == "msedge.exe" {
			return x.h
		}
	}
	return 0
}

// startPlayer opens the video page in its own small Edge window, parked past the edge of the desktop.
func startPlayer() bool {
	return shell("msedge.exe", `--user-data-dir="`+filepath.Join(dataDir(), "player")+`" --app=http://`+addr+`/player --window-size=720,460 --window-position=-4000,0 --no-first-run --no-default-browser-check --autoplay-policy=no-user-gesture-required --mute-audio --disable-background-timer-throttling --disable-renderer-backgrounding --disable-backgrounding-occluded-windows --disable-features=CalculateNativeWinOcclusion,msEdgeSidebarV2`)
}

func parkPlayer(h uintptr) {
	idx := ^uintptr(19) // GWL_EXSTYLE (-20)
	st, _, _ := u32.NewProc("GetWindowLongPtrW").Call(h, idx)
	if st&0x80 == 0 { // keep it off the taskbar
		u32.NewProc("ShowWindow").Call(h, 0)
		u32.NewProc("SetWindowLongPtrW").Call(h, idx, st&^0x40000|0x80)
		u32.NewProc("ShowWindow").Call(h, 4)
	}
	x, _, _ := u32.NewProc("GetSystemMetrics").Call(76) // left edge of all monitors
	u32.NewProc("SetWindowPos").Call(h, 1, uintptr(int32(x)-1000), 0, 0, 0, 0x11)
}

func stopPlayer(h uintptr) { u32.NewProc("PostMessageW").Call(h, 0x10, 0, 0) }

// quiet keeps a helper program from flashing a console window.
func quiet(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

func runInstaller(p string) error {
	cmd := exec.Command(p, "/S")
	return cmd.Start()
}

func runSetup(script []byte) bool {
	p := filepath.Join(dataDir(), "setup.ps1")
	if os.WriteFile(p, script, 0o644) != nil {
		return false
	}
	r, _, _ := sh32.NewProc("ShellExecuteW").Call(0, up(u16("runas")), up(u16("powershell.exe")), up(u16(`-NoProfile -ExecutionPolicy Bypass -File "`+p+`"`)), 0, 1)
	return r > 32
}

func documentsDir() string {
	if d := regString(syscall.HKEY_CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Shell Folders`, "Personal"); d != "" {
		return d
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "Documents")
}

func shell(file, args string) bool {
	r, _, _ := sh32.NewProc("ShellExecuteW").Call(0, up(u16("open")), up(u16(file)), up(u16(args)), 0, 1)
	return r > 32
}

type notifyIcon struct {
	Size           uint32
	Wnd            uintptr
	ID, Flags, Msg uint32
	Icon           uintptr
	Tip            [128]uint16
	State, Mask    uint32
	Info           [256]uint16
	Version        uint32
	Title          [64]uint16
	InfoFlags      uint32
	GUID           [16]byte
	BalloonIcon    uintptr
}

func runTray() {
	runtime.LockOSThread()
	inst, _, _ := k32.NewProc("GetModuleHandleW").Call(0)
	ico := filepath.Join(dataDir(), "app.ico")
	os.WriteFile(ico, icoFile, 0o644)
	hi, _, _ := u32.NewProc("LoadImageW").Call(0, up(u16(ico)), 1, 0, 0, 0x10|0x40)
	nid := notifyIcon{ID: 1, Flags: 7, Msg: 0x8001, Icon: hi}
	copy(nid.Tip[:], syscall.StringToUTF16("openCP3"))
	add := func() { sh32.NewProc("Shell_NotifyIconW").Call(0, uintptr(unsafe.Pointer(&nid))) }
	tc, _, _ := u32.NewProc("RegisterWindowMessageW").Call(up(u16("TaskbarCreated")))
	def := u32.NewProc("DefWindowProcW")
	proc := syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		switch {
		case m == tc: // Explorer restarted
			add()
			return 0
		case m == 0x8001 && l&0xffff == 0x202:
			openEditor()
			return 0
		case m == 0x8001 && l&0xffff == 0x205:
			c := getCfg()
			menu, _, _ := u32.NewProc("CreatePopupMenu").Call()
			item := func(id, flags uintptr, t string) {
				u32.NewProc("AppendMenuW").Call(menu, flags, id, up(u16(t)))
			}
			item(1, 0, "Open editor")
			item(0, 0x800, "")
			for i, x := range c.Layouts {
				f := uintptr(0)
				if i == c.Active {
					f = 8
				}
				item(uintptr(100+i), f, strings.ReplaceAll(x.Name, "&", "&&"))
			}
			item(0, 0x800, "")
			if c.Paused {
				item(2, 0, "Resume")
			} else {
				item(2, 0, "Pause")
			}
			item(3, 0, "Quit")
			var pt [2]int32
			u32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
			u32.NewProc("SetForegroundWindow").Call(h)
			id, _, _ := u32.NewProc("TrackPopupMenu").Call(menu, 0x100, uintptr(pt[0]), uintptr(pt[1]), 0, h, 0)
			u32.NewProc("DestroyMenu").Call(menu)
			switch {
			case id == 1:
				openEditor()
			case id == 2:
				c.Paused = !c.Paused
				setCfg(c)
			case id == 3:
				sh32.NewProc("Shell_NotifyIconW").Call(2, uintptr(unsafe.Pointer(&nid)))
				closeEditor()
				os.Exit(0)
			case id >= 100 && int(id) < 100+len(c.Layouts):
				c.Active = int(id) - 100
				setCfg(c)
			}
			return 0
		}
		r, _, _ := def.Call(h, m, w, l)
		return r
	})
	wc := struct {
		Size, Style               uint32
		Proc                      uintptr
		A, B                      int32
		Inst, Icon, Cur, Bg, Menu uintptr
		Class                     *uint16
		Small                     uintptr
	}{Proc: proc, Inst: inst, Class: u16("openCP3Tray")}
	wc.Size = uint32(unsafe.Sizeof(wc))
	u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	hw, _, _ := u32.NewProc("CreateWindowExW").Call(0, up(wc.Class), up(u16("openCP3")), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	nid.Wnd = hw
	nid.Size = uint32(unsafe.Sizeof(nid))
	add()
	msg := struct {
		H       uintptr
		M       uint32
		W, L    uintptr
		T       uint32
		X, Y, P int32
	}{}
	for {
		r, _, _ := u32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func uptime() time.Duration {
	r, _, _ := k32.NewProc("GetTickCount64").Call()
	return time.Duration(r) * time.Millisecond
}
