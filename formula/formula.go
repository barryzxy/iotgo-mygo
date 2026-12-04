// Package formula evaluates spreadsheet expressions.
package formula

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Sheet resolves references that a formula reads.
type Sheet interface {
	Cell(ref string) (float64, bool)
	Range(from, to string) []float64
}

// Eval computes an expression body, without the =.
func Eval(expr string, s Sheet) (float64, error) {
	toks, err := lex(expr)
	if err != nil {
		return 0, err
	}
	p := &parser{toks: toks}
	n, err := p.expr()
	if err != nil {
		return 0, err
	}
	if !p.atEnd() {
		return 0, fmt.Errorf("formula: trailing %q", p.peek().text)
	}
	vals, err := n.value(s)
	if err != nil {
		return 0, err
	}
	if len(vals) != 1 {
		return 0, fmt.Errorf("formula: yields %d values", len(vals))
	}
	return vals[0], nil
}

type kind int

const (
	tNum kind = iota
	tRef
	tName
	tOp
)

type token struct {
	kind kind
	text string
	num  float64
}

// lex splits an expression into number, ref, name, op.
func lex(src string) ([]token, error) {
	var out []token
	r := []rune(src)
	for i := 0; i < len(r); {
		switch c := r[i]; {
		case c == ' ':
			i++
		case isDigit(c) || c == '.':
			j := i
			for j < len(r) && (isDigit(r[j]) || r[j] == '.') {
				j++
			}
			num, err := strconv.ParseFloat(string(r[i:j]), 64)
			if err != nil {
				return nil, fmt.Errorf("formula: bad number")
			}
			out = append(out, token{tNum, string(r[i:j]), num})
			i = j
		case isLetter(c):
			j := i
			for j < len(r) && isLetter(r[j]) {
				j++
			}
			k := j
			for k < len(r) && isDigit(r[k]) {
				k++
			}
			if k > j {
				out = append(out, token{tRef, strings.ToUpper(string(r[i:k])), 0})
			} else {
				out = append(out, token{tName, strings.ToUpper(string(r[i:j])), 0})
			}
			i = k
		case strings.ContainsRune("+-*/^%(),:", c):
			out = append(out, token{tOp, string(c), 0})
			i++
		default:
			return nil, fmt.Errorf("formula: bad char %q", c)
		}
	}
	return out, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) atEnd() bool { return p.pos >= len(p.toks) }
func (p *parser) peek() token { return p.toks[p.pos] }
func (p *parser) next() token { t := p.toks[p.pos]; p.pos++; return t }
func (p *parser) isOp(s string) bool {
	return !p.atEnd() && p.peek().kind == tOp && p.peek().text == s
}
func (p *parser) accept(s string) bool {
	if p.isOp(s) {
		p.pos++
		return true
	}
	return false
}

// expr parses additive terms.
func (p *parser) expr() (node, error) {
	n, err := p.term()
	if err != nil {
		return nil, err
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.next().text
		r, err := p.term()
		if err != nil {
			return nil, err
		}
		n = binNode{op, n, r}
	}
	return n, nil
}

// term parses multiplicative factors.
func (p *parser) term() (node, error) {
	n, err := p.factor()
	if err != nil {
		return nil, err
	}
	for p.isOp("*") || p.isOp("/") || p.isOp("%") {
		op := p.next().text
		r, err := p.factor()
		if err != nil {
			return nil, err
		}
		n = binNode{op, n, r}
	}
	return n, nil
}

// factor parses signs, primaries and power.
func (p *parser) factor() (node, error) {
	if p.accept("-") {
		n, err := p.factor()
		if err != nil {
			return nil, err
		}
		return negNode{n}, nil
	}
	if p.accept("+") {
		return p.factor()
	}
	n, err := p.primary()
	if err != nil {
		return nil, err
	}
	if p.accept("^") {
		r, err := p.factor()
		if err != nil {
			return nil, err
		}
		return binNode{"^", n, r}, nil
	}
	return n, nil
}

// primary parses groups, numbers, refs, ranges, calls.
func (p *parser) primary() (node, error) {
	if p.accept("(") {
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		if !p.accept(")") {
			return nil, fmt.Errorf("formula: missing )")
		}
		return n, nil
	}
	if p.atEnd() {
		return nil, fmt.Errorf("formula: unexpected end")
	}
	t := p.next()
	switch t.kind {
	case tNum:
		return numNode{t.num}, nil
	case tRef:
		if p.accept(":") {
			if p.atEnd() || p.peek().kind != tRef {
				return nil, fmt.Errorf("formula: bad range end")
			}
			return rangeNode{t.text, p.next().text}, nil
		}
		return refNode{t.text}, nil
	case tName:
		if !p.accept("(") {
			return nil, fmt.Errorf("formula: %s needs (", t.text)
		}
		args, err := p.args()
		if err != nil {
			return nil, err
		}
		return funcNode{t.text, args}, nil
	}
	return nil, fmt.Errorf("formula: unexpected %q", t.text)
}

// args parses a comma separated call argument list.
func (p *parser) args() ([]node, error) {
	var args []node
	if p.accept(")") {
		return args, nil
	}
	for {
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		args = append(args, n)
		if p.accept(",") {
			continue
		}
		if p.accept(")") {
			return args, nil
		}
		return nil, fmt.Errorf("formula: expected , or )")
	}
}

// node is a parsed fragment yielding values.
type node interface {
	value(s Sheet) ([]float64, error)
}

type numNode struct{ v float64 }

func (n numNode) value(Sheet) ([]float64, error) { return []float64{n.v}, nil }

type refNode struct{ ref string }

func (n refNode) value(s Sheet) ([]float64, error) {
	v, ok := s.Cell(n.ref)
	if !ok {
		return nil, fmt.Errorf("formula: no value at %s", n.ref)
	}
	return []float64{v}, nil
}

type rangeNode struct{ from, to string }

func (n rangeNode) value(s Sheet) ([]float64, error) { return s.Range(n.from, n.to), nil }

type negNode struct{ a node }

func (n negNode) value(s Sheet) ([]float64, error) {
	v, err := one(n.a, s)
	if err != nil {
		return nil, err
	}
	return []float64{-v}, nil
}

type binNode struct {
	op   string
	a, b node
}

func (n binNode) value(s Sheet) ([]float64, error) {
	x, err := one(n.a, s)
	if err != nil {
		return nil, err
	}
	y, err := one(n.b, s)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "+":
		return []float64{x + y}, nil
	case "-":
		return []float64{x - y}, nil
	case "*":
		return []float64{x * y}, nil
	case "/":
		if y == 0 {
			return nil, fmt.Errorf("formula: divide by zero")
		}
		return []float64{x / y}, nil
	case "%":
		if y == 0 {
			return nil, fmt.Errorf("formula: mod by zero")
		}
		return []float64{math.Mod(x, y)}, nil
	case "^":
		return []float64{math.Pow(x, y)}, nil
	}
	return nil, fmt.Errorf("formula: bad operator %s", n.op)
}

// one evaluates a node that must yield a single value.
func one(n node, s Sheet) (float64, error) {
	v, err := n.value(s)
	if err != nil {
		return 0, err
	}
	if len(v) != 1 {
		return 0, fmt.Errorf("formula: needs a single value")
	}
	return v[0], nil
}

type funcNode struct {
	name string
	args []node
}

func (n funcNode) value(s Sheet) ([]float64, error) {
	vals := make([][]float64, len(n.args))
	var flat []float64
	for i, a := range n.args {
		v, err := a.value(s)
		if err != nil {
			return nil, err
		}
		vals[i] = v
		flat = append(flat, v...)
	}
	return call(n.name, vals, flat)
}

// call applies a named function to its arguments.
func call(name string, vals [][]float64, flat []float64) ([]float64, error) {
	switch name {
	case "SUM":
		return []float64{fold(flat, 0, func(a, b float64) float64 { return a + b })}, nil
	case "PRODUCT":
		return []float64{fold(flat, 1, func(a, b float64) float64 { return a * b })}, nil
	case "COUNT":
		return []float64{float64(len(flat))}, nil
	case "AVERAGE":
		if len(flat) == 0 {
			return nil, fmt.Errorf("formula: AVERAGE of nothing")
		}
		return []float64{fold(flat, 0, func(a, b float64) float64 { return a + b }) / float64(len(flat))}, nil
	case "MIN":
		return extremum(flat, true)
	case "MAX":
		return extremum(flat, false)
	case "ABS":
		v, err := single(vals)
		if err != nil {
			return nil, err
		}
		return []float64{math.Abs(v)}, nil
	case "ROUND":
		return round(vals)
	}
	return nil, fmt.Errorf("formula: unknown function %s", name)
}

// fold reduces a value list down to one number.
func fold(vs []float64, init float64, op func(a, b float64) float64) float64 {
	acc := init
	for _, v := range vs {
		acc = op(acc, v)
	}
	return acc
}

// extremum returns the smallest or largest value.
func extremum(vs []float64, min bool) ([]float64, error) {
	if len(vs) == 0 {
		return nil, fmt.Errorf("formula: no values")
	}
	best := vs[0]
	for _, v := range vs[1:] {
		if (min && v < best) || (!min && v > best) {
			best = v
		}
	}
	return []float64{best}, nil
}

// single checks one scalar argument and returns it.
func single(vals [][]float64) (float64, error) {
	if len(vals) != 1 || len(vals[0]) != 1 {
		return 0, fmt.Errorf("formula: needs one value")
	}
	return vals[0][0], nil
}

// round rounds a value to zero or more digits.
func round(vals [][]float64) ([]float64, error) {
	if len(vals) < 1 || len(vals) > 2 || len(vals[0]) != 1 {
		return nil, fmt.Errorf("formula: ROUND takes 1-2 values")
	}
	v := vals[0][0]
	d := 0.0
	if len(vals) == 2 {
		if len(vals[1]) != 1 {
			return nil, fmt.Errorf("formula: ROUND digits needs one value")
		}
		d = vals[1][0]
	}
	f := math.Pow(10, d)
	return []float64{math.Round(v*f) / f}, nil
}

func isDigit(c rune) bool  { return c >= '0' && c <= '9' }
func isLetter(c rune) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
