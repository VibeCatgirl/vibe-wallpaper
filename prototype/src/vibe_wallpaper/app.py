"""Main application coordinator, system tray, and lifecycle management."""

from __future__ import annotations

import argparse
import logging
import sys
import threading
from pathlib import Path

from PySide6.QtCore import QObject, Qt, Signal
from PySide6.QtGui import QAction, QColor, QIcon, QPainter, QPixmap
from PySide6.QtWidgets import QApplication, QMenu, QSystemTrayIcon

from vibe_wallpaper.canvas import WallpaperCanvas
from vibe_wallpaper.llm_client import is_llm_enabled_by_env, resolve_pattern_with_local_llm
from vibe_wallpaper.overlay import PromptOverlay
from vibe_wallpaper.patterns import PatternSpec
from vibe_wallpaper.win32_desktop import GlobalHotkeyFilter, attach_to_desktop, get_virtual_screen_rect

logger = logging.getLogger(__name__)


def _get_asset_path(filename: str) -> Path:
    base = Path(getattr(sys, "_MEIPASS", Path(__file__).resolve().parents[2]))
    return base / "assets" / filename


def _load_app_icon() -> QIcon:
    icon_path = _get_asset_path("icon.ico")
    if icon_path.exists():
        return QIcon(str(icon_path))

    pixmap = QPixmap(64, 64)
    pixmap.fill(Qt.GlobalColor.transparent)
    painter = QPainter(pixmap)
    painter.setRenderHint(QPainter.RenderHint.Antialiasing, True)
    painter.setBrush(QColor(15, 15, 22))
    painter.setPen(QColor(110, 170, 255))
    painter.drawRoundedRect(4, 4, 56, 56, 14, 14)
    painter.setPen(QColor(255, 90, 180))
    painter.drawEllipse(18, 18, 28, 28)
    painter.end()
    return QIcon(pixmap)


def run(argv: list[str] | None = None) -> int:
    """Run the Vibe Wallpaper application."""
    parser = argparse.ArgumentParser(description="Vibe Wallpaper — RGB live wallpaper for Windows")
    parser.add_argument(
        "--windowed",
        action="store_true",
        help="Run in a standalone window instead of attaching to the desktop",
    )
    args = parser.parse_args(argv)

    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s [%(levelname)s] %(name)s: %(message)s",
    )

    app = QApplication(sys.argv if argv is None else ["vibe-wallpaper", *argv])
    app.setQuitOnLastWindowClosed(False)
    app.setApplicationName("Vibe Wallpaper")

    app_icon = _load_app_icon()
    app.setWindowIcon(app_icon)

    canvas = WallpaperCanvas()
    canvas.setWindowIcon(app_icon)
    if args.windowed:
        canvas.resize(1280, 720)
        canvas.show()
    else:
        _, _, w, h = get_virtual_screen_rect()
        canvas.resize(w, h)
        canvas.show()
        attach_to_desktop(int(canvas.winId()))

    overlay = PromptOverlay()
    overlay.setWindowIcon(app_icon)

    class _PatternBridge(QObject):
        ready = Signal(object)

    bridge = _PatternBridge()
    bridge.ready.connect(lambda spec: canvas.set_pattern(spec))

    llm_enabled = is_llm_enabled_by_env()

    def _on_prompt(text: str) -> None:
        threading.Thread(
            target=lambda: bridge.ready.emit(resolve_pattern_with_local_llm(text, enabled=llm_enabled)),
            daemon=True,
        ).start()

    overlay.prompt_submitted.connect(_on_prompt)

    hotkey_filter = GlobalHotkeyFilter(on_trigger=overlay.toggle)
    app.installNativeEventFilter(hotkey_filter)
    hotkey_filter.register()

    tray = QSystemTrayIcon(app_icon, app)
    tray.setToolTip("Vibe Wallpaper (Alt+P)")

    menu = QMenu()
    action_prompt = QAction("Ввести узор (Alt+P)", menu)
    action_prompt.triggered.connect(overlay.show_animated)

    action_pause = QAction("Пауза", menu)
    action_pause.setCheckable(True)
    action_pause.triggered.connect(canvas.set_paused)

    action_clear = QAction("Очистить след", menu)
    action_clear.triggered.connect(canvas.clear_trail)

    action_llm = QAction("Локальная нейросеть (LLM)", menu)
    action_llm.setCheckable(True)
    action_llm.setChecked(llm_enabled)

    def _toggle_llm(checked: bool) -> None:
        nonlocal llm_enabled
        llm_enabled = checked

    action_llm.triggered.connect(_toggle_llm)

    action_quit = QAction("Выход", menu)
    action_quit.triggered.connect(app.quit)

    menu.addAction(action_prompt)
    menu.addAction(action_pause)
    menu.addAction(action_clear)
    menu.addAction(action_llm)
    menu.addSeparator()
    menu.addAction(action_quit)

    tray.setContextMenu(menu)
    tray.show()

    app.aboutToQuit.connect(hotkey_filter.unregister)
    return app.exec()
