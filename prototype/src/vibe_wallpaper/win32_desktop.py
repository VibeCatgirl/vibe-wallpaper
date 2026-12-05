"""Windows desktop (WorkerW) attachment and layout-independent global hotkey."""

from __future__ import annotations

import ctypes
import ctypes.wintypes
import logging
from collections.abc import Callable

from PySide6.QtCore import QAbstractNativeEventFilter

logger = logging.getLogger(__name__)

# Win32 constants
WM_HOTKEY = 0x0312
MOD_ALT = 0x0001
MOD_NOREPEAT = 0x4000
VK_P = 0x50  # Virtual-key 'P' — works on EN, RU ('З'), and all layouts

SM_XVIRTUALSCREEN = 76
SM_YVIRTUALSCREEN = 77
SM_CXVIRTUALSCREEN = 78
SM_CYVIRTUALSCREEN = 79

SWP_NOZORDER = 0x0004
SWP_NOACTIVATE = 0x0010
SWP_SHOWWINDOW = 0x0040
HWND_BOTTOM = 1

GWL_STYLE = -16
GWL_EXSTYLE = -20
WS_CHILD = 0x40000000
WS_POPUP = 0x80000000
WS_EX_TOOLWINDOW = 0x00000080
WS_EX_NOACTIVATE = 0x08000000

user32 = ctypes.windll.user32

WNDENUMPROC = ctypes.WINFUNCTYPE(
    ctypes.wintypes.BOOL,
    ctypes.wintypes.HWND,
    ctypes.wintypes.LPARAM,
)


def get_virtual_screen_rect() -> tuple[int, int, int, int]:
    """Return (x, y, width, height) covering all connected monitors."""
    x = user32.GetSystemMetrics(SM_XVIRTUALSCREEN)
    y = user32.GetSystemMetrics(SM_YVIRTUALSCREEN)
    w = user32.GetSystemMetrics(SM_CXVIRTUALSCREEN)
    h = user32.GetSystemMetrics(SM_CYVIRTUALSCREEN)
    return x, y, w, h


def _find_workerw() -> int | None:
    """Spawn and locate the WorkerW window behind desktop icons."""
    progman = user32.FindWindowW("Progman", None)
    if not progman:
        return None

    result = ctypes.c_ulong(0)
    user32.SendMessageTimeoutW(
        progman,
        0x052C,
        0,
        0,
        0x0000,
        1000,
        ctypes.byref(result),
    )

    workerw_hwnd: list[int] = []

    def enum_windows_proc(hwnd: int, _lparam: int) -> bool:
        shell_view = user32.FindWindowExW(hwnd, 0, "SHELLDLL_DefView", None)
        if shell_view:
            next_worker = user32.FindWindowExW(0, hwnd, "WorkerW", None)
            if next_worker:
                workerw_hwnd.append(next_worker)
                return False
        return True

    user32.EnumWindows(WNDENUMPROC(enum_windows_proc), 0)
    return workerw_hwnd[0] if workerw_hwnd else None


def attach_to_desktop(hwnd: int) -> bool:
    """Attach a window handle to the Windows desktop WorkerW/Progman layer."""
    target = _find_workerw() or user32.FindWindowW("Progman", None)
    if not target:
        logger.warning("Could not locate WorkerW or Progman; sending window to bottom.")
        user32.SetWindowPos(hwnd, HWND_BOTTOM, 0, 0, 0, 0, 0x0001 | 0x0002 | SWP_NOACTIVATE)
        return False

    user32.SetParent(hwnd, target)
    x, y, w, h = get_virtual_screen_rect()
    user32.SetWindowPos(hwnd, HWND_BOTTOM, 0, 0, w, h, SWP_NOACTIVATE | SWP_SHOWWINDOW)
    logger.info("Attached to desktop (%#x) with size %dx%d at (%d, %d)", target, w, h, x, y)
    return True


class GlobalHotkeyFilter(QAbstractNativeEventFilter):
    """Native event filter for layout-independent Alt+P global hotkey."""

    def __init__(self, on_trigger: Callable[[], None], hotkey_id: int = 1) -> None:
        super().__init__()
        self._on_trigger = on_trigger
        self._hotkey_id = hotkey_id
        self._registered = False

    def register(self) -> bool:
        """Register Alt+P globally using VK_P (0x50)."""
        if self._registered:
            return True
        ok = bool(user32.RegisterHotKey(None, self._hotkey_id, MOD_ALT | MOD_NOREPEAT, VK_P))
        if ok:
            self._registered = True
            logger.info("Registered global hotkey Alt+P (VK_P=0x50).")
        else:
            logger.error("Failed to register global hotkey Alt+P.")
        return ok

    def unregister(self) -> None:
        """Unregister the global hotkey."""
        if self._registered:
            user32.UnregisterHotKey(None, self._hotkey_id)
            self._registered = False

    def nativeEventFilter(self, event_type: bytes, message: int) -> tuple[bool, int]:
        """Handle WM_HOTKEY messages from Windows."""
        if event_type == b"windows_generic_MSG":
            msg = ctypes.wintypes.MSG.from_address(int(message))
            if msg.message == WM_HOTKEY and msg.wParam == self._hotkey_id:
                self._on_trigger()
                return True, 0
        return False, 0
