package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

type vibeConfig struct {
	Trail     int
	Explosion bool
	Line1     string
	Line2     string
	Patterns  map[string]patternSpec
}

type userFunc struct {
	name   string
	params []string
	body   []string
}

const defaultVibeConfig = `# ============================================================================
# Vibe Wallpaper — язык рисования (.vibe)
# Сохраните файл (Ctrl+S), и обои обновятся мгновенно!
# Горячая клавиша: Alt + S (Alt + Ы на русской раскладке)
# ============================================================================
#
# Возможности языка:
#   • Переменные:   t (время), i (линия 1 или 2), pi, tau, e
#   • Свои функции: fn name(a, b) { ... return expr }
#   • Условия:      if cond { ... } else { ... }   (<, >, <=, >=, ==, !=, and, or, not)
#   • Циклы:        for k = 1..6 { ... }   или   repeat 5 { ... }
#   • Управление пером и цветом внутри pattern:
#       x, y   — координаты точки
#       hue    — свой цвет (0..1), если нужен динамический цвет
#       width  — толщина линии (например 0.5 .. 3.0)
#       glow   — сила свечения (например 0 .. 2.0)
#       pen    — 1 (рисовать) или 0 (поднять перо, без соединительной линии)
#   • Функции: sin, cos, tan, abs, sqrt, pow, min, max, clamp, lerp,
#              smoothstep, mod, atan2, hypot, wave, tri, noise, hash, deg, rad
# ============================================================================

trail = 1600
explosion = true

line1 = fourier_lotus
line2 = cyber_orbit

fn epicycle_x(t, k) {
  return (1 / k) * cos(k * t)
}

fn epicycle_y(t, k) {
  return (1 / k) * sin(k * t)
}

pattern fourier_lotus {
  speed = 1.45
  hue_speed = 0.08
  drift = 0.42
  scale = 0.48
  rotate = 0.045

  x = 0
  y = 0
  for k = 1..4 {
    freq = k * 2 - 1
    x = x + epicycle_x(t, freq) * 0.68
    y = y + epicycle_y(t, freq) * 0.68
  }
  width = 0.8 + 0.7 * wave(t * 2.0)
  glow = 0.9 + 0.5 * wave(t * 1.5)
}

pattern cyber_orbit {
  speed = 1.5
  hue_speed = 0.10
  drift = 0.44
  scale = 0.46
  rotate = -0.055

  r = 0.45 + 0.45 * noise(t * 0.7)
  if sin(t * 0.5) > 0 {
    x = r * cos(t * 2.0) + 0.18 * sin(t * 5.0)
    y = r * sin(t * 2.0) + 0.18 * cos(t * 5.0)
  } else {
    x = r * cos(t * 1.5) - 0.15 * cos(t * 4.0)
    y = r * sin(t * 1.5) + 0.15 * sin(t * 4.0)
  }
  hue = mod(0.55 + 0.25 * sin(t * 0.3), 1.0)
}
`

func getConfigPath() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "VibeWallpaper", "patterns.vibe")
}

func ensureDefaultConfig() string {
	p := getConfigPath()
	_ = os.MkdirAll(filepath.Dir(p), 0755)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		_ = os.WriteFile(p, []byte(defaultVibeConfig), 0644)
	}
	return p
}

func stripComment(line string) string {
	if idx := strings.Index(line, "#"); idx >= 0 {
		line = line[:idx]
	}
	if idx := strings.Index(line, "//"); idx >= 0 {
		line = line[:idx]
	}
	return strings.TrimSpace(line)
}

func loadVibeConfig(path string) (vibeConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return vibeConfig{}, err
	}

	cfg := vibeConfig{
		Trail:     1600,
		Explosion: true,
		Patterns:  make(map[string]patternSpec),
	}

	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	globalVars := make(map[string]string)
	var funcs []userFunc

	i := 0
	for i < len(lines) {
		line := stripComment(lines[i])
		if line == "" {
			i++
			continue
		}

		if strings.HasPrefix(line, "fn ") && strings.HasSuffix(line, "{") {
			header := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "fn "), "{"))
			openParen := strings.Index(header, "(")
			closeParen := strings.LastIndex(header, ")")
			if openParen <= 0 || closeParen < openParen {
				return cfg, fmt.Errorf("line %d: invalid fn syntax", i+1)
			}
			fname := strings.TrimSpace(header[:openParen])
			rawParams := strings.TrimSpace(header[openParen+1 : closeParen])
			var params []string
			if rawParams != "" {
				for _, prm := range strings.Split(rawParams, ",") {
					p := strings.TrimSpace(prm)
					if p != "" {
						params = append(params, p)
					}
				}
			}
			body, nextIdx, err := collectBlock(lines, i+1)
			if err != nil {
				return cfg, fmt.Errorf("fn %s: %w", fname, err)
			}
			funcs = append(funcs, userFunc{name: fname, params: params, body: body})
			i = nextIdx
			continue
		}

		if strings.HasPrefix(line, "pattern ") && strings.HasSuffix(line, "{") {
			name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "pattern "), "{"))
			if name == "" {
				return cfg, fmt.Errorf("line %d: empty pattern name", i+1)
			}
			body, nextIdx, err := collectBlock(lines, i+1)
			if err != nil {
				return cfg, fmt.Errorf("pattern %s: %w", name, err)
			}
			spec, err := compilePatternBlock(strings.ToLower(name), body, globalVars, funcs)
			if err != nil {
				return cfg, fmt.Errorf("pattern %s: %w", name, err)
			}
			cfg.Patterns[strings.ToLower(name)] = spec
			i = nextIdx
			continue
		}

		k, v, ok := splitAssign(line)
		if !ok {
			return cfg, fmt.Errorf("line %d: expected key = value", i+1)
		}
		k = strings.TrimSpace(strings.TrimPrefix(k, "let "))
		switch k {
		case "trail":
			if n, err := strconv.Atoi(v); err == nil && n >= 100 && n <= 6000 {
				cfg.Trail = n
			}
		case "explosion":
			cfg.Explosion = strings.EqualFold(v, "true") || v == "1"
		case "line1":
			cfg.Line1 = strings.Trim(v, `"' `)
		case "line2":
			cfg.Line2 = strings.Trim(v, `"' `)
		default:
			globalVars[k] = v
		}
		i++
	}

	return cfg, nil
}

func collectBlock(lines []string, startIdx int) ([]string, int, error) {
	depth := 1
	var body []string
	i := startIdx
	for i < len(lines) {
		line := stripComment(lines[i])
		if line == "" {
			i++
			continue
		}
		opens := strings.Count(line, "{")
		closes := strings.Count(line, "}")
		depth += opens - closes
		if depth == 0 {
			return body, i + 1, nil
		}
		body = append(body, line)
		i++
	}
	return nil, i, fmt.Errorf("unclosed '{' block")
}

func splitAssign(line string) (string, string, bool) {
	for i := 0; i < len(line); i++ {
		if line[i] == '=' {
			if i > 0 && (line[i-1] == '<' || line[i-1] == '>' || line[i-1] == '!' || line[i-1] == '=') {
				continue
			}
			if i+1 < len(line) && line[i+1] == '=' {
				i++
				continue
			}
			if i == 0 {
				return "", "", false
			}
			return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
		}
	}
	return "", "", false
}

const jsHelpers = `
function _noise(x){
  var i=Math.floor(x), f=x-i;
  var u=f*f*(3-2*f);
  var a=_hash(i), b=_hash(i+1);
  return a+(b-a)*u;
}
function _hash(n){
  var s=Math.sin(n*127.1+311.7)*43758.5453123;
  return s-Math.floor(s);
}
function _tri(x){
  var p=x/(Math.PI*2);
  return 2*Math.abs(2*(p-Math.floor(p+0.5)))-1;
}
function _smooth(a,b,x){
  var t=Math.max(0,Math.min(1,(x-a)/(b-a||1e-6)));
  return t*t*(3-2*t);
}
`

func compilePatternBlock(name string, lines []string, globalVars map[string]string, funcs []userFunc) (patternSpec, error) {
	spec := patternSpec{
		Kind:         "custom",
		Speed:        1.5,
		HueSpeed:     0.08,
		CustomLayout: true,
		Drift:        0.42,
		Scale:        0.48,
		Rotate:       0.047,
	}

	funcArity := make(map[string]int)
	for _, fn := range funcs {
		funcArity[fn.name] = len(fn.params)
	}

	var stmts []string
	stmts = append(stmts, jsHelpers)

	for _, fn := range funcs {
		fnVars := map[string]bool{}
		for _, p := range fn.params {
			fnVars[p] = true
		}
		fnBody, _, err := compileBlock(fn.body, 0, fnVars, funcArity, true)
		if err != nil {
			return spec, fmt.Errorf("fn %s: %w", fn.name, err)
		}
		stmts = append(stmts, "function _u_"+fn.name+"("+strings.Join(fn.params, ",")+"){"+fnBody+"}")
	}

	localVars := map[string]bool{
		"t": true, "i": true,
		"x": true, "y": true,
		"hue": true, "width": true, "glow": true, "pen": true,
	}
	stmts = append(stmts, "var x=0,y=0,hue=null,width=1,glow=1,pen=1;")

	for k, v := range globalVars {
		jsExpr, err := compileExpr(v, localVars, funcArity)
		if err != nil {
			return spec, fmt.Errorf("global %s: %w", k, err)
		}
		localVars[k] = true
		stmts = append(stmts, "var "+k+"="+jsExpr+";")
	}

	var bodyLines []string
	depth := 0
	for _, line := range lines {
		if depth == 0 {
			if k, v, ok := splitAssign(line); ok {
				k = strings.TrimSpace(strings.TrimPrefix(k, "let "))
				switch k {
				case "speed":
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						spec.Speed = f
						continue
					}
				case "hue_speed":
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						spec.HueSpeed = f
						continue
					}
				case "drift":
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						spec.Drift = f
						continue
					}
				case "scale":
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						spec.Scale = f
						continue
					}
				case "rotate":
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						spec.Rotate = f
						continue
					}
				}
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		bodyLines = append(bodyLines, line)
	}

	compiledBody, _, err := compileBlock(bodyLines, 0, localVars, funcArity, false)
	if err != nil {
		return spec, err
	}
	stmts = append(stmts, compiledBody)
	stmts = append(stmts, "return [isFinite(x)?x:0,isFinite(y)?y:0,(hue!==null&&isFinite(hue))?hue:null,isFinite(width)?Math.max(0.2,Math.min(4,width)):1,isFinite(glow)?Math.max(0,Math.min(2.5,glow)):1,pen?1:0];")

	spec.Code = strings.Join(stmts, "")
	return spec, nil
}

func compileBlock(lines []string, idx int, vars map[string]bool, funcArity map[string]int, allowReturn bool) (string, int, error) {
	var out []string
	i := idx
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
			continue
		}
		if line == "}" {
			return strings.Join(out, ""), i + 1, nil
		}
		if strings.HasPrefix(line, "}") {
			return strings.Join(out, ""), i, nil
		}

		if strings.HasPrefix(line, "if ") && strings.HasSuffix(line, "{") {
			condSrc := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "if "), "{"))
			condJS, err := compileExpr(condSrc, vars, funcArity)
			if err != nil {
				return "", i, fmt.Errorf("if condition: %w", err)
			}
			thenJS, nextIdx, err := compileBlock(lines, i+1, copyVars(vars), funcArity, allowReturn)
			if err != nil {
				return "", nextIdx, err
			}
			stmt := "if(" + condJS + "){" + thenJS + "}"
			i = nextIdx
			if i < len(lines) && (strings.HasPrefix(lines[i], "} else {") || strings.HasPrefix(lines[i], "else {")) {
				elseJS, nextElse, err := compileBlock(lines, i+1, copyVars(vars), funcArity, allowReturn)
				if err != nil {
					return "", nextElse, err
				}
				stmt += "else{" + elseJS + "}"
				i = nextElse
			}
			out = append(out, stmt)
			continue
		}

		if strings.HasPrefix(line, "for ") && strings.HasSuffix(line, "{") {
			head := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "for "), "{"))
			vName, rangeExpr, ok := splitAssign(head)
			if !ok || !strings.Contains(rangeExpr, "..") {
				return "", i, fmt.Errorf("for syntax: expected 'for k = a..b {'")
			}
			parts := strings.SplitN(rangeExpr, "..", 2)
			startJS, err1 := compileExpr(parts[0], vars, funcArity)
			endJS, err2 := compileExpr(parts[1], vars, funcArity)
			if err1 != nil || err2 != nil {
				return "", i, fmt.Errorf("for range error")
			}
			loopVars := copyVars(vars)
			loopVars[vName] = true
			bodyJS, nextIdx, err := compileBlock(lines, i+1, loopVars, funcArity, allowReturn)
			if err != nil {
				return "", nextIdx, err
			}
			stmt := "for(var " + vName + "=Math.round(" + startJS + "),_e=Math.round(" + endJS + "),_c=0;" + vName + "<=_e&&_c<256;" + vName + "++,_c++){" + bodyJS + "}"
			out = append(out, stmt)
			i = nextIdx
			continue
		}

		if strings.HasPrefix(line, "repeat ") && strings.HasSuffix(line, "{") {
			cntSrc := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "repeat "), "{"))
			cntJS, err := compileExpr(cntSrc, vars, funcArity)
			if err != nil {
				return "", i, fmt.Errorf("repeat count: %w", err)
			}
			bodyJS, nextIdx, err := compileBlock(lines, i+1, copyVars(vars), funcArity, allowReturn)
			if err != nil {
				return "", nextIdx, err
			}
			stmt := "for(var _ri=0,_rn=Math.min(256,Math.round(" + cntJS + "));_ri<_rn;_ri++){" + bodyJS + "}"
			out = append(out, stmt)
			i = nextIdx
			continue
		}

		if allowReturn && strings.HasPrefix(line, "return ") {
			retSrc := strings.TrimSpace(strings.TrimPrefix(line, "return "))
			retJS, err := compileExpr(retSrc, vars, funcArity)
			if err != nil {
				return "", i, fmt.Errorf("return: %w", err)
			}
			out = append(out, "return ("+retJS+");")
			i++
			continue
		}

		k, v, ok := splitAssign(line)
		if !ok {
			return "", i, fmt.Errorf("expected assignment, got %q", line)
		}
		k = strings.TrimSpace(strings.TrimPrefix(k, "let "))
		jsExpr, err := compileExpr(v, vars, funcArity)
		if err != nil {
			return "", i, fmt.Errorf("%s: %w", k, err)
		}
		if !vars[k] {
			vars[k] = true
			out = append(out, "var "+k+"="+jsExpr+";")
		} else {
			out = append(out, k+"="+jsExpr+";")
		}
		i++
	}
	return strings.Join(out, ""), i, nil
}

func copyVars(m map[string]bool) map[string]bool {
	c := make(map[string]bool, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

type tokKind int

const (
	tokEOF tokKind = iota
	tokNum
	tokIdent
	tokOp
	tokLParen
	tokRParen
	tokComma
)

type token struct {
	kind tokKind
	val  string
}

func tokenize(s string) ([]token, error) {
	var toks []token
	i := 0
	for i < len(s) {
		ch := rune(s[i])
		if unicode.IsSpace(ch) {
			i++
			continue
		}
		if unicode.IsDigit(ch) || ch == '.' {
			j := i
			dot := false
			for j < len(s) && (unicode.IsDigit(rune(s[j])) || (s[j] == '.' && !dot)) {
				if s[j] == '.' {
					dot = true
				}
				j++
			}
			toks = append(toks, token{tokNum, s[i:j]})
			i = j
			continue
		}
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(s) && (unicode.IsLetter(rune(s[j])) || unicode.IsDigit(rune(s[j])) || s[j] == '_') {
				j++
			}
			word := s[i:j]
			switch word {
			case "and":
				toks = append(toks, token{tokOp, "&&"})
			case "or":
				toks = append(toks, token{tokOp, "||"})
			case "not":
				toks = append(toks, token{tokOp, "!"})
			default:
				toks = append(toks, token{tokIdent, word})
			}
			i = j
			continue
		}
		if i+1 < len(s) {
			two := s[i : i+2]
			if two == "<=" || two == ">=" || two == "==" || two == "!=" || two == "&&" || two == "||" {
				toks = append(toks, token{tokOp, two})
				i += 2
				continue
			}
		}
		switch s[i] {
		case '+', '-', '*', '/', '%', '^', '<', '>', '!':
			toks = append(toks, token{tokOp, s[i : i+1]})
		case '(':
			toks = append(toks, token{tokLParen, "("})
		case ')':
			toks = append(toks, token{tokRParen, ")"})
		case ',':
			toks = append(toks, token{tokComma, ","})
		default:
			return nil, fmt.Errorf("unexpected character %q", s[i])
		}
		i++
	}
	toks = append(toks, token{tokEOF, ""})
	return toks, nil
}

type exprParser struct {
	toks      []token
	pos       int
	vars      map[string]bool
	funcArity map[string]int
}

func compileExpr(src string, vars map[string]bool, funcArity map[string]int) (string, error) {
	toks, err := tokenize(src)
	if err != nil {
		return "", err
	}
	p := &exprParser{toks: toks, vars: vars, funcArity: funcArity}
	out, err := p.parseOr()
	if err != nil {
		return "", err
	}
	if p.peek().kind != tokEOF {
		return "", fmt.Errorf("unexpected token %q", p.peek().val)
	}
	return out, nil
}

func (p *exprParser) peek() token { return p.toks[p.pos] }
func (p *exprParser) next() token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

func (p *exprParser) parseOr() (string, error) {
	left, err := p.parseAnd()
	if err != nil {
		return "", err
	}
	for p.peek().kind == tokOp && p.peek().val == "||" {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return "", err
		}
		left = "(" + left + "||" + right + ")"
	}
	return left, nil
}

func (p *exprParser) parseAnd() (string, error) {
	left, err := p.parseCmp()
	if err != nil {
		return "", err
	}
	for p.peek().kind == tokOp && p.peek().val == "&&" {
		p.next()
		right, err := p.parseCmp()
		if err != nil {
			return "", err
		}
		left = "(" + left + "&&" + right + ")"
	}
	return left, nil
}

func (p *exprParser) parseCmp() (string, error) {
	left, err := p.parseAdd()
	if err != nil {
		return "", err
	}
	for p.peek().kind == tokOp {
		v := p.peek().val
		if v == "<" || v == "<=" || v == ">" || v == ">=" || v == "==" || v == "!=" {
			p.next()
			right, err := p.parseAdd()
			if err != nil {
				return "", err
			}
			left = "(" + left + v + right + ")"
			continue
		}
		break
	}
	return left, nil
}

func (p *exprParser) parseAdd() (string, error) {
	left, err := p.parseMul()
	if err != nil {
		return "", err
	}
	for p.peek().kind == tokOp && (p.peek().val == "+" || p.peek().val == "-") {
		op := p.next().val
		right, err := p.parseMul()
		if err != nil {
			return "", err
		}
		left = "(" + left + op + right + ")"
	}
	return left, nil
}

func (p *exprParser) parseMul() (string, error) {
	left, err := p.parsePow()
	if err != nil {
		return "", err
	}
	for p.peek().kind == tokOp && (p.peek().val == "*" || p.peek().val == "/" || p.peek().val == "%") {
		op := p.next().val
		right, err := p.parsePow()
		if err != nil {
			return "", err
		}
		left = "(" + left + op + right + ")"
	}
	return left, nil
}

func (p *exprParser) parsePow() (string, error) {
	left, err := p.parseUnary()
	if err != nil {
		return "", err
	}
	if p.peek().kind == tokOp && p.peek().val == "^" {
		p.next()
		right, err := p.parsePow()
		if err != nil {
			return "", err
		}
		return "Math.pow(" + left + "," + right + ")", nil
	}
	return left, nil
}

func (p *exprParser) parseUnary() (string, error) {
	if p.peek().kind == tokOp && (p.peek().val == "+" || p.peek().val == "-" || p.peek().val == "!") {
		op := p.next().val
		v, err := p.parseUnary()
		if err != nil {
			return "", err
		}
		return "(" + op + v + ")", nil
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() (string, error) {
	t := p.next()
	switch t.kind {
	case tokNum:
		return t.val, nil
	case tokLParen:
		v, err := p.parseOr()
		if err != nil {
			return "", err
		}
		if p.next().kind != tokRParen {
			return "", fmt.Errorf("missing ')'")
		}
		return "(" + v + ")", nil
	case tokIdent:
		if p.peek().kind == tokLParen {
			p.next()
			var args []string
			if p.peek().kind != tokRParen {
				for {
					a, err := p.parseOr()
					if err != nil {
						return "", err
					}
					args = append(args, a)
					if p.peek().kind == tokComma {
						p.next()
						continue
					}
					break
				}
			}
			if p.next().kind != tokRParen {
				return "", fmt.Errorf("missing ')' after %s", t.val)
			}
			return compileCall(t.val, args, p.funcArity)
		}
		switch t.val {
		case "pi", "PI":
			return "Math.PI", nil
		case "tau", "TAU":
			return "(Math.PI*2)", nil
		case "e", "E":
			return "Math.E", nil
		case "true":
			return "1", nil
		case "false":
			return "0", nil
		default:
			if p.vars[t.val] {
				return t.val, nil
			}
			return "", fmt.Errorf("unknown variable %q", t.val)
		}
	default:
		return "", fmt.Errorf("unexpected token %q", t.val)
	}
}

func compileCall(fn string, args []string, funcArity map[string]int) (string, error) {
	if arity, ok := funcArity[fn]; ok {
		if len(args) != arity {
			return "", fmt.Errorf("%s expects %d arg(s)", fn, arity)
		}
		return "_u_" + fn + "(" + strings.Join(args, ",") + ")", nil
	}
	switch fn {
	case "sin", "cos", "tan", "abs", "sqrt", "exp", "log", "floor", "ceil", "round", "sign":
		if len(args) != 1 {
			return "", fmt.Errorf("%s expects 1 arg", fn)
		}
		if fn == "sqrt" {
			return "Math.sqrt(Math.abs(" + args[0] + "))", nil
		}
		return "Math." + fn + "(" + args[0] + ")", nil
	case "deg":
		if len(args) != 1 {
			return "", fmt.Errorf("deg expects 1 arg")
		}
		return "((" + args[0] + ")*180/Math.PI)", nil
	case "rad":
		if len(args) != 1 {
			return "", fmt.Errorf("rad expects 1 arg")
		}
		return "((" + args[0] + ")*Math.PI/180)", nil
	case "wave":
		if len(args) != 1 {
			return "", fmt.Errorf("wave expects 1 arg")
		}
		return "(0.5+0.5*Math.sin(" + args[0] + "))", nil
	case "tri":
		if len(args) != 1 {
			return "", fmt.Errorf("tri expects 1 arg")
		}
		return "_tri(" + args[0] + ")", nil
	case "noise":
		if len(args) != 1 {
			return "", fmt.Errorf("noise expects 1 arg")
		}
		return "_noise(" + args[0] + ")", nil
	case "hash":
		if len(args) != 1 {
			return "", fmt.Errorf("hash expects 1 arg")
		}
		return "_hash(" + args[0] + ")", nil
	case "pow", "min", "max", "atan2", "hypot":
		if len(args) != 2 {
			return "", fmt.Errorf("%s expects 2 args", fn)
		}
		return "Math." + fn + "(" + args[0] + "," + args[1] + ")", nil
	case "mod":
		if len(args) != 2 {
			return "", fmt.Errorf("mod expects 2 args")
		}
		return "((" + args[0] + ")%(" + args[1] + "))", nil
	case "clamp":
		if len(args) != 3 {
			return "", fmt.Errorf("clamp expects 3 args")
		}
		return "Math.min(" + args[2] + ",Math.max(" + args[1] + "," + args[0] + "))", nil
	case "lerp":
		if len(args) != 3 {
			return "", fmt.Errorf("lerp expects 3 args")
		}
		return "((" + args[0] + ")+((" + args[1] + ")-(" + args[0] + "))*(" + args[2] + "))", nil
	case "smoothstep":
		if len(args) != 3 {
			return "", fmt.Errorf("smoothstep expects 3 args")
		}
		return "_smooth(" + args[0] + "," + args[1] + "," + args[2] + ")", nil
	default:
		return "", fmt.Errorf("unknown function %q", fn)
	}
}
