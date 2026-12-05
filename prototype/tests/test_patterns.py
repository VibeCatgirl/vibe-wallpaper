"""Unit tests for prompt parsing and parametric pattern evaluation."""

import math

from vibe_wallpaper.patterns import PatternSpec, evaluate_pattern, prompt_to_pattern


def test_known_keywords_ru_and_en() -> None:
    assert prompt_to_pattern("спираль").kind == "spiral"
    assert prompt_to_pattern("spiral").kind == "spiral"
    assert prompt_to_pattern("сердце").kind == "heart"
    assert prompt_to_pattern("heart").kind == "heart"
    assert prompt_to_pattern("галактика").kind == "galaxy"
    assert prompt_to_pattern("galaxy").kind == "galaxy"
    assert prompt_to_pattern("бесконечность").kind == "infinity"
    assert prompt_to_pattern("flower").kind == "rose"


def test_arbitrary_prompt_is_deterministic() -> None:
    p1 = prompt_to_pattern("неоновый дождь в токио")
    p2 = prompt_to_pattern("неоновый дождь в токио")
    p3 = prompt_to_pattern("другой уникальный запрос")

    assert p1 == p2
    assert p1 != p3


def test_evaluate_pattern_finite_coordinates() -> None:
    prompts = ["спираль", "сердце", "звезда", "волна", "бабочка", "атом", "спирограф", "abc123"]
    for text in prompts:
        spec = prompt_to_pattern(text)
        for i in range(50):
            x, y = evaluate_pattern(spec, i * 0.25)
            assert math.isfinite(x)
            assert math.isfinite(y)


def test_empty_prompt_returns_default() -> None:
    spec = prompt_to_pattern("   ")
    assert isinstance(spec, PatternSpec)
    assert spec.kind == "lissajous"


def test_formula_and_polyline_patterns() -> None:
    formula_spec = PatternSpec(name="custom", kind="formula", fx="sin(2*t)", fy="cos(3*t)")
    fx, fy = evaluate_pattern(formula_spec, 0.5)
    assert math.isfinite(fx) and math.isfinite(fy)

    poly_spec = PatternSpec(name="poly", kind="polyline", points=((0.0, 0.0), (1.0, 0.0), (0.0, 1.0)))
    px, py = evaluate_pattern(poly_spec, 1.0)
    assert -1.0 <= px <= 1.0 and -1.0 <= py <= 1.0
