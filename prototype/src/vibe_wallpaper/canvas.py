"""High-FPS RGB line wallpaper canvas with glowing trail and seamless morphing."""

from __future__ import annotations

import time
from collections import deque

from PySide6.QtCore import Qt, QTimer
from PySide6.QtGui import QColor, QPainter, QPaintEvent, QPen
from PySide6.QtWidgets import QWidget

from vibe_wallpaper.patterns import PatternSpec, evaluate_pattern, prompt_to_pattern


def _smoothstep(u: float) -> float:
    u = max(0.0, min(1.0, u))
    return u * u * (3.0 - 2.0 * u)


class WallpaperCanvas(QWidget):
    """Black-background widget rendering a continuous, glowing RGB line."""

    def __init__(self, max_trail: int = 1400, parent: QWidget | None = None) -> None:
        super().__init__(parent)
        self.setAttribute(Qt.WidgetAttribute.WA_OpaquePaintEvent, True)
        self.setWindowFlags(
            Qt.WindowType.FramelessWindowHint | Qt.WindowType.WindowDoesNotAcceptFocus
        )

        self._spec: PatternSpec = prompt_to_pattern("default")
        self._prev_spec: PatternSpec | None = None
        self._morph_progress: float = 1.0
        self._morph_duration: float = 1.6

        self._t: float = 0.0
        self._hue: float = 0.0
        self._last_time: float = time.perf_counter()
        self._paused: bool = False

        # Each item: (nx1, ny1, nx2, ny2, hue) in normalized [-1, 1] space
        self._trail: deque[tuple[float, float, float, float, float]] = deque(maxlen=max_trail)
        self._last_pos: tuple[float, float] | None = None

        self._timer = QTimer(self)
        self._timer.setTimerType(Qt.TimerType.PreciseTimer)
        self._timer.timeout.connect(self._on_tick)
        self._timer.start(16)  # ~60 FPS

    def set_pattern(self, spec: PatternSpec) -> None:
        """Seamlessly transition to a new pattern without clearing the trail."""
        self._prev_spec = self._spec
        self._spec = spec
        self._morph_progress = 0.0

    def set_paused(self, paused: bool) -> None:
        """Pause or resume animation."""
        self._paused = paused
        if not paused:
            self._last_time = time.perf_counter()

    def is_paused(self) -> bool:
        """Return whether the animation is currently paused."""
        return self._paused

    def clear_trail(self) -> None:
        """Clear the existing line trail."""
        self._trail.clear()
        self._last_pos = None
        self.update()

    def _current_normalized_pos(self, t: float) -> tuple[float, float]:
        nx, ny = evaluate_pattern(self._spec, t)
        if self._prev_spec is not None and self._morph_progress < 1.0:
            px, py = evaluate_pattern(self._prev_spec, t)
            blend = _smoothstep(self._morph_progress)
            nx = px + (nx - px) * blend
            ny = py + (ny - py) * blend
        return nx, ny

    def _on_tick(self) -> None:
        now = time.perf_counter()
        dt = min(now - self._last_time, 0.05)
        self._last_time = now

        if self._paused:
            return

        if self._morph_progress < 1.0:
            self._morph_progress = min(1.0, self._morph_progress + dt / self._morph_duration)

        # Sub-step for smooth curves at high angular speeds
        steps = 3
        sub_dt = dt / steps
        for _ in range(steps):
            self._t += sub_dt * self._spec.speed
            self._hue = (self._hue + sub_dt * self._spec.hue_speed) % 1.0
            nx, ny = self._current_normalized_pos(self._t)
            if self._last_pos is not None:
                self._trail.append((self._last_pos[0], self._last_pos[1], nx, ny, self._hue))
            self._last_pos = (nx, ny)

        self.update()

    def paintEvent(self, _event: QPaintEvent) -> None:
        painter = QPainter(self)
        painter.setRenderHint(QPainter.RenderHint.Antialiasing, True)

        w = self.width()
        h = self.height()
        painter.fillRect(0, 0, w, h, Qt.GlobalColor.black)

        if not self._trail:
            return

        cx = w * 0.5
        cy = h * 0.5
        rx = w * 0.46
        ry = h * 0.46

        total = len(self._trail)
        glow_pen = QPen()
        glow_pen.setCapStyle(Qt.PenCapStyle.RoundCap)
        core_pen = QPen()
        core_pen.setCapStyle(Qt.PenCapStyle.RoundCap)

        for idx, (nx1, ny1, nx2, ny2, hue) in enumerate(self._trail):
            age = (idx + 1) / total  # 0 (oldest) -> 1 (newest)
            alpha_factor = age * age

            x1 = cx + nx1 * rx
            y1 = cy + ny1 * ry
            x2 = cx + nx2 * rx
            y2 = cy + ny2 * ry

            # Outer soft RGB glow
            glow_color = QColor.fromHsvF(hue, 0.95, 1.0, alpha_factor * 0.22)
            glow_pen.setColor(glow_color)
            glow_pen.setWidthF(7.5 * (0.4 + 0.6 * age))
            painter.setPen(glow_pen)
            painter.drawLine(int(x1), int(y1), int(x2), int(y2))

            # Crisp inner RGB core
            core_color = QColor.fromHsvF(hue, 0.85, 1.0, alpha_factor * 0.95)
            core_pen.setColor(core_color)
            core_pen.setWidthF(2.4 * (0.5 + 0.5 * age))
            painter.setPen(core_pen)
            painter.drawLine(int(x1), int(y1), int(x2), int(y2))

        # Bright glowing head
        if self._last_pos is not None:
            hx = cx + self._last_pos[0] * rx
            hy = cy + self._last_pos[1] * ry
            head_color = QColor.fromHsvF(self._hue, 0.5, 1.0, 0.95)
            painter.setPen(Qt.PenStyle.NoPen)
            painter.setBrush(head_color)
            painter.drawEllipse(int(hx - 4), int(hy - 4), 8, 8)
