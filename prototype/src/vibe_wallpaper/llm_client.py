"""Optional local LLM client (Ollama / OpenAI-compatible) for pattern generation."""

from __future__ import annotations

import json
import logging
import os
import urllib.error
import urllib.request

from vibe_wallpaper.patterns import PatternSpec, prompt_to_pattern, safe_eval_formula

logger = logging.getLogger(__name__)

_SYSTEM_PROMPT = (
    "You convert a user's visual prompt into a 2D continuous RGB line pattern JSON. "
    "Choose one of three formats and reply ONLY with valid JSON:\n"
    '1) Preset: {"kind": "<lissajous|rose|spiral|heart|infinity|star|spirograph|wave|butterfly|atom|galaxy>", "params": {...}, "speed": 1.6, "hue_speed": 0.08}\n'
    '2) Custom math formula in t: {"kind": "formula", "fx": "sin(2*t)", "fy": "cos(3*t)", "speed": 1.6, "hue_speed": 0.08}\n'
    '3) Silhouette polyline in [-1, 1]: {"kind": "polyline", "points": [[x1, y1], [x2, y2], ...], "speed": 1.6, "hue_speed": 0.08}'
)

_VALID_PRESETS = {
    "lissajous",
    "rose",
    "spiral",
    "heart",
    "infinity",
    "star",
    "spirograph",
    "wave",
    "butterfly",
    "atom",
    "galaxy",
}


def is_llm_enabled_by_env() -> bool:
    """Return True only if VIBE_LLM_ENABLED is explicitly set to 1/true."""
    return os.environ.get("VIBE_LLM_ENABLED", "").strip().lower() in {"1", "true", "yes"}


def resolve_pattern_with_local_llm(
    prompt: str,
    enabled: bool = False,
    url: str | None = None,
    model: str | None = None,
    timeout: float = 4.0,
) -> PatternSpec:
    """Query a local LLM for a PatternSpec when enabled; otherwise use offline engine."""
    if not enabled:
        return prompt_to_pattern(prompt)

    endpoint = url or os.environ.get("VIBE_LLM_URL", "http://127.0.0.1:11434/api/generate")
    model_name = model or os.environ.get("VIBE_LLM_MODEL", "llama3.2")

    payload = {
        "model": model_name,
        "prompt": f"{_SYSTEM_PROMPT}\nUser prompt: {prompt}",
        "stream": False,
        "format": "json",
    }

    req = urllib.request.Request(
        endpoint,
        data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )

    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = json.loads(resp.read().decode("utf-8"))
        text = raw.get("response") or raw.get("choices", [{}])[0].get("message", {}).get("content", "")
        data = json.loads(text)
        kind = str(data.get("kind", "")).lower()
        speed = max(0.5, min(3.5, float(data.get("speed", 1.6))))
        hue_speed = max(0.02, min(0.25, float(data.get("hue_speed", 0.08))))

        if kind == "formula":
            fx = str(data.get("fx", "")).strip()
            fy = str(data.get("fy", "")).strip()
            if fx and fy:
                safe_eval_formula(fx, 0.0)
                safe_eval_formula(fy, 0.0)
                return PatternSpec(name=prompt, kind="formula", fx=fx, fy=fy, speed=speed, hue_speed=hue_speed)

        if kind == "polyline":
            raw_pts = data.get("points", [])
            pts = tuple(
                (max(-1.0, min(1.0, float(p[0]))), max(-1.0, min(1.0, float(p[1]))))
                for p in raw_pts
                if isinstance(p, (list, tuple)) and len(p) >= 2
            )
            if len(pts) >= 3:
                return PatternSpec(name=prompt, kind="polyline", points=pts, speed=speed, hue_speed=hue_speed)

        if kind in _VALID_PRESETS:
            raw_params = data.get("params", {})
            params = {str(k): float(v) for k, v in raw_params.items()} if isinstance(raw_params, dict) else {}
            return PatternSpec(name=prompt, kind=kind, params=params, speed=speed, hue_speed=hue_speed)

        return prompt_to_pattern(prompt)
    except (urllib.error.URLError, TimeoutError, ValueError, KeyError, json.JSONDecodeError) as exc:
        logger.debug("Local LLM unavailable (%s); using offline pattern engine.", exc)
        return prompt_to_pattern(prompt)
