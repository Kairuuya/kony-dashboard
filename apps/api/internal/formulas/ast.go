package formulas

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

type Value struct {
	Num   float64
	Str   string
	Bool  bool
	IsNum bool
	IsStr bool
	IsBln bool
	IsNil bool
}

func NumVal(v float64) Value  { return Value{Num: v, IsNum: true} }
func StrVal(s string) Value   { return Value{Str: s, IsStr: true} }
func BoolVal(b bool) Value    { return Value{Bool: b, IsBln: true} }
func NilVal() Value           { return Value{IsNil: true} }

func (v Value) AsFloat() (float64, bool) {
	if v.IsNum {
		return v.Num, true
	}
	if v.IsBln {
		if v.Bool {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func (v Value) AsBool() bool {
	if v.IsBln {
		return v.Bool
	}
	if v.IsNum {
		return v.Num != 0
	}
	if v.IsStr {
		return v.Str != ""
	}
	return false
}

type tokKind int

const (
	tokEOF tokKind = iota
	tokNum
	tokStr
	tokIdent
	tokVar
	tokLParen
	tokRParen
	tokComma
	tokOp
)

type token struct {
	kind tokKind
	val  string
}

func tokenize(src string) ([]token, error) {
	var tokens []token
	i := 0
	n := len(src)
	for i < n {
		ch := rune(src[i])
		if unicode.IsSpace(ch) {
			i++
			continue
		}
		switch ch {
		case '(':
			tokens = append(tokens, token{tokLParen, "("})
			i++
		case ')':
			tokens = append(tokens, token{tokRParen, ")"})
			i++
		case ',', ';':
			tokens = append(tokens, token{tokComma, ","})
			i++
		case '+', '-', '*', '/':
			tokens = append(tokens, token{tokOp, string(ch)})
			i++
		case '=':
			tokens = append(tokens, token{tokOp, "="})
			i++
		case '<':
			if i+1 < n && src[i+1] == '>' {
				tokens = append(tokens, token{tokOp, "<>"})
				i += 2
			} else if i+1 < n && src[i+1] == '=' {
				tokens = append(tokens, token{tokOp, "<="})
				i += 2
			} else {
				tokens = append(tokens, token{tokOp, "<"})
				i++
			}
		case '>':
			if i+1 < n && src[i+1] == '=' {
				tokens = append(tokens, token{tokOp, ">="})
				i += 2
			} else {
				tokens = append(tokens, token{tokOp, ">"})
				i++
			}
		case '!':
			if i+1 < n && src[i+1] == '=' {
				tokens = append(tokens, token{tokOp, "<>"})
				i += 2
			} else {
				return nil, fmt.Errorf("unexpected character '!' at position %d", i)
			}
		case '"':
			i++
			start := i
			for i < n && src[i] != '"' {
				i++
			}
			if i >= n {
				return nil, fmt.Errorf("unterminated string literal")
			}
			tokens = append(tokens, token{tokStr, src[start:i]})
			i++
		case '@':
			i++
			start := i
			for i < n && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '_') {
				i++
			}
			if start == i {
				return nil, fmt.Errorf("expected variable name after '@' at position %d", i)
			}
			tokens = append(tokens, token{tokVar, src[start:i]})
		default:
			if unicode.IsDigit(ch) || ch == '.' {
				start := i
				for i < n && (unicode.IsDigit(rune(src[i])) || src[i] == '.') {
					i++
				}
				tokens = append(tokens, token{tokNum, src[start:i]})
			} else if unicode.IsLetter(ch) || ch == '_' {
				start := i
				for i < n && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '_') {
					i++
				}
				tokens = append(tokens, token{tokIdent, strings.ToUpper(src[start:i])})
			} else {
				return nil, fmt.Errorf("unexpected character %q at position %d", ch, i)
			}
		}
	}
	tokens = append(tokens, token{tokEOF, ""})
	return tokens, nil
}

type Node interface {
	Eval(vars map[string]Value) (Value, error)
}

type literalNode struct{ v Value }

func (n literalNode) Eval(_ map[string]Value) (Value, error) { return n.v, nil }

type varNode struct{ name string }

func (n varNode) Eval(vars map[string]Value) (Value, error) {
	v, ok := vars[n.name]
	if !ok {
		return NilVal(), nil
	}
	return v, nil
}

type binaryNode struct {
	op          string
	left, right Node
}

func (n binaryNode) Eval(vars map[string]Value) (Value, error) {
	l, err := n.left.Eval(vars)
	if err != nil {
		return NilVal(), err
	}
	r, err := n.right.Eval(vars)
	if err != nil {
		return NilVal(), err
	}

	switch n.op {
	case "+", "-", "*", "/":
		lf, lok := l.AsFloat()
		rf, rok := r.AsFloat()
		if !lok || !rok {
			return NumVal(0), nil
		}
		switch n.op {
		case "+":
			return NumVal(lf + rf), nil
		case "-":
			return NumVal(lf - rf), nil
		case "*":
			return NumVal(lf * rf), nil
		case "/":
			if rf == 0 {
				return NumVal(0), nil
			}
			return NumVal(lf / rf), nil
		}
	case "=", "<>":
		eq := valuesEqual(l, r)
		if n.op == "=" {
			return BoolVal(eq), nil
		}
		return BoolVal(!eq), nil
	case "<", "<=", ">", ">=":
		lf, lok := l.AsFloat()
		rf, rok := r.AsFloat()
		if !lok || !rok {
			return BoolVal(false), nil
		}
		switch n.op {
		case "<":
			return BoolVal(lf < rf), nil
		case "<=":
			return BoolVal(lf <= rf), nil
		case ">":
			return BoolVal(lf > rf), nil
		case ">=":
			return BoolVal(lf >= rf), nil
		}
	}
	return NilVal(), fmt.Errorf("unknown operator %q", n.op)
}

func valuesEqual(a, b Value) bool {
	if a.IsStr && b.IsStr {
		return strings.EqualFold(strings.TrimSpace(a.Str), strings.TrimSpace(b.Str))
	}
	if af, ok1 := a.AsFloat(); ok1 {
		if bf, ok2 := b.AsFloat(); ok2 {
			return af == bf
		}
	}
	if a.IsNil && b.IsNil {
		return true
	}
	return false
}

type callNode struct {
	fn   string
	args []Node
}

func (n callNode) Eval(vars map[string]Value) (Value, error) {
	switch n.fn {
	case "IF":
		if len(n.args) != 3 {
			return NilVal(), fmt.Errorf("IF requires 3 arguments")
		}
		cond, err := n.args[0].Eval(vars)
		if err != nil {
			return NilVal(), err
		}
		if cond.AsBool() {
			return n.args[1].Eval(vars)
		}
		return n.args[2].Eval(vars)
	case "AND":
		if len(n.args) == 0 {
			return BoolVal(false), nil
		}
		for _, a := range n.args {
			v, err := a.Eval(vars)
			if err != nil {
				return NilVal(), err
			}
			if !v.AsBool() {
				return BoolVal(false), nil
			}
		}
		return BoolVal(true), nil
	case "OR":
		for _, a := range n.args {
			v, err := a.Eval(vars)
			if err != nil {
				return NilVal(), err
			}
			if v.AsBool() {
				return BoolVal(true), nil
			}
		}
		return BoolVal(false), nil
	case "NOT":
		if len(n.args) != 1 {
			return NilVal(), fmt.Errorf("NOT requires 1 argument")
		}
		v, err := n.args[0].Eval(vars)
		if err != nil {
			return NilVal(), err
		}
		return BoolVal(!v.AsBool()), nil
	case "ISNUMBER":
		if len(n.args) != 1 {
			return NilVal(), fmt.Errorf("ISNUMBER requires 1 argument")
		}
		v, err := n.args[0].Eval(vars)
		if err != nil {
			return NilVal(), err
		}
		return BoolVal(v.IsNum && !math.IsNaN(v.Num)), nil
	case "COALESCE":
		for _, a := range n.args {
			v, err := a.Eval(vars)
			if err != nil {
				return NilVal(), err
			}
			if !v.IsNil {
				return v, nil
			}
		}
		return NilVal(), nil
	case "ROUND":
		if len(n.args) != 2 {
			return NilVal(), fmt.Errorf("ROUND requires 2 arguments")
		}
		v, err := n.args[0].Eval(vars)
		if err != nil {
			return NilVal(), err
		}
		d, err := n.args[1].Eval(vars)
		if err != nil {
			return NilVal(), err
		}
		vf, _ := v.AsFloat()
		df, _ := d.AsFloat()
		pow := math.Pow(10, df)
		return NumVal(math.Round(vf*pow) / pow), nil
	default:
		return NilVal(), fmt.Errorf("unsupported function %q", n.fn)
	}
}

var AllowedVariables = map[string]string{
	"machine_type":            "Machine Type (PROSES / PACKING)",
	"quantity":                "Quantity / Planning Tonnage",
	"packing_ct":              "Packing Cycle Time (Sec)",
	"packing_mp":              "Packing Manpower",
	"prepare_ct":              "Prepare Cycle Time (Sec)",
	"prepare_mp":              "Prepare Manpower",
	"production_ct":           "Production Cycle Time (Sec)",
	"production_mp":           "Production Manpower",
	"production_cycle":        "Production Cycle",
	"pva_pouring_hours":       "PVA/Filler Pouring Hours (MH)",
	"drum_pouring_hours":      "Drum Pouring Hours (MH)",
	"spray_ct":                "Spray Cycle Time (Sec)",
	"spray_mp":                "Spray Manpower",
	"total_loading_hours":     "Total Loading Hours (MH)",
	"available_working_hours": "Available Working Hours (MH)",
	"planning_tonnage":        "Planning Tonnage (Kg)",
	"actual_material_input":   "Actual Material Input (Kg)",
	"actual_output":           "Actual Output (Kg)",
}

var allowedFunctions = map[string]bool{
	"IF": true, "AND": true, "OR": true, "NOT": true,
	"ISNUMBER": true, "COALESCE": true, "ROUND": true,
}

type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() token { return p.tokens[p.pos] }
func (p *parser) next() token { t := p.tokens[p.pos]; p.pos++; return t }

// ParseAndValidate compiles a DSL expression and validates all functions and @variables.
func ParseAndValidate(expr string) (Node, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return nil, fmt.Errorf("formula expression cannot be empty")
	}
	tokens, err := tokenize(trimmed)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	node, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, fmt.Errorf("unexpected token %q", p.peek().val)
	}
	return node, nil
}

func (p *parser) parseComparison() (Node, error) {
	left, err := p.parseAddSub()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOp && (p.peek().val == "=" || p.peek().val == "<>" || p.peek().val == "<" || p.peek().val == "<=" || p.peek().val == ">" || p.peek().val == ">=") {
		op := p.next().val
		right, err := p.parseAddSub()
		if err != nil {
			return nil, err
		}
		left = binaryNode{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAddSub() (Node, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOp && (p.peek().val == "+" || p.peek().val == "-") {
		op := p.next().val
		right, err := p.parseMulDiv()
		if err != nil {
			return nil, err
		}
		left = binaryNode{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseMulDiv() (Node, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOp && (p.peek().val == "*" || p.peek().val == "/") {
		op := p.next().val
		right, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		left = binaryNode{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parsePrimary() (Node, error) {
	t := p.peek()
	switch t.kind {
	case tokNum:
		p.next()
		f, err := strconv.ParseFloat(t.val, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", t.val)
		}
		return literalNode{NumVal(f)}, nil
	case tokStr:
		p.next()
		return literalNode{StrVal(t.val)}, nil
	case tokVar:
		p.next()
		if _, ok := AllowedVariables[t.val]; !ok {
			return nil, fmt.Errorf("unknown variable @%s", t.val)
		}
		return varNode{name: t.val}, nil
	case tokIdent:
		p.next()
		if t.val == "TRUE" {
			return literalNode{BoolVal(true)}, nil
		}
		if t.val == "FALSE" {
			return literalNode{BoolVal(false)}, nil
		}
		if !allowedFunctions[t.val] {
			return nil, fmt.Errorf("unknown function %q", t.val)
		}
		if p.peek().kind != tokLParen {
			return nil, fmt.Errorf("expected '(' after function %s", t.val)
		}
		p.next()
		var args []Node
		if p.peek().kind != tokRParen {
			for {
				arg, err := p.parseComparison()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
				if p.peek().kind == tokComma {
					p.next()
					continue
				}
				break
			}
		}
		if p.peek().kind != tokRParen {
			return nil, fmt.Errorf("expected ')' closing %s", t.val)
		}
		p.next()
		return callNode{fn: t.val, args: args}, nil
	case tokLParen:
		p.next()
		inner, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokRParen {
			return nil, fmt.Errorf("expected ')'")
		}
		p.next()
		return inner, nil
	case tokOp:
		if t.val == "-" {
			p.next()
			inner, err := p.parsePrimary()
			if err != nil {
				return nil, err
			}
			return binaryNode{op: "-", left: literalNode{NumVal(0)}, right: inner}, nil
		}
	}
	return nil, fmt.Errorf("unexpected token %q", t.val)
}
