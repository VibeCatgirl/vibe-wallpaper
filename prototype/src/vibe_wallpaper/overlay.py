"""Animated glassmorphic prompt overlay triggered by Alt+P."""

from __future__ import annotations

from PySide6.QtCore import (
    QEasingCurve,
    QParallelAnimationGroup,
    QPoint,
    QPropertyAnimation,
    Qt,
    Signal,
)
from PySide6.QtGui import QColor, QGuiApplication, QKeyEvent, QPainter, QPen
from PySide6.QtWidgets import QGraphicsDropShadowEffect, QLabel, QLineEdit, QVBoxLayout, QWidget


class PromptOverlay(QWidget):
    """Floating, animated input overlay for entering live wallpaper prompts."""

    prompt_submitted = Signal(str)

    def __init__(self, parent: QWidget | None = None) -> None:
        super().__init__(parent)
        self.setWindowFlags(
            Qt.WindowType.FramelessWindowHint
            | Qt.WindowType.Tool
        )
        self.setAttribute(Qt.WidgetAttribute.WA_TranslucentBackground, True)
        self.setFixedSize(560, 108)

        self._anim_group: QParallelAnimationGroup | None = None
        self._is_hiding = False

        self._setup_ui()

    def _setup_ui(self) -> None:
        layout = QVBoxLayout(self)
        layout.setContentsMargins(20, 16, 20, 14)
        layout.setSpacing(6)

        self._input = QLineEdit(self)
        self._input.setPlaceholderText("Введите узор (спираль, сердце, galaxy, любой текст)...")
        self._input.setStyleSheet(
            """
            QLineEdit {
                background: rgba(255, 255, 255, 14);
                color: #F5F7FA;
                border: 1px solid rgba(255, 255, 255, 35);
                border-radius: 10px;
                padding: 10px 14px;
                font-family: "Segoe UI", sans-serif;
                font-size: 15px;
                selection-background-color: #6C5CE7;
            }
            QLineEdit:focus {
                border: 1px solid rgba(130, 170, 255, 190);
                background: rgba(255, 255, 255, 20);
            }
            """
        )
        self._input.returnPressed.connect(self._on_submit)

        hint = QLabel("Enter — применить узор   •   Esc / Alt+P — скрыть", self)
        hint.setAlignment(Qt.AlignmentFlag.AlignRight)
        hint.setStyleSheet(
            """
            QLabel {
                color: rgba(210, 220, 235, 140);
                font-family: "Segoe UI", sans-serif;
                font-size: 11px;
                padding-right: 4px;
            }
            """
        )

        layout.addWidget(self._input)
        layout.addWidget(hint)

        shadow = QGraphicsDropShadowEffect(self)
        shadow.setBlurRadius(32)
        shadow.setOffset(0, 10)
        shadow.setColor(QColor(0, 0, 0, 180))
        self.setGraphicsEffect(shadow)

    def _target_pos(self) -> QPoint:
        screen = QGuiApplication.primaryScreen()
        geo = screen.availableGeometry() if screen else QGuiApplication.screens()[0].geometry()
        x = geo.x() + (geo.width() - self.width()) // 2
        y = geo.y() + int(geo.height() * 0.22)
        return QPoint(x, y)

    def toggle(self) -> None:
        """Show or hide the overlay with animation."""
        if self.isVisible() and not self._is_hiding:
            self.hide_animated()
        else:
            self.show_animated()

    def show_animated(self) -> None:
        """Fade and slide the overlay in."""
        if self._anim_group:
            self._anim_group.stop()
        self._is_hiding = False

        target = self._target_pos()
        start = QPoint(target.x(), target.y() + 24)

        self.move(start)
        self.setWindowOpacity(0.0)
        self.show()
        self.raise_()
        self.activateWindow()
        self._input.setFocus(Qt.FocusReason.ActiveWindowFocusReason)
        self._input.selectAll()

        fade = QPropertyAnimation(self, b"windowOpacity")
        fade.setDuration(220)
        fade.setStartValue(0.0)
        fade.setEndValue(1.0)
        fade.setEasingCurve(QEasingCurve.Type.OutCubic)

        slide = QPropertyAnimation(self, b"pos")
        slide.setDuration(240)
        slide.setStartValue(start)
        slide.setEndValue(target)
        slide.setEasingCurve(QEasingCurve.Type.OutCubic)

        group = QParallelAnimationGroup(self)
        group.addAnimation(fade)
        group.addAnimation(slide)
        self._anim_group = group
        group.start()

    def hide_animated(self) -> None:
        """Fade and slide the overlay out."""
        if not self.isVisible() or self._is_hiding:
            return
        if self._anim_group:
            self._anim_group.stop()
        self._is_hiding = True

        start = self.pos()
        end = QPoint(start.x(), start.y() + 18)

        fade = QPropertyAnimation(self, b"windowOpacity")
        fade.setDuration(180)
        fade.setStartValue(self.windowOpacity())
        fade.setEndValue(0.0)
        fade.setEasingCurve(QEasingCurve.Type.InCubic)

        slide = QPropertyAnimation(self, b"pos")
        slide.setDuration(180)
        slide.setStartValue(start)
        slide.setEndValue(end)
        slide.setEasingCurve(QEasingCurve.Type.InCubic)

        group = QParallelAnimationGroup(self)
        group.addAnimation(fade)
        group.addAnimation(slide)
        group.finished.connect(self._on_hide_finished)
        self._anim_group = group
        group.start()

    def _on_hide_finished(self) -> None:
        self._is_hiding = False
        self.hide()

    def _on_submit(self) -> None:
        text = self._input.text().strip()
        if text:
            self.prompt_submitted.emit(text)
        self.hide_animated()

    def keyPressEvent(self, event: QKeyEvent) -> None:
        if event.key() == Qt.Key.Key_Escape:
            self.hide_animated()
            return
        super().keyPressEvent(event)

    def paintEvent(self, _event) -> None:
        painter = QPainter(self)
        painter.setRenderHint(QPainter.RenderHint.Antialiasing, True)

        rect = self.rect().adjusted(4, 4, -4, -4)
        painter.setBrush(QColor(14, 14, 20, 232))
        painter.setPen(QPen(QColor(130, 160, 255, 90), 1.2))
        painter.drawRoundedRect(rect, 16, 16)
