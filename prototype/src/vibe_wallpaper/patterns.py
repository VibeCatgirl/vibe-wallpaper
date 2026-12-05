"""Prompt-to-pattern parser and continuous parametric curve evaluator."""

from __future__ import annotations

import ast
import hashlib
import math
import operator
from dataclasses import dataclass, field


_SAFE_FUNCS: dict[str, object] = {
    "sin": math.sin,
    "cos": math.cos,
    "tan": math.tan,
    "exp": math.exp,
    "sqrt": lambda v: math.sqrt(abs(v)),
    "abs": abs,
    "pi": math.pi,
    "e": math.e,
}

_SAFE_OPS = {
    ast.Add: operator.add,
    ast.Sub: operator.sub,
    ast.Mult: operator.mul,
    ast.Div: lambda a, b: a / b if abs(b) > 1e-9 else 0.0,
    ast.Pow: lambda a, b: a ** max(-4.0, min(4.0, b)),
    ast.USub: operator.neg,
    ast.UAdd: operator.pos,
}


def _eval_math_ast(node: ast.AST, t: float) -> float:
    if isinstance(node, ast.Expression):
        return _eval_math_ast(node.body, t)
    if isinstance(node, ast.Constant) and isinstance(node.value, (int, float)):
        return float(node.value)
    if isinstance(node, ast.Name):
        if node.id == "t":
            return t
        val = _SAFE_FUNCS.get(node.id)
        if isinstance(val, (int, float)):
            return float(val)
        raise ValueError(f"Unknown identifier: {node.id}")
    if isinstance(node, ast.BinOp) and type(node.op) in _SAFE_OPS:
        return float(_SAFE_OPS[type(node.op)](_eval_math_ast(node.left, t), _eval_math_ast(node.right, t)))
    if isinstance(node, ast.UnaryOp) and type(node.op) in _SAFE_OPS:
        return float(_SAFE_OPS[type(node.op)](_eval_math_ast(node.operand, t)))
    if isinstance(node, ast.Call) and isinstance(node.func, ast.Name):
        fn = _SAFE_FUNCS.get(node.func.id)
        if callable(fn) and len(node.args) == 1:
            return float(fn(_eval_math_ast(node.args[0], t)))
    raise ValueError("Unsupported expression")


def safe_eval_formula(expr: str, t: float) -> float:
    """Safely evaluate a 1D math expression in variable `t`."""
    tree = ast.parse(expr, mode="eval")
    val = _eval_math_ast(tree, t)
    return max(-1.5, min(1.5, val)) if math.isfinite(val) else 0.0


@dataclass(frozen=True)
class PatternSpec:
    """Specification for a continuous 2D parametric RGB pattern."""

    name: str
    kind: str
    params: dict[str, float] = field(default_factory=dict)
    speed: float = 1.6
    hue_speed: float = 0.08
    scale: float = 0.38
    fx: str = ""
    fy: str = ""
    points: tuple[tuple[float, float], ...] = ()
    seed: int = 0


_KEYWORD_RULES: list[tuple[tuple[str, ...], str, dict[str, float], float]] = [
    (("сердц", "heart", "люб", "love"), "heart", {}, 1.8),
    (("спирал", "spiral", "вихр", "vortex"), "spiral", {"arms": 3.0}, 2.2),
    (("звезд", "star"), "star", {"points": 5.0, "inner": 0.42}, 1.5),
    (("бесконеч", "infinity", "лемнискат"), "infinity", {}, 1.9),
    (("волн", "wave", "синус", "sine", "океан", "ocean"), "wave", {"freq": 3.0}, 1.7),
    (("цвет", "flower", "роз", "rose", "мандал", "mandala", "лотос", "lotus"), "rose", {"k": 5.0}, 1.5),
    (("бабочк", "butterfly"), "butterfly", {}, 1.3),
    (("атом", "atom", "орбит", "orbit"), "atom", {"rings": 3.0}, 2.4),
    (("галактик", "galaxy", "космос", "space"), "galaxy", {"arms": 4.0}, 1.6),
    (("спирограф", "spirograph", "шестер", "gear"), "spirograph", {"R": 5.0, "r": 3.0, "d": 4.2}, 1.7),
]


def prompt_to_pattern(prompt: str) -> PatternSpec:
    """Convert any user prompt (RU/EN/arbitrary) into a deterministic PatternSpec."""
    cleaned = prompt.strip()
    if not cleaned:
        return PatternSpec(name="default", kind="lissajous", params={"a": 3.0, "b": 4.0, "delta": 1.2})

    lowered = cleaned.lower()
    for keywords, kind, params, speed in _KEYWORD_RULES:
        if any(kw in lowered for kw in keywords):
            return PatternSpec(name=cleaned, kind=kind, params=dict(params), speed=speed)

    # Built-in CPPN neural network generator: creates unique organic patterns by default
    digest = hashlib.sha256(cleaned.encode("utf-8")).digest()
    seed = int.from_bytes(digest[:4], "big")
    return PatternSpec(
        name=cleaned,
        kind="cppn",
        speed=1.3 + (digest[4] / 255.0) * 0.7,
        hue_speed=0.06 + (digest[5] / 255.0) * 0.08,
        seed=seed,
    )


def _eval_cppn(seed: int, t: float) -> tuple[float, float]:
    """Evaluate a symmetric, harmonious harmonic-neural curve seeded by prompt."""
    import random

    rng = random.Random(seed)
    k1 = rng.choice([1, 2, 3])
    k2 = rng.choice([3, 4, 5, 6, 7])
    k3 = rng.choice([5, 7, 9, 11])
    a1 = 0.52
    a2 = rng.uniform(0.24, 0.36)
    a3 = rng.uniform(0.10, 0.18)
    phase = rng.uniform(0.0, math.pi)

    x = a1 * math.cos(k1 * t) + a2 * math.cos(k2 * t + phase) + a3 * math.sin(k3 * t)
    y = a1 * math.sin(k1 * t) - a2 * math.sin(k2 * t + phase) + a3 * math.cos(k3 * t)
    norm = a1 + a2 + a3
    return x / norm, y / norm


def evaluate_pattern(spec: PatternSpec, t: float) -> tuple[float, float]:
    """Evaluate normalized (x, y) in roughly [-1, 1] for parameter t."""
    kind = spec.kind
    p = spec.params

    if kind == "heart":
        x = 16.0 * (math.sin(t) ** 3)
        y = -(
            13.0 * math.cos(t)
            - 5.0 * math.cos(2.0 * t)
            - 2.0 * math.cos(3.0 * t)
            - math.cos(4.0 * t)
        )
        return x / 17.0, y / 17.0

    if kind == "infinity":
        denom = 1.0 + math.sin(t) ** 2
        x = math.cos(t) / denom
        y = (math.sin(t) * math.cos(t)) / denom
        return x, y * 1.4

    if kind == "spiral":
        # Smooth breathing spiral that expands and contracts seamlessly
        r = 0.15 + 0.85 * (0.5 + 0.5 * math.sin(t * 0.25))
        arms = p.get("arms", 3.0)
        angle = t * arms * 0.5
        return r * math.cos(angle), r * math.sin(angle)

    if kind == "star":
        points = p.get("points", 5.0)
        inner = p.get("inner", 0.42)
        r = inner + (1.0 - inner) * (0.5 + 0.5 * math.cos(points * t))
        return r * math.cos(t), r * math.sin(t)

    if kind == "wave":
        freq = p.get("freq", 3.0)
        x = math.sin(t * 0.45)
        y = 0.65 * math.sin(t * freq) * math.cos(t * 0.3)
        return x, y

    if kind == "rose":
        k = p.get("k", 5.0)
        r = math.cos(k * t)
        return r * math.cos(t), r * math.sin(t)

    if kind == "butterfly":
        exp_term = math.exp(math.cos(t)) - 2.0 * math.cos(4.0 * t) - (math.sin(t / 12.0) ** 5)
        x = math.sin(t) * exp_term / 4.0
        y = -math.cos(t) * exp_term / 4.0
        return x, y

    if kind == "atom":
        rings = int(p.get("rings", 3.0))
        # Rotate orbital plane smoothly over time
        tilt = (t * 0.15) % math.pi
        rx = math.cos(t * 2.0)
        ry = 0.35 * math.sin(t * 2.0)
        angle = tilt + (int(t / (2.0 * math.pi)) % rings) * (math.pi / rings)
        x = rx * math.cos(angle) - ry * math.sin(angle)
        y = rx * math.sin(angle) + ry * math.cos(angle)
        return x, y

    if kind == "galaxy":
        arms = p.get("arms", 4.0)
        r = 0.1 + 0.9 * (0.5 + 0.5 * math.sin(t * 0.2))
        theta = t + r * arms
        return r * math.cos(theta), r * math.sin(theta)

    if kind == "spirograph":
        big_r = p.get("R", 5.0)
        small_r = p.get("r", 3.0)
        d = p.get("d", 4.2)
        diff = big_r - small_r
        ratio = diff / small_r
        norm = abs(diff) + d + 1e-6
        x = (diff * math.cos(t) + d * math.cos(ratio * t)) / norm
        y = (diff * math.sin(t) - d * math.sin(ratio * t)) / norm
        return x, y

    if kind == "cppn":
        return _eval_cppn(spec.seed, t)

    if kind == "formula" and spec.fx and spec.fy:
        return safe_eval_formula(spec.fx, t), safe_eval_formula(spec.fy, t)

    if kind == "polyline" and len(spec.points) >= 2:
        pts = spec.points
        n = len(pts)
        # Smoothly loop around the polyline
        u = (t * 0.35) % n
        i0 = int(u) % n
        i1 = (i0 + 1) % n
        frac = u - int(u)
        x = pts[i0][0] + (pts[i1][0] - pts[i0][0]) * frac
        y = pts[i0][1] + (pts[i1][1] - pts[i0][1]) * frac
        return x, y

    # Default: Lissajous
    a = p.get("a", 3.0)
    b = p.get("b", 4.0)
    delta = p.get("delta", 1.2)
    return math.sin(a * t + delta), math.sin(b * t)
