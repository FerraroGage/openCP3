package main

import (
	"bytes"
	"errors"
	"image"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Reads Windows' own "now playing" info (the same thing the volume popup shows).
// Numbers in com() calls are positions in each interface's function table.

var (
	combase = syscall.NewLazyDLL("combase.dll")
	shcore  = syscall.NewLazyDLL("shcore.dll")

	iidManager   = syscall.GUID{Data1: 0x2050c4ee, Data2: 0x11a0, Data3: 0x57de, Data4: [8]byte{0xae, 0xd7, 0xc9, 0x7c, 0x70, 0x33, 0x82, 0x45}}
	iidAsyncInfo = syscall.GUID{Data1: 0x36, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidStream    = syscall.GUID{Data1: 0x0c, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

func com(obj uintptr, i int, a ...uintptr) bool {
	if obj == 0 {
		return false
	}
	vt := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(i)*unsafe.Sizeof(vt)))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, a...)...)
	return int32(r) >= 0
}

// get calls a function whose only result is another object.
func get(obj uintptr, i int) (out uintptr) {
	if !com(obj, i, uintptr(unsafe.Pointer(&out))) {
		return 0
	}
	return
}

func drop(o uintptr) {
	if o != 0 {
		com(o, 2)
	}
}

func hstr(obj uintptr, i int) string {
	h := get(obj, i)
	if h == 0 {
		return ""
	}
	var n uint32
	p, _, _ := combase.NewProc("WindowsGetStringRawBuffer").Call(h, uintptr(unsafe.Pointer(&n)))
	s := ""
	if p != 0 && n < 4000 {
		s = syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), n))
	}
	combase.NewProc("WindowsDeleteString").Call(h)
	return s
}

// await waits for an async operation, returns its result and lets go of it.
func await(op uintptr) uintptr {
	if op == 0 {
		return 0
	}
	defer drop(op)
	var info uintptr
	if !com(op, 0, uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(&info))) {
		return 0
	}
	defer drop(info)
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		var st int32
		if !com(info, 7, uintptr(unsafe.Pointer(&st))) || st > 1 {
			return 0
		}
		if st == 1 {
			return get(op, 8)
		}
	}
	return 0
}

func mediaManager() (uintptr, error) {
	n := syscall.StringToUTF16("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	var h, f uintptr
	combase.NewProc("WindowsCreateString").Call(uintptr(unsafe.Pointer(&n[0])), uintptr(len(n)-1), uintptr(unsafe.Pointer(&h)))
	defer combase.NewProc("WindowsDeleteString").Call(h)
	if r, _, _ := combase.NewProc("RoGetActivationFactory").Call(h, uintptr(unsafe.Pointer(&iidManager)), uintptr(unsafe.Pointer(&f))); int32(r) < 0 || f == 0 {
		return 0, errors.New("this Windows has no media info")
	}
	defer drop(f)
	if m := await(get(f, 6)); m != 0 {
		return m, nil
	}
	return 0, errors.New("Windows refused media info")
}

func thumbnail(ref uintptr) image.Image {
	st := await(get(ref, 6))
	if st == 0 {
		return nil
	}
	defer drop(st)
	var is uintptr
	r, _, _ := shcore.NewProc("CreateStreamOverRandomAccessStream").Call(st, uintptr(unsafe.Pointer(&iidStream)), uintptr(unsafe.Pointer(&is)))
	if int32(r) < 0 || is == 0 {
		return nil
	}
	defer drop(is)
	var all []byte
	b := make([]byte, 64<<10)
	for len(all) < 8<<20 {
		var n uint32
		if !com(is, 3, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&n))) || n == 0 {
			break
		}
		all = append(all, b[:n]...)
	}
	im, _, err := image.Decode(bytes.NewReader(all))
	if err != nil {
		return nil
	}
	return im
}

func readMedia(on func() bool, put func(Song)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	combase.NewProc("RoInitialize").Call(1)
	defer combase.NewProc("RoUninitialize").Call()
	m, err := mediaManager()
	if err != nil {
		logf("now playing: %v", err)
	}
	defer drop(m)
	var old Song
	var changed time.Time
	for ; on(); time.Sleep(time.Second) {
		s := Song{}
		if ses := get(m, 6); ses != 0 {
			s.App = hstr(ses, 6)
			if pi := get(ses, 9); pi != 0 {
				var st int32
				com(pi, 7, uintptr(unsafe.Pointer(&st)))
				s.Playing = st == 4
				drop(pi)
			}
			if tl := get(ses, 8); tl != 0 {
				var pos, end, at int64
				com(tl, 7, uintptr(unsafe.Pointer(&end)))
				com(tl, 10, uintptr(unsafe.Pointer(&pos)))
				com(tl, 11, uintptr(unsafe.Pointer(&at)))
				s.Pos, s.End = time.Duration(pos*100), time.Duration(end*100)
				s.At = time.Unix(0, (at-116444736000000000)*100)
				if d := time.Since(s.At); d < 0 || d > 6*time.Hour {
					s.At = time.Now()
				}
				drop(tl)
			}
			if p := await(get(ses, 7)); p != 0 {
				s.Title, s.Artist = hstr(p, 6), hstr(p, 9)
				if s.Title != old.Title || s.Artist != old.Artist {
					changed = time.Now()
				} else {
					s.Art, s.Color = old.Art, old.Color
				}
				// players often send the cover a moment after the title
				if s.Title != "" && time.Since(changed) < 6*time.Second {
					if ref := get(p, 15); ref != 0 {
						if im := thumbnail(ref); im != nil {
							s.Art, s.Color = cover(im, s.App)
						}
						drop(ref)
					}
				}
				drop(p)
			}
			drop(ses)
		}
		old = s
		put(s)
	}
}
