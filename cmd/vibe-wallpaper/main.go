package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

var logFile *os.File

func logf(format string, args ...any) {
	if logFile == nil {
		p := filepath.Join(os.TempDir(), "vibe_wallpaper.log")
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return
		}
		logFile = f
	}
	fmt.Fprintf(logFile, "%s "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, args...)...)
	logFile.Sync()
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	procFindWindowW                = user32.NewProc("FindWindowW")
	procFindWindowExW              = user32.NewProc("FindWindowExW")
	procSendMessageTimeoutW        = user32.NewProc("SendMessageTimeoutW")
	procEnumWindows                = user32.NewProc("EnumWindows")
	procSetParent                  = user32.NewProc("SetParent")
	procIsWindow                   = user32.NewProc("IsWindow")
	procGetWindowRect              = user32.NewProc("GetWindowRect")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procSetTimer                   = user32.NewProc("SetTimer")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procPostQuitMessage            = user32.NewProc("PostQuitMessage")
	procRegisterHotKey             = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey           = user32.NewProc("UnregisterHotKey")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procSetForegroundWindow        = user32.NewProc("SetForegroundWindow")
	procSetFocus                   = user32.NewProc("SetFocus")
	procIsWindowVisible            = user32.NewProc("IsWindowVisible")
	procSetWindowLongPtrW          = user32.NewProc("SetWindowLongPtrW")
	procGetWindowLongPtrW          = user32.NewProc("GetWindowLongPtrW")
	procGetDpiForWindow            = user32.NewProc("GetDpiForWindow")
	procSetProcessDpiAware         = user32.NewProc("SetProcessDPIAware")
	procSetDpiAwarenessContext     = user32.NewProc("SetProcessDpiAwarenessContext")
	procDwmSetWindowAttribute      = dwmapi.NewProc("DwmSetWindowAttribute")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenuW      = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procLoadIconW        = user32.NewProc("LoadIconW")
)

const (
	wmDestroy    = 0x0002
	wmTimer      = 0x0113
	wmCommand    = 0x0111
	wmHotKey     = 0x0312
	wmTrayIcon   = 0x8001
	wmRButtonUp  = 0x0205
	wmLButtonDbl = 0x0203

	nimAdd      = 0x00000000
	nimDelete   = 0x00000002
	nifMessage  = 0x00000001
	nifIcon     = 0x00000002
	nifTip      = 0x00000004
	idiApp      = 32512
	mfString    = 0x00000000
	tpmRightBtn = 0x0002

	vkP         = 0x50
	vkS         = 0x53
	modAlt      = 0x0001
	modNoRepeat = 0x4000

	wsPopup        = 0x80000000
	wsVisible      = 0x10000000
	wsClipSiblings = 0x04000000
	wsClipChildren = 0x02000000

	wsExToolWindow    = 0x00000080
	wsExTopMost       = 0x00000008
	wsExLayered       = 0x00080000
	wsExControlParent = 0x00010000
	lwaAlpha          = 0x00000002

	swShow          = 5
	swHide          = 0
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpShowWindow   = 0x0040
	swpNoSize       = 0x0001
	swpFrameChanged = 0x0020
	hwndTopMost     = ^uintptr(0)

	smCxScreen  = 0
	smCyScreen  = 1
	smXVirtual  = 76
	smYVirtual  = 77
	smCxVirtual = 78
	smCyVirtual = 79

	dwmwaWindowCornerPreference = 33
	dwmwaBorderColor            = 34
	dwmwcpRound                 = 2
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

type rect struct{ left, top, right, bottom int32 }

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

type patternSpec struct {
	Kind         string  `json:"kind"`
	K1           float64 `json:"k1"`
	K2           float64 `json:"k2"`
	K3           float64 `json:"k3"`
	A1           float64 `json:"a1"`
	A2           float64 `json:"a2"`
	A3           float64 `json:"a3"`
	Phase        float64 `json:"phase"`
	Speed        float64 `json:"speed"`
	HueSpeed     float64 `json:"hueSpeed"`
	Code         string  `json:"code,omitempty"`
	CustomLayout bool    `json:"customLayout"`
	Drift        float64 `json:"drift"`
	Scale        float64 `json:"scale"`
	Rotate       float64 `json:"rotate"`
}

var (
	customPatterns    = make(map[string]patternSpec)
	configPath        string
	configModTime     time.Time
	curSpec, curSpec2 = promptToDualPatterns("default")
	overlayHwnd       uintptr
	overlayWeb        webview2.WebView
	overlayAlpha      byte
	overlayShow       bool
	overlayTargetX    int32
	overlayTargetY    int32
	editorHwnd        uintptr
	editorWeb         webview2.WebView
	msgHwnd           uintptr
	wallpaperHwnd     uintptr
	desktopParent     uintptr
	wallpaperWeb      webview2.WebView
	previewMode       bool
	previewIdx        int
)

func previewCycle() {
	prompts := []string{"heart", "infinity", "star", "spiral", "rose", "wave", "galaxy", "butterfly", "atom", "harmonic"}
	previewIdx = (previewIdx + 1) % len(prompts)
	curSpec, curSpec2 = promptToDualPatterns(prompts[previewIdx])
	applyPatterns(curSpec, curSpec2)
	logf("Preview pattern: %s", prompts[previewIdx])
}

func wordToNumbers(s string) []int {
	var nums []int
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r >= 'а' && r <= 'я':
			nums = append(nums, int(r-'а')+1)
		case r == 'ё':
			nums = append(nums, 33)
		case r >= 'a' && r <= 'z':
			nums = append(nums, int(r-'a')+1)
		case r >= '0' && r <= '9':
			nums = append(nums, int(r-'0')+1)
		case r > ' ':
			nums = append(nums, int(r)%33+1)
		}
	}
	if len(nums) == 0 {
		return []int{3, 5, 7, 11}
	}
	return nums
}

func numbersToHarmonic(nums []int) patternSpec {
	n := len(nums)
	sum := 0
	for _, v := range nums {
		sum += v
	}
	v0 := nums[0]
	v1 := nums[1%n]
	v2 := nums[2%n]
	v3 := nums[(n-1)%n]

	k1 := float64(1 + (v0 % 4))
	k2 := float64(2 + ((v1 + v0) % 6))
	k3 := float64(5 + ((v2 + sum) % 8))
	if k2 == k1 {
		k2 += 1
	}
	if k3 == k2 || k3 == k1 {
		k3 += 2
	}

	a1 := 0.46 + float64(v0%12)*0.01
	a2 := 0.22 + float64(v1%15)*0.01
	a3 := 0.10 + float64(v2%12)*0.01
	phase := float64(sum%628) / 100.0
	speed := 1.35 + float64((sum+v3)%9)*0.09
	hueSpeed := 0.06 + float64((v0+v3)%7)*0.01

	return patternSpec{
		Kind:     "harmonic",
		K1:       k1,
		K2:       k2,
		K3:       k3,
		A1:       a1,
		A2:       a2,
		A3:       a3,
		Phase:    phase,
		Speed:    speed,
		HueSpeed: hueSpeed,
	}
}

func promptToDualPatterns(prompt string) (patternSpec, patternSpec) {
	for _, sep := range []string{"+", ",", "&"} {
		if parts := strings.SplitN(prompt, sep, 2); len(parts) == 2 {
			p1 := strings.TrimSpace(parts[0])
			p2 := strings.TrimSpace(parts[1])
			if p1 != "" && p2 != "" {
				return promptToPattern(p1), promptToPattern(p2)
			}
		}
	}

	s1 := promptToPattern(prompt)
	if s1.Kind == "harmonic" {
		nums := wordToNumbers(prompt)
		rev := make([]int, len(nums))
		for i := range nums {
			rev[i] = nums[len(nums)-1-i] + i + 1
		}
		return s1, numbersToHarmonic(rev)
	}

	candidates := []string{"galaxy", "star", "spiral", "rose", "wave", "atom", "infinity", "butterfly", "spirograph"}
	nums := wordToNumbers(prompt)
	sum := 0
	for _, v := range nums {
		sum += v
	}
	idx := sum % len(candidates)
	s2 := promptToPattern(candidates[idx])
	if s2.Kind == s1.Kind {
		s2 = promptToPattern(candidates[(idx+3)%len(candidates)])
	}
	return s1, s2
}

func promptToPattern(prompt string) patternSpec {
	p := strings.ToLower(strings.TrimSpace(prompt))
	if spec, ok := customPatterns[p]; ok {
		return spec
	}
	switch {
	case strings.Contains(p, "сердц") || strings.Contains(p, "heart") || strings.Contains(p, "люб") || strings.Contains(p, "love"):
		return patternSpec{Kind: "heart", Speed: 1.7, HueSpeed: 0.08}
	case strings.Contains(p, "бесконеч") || strings.Contains(p, "infinity") || strings.Contains(p, "лемнискат"):
		return patternSpec{Kind: "infinity", Speed: 1.9, HueSpeed: 0.08}
	case strings.Contains(p, "звезд") || strings.Contains(p, "star"):
		return patternSpec{Kind: "star", K1: 5, Speed: 1.5, HueSpeed: 0.08}
	case strings.Contains(p, "спирал") || strings.Contains(p, "spiral") || strings.Contains(p, "вихр") || strings.Contains(p, "vortex"):
		return patternSpec{Kind: "spiral", K1: 3, Speed: 2.1, HueSpeed: 0.09}
	case strings.Contains(p, "цвет") || strings.Contains(p, "flower") || strings.Contains(p, "роз") || strings.Contains(p, "мандал") || strings.Contains(p, "mandala") || strings.Contains(p, "лотос"):
		return patternSpec{Kind: "rose", K1: 5, Speed: 1.6, HueSpeed: 0.08}
	case strings.Contains(p, "волн") || strings.Contains(p, "wave") || strings.Contains(p, "синус") || strings.Contains(p, "океан") || strings.Contains(p, "ocean"):
		return patternSpec{Kind: "wave", K1: 3, Speed: 1.7, HueSpeed: 0.08}
	case strings.Contains(p, "галактик") || strings.Contains(p, "galaxy") || strings.Contains(p, "космос") || strings.Contains(p, "space"):
		return patternSpec{Kind: "galaxy", K1: 4, Speed: 1.6, HueSpeed: 0.09}
	case strings.Contains(p, "бабочк") || strings.Contains(p, "butterfly"):
		return patternSpec{Kind: "butterfly", Speed: 1.3, HueSpeed: 0.07}
	case strings.Contains(p, "атом") || strings.Contains(p, "atom") || strings.Contains(p, "орбит") || strings.Contains(p, "orbit"):
		return patternSpec{Kind: "atom", K1: 3, Speed: 2.3, HueSpeed: 0.09}
	case strings.Contains(p, "спирограф") || strings.Contains(p, "spirograph") || strings.Contains(p, "шестер"):
		return patternSpec{Kind: "spirograph", K1: 5, K2: 3, K3: 4.2, Speed: 1.7, HueSpeed: 0.08}
	}

	return numbersToHarmonic(wordToNumbers(p))
}

func applyPatterns(s1, s2 patternSpec) {
	if wallpaperWeb == nil {
		return
	}
	b1, err1 := json.Marshal(s1)
	b2, err2 := json.Marshal(s2)
	if err1 != nil || err2 != nil {
		return
	}
	wallpaperWeb.Eval("window.setPatterns(" + string(b1) + "," + string(b2) + ")")
	logf("Patterns -> %s | %s", string(b1), string(b2))
}

// findDesktopTarget returns the window that hosts the wallpaper layer. On the
// Windows 11 "raised desktop" that is the WorkerW child of Progman, stacked
// below SHELLDLL_DefView. Rendering works there only for DirectComposition
// content (WebView2), which is why the canvas is a WebView2 window.
func findDesktopTarget() uintptr {
	progmanName, _ := syscall.UTF16PtrFromString("Progman")
	progman, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(progmanName)), 0)
	if progman == 0 {
		return 0
	}

	exStyle, _, _ := procGetWindowLongPtrW.Call(progman, ^uintptr(19))
	raised := exStyle&0x00200000 != 0

	workerName, _ := syscall.UTF16PtrFromString("WorkerW")
	if raised {
		if worker, _, _ := procFindWindowExW.Call(progman, 0, uintptr(unsafe.Pointer(workerName)), 0); worker != 0 {
			return worker
		}
		var res uintptr
		procSendMessageTimeoutW.Call(progman, 0x052C, 0x0D, 0x01, 0, 1000, uintptr(unsafe.Pointer(&res)))
		if worker, _, _ := procFindWindowExW.Call(progman, 0, uintptr(unsafe.Pointer(workerName)), 0); worker != 0 {
			return worker
		}
	}

	shellName, _ := syscall.UTF16PtrFromString("SHELLDLL_DefView")
	var workerW uintptr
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
	if childWorker, _, _ := procFindWindowExW.Call(progman, 0, uintptr(unsafe.Pointer(workerName)), 0); childWorker != 0 {
		return childWorker
	}
	return progman
}

func placeWallpaperWindow() {
	if wallpaperHwnd == 0 {
		return
	}
	target := findDesktopTarget()
	if target == 0 {
		return
	}
	desktopParent = target
	procSetParent.Call(wallpaperHwnd, target)

	var hostRect rect
	procGetWindowRect.Call(target, uintptr(unsafe.Pointer(&hostRect)))
	vx, _, _ := procGetSystemMetrics.Call(smXVirtual)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtual)
	w, _, _ := procGetSystemMetrics.Call(smCxVirtual)
	h, _, _ := procGetSystemMetrics.Call(smCyVirtual)
	x := int32(vx) - hostRect.left
	y := int32(vy) - hostRect.top
	procSetWindowPos.Call(wallpaperHwnd, 0, uintptr(x), uintptr(y), w, h, swpNoZOrder|swpNoActivate|swpShowWindow)
	logf("Wallpaper attached hwnd=%#x parent=%#x at (%d, %d)", wallpaperHwnd, target, x, y)
}

func toggleOverlay() {
	if overlayHwnd == 0 {
		return
	}
	logf("toggleOverlay: hwnd=%#x show=%v", overlayHwnd, overlayShow)
	vis, _, _ := procIsWindowVisible.Call(overlayHwnd)
	if vis != 0 && overlayShow {
		overlayShow = false
		return
	}
	overlayShow = true
	overlayAlpha = 0

	sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCyScreen)
	var rc rect
	procGetWindowRect.Call(overlayHwnd, uintptr(unsafe.Pointer(&rc)))
	ow := rc.right - rc.left
	overlayTargetX = (int32(sw) - ow) / 2
	overlayTargetY = int32(float64(sh) * 0.22)

	procSetLayeredWindowAttributes.Call(overlayHwnd, 0, 0, lwaAlpha)
	procSetWindowPos.Call(
		overlayHwnd,
		hwndTopMost,
		uintptr(overlayTargetX),
		uintptr(overlayTargetY+24),
		0, 0,
		swpNoSize|swpShowWindow,
	)
	procShowWindow.Call(overlayHwnd, swShow)
	procSetForegroundWindow.Call(overlayHwnd)
	procSetFocus.Call(overlayHwnd)
	if overlayWeb != nil {
		overlayWeb.Eval("window.onOverlayShow && window.onOverlayShow()")
	}
}

func hideOverlay() {
	overlayShow = false
}

type notifyIconDataW struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
}

func addTrayIcon(hwnd uintptr) {
	icon, _, _ := procLoadIconW.Call(0, idiApp)
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = 1
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTrayIcon
	nid.hIcon = icon
	tip, _ := syscall.UTF16FromString("Vibe Wallpaper — Эля Кэт (Alt+P)")
	copy(nid.szTip[:], tip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func removeTrayIcon(hwnd uintptr) {
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = 1
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func toggleEditor() {
	if editorHwnd == 0 {
		return
	}
	vis, _, _ := procIsWindowVisible.Call(editorHwnd)
	if vis != 0 {
		procShowWindow.Call(editorHwnd, swHide)
		return
	}
	if configPath == "" {
		configPath = ensureDefaultConfig()
	}
	raw, err := os.ReadFile(configPath)
	if err == nil && editorWeb != nil {
		b, _ := json.Marshal(string(raw))
		editorWeb.Eval("window.setEditorCode && window.setEditorCode(" + string(b) + ")")
	}
	procShowWindow.Call(editorHwnd, swShow)
	procSetForegroundWindow.Call(editorHwnd)
	procSetFocus.Call(editorHwnd)
	if editorWeb != nil {
		editorWeb.Eval("window.focusEditor && window.focusEditor()")
	}
}

func reloadConfigIfChanged(force bool) {
	if configPath == "" {
		configPath = ensureDefaultConfig()
	}
	info, err := os.Stat(configPath)
	if err != nil {
		return
	}
	if !force && !info.ModTime().After(configModTime) {
		return
	}
	cfg, err := loadVibeConfig(configPath)
	if err != nil {
		logf("Config error: %v", err)
		configModTime = info.ModTime()
		return
	}
	configModTime = info.ModTime()
	customPatterns = cfg.Patterns

	if wallpaperWeb != nil {
		cfgJSON, _ := json.Marshal(map[string]any{
			"trail":     cfg.Trail,
			"explosion": cfg.Explosion,
		})
		wallpaperWeb.Eval("window.setConfig && window.setConfig(" + string(cfgJSON) + ")")
	}

	if cfg.Line1 != "" && cfg.Line2 != "" {
		curSpec = promptToPattern(cfg.Line1)
		curSpec2 = promptToPattern(cfg.Line2)
		applyPatterns(curSpec, curSpec2)
	} else if cfg.Line1 != "" {
		curSpec, curSpec2 = promptToDualPatterns(cfg.Line1)
		applyPatterns(curSpec, curSpec2)
	}
	logf("Config reloaded (%d custom patterns)", len(customPatterns))
}

func showTrayMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	p1, _ := syscall.UTF16PtrFromString("Ввести узор (Alt+P)")
	p4, _ := syscall.UTF16PtrFromString("Редактор узоров (Alt+S)")
	p2, _ := syscall.UTF16PtrFromString("Очистить след")
	p3, _ := syscall.UTF16PtrFromString("Выход")
	procAppendMenuW.Call(menu, mfString, 1001, uintptr(unsafe.Pointer(p1)))
	procAppendMenuW.Call(menu, mfString, 1004, uintptr(unsafe.Pointer(p4)))
	procAppendMenuW.Call(menu, mfString, 1003, uintptr(unsafe.Pointer(p2)))
	procAppendMenuW.Call(menu, mfString, 1002, uintptr(unsafe.Pointer(p3)))

	var pt struct{ x, y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)
	procTrackPopupMenu.Call(menu, tpmRightBtn, uintptr(pt.x), uintptr(pt.y), 0, hwnd, 0)
	procDestroyMenu.Call(menu)
}

func wndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	switch uMsg {
	case wmTrayIcon:
		if lParam == wmRButtonUp {
			showTrayMenu(hwnd)
		} else if lParam == wmLButtonDbl {
			toggleOverlay()
		}
		return 0

	case wmCommand:
		switch wParam & 0xFFFF {
		case 1001:
			toggleOverlay()
		case 1004:
			toggleEditor()
		case 1003:
			if wallpaperWeb != nil {
				wallpaperWeb.Eval("window.clearTrail && window.clearTrail()")
			}
		case 1002:
			removeTrayIcon(hwnd)
			procUnregisterHotKey.Call(hwnd, 1)
			procUnregisterHotKey.Call(hwnd, 2)
			if wallpaperWeb != nil {
				wallpaperWeb.Terminate()
			} else {
				procPostQuitMessage.Call(0)
			}
		}
		return 0

	case wmHotKey:
		logf("WM_HOTKEY wparam=%d", wParam)
		if wParam == 1 {
			toggleOverlay()
		} else if wParam == 2 {
			toggleEditor()
		}
		return 0

	case wmTimer:
		if wParam == 5 {
			reloadConfigIfChanged(false)
			return 0
		}
		if wParam == 4 && previewMode {
			previewCycle()
			return 0
		}
		if wParam == 2 {
			if overlayHwnd == 0 {
				return 0
			}
			const maxAlpha = 248
			if overlayShow && overlayAlpha < maxAlpha {
				if int(overlayAlpha)+28 > maxAlpha {
					overlayAlpha = maxAlpha
				} else {
					overlayAlpha += 28
				}
				progress := float64(overlayAlpha) / float64(maxAlpha)
				yOff := int32((1.0 - progress) * (1.0 - progress) * 24.0)
				procSetLayeredWindowAttributes.Call(overlayHwnd, 0, uintptr(overlayAlpha), lwaAlpha)
				procSetWindowPos.Call(
					overlayHwnd,
					hwndTopMost,
					uintptr(overlayTargetX),
					uintptr(overlayTargetY+yOff),
					0, 0,
					swpNoSize|swpNoActivate,
				)
			} else if !overlayShow && overlayAlpha > 0 {
				if overlayAlpha <= 28 {
					overlayAlpha = 0
					procShowWindow.Call(overlayHwnd, swHide)
				} else {
					overlayAlpha -= 28
					progress := float64(overlayAlpha) / float64(maxAlpha)
					yOff := int32((1.0 - progress) * 18.0)
					procSetLayeredWindowAttributes.Call(overlayHwnd, 0, uintptr(overlayAlpha), lwaAlpha)
					procSetWindowPos.Call(
						overlayHwnd,
						hwndTopMost,
						uintptr(overlayTargetX),
						uintptr(overlayTargetY+yOff),
						0, 0,
						swpNoSize|swpNoActivate,
					)
				}
			}
			return 0
		}
		if wParam == 3 {
			if previewMode {
				return 0
			}
			// Explorer restarted and destroyed the wallpaper layer?
			if desktopParent != 0 {
				ok, _, _ := procIsWindow.Call(desktopParent)
				if ok != 0 {
					return 0
				}
			}
			placeWallpaperWindow()
			return 0
		}
		return 0

	case wmDestroy:
		removeTrayIcon(hwnd)
		procUnregisterHotKey.Call(hwnd, 1)
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

const htmlTemplate = `<!DOCTYPE html>
<html><head><meta charset="utf-8">
<style>html,body{margin:0;padding:0;overflow:hidden;background:#000}canvas{display:block;width:100vw;height:100vh}</style>
</head><body>
<canvas id="c"></canvas>
<script>
var canvas=document.getElementById('c'),ctx=canvas.getContext('2d');
var W=0,H=0,dpr=1;
function resize(){
  dpr=Math.min(window.devicePixelRatio||1,2);
  W=window.innerWidth;H=window.innerHeight;
  canvas.width=Math.floor(W*dpr);canvas.height=Math.floor(H*dpr);
  ctx.setTransform(dpr,0,0,dpr,0,0);
}
window.addEventListener('resize',resize);resize();

var initial1=__SPEC1__, initial2=__SPEC2__;
var cur1=initial1, prev1=initial1, morph1=1.0;
var cur2=initial2, prev2=initial2, morph2=1.0;
var t1=0, t2=Math.PI*1.3, rot1=0, rot2=0, hue1=0.0, hue2=0.52, lastNow=performance.now();
var MAX_TRAIL=1600;
var explosionEnabled=true;
var trail1=[], trail2=[];
var explosions=[];
var explosionCooldown=0;

function evalP(s,tt,lineIdx){
  if(s.kind==='custom' && s.code){
    if(!s._fn){
      try{ s._fn=new Function('t','i',s.code); }
      catch(e){ s._fn=function(){return [0,0,null,1,1,1];}; }
    }
    try{
      var res=s._fn(tt,lineIdx||1);
      var cx=isFinite(res[0])?Math.max(-1.5,Math.min(1.5,res[0])):0;
      var cy=isFinite(res[1])?Math.max(-1.5,Math.min(1.5,res[1])):0;
      var ch=(res.length>2 && res[2]!==null && isFinite(res[2]))?res[2]:null;
      var cw=(res.length>3 && isFinite(res[3]))?res[3]:1;
      var cg=(res.length>4 && isFinite(res[4]))?res[4]:1;
      var cp=(res.length>5)?(res[5]?1:0):1;
      return [cx,cy,ch,cw,cg,cp];
    }catch(e){ return [0,0,null,1,1,1]; }
  }
  switch(s.kind){
    case 'heart': {
      var x=16*Math.pow(Math.sin(tt),3);
      var y=-(13*Math.cos(tt)-5*Math.cos(2*tt)-2*Math.cos(3*tt)-Math.cos(4*tt));
      return [x/17.0,y/17.0];
    }
    case 'infinity': {
      var d=1+Math.sin(tt)*Math.sin(tt);
      return [Math.cos(tt)/d,(Math.sin(tt)*Math.cos(tt)/d)*1.4];
    }
    case 'star': {
      var pts=s.k1||5;
      var r=0.42+0.58*(0.5+0.5*Math.cos(pts*tt));
      return [r*Math.cos(tt),r*Math.sin(tt)];
    }
    case 'spiral': {
      var r=0.14+0.86*(0.5+0.5*Math.sin(tt*0.23));
      return [r*Math.cos(tt*1.55),r*Math.sin(tt*1.55)];
    }
    case 'rose': {
      var r=Math.cos((s.k1||5)*tt);
      return [r*Math.cos(tt),r*Math.sin(tt)];
    }
    case 'wave': {
      var freq=s.k1||3;
      var x=Math.sin(tt*0.42);
      var y=0.55*Math.sin(tt*freq*0.65)+0.35*Math.cos(tt*0.91);
      return [x,y];
    }
    case 'galaxy': {
      var arms=s.k1||4;
      var a=tt*0.65;
      var r=0.25+0.75*(0.5+0.5*Math.sin(tt*0.17));
      var twist=r*arms*0.8;
      return [r*Math.cos(a+twist),r*Math.sin(a+twist)];
    }
    case 'butterfly': {
      var eb=Math.exp(Math.cos(tt))-2*Math.cos(4*tt)-Math.pow(Math.sin(tt/12),5);
      return [Math.sin(tt)*eb/3.6,-Math.cos(tt)*eb/3.6];
    }
    case 'atom': {
      var rings=s.k1||3;
      var ringIdx=Math.floor((tt/(Math.PI*2))%rings);
      var tilt=(ringIdx*Math.PI)/rings;
      var ex=0.95*Math.cos(tt*1.8), ey=0.34*Math.sin(tt*1.8);
      return [ex*Math.cos(tilt)-ey*Math.sin(tilt),ex*Math.sin(tilt)+ey*Math.cos(tilt)];
    }
    case 'spirograph': {
      var R=s.k1||5, r=s.k2||3, d=s.k3||4.2;
      var diff=R-r;
      var x=diff*Math.cos(tt)+d*Math.cos((diff/r)*tt);
      var y=diff*Math.sin(tt)-d*Math.sin((diff/r)*tt);
      var norm=Math.abs(diff)+d;
      return [x/norm,y/norm];
    }
    default: {
      var n=s.a1+s.a2+s.a3;
      var x=s.a1*Math.cos(s.k1*tt)+s.a2*Math.cos(s.k2*tt+s.phase)+s.a3*Math.sin(s.k3*tt);
      var y=s.a1*Math.sin(s.k1*tt)-s.a2*Math.sin(s.k2*tt+s.phase)+s.a3*Math.cos(s.k3*tt);
      return [x/n,y/n];
    }
  }
}

function evalMorph(c,p,m,tt,lineIdx){
  var n=evalP(c,tt,lineIdx);
  if(m<1.0){
    var pv=evalP(p,tt,lineIdx);
    var sm=m*m*(3-2*m);
    n=[
      pv[0]+(n[0]-pv[0])*sm,
      pv[1]+(n[1]-pv[1])*sm,
      n[2]!==undefined?n[2]:null,
      (pv[3]||1)+((n[3]||1)-(pv[3]||1))*sm,
      (pv[4]!==undefined?pv[4]:1)+((n[4]!==undefined?n[4]:1)-(pv[4]!==undefined?pv[4]:1))*sm,
      n[5]!==undefined?n[5]:1
    ];
  }
  return n;
}

function lerpLayout(c,p,m,defRot){
  var sm=m<1.0 ? m*m*(3-2*m) : 1.0;
  var r0=(p.customLayout && typeof p.rotate==='number') ? p.rotate : defRot;
  var r1=(c.customLayout && typeof c.rotate==='number') ? c.rotate : defRot;
  var d0=(p.customLayout && typeof p.drift==='number') ? p.drift : 0.42;
  var d1=(c.customLayout && typeof c.drift==='number') ? c.drift : 0.42;
  var s0=(p.customLayout && typeof p.scale==='number') ? p.scale : 0.48;
  var s1=(c.customLayout && typeof c.scale==='number') ? c.scale : 0.48;
  return {
    rotRate: r0+(r1-r0)*sm,
    drift:   d0+(d1-d0)*sm,
    scale:   s0+(s1-s0)*sm
  };
}

function evalDesktop1(tt,rot){
  var b=evalMorph(cur1,prev1,morph1,tt,1);
  var lay=lerpLayout(cur1,prev1,morph1,0.047);
  var cr=Math.cos(rot), sr=Math.sin(rot);
  var rx=b[0]*cr - b[1]*sr;
  var ry=b[0]*sr + b[1]*cr;
  var dx=lay.drift*Math.sin(tt*0.067) + (lay.drift*0.19)*Math.cos(tt*0.113);
  var dy=lay.drift*Math.cos(tt*0.053) + (lay.drift*0.19)*Math.sin(tt*0.097);
  return [dx + rx*lay.scale, dy + ry*lay.scale, b[2]!==undefined?b[2]:null, b[3]||1, b[4]!==undefined?b[4]:1, b[5]!==undefined?b[5]:1];
}

function evalDesktop2(tt,rot){
  var b=evalMorph(cur2,prev2,morph2,tt,2);
  var lay=lerpLayout(cur2,prev2,morph2,-0.053);
  var cr=Math.cos(rot), sr=Math.sin(rot);
  var rx=b[0]*cr - b[1]*sr;
  var ry=b[0]*sr + b[1]*cr;
  var dx=lay.drift*Math.cos(tt*0.061) - (lay.drift*0.19)*Math.sin(tt*0.107);
  var dy=lay.drift*Math.sin(tt*0.059) + (lay.drift*0.19)*Math.cos(tt*0.089);
  return [dx + rx*lay.scale, dy + ry*lay.scale, b[2]!==undefined?b[2]:null, b[3]||1, b[4]!==undefined?b[4]:1, b[5]!==undefined?b[5]:1];
}

function hsv2rgb(h,s,v){
  h=((h%1)+1)%1;
  var i=Math.floor(h*6),f=h*6-i;
  var p=v*(1-s),q=v*(1-f*s),u=v*(1-(1-f)*s);
  var r,g,b;
  switch(i%6){
    case 0:r=v;g=u;b=p;break;
    case 1:r=q;g=v;b=p;break;
    case 2:r=p;g=v;b=u;break;
    case 3:r=p;g=q;b=v;break;
    case 4:r=u;g=p;b=v;break;
    default:r=v;g=p;b=q;break;
  }
  return [Math.round(r*255),Math.round(g*255),Math.round(b*255)];
}

window.setPatterns=function(s1,s2){
  prev1=cur1;cur1=s1;morph1=0.0;
  prev2=cur2;cur2=s2;morph2=0.0;
};
window.setConfig=function(cfg){
  if(cfg.trail)MAX_TRAIL=cfg.trail;
  if(typeof cfg.explosion==='boolean')explosionEnabled=cfg.explosion;
  while(trail1.length>MAX_TRAIL)trail1.shift();
  while(trail2.length>MAX_TRAIL)trail2.shift();
};
window.clearTrail=function(){trail1=[];trail2=[];explosions=[];};

function spawnExplosion(ex,ey,h1,h2){
  var maxR=Math.hypot(W,H)*1.05;
  var sparks=[];
  var count=180;
  for(var i=0;i<count;i++){
    var ang=(i/count)*Math.PI*2 + (Math.random()-0.5)*0.16;
    var spd=maxR*(0.30 + Math.random()*0.92);
    var sh=(i%2===0?h1:h2) + (Math.random()-0.5)*0.14;
    sparks.push({
      x:ex, y:ey, px:ex, py:ey,
      vx:Math.cos(ang)*spd, vy:Math.sin(ang)*spd,
      hue:sh, size:1.6+Math.random()*3.0,
      twinkle:Math.random()*Math.PI*2
    });
  }
  explosions.push({
    x:ex, y:ey, age:0, dur:1.7, maxR:maxR,
    h1:h1, h2:h2, sparks:sparks,
    rings:[
      {delay:0.00, spd:1.05, hue:h1, w:6.0},
      {delay:0.07, spd:0.84, hue:h2, w:4.5},
      {delay:0.15, spd:0.64, hue:(h1+h2)*0.5, w:3.0}
    ]
  });
}

function distPointToSegSq(px,py,ax,ay,bx,by){
  var vx=bx-ax, vy=by-ay;
  var wx=px-ax, wy=py-ay;
  var lenSq=vx*vx+vy*vy;
  var u=lenSq>1e-6 ? Math.max(0,Math.min(1,(wx*vx+wy*vy)/lenSq)) : 0;
  var dx=px-(ax+u*vx), dy=py-(ay+u*vy);
  return dx*dx+dy*dy;
}

function checkHeadAgainstTrail(hx,hy,headHue,otherTrail,cx,cy,rx,ry,hitSq){
  var len=otherTrail.length;
  if(len<2)return false;
  var stride=2;
  var startIdx=Math.max(0,len-140);
  for(var i=startIdx;i<len-stride;i+=stride){
    var pA=otherTrail[i], pB=otherTrail[i+stride];
    var ax=cx+pA[0]*rx, ay=cy+pA[1]*ry;
    var bx=cx+pB[0]*rx, by=cy+pB[1]*ry;
    if(Math.abs(hx-ax)>32 && Math.abs(hx-bx)>32)continue;
    if(Math.abs(hy-ay)>32 && Math.abs(hy-by)>32)continue;
    if(distPointToSegSq(hx,hy,ax,ay,bx,by)<=hitSq){
      spawnExplosion(hx,hy,headHue,pA[2]);
      explosionCooldown=3.5;
      return true;
    }
  }
  return false;
}

function checkCollisions(newCount,cx,cy,rx,ry){
  if(!explosionEnabled || explosionCooldown>0 || trail1.length<12 || trail2.length<12)return;
  var p1=trail1[trail1.length-1], p2=trail2[trail2.length-1];
  var h1x=cx+p1[0]*rx, h1y=cy+p1[1]*ry;
  var h2x=cx+p2[0]*rx, h2y=cy+p2[1]*ry;
  var ddx=h1x-h2x, ddy=h1y-h2y;
  if(ddx*ddx+ddy*ddy<=22*22){
    spawnExplosion((h1x+h2x)*0.5,(h1y+h2y)*0.5,p1[2],p2[2]);
    explosionCooldown=3.5;
    return;
  }

  var hitSq=12*12;
  var start1=Math.max(0,trail1.length-newCount);
  var start2=Math.max(0,trail2.length-newCount);

  for(var i=start1;i<trail1.length;i++){
    var hx1=cx+trail1[i][0]*rx, hy1=cy+trail1[i][1]*ry;
    if(checkHeadAgainstTrail(hx1,hy1,trail1[i][2],trail2,cx,cy,rx,ry,hitSq))return;
  }
  for(var j=start2;j<trail2.length;j++){
    var hx2=cx+trail2[j][0]*rx, hy2=cy+trail2[j][1]*ry;
    if(checkHeadAgainstTrail(hx2,hy2,trail2[j][2],trail1,cx,cy,rx,ry,hitSq))return;
  }
}

function drawTrail(tr,curHue,cx,cy,rx,ry){
  var len=tr.length;
  if(len<3)return;
  var chunks=52;
  var step=Math.max(2,Math.floor(len/chunks));
  ctx.lineCap='round';
  ctx.lineJoin='round';

  for(var start=0;start<len-2;start+=step){
    var end=Math.min(len-2,start+step);
    var mid=Math.floor((start+end)*0.5);
    var age=(end+1)/len;
    var alpha=age*age;
    var col=hsv2rgb(tr[mid][2],0.92,1.0);
    var rgb='rgb('+col[0]+','+col[1]+','+col[2]+')';

    ctx.beginPath();
    var drawing=false;
    for(var i=start;i<=end;i++){
      if(tr[i][5]===0 || tr[i+1][5]===0){
        drawing=false;
        continue;
      }
      var xi=cx+tr[i][0]*rx, yi=cy+tr[i][1]*ry;
      var xn=cx+tr[i+1][0]*rx, yn=cy+tr[i+1][1]*ry;
      if(!drawing){
        ctx.moveTo((xi+xn)*0.5,(yi+yn)*0.5);
        drawing=true;
      }else{
        ctx.quadraticCurveTo(xi,yi,(xi+xn)*0.5,(yi+yn)*0.5);
      }
    }

    var wMul=tr[mid][3]||1;
    var gMul=(tr[mid][4]!==undefined)?tr[mid][4]:1;

    ctx.strokeStyle=rgb;
    if(gMul>0.01){
      ctx.globalAlpha=Math.min(1,alpha*0.22*gMul);
      ctx.lineWidth=8.0*(0.35+0.65*age)*wMul;
      ctx.stroke();
    }

    ctx.globalAlpha=alpha*0.96;
    ctx.lineWidth=2.5*(0.45+0.55*age)*wMul;
    ctx.stroke();
  }

  var last=tr[len-1];
  var hx=cx+last[0]*rx, hy=cy+last[1]*ry;
  var hc=hsv2rgb(curHue,0.55,1.0);
  var grad=ctx.createRadialGradient(hx,hy,0,hx,hy,16);
  grad.addColorStop(0,'rgba(255,255,255,0.95)');
  grad.addColorStop(0.35,'rgba('+hc[0]+','+hc[1]+','+hc[2]+',0.75)');
  grad.addColorStop(1,'rgba('+hc[0]+','+hc[1]+','+hc[2]+',0)');
  ctx.globalAlpha=1.0;
  ctx.fillStyle=grad;
  ctx.beginPath();
  ctx.arc(hx,hy,16,0,Math.PI*2);
  ctx.fill();
}

function drawExplosions(dt){
  if(explosions.length===0)return;
  ctx.save();
  ctx.globalCompositeOperation='lighter';
  var drag=Math.pow(0.958, dt*60);

  for(var e=explosions.length-1;e>=0;e--){
    var exp=explosions[e];
    exp.age+=dt;
    if(exp.age>=exp.dur){explosions.splice(e,1);continue;}
    var p=exp.age/exp.dur;

    if(exp.age<0.55){
      var fp=1.0-(exp.age/0.55);
      var fr=exp.maxR*0.48*(0.12+0.88*(exp.age/0.55));
      var fc=hsv2rgb(exp.h1,0.5,1.0);
      var fg=ctx.createRadialGradient(exp.x,exp.y,0,exp.x,exp.y,fr);
      fg.addColorStop(0,'rgba(255,255,255,'+(fp*0.6)+')');
      fg.addColorStop(0.3,'rgba('+fc[0]+','+fc[1]+','+fc[2]+','+(fp*0.35)+')');
      fg.addColorStop(1,'rgba(0,0,0,0)');
      ctx.globalAlpha=1.0;
      ctx.fillStyle=fg;
      ctx.beginPath();
      ctx.arc(exp.x,exp.y,fr,0,Math.PI*2);
      ctx.fill();
    }

    for(var r=0;r<exp.rings.length;r++){
      var rg=exp.rings[r];
      var rt=exp.age-rg.delay;
      if(rt<=0)continue;
      var rp=Math.min(1.0, rt/(exp.dur-rg.delay));
      var rad=exp.maxR*rg.spd*Math.pow(rp,0.72);
      var rAlpha=(1.0-rp)*(1.0-rp)*0.9;
      var rc=hsv2rgb(rg.hue,0.85,1.0);
      ctx.strokeStyle='rgba('+rc[0]+','+rc[1]+','+rc[2]+','+rAlpha+')';
      ctx.lineWidth=rg.w*(1.0-rp*0.65);
      ctx.beginPath();
      ctx.arc(exp.x,exp.y,rad,0,Math.PI*2);
      ctx.stroke();
    }

    var sAlpha=Math.pow(1.0-p,1.35);
    ctx.lineCap='round';
    for(var k=0;k<exp.sparks.length;k++){
      var sp=exp.sparks[k];
      sp.px=sp.x; sp.py=sp.y;
      sp.x+=sp.vx*dt; sp.y+=sp.vy*dt;
      sp.vx*=drag; sp.vy*=drag;
      var tw=0.7+0.3*Math.sin(exp.age*24+sp.twinkle);
      var sc=hsv2rgb(sp.hue+p*0.08,0.78,1.0);
      ctx.strokeStyle='rgba('+sc[0]+','+sc[1]+','+sc[2]+','+(sAlpha*tw)+')';
      ctx.lineWidth=sp.size*(1.0-p*0.45);
      ctx.beginPath();
      ctx.moveTo(sp.px,sp.py);
      ctx.lineTo(sp.x,sp.y);
      ctx.stroke();
    }
  }
  ctx.restore();
}

function frame(now){
  var dt=Math.min((now-lastNow)/1000.0, 0.05);
  if(dt<0)dt=0.016;
  lastNow=now;

  if(explosionCooldown>0)explosionCooldown=Math.max(0,explosionCooldown-dt);
  if(morph1<1.0)morph1=Math.min(1.0,morph1+dt/1.6);
  if(morph2<1.0)morph2=Math.min(1.0,morph2+dt/1.6);

  var steps=6, subDt=dt/steps;
  for(var s=0;s<steps;s++){
    var lay1=lerpLayout(cur1,prev1,morph1,0.047);
    var lay2=lerpLayout(cur2,prev2,morph2,-0.053);
    var dt1=subDt*cur1.speed*1.35;
    var dt2=subDt*cur2.speed*1.28;
    t1+=dt1;
    t2+=dt2;
    rot1+=dt1*lay1.rotRate;
    rot2+=dt2*lay2.rotRate;
    hue1=(hue1+subDt*cur1.hueSpeed)%1.0;
    hue2=(hue2+subDt*cur2.hueSpeed*1.12)%1.0;

    var pt1=evalDesktop1(t1,rot1);
    if(isFinite(pt1[0]) && isFinite(pt1[1])){
      var h1=(pt1[2]!==null)?pt1[2]:hue1;
      trail1.push([pt1[0],pt1[1],h1,pt1[3],pt1[4],pt1[5]]);
      if(trail1.length>MAX_TRAIL)trail1.shift();
    }

    var pt2=evalDesktop2(t2,rot2);
    if(isFinite(pt2[0]) && isFinite(pt2[1])){
      var h2=(pt2[2]!==null)?pt2[2]:hue2;
      trail2.push([pt2[0],pt2[1],h2,pt2[3],pt2[4],pt2[5]]);
      if(trail2.length>MAX_TRAIL)trail2.shift();
    }
  }

  ctx.fillStyle='#000';
  ctx.fillRect(0,0,W,H);

  var cx=W*0.5, cy=H*0.5, rx=W*0.49, ry=H*0.49;
  checkCollisions(steps,cx,cy,rx,ry);
  drawTrail(trail1,hue1,cx,cy,rx,ry);
  drawTrail(trail2,hue2,cx,cy,rx,ry);
  drawExplosions(dt);

  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);
</script>
</body></html>`

const overlayHTML = `<!DOCTYPE html>
<html><head><meta charset="utf-8">
<style>
  *{box-sizing:border-box;margin:0;padding:0;user-select:none}
  html,body{
    width:100%;height:100%;overflow:hidden;
    background:#0d101b;
    font-family:"Segoe UI",system-ui,-apple-system,sans-serif;
    color:#eef2ff;
  }
  .card{
    position:relative;
    width:100%;height:100%;
    padding:14px 18px 12px;
    background:linear-gradient(165deg,#151a2c 0%,#0b0d16 100%);
    display:flex;flex-direction:column;justify-content:space-between;
  }
  .accent-bar{
    position:absolute;top:0;left:0;right:0;height:2px;
    background:linear-gradient(90deg,#ff4d9d,#7c5cff,#2dd4bf,#38bdf8,#ff4d9d);
    background-size:200% 100%;
    animation:flow 4s linear infinite;
  }
  @keyframes flow{0%{background-position:0% 0}100%{background-position:200% 0}}
  .header{
    display:flex;align-items:center;justify-content:space-between;
    font-size:12px;color:rgba(215,225,250,0.8);
  }
  .brand{display:flex;align-items:center;gap:8px;font-weight:600;letter-spacing:0.2px}
  .dot{
    width:8px;height:8px;border-radius:50%;
    background:#7c5cff;
    box-shadow:0 0 10px #7c5cff,0 0 18px #38bdf8;
  }
  .kbd{
    font-size:11px;padding:2px 8px;border-radius:6px;
    background:rgba(255,255,255,0.07);
    border:1px solid rgba(255,255,255,0.12);
    color:rgba(220,230,255,0.85);
  }
  .input-row{
    display:flex;align-items:center;gap:8px;
  }
  input{
    flex:1;height:38px;
    padding:0 13px;
    border-radius:9px;
    border:1px solid rgba(145,175,255,0.24);
    background:rgba(255,255,255,0.055);
    color:#f8faff;
    font-size:14px;
    font-family:inherit;
    outline:none;
    transition:border-color 0.16s,background 0.16s,box-shadow 0.16s;
  }
  input::placeholder{color:rgba(180,195,225,0.45)}
  input:focus{
    border-color:rgba(120,170,255,0.8);
    background:rgba(255,255,255,0.09);
    box-shadow:0 0 0 3px rgba(108,140,255,0.2);
  }
  .btn{
    height:38px;padding:0 16px;
    border:none;border-radius:9px;
    background:linear-gradient(135deg,#6c5ce7,#3b82f6);
    color:#fff;font-size:13px;font-weight:600;font-family:inherit;
    cursor:pointer;flex-shrink:0;
    transition:filter 0.15s,transform 0.1s;
  }
  .btn:hover{filter:brightness(1.12)}
  .btn:active{transform:scale(0.97)}
  .chips{
    display:flex;align-items:center;justify-content:space-between;gap:6px;
  }
  .chip{
    flex:1;text-align:center;white-space:nowrap;
    font-size:11.5px;padding:4px 6px;border-radius:7px;
    background:rgba(255,255,255,0.055);
    border:1px solid rgba(255,255,255,0.1);
    color:rgba(225,234,255,0.85);
    cursor:pointer;
    transition:background 0.15s,border-color 0.15s,color 0.15s;
  }
  .chip:hover{
    background:rgba(124,92,255,0.26);
    border-color:rgba(140,175,255,0.55);
    color:#fff;
  }
  .footer{
    display:flex;justify-content:space-between;align-items:center;
    font-size:11px;color:rgba(185,200,230,0.5);
  }
</style>
</head><body>
<div class="card">
  <div class="accent-bar"></div>
  <div class="header">
    <div class="brand"><span class="dot"></span><span>Vibe Wallpaper</span></div>
    <span class="kbd">Alt + P</span>
  </div>
  <div class="input-row">
    <input id="prompt" type="text" placeholder="Введите узор (спираль, сердце, космос, любой текст)..." autocomplete="off" spellcheck="false"/>
    <button class="btn" id="apply">Применить</button>
  </div>
  <div class="chips" id="chips">
    <span class="chip" data-p="спираль">Спираль</span>
    <span class="chip" data-p="сердце">Сердце</span>
    <span class="chip" data-p="звезда">Звезда</span>
    <span class="chip" data-p="галактика">Космос</span>
    <span class="chip" data-p="волна">Волна</span>
    <span class="chip" data-p="атом">Атом</span>
    <span class="chip" data-p="цветок">Цветок</span>
  </div>
  <div class="footer">
    <span>Alt+S — свой язык узоров (.vibe)</span>
    <span>Enter — применить &nbsp;•&nbsp; Esc — скрыть</span>
  </div>
</div>
<script>
var inp=document.getElementById('prompt');
var btn=document.getElementById('apply');
function submit(val){
  var text=(val!==undefined?val:inp.value).trim();
  if(window.submitPrompt){window.submitPrompt(text);}
}
inp.addEventListener('keydown',function(e){
  if(e.key==='Enter'){e.preventDefault();submit();}
  else if(e.key==='Escape'){e.preventDefault();if(window.hideOverlay)window.hideOverlay();}
});
btn.addEventListener('click',function(){submit();});
document.getElementById('chips').addEventListener('click',function(e){
  var t=e.target.closest('.chip');
  if(!t)return;
  var p=t.getAttribute('data-p');
  inp.value=p;
  submit(p);
});
window.onOverlayShow=function(){
  setTimeout(function(){inp.focus();inp.select();},20);
};
</script>
</body></html>`

func createOverlayWebview(dataPath string) {
	sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCyScreen)

	overlayWeb = webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "VibeWallpaperPrompt",
			Width:  600,
			Height: 150,
		},
	})
	if overlayWeb == nil {
		logf("Overlay WebView2 creation failed")
		return
	}

	overlayHwnd = uintptr(overlayWeb.Window())
	procShowWindow.Call(overlayHwnd, swHide)

	style, _, _ := procGetWindowLongPtrW.Call(overlayHwnd, ^uintptr(15))
	style = (style &^ 0x00CF0000) | wsPopup | wsClipSiblings | wsClipChildren
	procSetWindowLongPtrW.Call(overlayHwnd, ^uintptr(15), style)

	ex, _, _ := procGetWindowLongPtrW.Call(overlayHwnd, ^uintptr(19))
	procSetWindowLongPtrW.Call(overlayHwnd, ^uintptr(19), ex|wsExLayered|wsExToolWindow|wsExTopMost)
	procSetLayeredWindowAttributes.Call(overlayHwnd, 0, 0, lwaAlpha)

	roundPref := uint32(dwmwcpRound)
	procDwmSetWindowAttribute.Call(overlayHwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&roundPref)), 4)
	borderColor := uint32(0x006A4236) // BGR: subtle indigo-blue border
	procDwmSetWindowAttribute.Call(overlayHwnd, dwmwaBorderColor, uintptr(unsafe.Pointer(&borderColor)), 4)

	dpi := uintptr(96)
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(overlayHwnd); d > 0 {
			dpi = d
		}
	}
	ow := int32(600 * dpi / 96)
	oh := int32(150 * dpi / 96)
	overlayTargetX = (int32(sw) - ow) / 2
	overlayTargetY = int32(float64(sh) * 0.22)
	procSetWindowPos.Call(
		overlayHwnd,
		hwndTopMost,
		uintptr(overlayTargetX),
		uintptr(overlayTargetY),
		uintptr(ow),
		uintptr(oh),
		swpNoActivate|swpFrameChanged,
	)

	_ = overlayWeb.Bind("submitPrompt", func(text string) {
		text = strings.TrimSpace(text)
		if text != "" {
			curSpec, curSpec2 = promptToDualPatterns(text)
			applyPatterns(curSpec, curSpec2)
		}
		hideOverlay()
	})
	_ = overlayWeb.Bind("hideOverlay", func() {
		hideOverlay()
	})

	overlayWeb.SetHtml(overlayHTML)
	logf("Overlay WebView2 ready hwnd=%#x", overlayHwnd)
}

const editorHTML = `<!DOCTYPE html>
<html><head><meta charset="utf-8">
<style>
  *{box-sizing:border-box;margin:0;padding:0}
  html,body{
    width:100%;height:100%;overflow:hidden;
    background:#0c0e17;color:#eef2ff;
    font-family:"Segoe UI",system-ui,-apple-system,sans-serif;
  }
  .wrap{
    position:relative;
    width:100%;height:100%;
    display:flex;flex-direction:column;
    background:linear-gradient(170deg,#141829 0%,#0b0d16 100%);
  }
  .accent{
    height:2px;width:100%;flex-shrink:0;
    background:linear-gradient(90deg,#ff4d9d,#7c5cff,#2dd4bf,#38bdf8,#ff4d9d);
    background-size:200% 100%;
    animation:flow 4s linear infinite;
  }
  @keyframes flow{0%{background-position:0% 0}100%{background-position:200% 0}}
  .topbar{
    display:flex;align-items:center;justify-content:space-between;
    padding:10px 16px;
    border-bottom:1px solid rgba(145,175,255,0.12);
    user-select:none;
  }
  .title{display:flex;align-items:center;gap:9px;font-size:13px;font-weight:600}
  .dot{
    width:8px;height:8px;border-radius:50%;
    background:#2dd4bf;box-shadow:0 0 10px #2dd4bf;
  }
  .badge{
    font-size:11px;padding:2px 8px;border-radius:6px;
    background:rgba(255,255,255,0.06);border:1px solid rgba(255,255,255,0.12);
    color:rgba(215,225,250,0.8);font-weight:400;
  }
  .actions{display:flex;align-items:center;gap:8px}
  .btn{
    height:30px;padding:0 12px;border-radius:7px;border:1px solid rgba(255,255,255,0.14);
    background:rgba(255,255,255,0.06);color:#e5ecff;
    font-size:12px;font-family:inherit;cursor:pointer;
    transition:background 0.15s,filter 0.15s;
  }
  .btn:hover{background:rgba(255,255,255,0.12)}
  .btn-primary{
    border:none;background:linear-gradient(135deg,#6c5ce7,#3b82f6);
    color:#fff;font-weight:600;
  }
  .btn-primary:hover{filter:brightness(1.12);background:linear-gradient(135deg,#6c5ce7,#3b82f6)}
  .editor-box{flex:1;padding:10px 14px;display:flex}
  textarea{
    width:100%;height:100%;resize:none;
    padding:12px 14px;border-radius:10px;
    border:1px solid rgba(145,175,255,0.18);
    background:rgba(6,8,14,0.82);
    color:#e6edf7;
    font-family:"Cascadia Code","Consolas","Courier New",monospace;
    font-size:13px;line-height:1.5;tab-size:2;
    outline:none;
  }
  textarea:focus{border-color:rgba(120,170,255,0.65)}
  .statusbar{
    display:flex;align-items:center;justify-content:space-between;
    padding:8px 16px 10px;font-size:11.5px;
    border-top:1px solid rgba(145,175,255,0.1);
    color:rgba(195,210,240,0.7);
    user-select:none;
  }
  .ok{color:#34d399}
  .err{color:#fb7185}
  .hint{color:rgba(185,200,230,0.48)}
</style>
</head><body>
<div class="wrap">
  <div class="accent"></div>
  <div class="topbar">
    <div class="title">
      <span class="dot"></span>
      <span>Редактор узоров (.vibe)</span>
      <span class="badge">Alt + S</span>
    </div>
    <div class="actions">
      <button class="btn" id="resetBtn">Сбросить</button>
      <button class="btn btn-primary" id="saveBtn">Применить (Ctrl+S)</button>
      <button class="btn" id="closeBtn">✕</button>
    </div>
  </div>
  <div class="editor-box">
    <textarea id="code" spellcheck="false"></textarea>
  </div>
  <div class="statusbar">
    <span id="status">Готово • fn, if/else, for, repeat, hue, width, glow, pen</span>
    <span class="hint">Ctrl+S — применить &nbsp;•&nbsp; Esc — закрыть</span>
  </div>
</div>
<script>
var ed=document.getElementById('code');
var st=document.getElementById('status');
function setStatus(msg,cls){st.textContent=msg;st.className=cls||'';}
function doSave(){
  if(!window.saveAndApply)return;
  window.saveAndApply(ed.value).then(function(res){
    if(res && res.indexOf('ERR:')===0){
      setStatus('Ошибка: '+res.slice(4),'err');
    }else if(res && res.indexOf('OK:')===0){
      setStatus('Применено (своих узоров: '+res.slice(3)+')','ok');
    }
  });
}
document.getElementById('saveBtn').addEventListener('click',doSave);
document.getElementById('closeBtn').addEventListener('click',function(){if(window.closeEditor)window.closeEditor();});
document.getElementById('resetBtn').addEventListener('click',function(){
  if(!window.resetEditorConfig)return;
  window.resetEditorConfig().then(function(txt){
    ed.value=txt;
    setStatus('Сброшено к шаблону по умолчанию','ok');
  });
});
ed.addEventListener('keydown',function(e){
  if((e.ctrlKey||e.metaKey) && (e.key==='s'||e.key==='S'||e.key==='ы'||e.key==='Ы'||e.key==='Enter')){
    e.preventDefault();doSave();return;
  }
  if(e.key==='Escape'){
    e.preventDefault();if(window.closeEditor)window.closeEditor();return;
  }
  if(e.key==='Tab'){
    e.preventDefault();
    var start=ed.selectionStart, end=ed.selectionEnd;
    ed.value=ed.value.substring(0,start)+'  '+ed.value.substring(end);
    ed.selectionStart=ed.selectionEnd=start+2;
  }
});
window.setEditorCode=function(txt){ed.value=txt;};
window.focusEditor=function(){setTimeout(function(){ed.focus();},25);};
</script>
</body></html>`

func createEditorWebview(dataPath string) {
	sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCyScreen)

	editorWeb = webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "VibeWallpaperEditor",
			Width:  780,
			Height: 560,
		},
	})
	if editorWeb == nil {
		logf("Editor WebView2 creation failed")
		return
	}

	editorHwnd = uintptr(editorWeb.Window())
	procShowWindow.Call(editorHwnd, swHide)

	style, _, _ := procGetWindowLongPtrW.Call(editorHwnd, ^uintptr(15))
	style = (style &^ 0x00CF0000) | wsPopup | wsClipSiblings | wsClipChildren
	procSetWindowLongPtrW.Call(editorHwnd, ^uintptr(15), style)

	ex, _, _ := procGetWindowLongPtrW.Call(editorHwnd, ^uintptr(19))
	procSetWindowLongPtrW.Call(editorHwnd, ^uintptr(19), ex|wsExToolWindow|wsExTopMost)

	roundPref := uint32(dwmwcpRound)
	procDwmSetWindowAttribute.Call(editorHwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&roundPref)), 4)
	borderColor := uint32(0x006A4236)
	procDwmSetWindowAttribute.Call(editorHwnd, dwmwaBorderColor, uintptr(unsafe.Pointer(&borderColor)), 4)

	dpi := uintptr(96)
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(editorHwnd); d > 0 {
			dpi = d
		}
	}
	ew := int32(780 * dpi / 96)
	eh := int32(560 * dpi / 96)
	exPos := (int32(sw) - ew) / 2
	eyPos := (int32(sh) - eh) / 2
	procSetWindowPos.Call(
		editorHwnd,
		hwndTopMost,
		uintptr(exPos),
		uintptr(eyPos),
		uintptr(ew),
		uintptr(eh),
		swpNoActivate|swpFrameChanged,
	)

	_ = editorWeb.Bind("saveAndApply", func(code string) string {
		if configPath == "" {
			configPath = ensureDefaultConfig()
		}
		if err := os.WriteFile(configPath, []byte(code), 0644); err != nil {
			return "ERR:" + err.Error()
		}
		cfg, err := loadVibeConfig(configPath)
		if err != nil {
			return "ERR:" + err.Error()
		}
		reloadConfigIfChanged(true)
		return "OK:" + strconv.Itoa(len(cfg.Patterns))
	})
	_ = editorWeb.Bind("resetEditorConfig", func() string {
		if configPath == "" {
			configPath = ensureDefaultConfig()
		}
		_ = os.WriteFile(configPath, []byte(defaultVibeConfig), 0644)
		reloadConfigIfChanged(true)
		return defaultVibeConfig
	})
	_ = editorWeb.Bind("closeEditor", func() {
		if editorHwnd != 0 {
			procShowWindow.Call(editorHwnd, swHide)
		}
	})

	editorWeb.SetHtml(editorHTML)
	logf("Editor WebView2 ready hwnd=%#x", editorHwnd)
}

func makeHTML(s1, s2 patternSpec) string {
	b1, _ := json.Marshal(s1)
	b2, _ := json.Marshal(s2)
	html := strings.Replace(htmlTemplate, "__SPEC1__", string(b1), 1)
	return strings.Replace(html, "__SPEC2__", string(b2), 1)
}

func createWallpaperWebview() {
	dataPath := filepath.Join(os.Getenv("LOCALAPPDATA"), "VibeWallpaper", "WebView2")
	if os.Getenv("LOCALAPPDATA") == "" {
		dataPath = filepath.Join(os.TempDir(), "vibe-wallpaper-webview2")
	}
	os.MkdirAll(dataPath, 0755)

	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS",
		"--autoplay-policy=no-user-gesture-required "+
			"--disable-features=CalculateNativeWinOcclusion "+
			"--disable-backgrounding-occluded-windows "+
			"--disable-renderer-backgrounding "+
			"--disable-background-timer-throttling")

	vx, _, _ := procGetSystemMetrics.Call(smXVirtual)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtual)
	w, _, _ := procGetSystemMetrics.Call(smCxVirtual)
	h, _, _ := procGetSystemMetrics.Call(smCyVirtual)
	_ = vx
	_ = vy

	wallpaperWeb = webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "VibeWallpaper",
			Width:  uint(w),
			Height: uint(h),
		},
	})
	if wallpaperWeb == nil {
		logf("WebView2 creation failed")
		return
	}

	wallpaperHwnd = uintptr(wallpaperWeb.Window())
	procShowWindow.Call(wallpaperHwnd, swHide)

	// Borderless overlapped window. It must stay overlapped (neither WS_POPUP
	// nor WS_CHILD) so DWM composites its DirectComposition content below the
	// desktop icons on the raised desktop.
	style, _, _ := procGetWindowLongPtrW.Call(wallpaperHwnd, ^uintptr(15))
	style = (style &^ 0x00CF0000) | wsVisible | wsClipSiblings | wsClipChildren
	procSetWindowLongPtrW.Call(wallpaperHwnd, ^uintptr(15), style)

	ex, _, _ := procGetWindowLongPtrW.Call(wallpaperHwnd, ^uintptr(19))
	procSetWindowLongPtrW.Call(wallpaperHwnd, ^uintptr(19), ex|wsExLayered|wsExToolWindow|wsExControlParent)
	procSetLayeredWindowAttributes.Call(wallpaperHwnd, 0, 255, lwaAlpha)

	if os.Getenv("VIBE_WALLPAPER_PREVIEW") == "1" {
		previewMode = true
		procSetWindowPos.Call(wallpaperHwnd, 0, 40, 40, 1200, 700, swpNoZOrder|swpShowWindow)
		wallpaperWeb.SetHtml(makeHTML(curSpec, curSpec2))
		logf("Preview mode: windowed, not attached to desktop")
		return
	}

	placeWallpaperWindow()
	wallpaperWeb.SetHtml(makeHTML(curSpec, curSpec2))
	logf("WebView2 wallpaper ready")
}

func main() {
	// Per-Monitor DPI v2 (-4) for crisp rendering on high-DPI displays.
	if procSetDpiAwarenessContext.Find() == nil {
		procSetDpiAwarenessContext.Call(^uintptr(3))
	} else if procSetProcessDpiAware.Find() == nil {
		procSetProcessDpiAware.Call()
	}

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("VibeWallpaperMsg")
	title, _ := syscall.UTF16PtrFromString("VibeWallpaper")

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// Hidden message-only style window: tray icon, hotkey, timers.
	msgHwnd, _, _ = procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	logf("Startup: virtual screen prepared")

	configPath = ensureDefaultConfig()
	reloadConfigIfChanged(true)

	createWallpaperWebview()

	dataPath := filepath.Join(os.Getenv("LOCALAPPDATA"), "VibeWallpaper", "WebView2")
	if os.Getenv("LOCALAPPDATA") == "" {
		dataPath = filepath.Join(os.TempDir(), "vibe-wallpaper-webview2")
	}
	createOverlayWebview(dataPath)
	createEditorWebview(dataPath)
	logf("hwnds msg=%#x overlay=%#x editor=%#x", msgHwnd, overlayHwnd, editorHwnd)

	addTrayIcon(msgHwnd)
	hkRet, _, hkErr := procRegisterHotKey.Call(msgHwnd, 1, modAlt|modNoRepeat, vkP)
	hkRet2, _, hkErr2 := procRegisterHotKey.Call(msgHwnd, 2, modAlt|modNoRepeat, vkS)
	logf("RegisterHotKey Alt+P ret=%d err=%v | Alt+S ret=%d err=%v", hkRet, hkErr, hkRet2, hkErr2)
	procSetTimer.Call(msgHwnd, 2, 16, 0)   // overlay slide + fade
	procSetTimer.Call(msgHwnd, 3, 5000, 0) // wallpaper re-attach watchdog
	procSetTimer.Call(msgHwnd, 5, 800, 0)  // live config reload
	if previewMode {
		procSetTimer.Call(msgHwnd, 4, 3000, 0)
	}

	if wallpaperWeb == nil {
		logf("No WebView2, exiting")
		return
	}
	reloadConfigIfChanged(true)
	wallpaperWeb.Run()

	if overlayWeb != nil {
		overlayWeb.Destroy()
	}
	if editorWeb != nil {
		editorWeb.Destroy()
	}
	removeTrayIcon(msgHwnd)
	procUnregisterHotKey.Call(msgHwnd, 1)
	procUnregisterHotKey.Call(msgHwnd, 2)
}
