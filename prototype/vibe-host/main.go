package main

import (
	"math"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procFindWindowW          = user32.NewProc("FindWindowW")
	procFindWindowExW        = user32.NewProc("FindWindowExW")
	procSendMessageTimeoutW  = user32.NewProc("SendMessageTimeoutW")
	procEnumWindows          = user32.NewProc("EnumWindows")
	procSetParent            = user32.NewProc("SetParent")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	procShowWindow           = user32.NewProc("ShowWindow")
	procSetTimer             = user32.NewProc("SetTimer")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procBeginPaint           = user32.NewProc("BeginPaint")
	procEndPaint             = user32.NewProc("EndPaint")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procCreateCompatibleDC   = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBmp  = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject         = gdi32.NewProc("SelectObject")
	procDeleteObject         = gdi32.NewProc("DeleteObject")
	procDeleteDC             = gdi32.NewProc("DeleteDC")
	procBitBlt               = gdi32.NewProc("BitBlt")
	procCreateSolidBrush     = gdi32.NewProc("CreateSolidBrush")
	procFillRect             = user32.NewProc("FillRect")
	procCreatePen            = gdi32.NewProc("CreatePen")
	procMoveToEx             = gdi32.NewProc("MoveToEx")
	procLineTo               = gdi32.NewProc("LineTo")
	procGetModuleHandleW     = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy = 0x0002
	wmPaint   = 0x000F
	wmTimer   = 0x0113

	wsPopup          = 0x80000000
	wsVisible        = 0x10000000
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	swShow           = 5
	hwndBottom       = 1
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040
	smCxVirtual      = 78
	smCyVirtual      = 79
	srccopy          = 0x00CC0020
	psSolid          = 0
	maxTrail         = 900
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type rect struct {
	left, top, right, bottom int32
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

type trailPt struct {
	x, y float64
	hue  float64
}

var (
	trail []trailPt
	tVal  float64
	hue   float64
)

func hsvToColorRef(h, s, v float64) uint32 {
	i := int(h * 6)
	f := h*6 - float64(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}
	return uint32(r*255) | (uint32(g*255) << 8) | (uint32(b*255) << 16)
}

func findDesktopTarget() uintptr {
	progmanName, _ := syscall.UTF16PtrFromString("Progman")
	progman, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(progmanName)), 0)
	if progman == 0 {
		return 0
	}
	var res uintptr
	procSendMessageTimeoutW.Call(progman, 0x052C, 0, 0, 0, 1000, uintptr(unsafe.Pointer(&res)))

	var workerW uintptr
	shellName, _ := syscall.UTF16PtrFromString("SHELLDLL_DefView")
	workerName, _ := syscall.UTF16PtrFromString("WorkerW")

	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		sv, _, _ := procFindWindowExW.Call(hwnd, 0, uintptr(unsafe.Pointer(shellName)), 0)
		if sv != 0 {
			nw, _, _ := procFindWindowExW.Call(0, hwnd, uintptr(unsafe.Pointer(workerName)), 0)
			if nw != 0 {
				workerW = nw
				return 0
			}
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	if workerW != 0 {
		return workerW
	}
	return progman
}

func wndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	switch uMsg {
	case wmTimer:
		for i := 0; i < 3; i++ {
			tVal += 0.018
			hue = math.Mod(hue+0.0012, 1.0)
			nx := 0.52*math.Cos(2*tVal) + 0.30*math.Cos(5*tVal+0.6) + 0.14*math.Sin(7*tVal)
			ny := 0.52*math.Sin(2*tVal) - 0.30*math.Sin(5*tVal+0.6) + 0.14*math.Cos(7*tVal)
			trail = append(trail, trailPt{x: nx, y: ny, hue: hue})
			if len(trail) > maxTrail {
				trail = trail[1:]
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		w := rc.right - rc.left
		h := rc.bottom - rc.top

		memDC, _, _ := procCreateCompatibleDC.Call(hdc)
		memBmp, _, _ := procCreateCompatibleBmp.Call(hdc, uintptr(w), uintptr(h))
		oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)

		blackBrush, _, _ := procCreateSolidBrush.Call(0x00000000)
		procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rc)), blackBrush)
		procDeleteObject.Call(blackBrush)

		if len(trail) > 1 {
			cx := float64(w) * 0.5
			cy := float64(h) * 0.5
			rx := float64(w) * 0.46
			ry := float64(h) * 0.46
			total := float64(len(trail))

			for i := 1; i < len(trail); i++ {
				age := float64(i) / total
				color := hsvToColorRef(trail[i].hue, 0.9, age*age)
				pen, _, _ := procCreatePen.Call(psSolid, 3, uintptr(color))
				oldPen, _, _ := procSelectObject.Call(memDC, pen)

				x1 := int32(cx + trail[i-1].x*rx)
				y1 := int32(cy + trail[i-1].y*ry)
				x2 := int32(cx + trail[i].x*rx)
				y2 := int32(cy + trail[i].y*ry)
				procMoveToEx.Call(memDC, uintptr(x1), uintptr(y1), 0)
				procLineTo.Call(memDC, uintptr(x2), uintptr(y2))

				procSelectObject.Call(memDC, oldPen)
				procDeleteObject.Call(pen)
			}
		}

		procBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), memDC, 0, 0, srccopy)
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(memBmp)
		procDeleteDC.Call(memDC)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

func main() {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("VibeWallpaperGoHost")
	title, _ := syscall.UTF16PtrFromString("VibeWallpaperHost")

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	w, _, _ := procGetSystemMetrics.Call(smCxVirtual)
	h, _, _ := procGetSystemMetrics.Call(smCyVirtual)

	hwnd, _, _ := procCreateWindowExW.Call(
		wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup|wsVisible,
		0, 0, w, h,
		0, 0, hInst, 0,
	)

	if target := findDesktopTarget(); target != 0 {
		procSetParent.Call(hwnd, target)
	}
	procSetWindowPos.Call(hwnd, hwndBottom, 0, 0, w, h, swpNoActivate|swpShowWindow)
	procShowWindow.Call(hwnd, swShow)
	procSetTimer.Call(hwnd, 1, 16, 0)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
