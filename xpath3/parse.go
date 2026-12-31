package xpath3

import (
	"math"
	"strconv"
)

// Namespaces of the function library, bound to the usual prefixes unless CompileOptions.Namespaces binds
// them otherwise.
const (
	NamespaceFn    = "http://www.w3.org/2005/xpath-functions"
	NamespaceMath  = "http://www.w3.org/2005/xpath-functions/math"
	NamespaceMap   = "http://www.w3.org/2005/xpath-functions/map"
	NamespaceArray = "http://www.w3.org/2005/xpath-functions/array"
	NamespaceXSI   = "http://www.w3.org/2001/XMLSchema-instance"
)

// DefaultMaxExprDepth is the default limit on the nesting of an expression.
const DefaultMaxExprDepth = 256

// MaxExprLinks limits the links of chains in one expression: binary operators, path steps, predicates, calls and
// lookups after an expression, arrows, and the second and later clauses of for, let, some and every. Each link
// makes the tree one level deeper, and a chain is not nested in the source, so MaxDepth does not see it. The
// limit counts the whole expression, so parentheses do not multiply it; exceeding it is CodeLimitExprDepth.
// Without it a long chain (a|a|… with millions of operators) would overflow the stack, which ends the process.
const MaxExprLinks = 100_000

// maxArity: the largest number of arguments in a reference f#n (for fn:concat, the only function with any number).
const maxArity = 1 << 17

// NamespaceResolver gives the namespace bound to a prefix in the static context of an expression. The empty
// prefix is not looked up: names without a prefix use CompileOptions.DefaultElementNamespace.
type NamespaceResolver interface {
	LookupNamespace(prefix string) (uri string, ok bool)
}

// Namespaces is a NamespaceResolver made of a map from prefix to namespace name.
type Namespaces map[string]string

// LookupNamespace returns the namespace bound to prefix.
func (m Namespaces) LookupNamespace(prefix string) (string, bool) {
	uri, ok := m[prefix]
	return uri, ok
}

// CompileOptions are the static context of an expression (XPath 3.1, section 2.1.1). The zero value is the
// default.
type CompileOptions struct {
	// Namespaces binds the prefixes used in the expression. The prefixes xml, xs, xsi, fn, math, map and
	// array are bound to their usual namespaces unless Namespaces binds them.
	Namespaces NamespaceResolver
	// DefaultElementNamespace is the namespace of element and type names written without a prefix; the
	// empty string means that such names are in no namespace. It is where the xpathDefaultNamespace of XML
	// Schema 1.1 goes, once the caller has resolved ##defaultNamespace, ##targetNamespace and ##local.
	DefaultElementNamespace string
	// Variables are the names of the variables that EvalOptions.Variables gives values to. A reference to
	// any other variable is an error when the expression is compiled (XPST0008).
	Variables []Name
	// BaseURI is the static base URI.
	BaseURI string
	// NamespaceAxis says whether the expression may use the namespace axis.
	NamespaceAxis NamespaceAxis
	// DecimalFormats are the decimal formats that fn:format-number can use; the format under the zero Name is
	// the unnamed one. There is always an unnamed format: the zero DecimalFormat unless this map gives another.
	DecimalFormats map[Name]DecimalFormat
	// MaxDepth limits the nesting of the expression; zero or a negative value means DefaultMaxExprDepth.
	MaxDepth int
	// Language is the version of the language that the expression is written in; the zero value is
	// XPath 3.1.
	Language Language
	// Functions are functions of the caller that the expression can call (docs/adr/0013), in every
	// Language; the subset of XML Schema 1.1 type alternatives allows no call of them.
	Functions []HostFunction
	// DefaultCollation is the URI of the default collation (docs/adr/0014): value and general comparisons
	// of strings, fn:default-collation and the functions called without a collation argument use it. A
	// relative URI is resolved against BaseURI. Empty means the codepoint collation. A collation that the
	// package does not support is FOCH0002 from Compile.
	DefaultCollation string
}

// expr is a node of the expression tree.
type expr interface {
	eval(c *evalCtx) (Sequence, error)
}

// Variable scopes: the binding of a variable and the function scope (the main expression or an inline function) in
// which the variable has a slot number in the frame.
type binding struct {
	parent *binding
	fn     *fnScope
	name   Name
	slot   int
}

type capture struct{ outer, inner int }

type fnScope struct {
	parent   *fnScope
	nslots   int
	captures []capture
	captured map[*binding]int
}

type parser struct {
	src  string
	toks []token
	pos  int
	// host: the functions of the caller (CompileOptions.Functions)
	host map[funcKey]*builtin
	// coll, collURI: the default collation when it is not the codepoint one (nil, "")
	coll    *collator
	collURI string
	opts    *CompileOptions
	// formats: the decimal formats from the options, completed and checked
	formats map[Name]*DecimalFormat
	depth   int
	max     int
	// links: the links of chains so far in the whole expression (MaxExprLinks)
	links int
	vars  *binding
	fn    *fnScope
	// usesFocus: the expression uses the context item (for API checks)
	err *Error
	// v20: the language is XPath 2.0 (CompileOptions.Language); syntax and functions of later versions are an error
	v20 bool
	// folding: constant folding (XP-016); turned off in the subset of XSD 1.1 type alternatives
	folding bool
}

// later reports an error when a construct of a later language version appears in XPath 2.0 mode.
func (p *parser) later(t *token, what string) *Error {
	if !p.v20 {
		return nil
	}
	return p.fail(t.pos, "XPST0003", what+" is not part of XPath 2.0")
}

func (p *parser) fail(pos int, code, msg string) *Error {
	e := xerr(code, msg)
	e.Expr, e.Offset = p.src, pos
	return e
}

func (p *parser) syntax(msg string) *Error {
	return p.fail(p.toks[p.pos].pos, "XPST0003", msg)
}

func (p *parser) tok() *token { return &p.toks[p.pos] }
func (p *parser) peek(n int) *token {
	if p.pos+n >= len(p.toks) {
		return &p.toks[len(p.toks)-1]
	}
	return &p.toks[p.pos+n]
}

func (p *parser) acceptSym(s string) bool {
	if p.tok().is(s) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expectSym(s string) *Error {
	if !p.acceptSym(s) {
		return p.syntax("expected " + strconv.Quote(s))
	}
	return nil
}

func (p *parser) acceptWord(s string) bool {
	if p.tok().isWord(s) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expectWord(s string) *Error {
	if !p.acceptWord(s) {
		return p.syntax("expected " + strconv.Quote(s))
	}
	return nil
}

func (p *parser) enter() *Error {
	p.depth++
	if p.depth > p.max {
		e := ownErr(CodeLimitExprDepth, "the expression is nested deeper than "+strconv.Itoa(p.max))
		e.Expr, e.Offset = p.src, p.tok().pos
		return e
	}
	return nil
}

func (p *parser) leave() { p.depth-- }

// link counts one link of a chain against MaxExprLinks.
func (p *parser) link() *Error {
	p.links++
	if p.links > MaxExprLinks {
		e := ownErr(CodeLimitExprDepth, "the expression has more than "+strconv.Itoa(MaxExprLinks)+
			" operators, steps, predicates, calls and clauses that nest")
		e.Expr, e.Offset = p.src, p.tok().pos
		return e
	}
	return nil
}

var defaultPrefixes = map[string]string{
	"xml": NamespaceXML, "xs": NamespaceXS, "xsi": NamespaceXSI, "fn": NamespaceFn, "math": NamespaceMath,
	"map": NamespaceMap, "array": NamespaceArray, "err": NamespaceErrors,
}

func (p *parser) lookupPrefix(prefix string) (string, bool) {
	if p.opts.Namespaces != nil {
		if uri, ok := p.opts.Namespaces.LookupNamespace(prefix); ok {
			return uri, true
		}
	}
	uri, ok := defaultPrefixes[prefix]
	return uri, ok
}

// How a name without a prefix is resolved.
const (
	nameNoDefault = iota // variables, attributes, keys: no namespace
	nameElement          // elements and types: the default element namespace
	nameFunction         // functions: the fn namespace
)

// eqname resolves a name token (tName or tURIName) to an expanded name.
func (p *parser) eqname(t *token, mode int) (Name, *Error) {
	if t.kind == tURIName {
		if t.uri == "http://www.w3.org/2000/xmlns/" {
			return Name{}, p.fail(t.pos, "XQST0070", "the namespace http://www.w3.org/2000/xmlns/ cannot be used in a name")
		}
		return Name{t.uri, t.local}, nil
	}
	if t.prefix == "" {
		switch mode {
		case nameElement:
			return Name{p.opts.DefaultElementNamespace, t.local}, nil
		case nameFunction:
			return Name{NamespaceFn, t.local}, nil
		}
		return Name{"", t.local}, nil
	}
	uri, ok := p.lookupPrefix(t.prefix)
	if !ok {
		return Name{}, p.fail(t.pos, "XPST0081", "prefix "+strconv.Quote(t.prefix)+" is not bound to a namespace")
	}
	return Name{uri, t.local}, nil
}

func (p *parser) isName() bool {
	k := p.tok().kind
	return k == tName || k == tURIName
}

// Variables.

func (p *parser) declare(name Name) int {
	slot := p.fn.nslots
	p.fn.nslots++
	p.vars = &binding{parent: p.vars, fn: p.fn, name: name, slot: slot}
	return slot
}

func (p *parser) resolve(fn *fnScope, b *binding) int {
	if b.fn == fn {
		return b.slot
	}
	if slot, ok := fn.captured[b]; ok {
		return slot
	}
	outer := p.resolve(fn.parent, b)
	slot := fn.nslots
	fn.nslots++
	if fn.captured == nil {
		fn.captured = map[*binding]int{}
	}
	fn.captured[b] = slot
	fn.captures = append(fn.captures, capture{outer, slot})
	return slot
}

func (p *parser) varRef() (expr, *Error) {
	// after "$"
	if !p.isName() {
		return nil, p.syntax("expected a variable name")
	}
	t := p.tok()
	name, err := p.eqname(t, nameNoDefault)
	if err != nil {
		return nil, err
	}
	p.pos++
	for b := p.vars; b != nil; b = b.parent {
		if b.name == name {
			return &varExpr{slot: p.resolve(p.fn, b), name: name}, nil
		}
	}
	return nil, p.fail(t.pos, "XPST0008", "variable $"+t.local+" is not declared")
}

func (p *parser) varName() (Name, *Error) {
	if err := p.expectSym("$"); err != nil {
		return Name{}, err
	}
	if !p.isName() {
		return Name{}, p.syntax("expected a variable name")
	}
	name, err := p.eqname(p.tok(), nameNoDefault)
	if err != nil {
		return Name{}, err
	}
	p.pos++
	return name, nil
}

// Expressions.

func (p *parser) parseExpr() (expr, *Error) {
	first, err := p.parseExprSingle()
	if err != nil {
		return nil, err
	}
	if !p.tok().is(",") {
		return first, nil
	}
	items := []expr{first}
	for p.acceptSym(",") {
		e, err := p.parseExprSingle()
		if err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return &seqExpr{items}, nil
}

func (p *parser) parseExprSingle() (expr, *Error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()
	t := p.tok()
	if t.kind == tName && t.prefix == "" {
		next := p.peek(1)
		switch {
		case (t.local == "for" || t.local == "let" || t.local == "some" || t.local == "every") && next.is("$"):
			if t.local == "let" {
				if err := p.later(t, "let"); err != nil {
					return nil, err
				}
			}
			return p.parseBinding(t.local)
		case t.local == "if" && next.is("("):
			return p.parseIf()
		}
	}
	return p.parseOr()
}

// parseBinding: for, let, some, every. Each binding is a separate node; the next one nests in the previous one.
func (p *parser) parseBinding(kind string) (expr, *Error) {
	p.pos++
	saved := p.vars
	defer func() { p.vars = saved }()
	type clause struct {
		slot int
		e    expr
	}
	var clauses []clause
	for {
		name, err := p.varName()
		if err != nil {
			return nil, err
		}
		if kind == "let" {
			if err := p.expectSym(":="); err != nil {
				return nil, err
			}
		} else if err := p.expectWord("in"); err != nil {
			return nil, err
		}
		e, err := p.parseExprSingle()
		if err != nil {
			return nil, err
		}
		// the variable is visible only after its own expression
		clauses = append(clauses, clause{p.declare(name), e})
		if !p.acceptSym(",") {
			break
		}
		if err := p.link(); err != nil {
			return nil, err
		}
	}
	word := "return"
	if kind == "some" || kind == "every" {
		word = "satisfies"
	}
	if err := p.expectWord(word); err != nil {
		return nil, err
	}
	body, err := p.parseExprSingle()
	if err != nil {
		return nil, err
	}
	for i := len(clauses) - 1; i >= 0; i-- {
		c := clauses[i]
		switch kind {
		case "for":
			body = &forExpr{slot: c.slot, in: c.e, ret: body}
		case "let":
			body = &letExpr{slot: c.slot, val: c.e, ret: body}
		default:
			body = &quantExpr{every: kind == "every", slot: c.slot, in: c.e, sat: body}
		}
	}
	return body, nil
}

func (p *parser) parseIf() (expr, *Error) {
	p.pos += 2
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if err := p.expectSym(")"); err != nil {
		return nil, err
	}
	if err := p.expectWord("then"); err != nil {
		return nil, err
	}
	then, err := p.parseExprSingle()
	if err != nil {
		return nil, err
	}
	if err := p.expectWord("else"); err != nil {
		return nil, err
	}
	els, err := p.parseExprSingle()
	if err != nil {
		return nil, err
	}
	return p.fold(&ifExpr{cond, then, els}), nil
}

func (p *parser) parseOr() (expr, *Error) {
	l, err := p.parseAnd()
	for err == nil && p.acceptWord("or") {
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseAnd(); err == nil {
			l = p.fold(&logicExpr{or: true, l: l, r: r})
		}
	}
	return l, err
}

func (p *parser) parseAnd() (expr, *Error) {
	l, err := p.parseComparison()
	for err == nil && p.acceptWord("and") {
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseComparison(); err == nil {
			l = p.fold(&logicExpr{l: l, r: r})
		}
	}
	return l, err
}

// Comparison operators.
const (
	opEq = iota
	opNe
	opLt
	opLe
	opGt
	opGe
)

var generalOps = map[string]int{"=": opEq, "!=": opNe, "<": opLt, "<=": opLe, ">": opGt, ">=": opGe}
var valueOps = map[string]int{"eq": opEq, "ne": opNe, "lt": opLt, "le": opLe, "gt": opGt, "ge": opGe}

func (p *parser) parseComparison() (expr, *Error) {
	l, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	t := p.tok()
	var mk func(r expr) expr
	switch t.kind {
	case tSym:
		if op, ok := generalOps[t.text]; ok {
			mk = func(r expr) expr {
				g := &generalCmp{op: op, l: l, r: r, coll: p.coll}
				if !p.v20 {
					g.ns = p.nsSnapshot()
				}
				return p.fold(g)
			}
		} else if t.text == "<<" || t.text == ">>" {
			mk = func(r expr) expr { return &nodeCmp{t.text, l, r} }
		}
	case tName:
		if t.prefix == "" {
			if op, ok := valueOps[t.local]; ok {
				mk = func(r expr) expr { return p.fold(&valueCmp{op: op, l: l, r: r, coll: p.coll}) }
			} else if t.local == "is" {
				mk = func(r expr) expr { return &nodeCmp{"is", l, r} }
			}
		}
	}
	if mk == nil {
		return l, nil
	}
	p.pos++
	r, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	return mk(r), nil
}

func (p *parser) parseConcat() (expr, *Error) {
	l, err := p.parseRange()
	for err == nil && p.tok().is("||") {
		if err := p.later(p.tok(), "the operator ||"); err != nil {
			return nil, err
		}
		p.pos++
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseRange(); err == nil {
			l = p.fold(&concatExpr{l, r})
		}
	}
	return l, err
}

func (p *parser) parseRange() (expr, *Error) {
	l, err := p.parseAdditive()
	if err == nil && p.acceptWord("to") {
		var r expr
		if r, err = p.parseAdditive(); err == nil {
			l = &rangeExpr{l, r}
		}
	}
	return l, err
}

func (p *parser) parseAdditive() (expr, *Error) {
	l, err := p.parseMultiplicative()
	for err == nil && (p.tok().is("+") || p.tok().is("-")) {
		op := p.tok().text[0]
		p.pos++
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseMultiplicative(); err == nil {
			l = p.fold(&arithExpr{op, l, r})
		}
	}
	return l, err
}

func (p *parser) parseMultiplicative() (expr, *Error) {
	l, err := p.parseUnion()
	for err == nil {
		var op byte
		t := p.tok()
		switch {
		case t.is("*"):
			op = '*'
		case t.isWord("div"):
			op = '/'
		case t.isWord("idiv"):
			op = 'i'
		case t.isWord("mod"):
			op = '%'
		default:
			return l, nil
		}
		p.pos++
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseUnion(); err == nil {
			l = p.fold(&arithExpr{op, l, r})
		}
	}
	return l, err
}

func (p *parser) parseUnion() (expr, *Error) {
	l, err := p.parseIntersect()
	for err == nil && (p.tok().is("|") || p.tok().isWord("union")) {
		p.pos++
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseIntersect(); err == nil {
			l = &setExpr{'|', l, r}
		}
	}
	return l, err
}

func (p *parser) parseIntersect() (expr, *Error) {
	l, err := p.parseInstanceOf()
	for err == nil {
		var op byte
		switch {
		case p.tok().isWord("intersect"):
			op = '&'
		case p.tok().isWord("except"):
			op = '-'
		default:
			return l, nil
		}
		p.pos++
		if err = p.link(); err != nil {
			break
		}
		var r expr
		if r, err = p.parseInstanceOf(); err == nil {
			l = &setExpr{op, l, r}
		}
	}
	return l, err
}

func (p *parser) parseInstanceOf() (expr, *Error) {
	l, err := p.parseTreat()
	if err == nil && p.tok().isWord("instance") && p.peek(1).isWord("of") {
		p.pos += 2
		t, err := p.parseSeqType()
		if err != nil {
			return nil, err
		}
		return &instanceExpr{l, t}, nil
	}
	return l, err
}

func (p *parser) parseTreat() (expr, *Error) {
	l, err := p.parseCastable()
	if err == nil && p.tok().isWord("treat") && p.peek(1).isWord("as") {
		p.pos += 2
		t, err := p.parseSeqType()
		if err != nil {
			return nil, err
		}
		return &treatExpr{l, t}, nil
	}
	return l, err
}

func (p *parser) parseCastable() (expr, *Error) {
	l, err := p.parseCast()
	if err == nil && p.tok().isWord("castable") && p.peek(1).isWord("as") {
		p.pos += 2
		t, opt, err := p.parseSingleType()
		if err != nil {
			return nil, err
		}
		return p.fold(&castExpr{e: l, typ: t, optional: opt, castable: true, ns: p.nsSnapshot(), literalOnly: p.literalOnly(l, t)}), nil
	}
	return l, err
}

func (p *parser) parseCast() (expr, *Error) {
	l, err := p.parseArrow()
	if err == nil && p.tok().isWord("cast") && p.peek(1).isWord("as") {
		p.pos += 2
		t, opt, err := p.parseSingleType()
		if err != nil {
			return nil, err
		}
		return p.fold(&castExpr{e: l, typ: t, optional: opt, ns: p.nsSnapshot(), literalOnly: p.literalOnly(l, t)}), nil
	}
	return l, err
}

// literalOnly: in XPath 2.0 a string is cast to xs:QName only when it is a literal (XPath 2.0, 3.10.2);
// XPath 3.0 removed this restriction.
func (p *parser) literalOnly(operand expr, t Type) bool {
	if !p.v20 || t != TypeQName {
		return false
	}
	if lit, ok := operand.(*literalExpr); ok && len(lit.v) == 1 {
		if a, ok := lit.v[0].(Atomic); ok && a.typ == TypeString {
			return false
		}
	}
	return true
}

// nsSnapshot gives a function that resolves prefixes at evaluation time (a cast of a string to xs:QName).
func (p *parser) nsSnapshot() nsLookup {
	opts := p.opts
	return func(prefix string) (string, bool) {
		if prefix == "" {
			return opts.DefaultElementNamespace, true
		}
		if opts.Namespaces != nil {
			if uri, ok := opts.Namespaces.LookupNamespace(prefix); ok {
				return uri, true
			}
		}
		uri, ok := defaultPrefixes[prefix]
		return uri, ok
	}
}

func (p *parser) parseSingleType() (Type, bool, *Error) {
	if !p.isName() {
		return 0, false, p.syntax("expected a type name")
	}
	t := p.tok()
	typ, err := p.atomicType(t, true)
	if err != nil {
		return 0, false, err
	}
	p.pos++
	return typ, p.acceptSym("?"), nil
}

// atomicType resolves the name of an atomic type; cast: the target of a cast (other error codes, forbidden types).
func (p *parser) atomicType(t *token, cast bool) (Type, *Error) {
	name, err := p.eqname(t, nameElement)
	if err != nil {
		return 0, err
	}
	typ, ok := typeByName[name.Local]
	if p.v20 && typ == typeNumeric {
		ok = false // xs:numeric is a type of XPath 3.1
	}
	if cast && p.peek(1).is("(") {
		return 0, p.fail(t.pos, "XPST0003", "expected the name of an atomic type")
	}
	if name.Space != NamespaceXS || !ok || (!typ.atomic() && typ != typeNumeric && typ != typeError && !(cast && typ >= TypeNMTOKENS)) {
		code := "XPST0051"
		if cast {
			code = "XQST0052"
		}
		return 0, p.fail(t.pos, code, "unknown atomic type "+t.local)
	}
	if cast && (typ == TypeAnyAtomic || typ == TypeNOTATION || typ == typeNumeric && false) {
		return 0, p.fail(t.pos, "XPST0080", "cannot cast to "+typ.String())
	}
	return typ, nil
}

func (p *parser) parseArrow() (expr, *Error) {
	l, err := p.parseUnary()
	for err == nil && p.tok().is("=>") {
		if err := p.later(p.tok(), "the operator =>"); err != nil {
			return nil, err
		}
		if err := p.link(); err != nil {
			return nil, err
		}
		p.pos++
		t := p.tok()
		switch {
		case p.isName():
			if !p.peek(1).is("(") {
				return nil, p.syntax("expected an argument list")
			}
			p.pos++
			args, _, err := p.parseArgs(l)
			if err != nil {
				return nil, err
			}
			if l, err = p.staticCall(t, args); err != nil {
				return nil, err
			}
		case t.is("$") || t.is("("):
			var f expr
			if p.acceptSym("$") {
				f, err = p.varRef()
			} else {
				f, err = p.parseParenthesized()
			}
			if err != nil {
				return nil, err
			}
			if !p.tok().is("(") {
				return nil, p.syntax("expected an argument list")
			}
			args, _, err := p.parseArgs(l)
			if err != nil {
				return nil, err
			}
			l = &dynCallExpr{f, args}
		default:
			return nil, p.syntax("expected a function after =>")
		}
	}
	return l, err
}

func (p *parser) parseUnary() (expr, *Error) {
	neg, signed := false, false
	start := p.depth
	for p.tok().is("-") || p.tok().is("+") {
		if p.tok().text == "-" {
			neg = !neg
		}
		signed = true
		p.pos++
		if err := p.enter(); err != nil {
			return nil, err
		}
	}
	p.depth = start
	e, err := p.parseSimpleMap()
	if err != nil || !signed {
		return e, err
	}
	return p.fold(&unaryExpr{neg, e}), nil
}

func (p *parser) parseSimpleMap() (expr, *Error) {
	l, err := p.parsePath()
	for err == nil && p.tok().is("!") {
		if err := p.later(p.tok(), "the operator !"); err != nil {
			return nil, err
		}
		if err := p.link(); err != nil {
			return nil, err
		}
		p.pos++
		var r expr
		if r, err = p.parsePath(); err == nil {
			l = &mapExpr{l, r}
		}
	}
	return l, err
}

// startsStep: the token can start a path step (after a lone "/").
func (p *parser) startsStep() bool {
	t := p.tok()
	switch t.kind {
	case tEOF:
		return false
	case tSym:
		switch t.text {
		case "(", "[", "$", "@", ".", "..", "*", "?":
			return true
		}
		return false
	}
	return true
}

var descendantOrSelfNode = &stepExpr{axis: axisDescendantOrSelf, test: nodeTest{anyName: true}}

func (p *parser) parsePath() (expr, *Error) {
	var l expr
	switch {
	case p.acceptSym("/"):
		l = rootExpr{}
		if !p.startsStep() {
			return l, nil
		}
	case p.acceptSym("//"):
		l = &pathExpr{rootExpr{}, descendantOrSelfNode}
	}
	for {
		step, err := p.parseStep()
		if err != nil {
			return nil, err
		}
		if l == nil {
			l = step
		} else if r := descendantShortcut(l, step); r != nil {
			l = r
		} else {
			l = &pathExpr{l, step}
		}
		switch {
		case p.acceptSym("/"):
		case p.acceptSym("//"):
			l = &pathExpr{l, descendantOrSelfNode}
		default:
			return l, nil
		}
		if err := p.link(); err != nil {
			return nil, err
		}
	}
}

var axisNames = map[string]axis{
	"child": axisChild, "descendant": axisDescendant, "attribute": axisAttribute, "self": axisSelf,
	"descendant-or-self": axisDescendantOrSelf, "following-sibling": axisFollowingSibling,
	"following": axisFollowing, "namespace": axisNamespace, "parent": axisParent, "ancestor": axisAncestor,
	"preceding-sibling": axisPrecedingSibling, "preceding": axisPreceding, "ancestor-or-self": axisAncestorOrSelf,
}

var kindTestNames = map[string]bool{
	"node": true, "text": true, "comment": true, "processing-instruction": true, "element": true,
	"attribute": true, "document-node": true, "schema-element": true, "schema-attribute": true,
	"namespace-node": true,
}

var reservedFunctionNames = map[string]bool{
	"array": true, "attribute": true, "comment": true, "document-node": true, "element": true,
	"empty-sequence": true, "function": true, "if": true, "item": true, "map": true, "namespace-node": true,
	"node": true, "processing-instruction": true, "schema-attribute": true, "schema-element": true,
	"switch": true, "text": true, "typeswitch": true,
}

// later20: names reserved only from XPath 3.0 and 3.1 on (XPath 3.1, appendix H); in XPath 2.0 they are ordinary
// function names, and namespace-node() is not a kind test.
var later20 = map[string]bool{"array": true, "function": true, "map": true, "namespace-node": true, "switch": true}

func (p *parser) reserved(local string) bool {
	return reservedFunctionNames[local] && !(p.v20 && later20[local])
}

func (p *parser) kindTest(local string) bool {
	return kindTestNames[local] && !(p.v20 && local == "namespace-node")
}

func (p *parser) parseStep() (expr, *Error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()
	t := p.tok()
	ax := axisChild
	explicit := false
	switch {
	case t.is(".."):
		p.pos++
		return p.parsePredicates(&stepExpr{axis: axisParent, test: nodeTest{anyName: true}})
	case t.is("@"):
		p.pos++
		ax, explicit = axisAttribute, true
	case t.kind == tName && t.prefix == "" && p.peek(1).is("::"):
		a, ok := axisNames[t.local]
		if !ok {
			return nil, p.syntax("unknown axis " + t.local)
		}
		p.pos += 2
		ax, explicit = a, true
	}
	t = p.tok()
	isStep := explicit
	if !explicit {
		switch t.kind {
		case tPrefixWild, tLocalWild, tURIWild:
			isStep = true
		case tSym:
			isStep = t.text == "*"
		case tName, tURIName:
			next := p.peek(1)
			switch {
			case next.is("("):
				isStep = t.kind == tName && t.prefix == "" && p.kindTest(t.local)
			case next.is("#"):
			case next.is("{") && t.kind == tName && t.prefix == "" && (t.local == "map" || t.local == "array"):
			default:
				isStep = true
			}
		}
	}
	if !isStep {
		return p.parsePostfix()
	}
	test, err := p.parseNodeTest(ax)
	if err != nil {
		return nil, err
	}
	if !explicit && (test.kind == KindAttribute) {
		// attribute(...) without an axis selects the attribute axis (3.3.5)
		ax = axisAttribute
	}
	if !explicit && test.kind == KindNamespace {
		ax = axisNamespace
	}
	if ax == axisNamespace && p.opts.NamespaceAxis == NamespaceAxisOff {
		return nil, p.fail(t.pos, "XPST0010", "the namespace axis is not supported (CompileOptions.NamespaceAxis)")
	}
	return p.parsePredicates(&stepExpr{axis: ax, test: *test})
}

func (p *parser) parsePredicates(s *stepExpr) (expr, *Error) {
	for p.acceptSym("[") {
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if err := p.expectSym("]"); err != nil {
			return nil, err
		}
		s.preds = append(s.preds, e)
	}
	return s, nil
}

// parseNodeTest reads a name test or a kind test in a step on axis ax.
func (p *parser) parseNodeTest(ax axis) (*nodeTest, *Error) {
	principal := KindElement
	switch ax {
	case axisAttribute:
		principal = KindAttribute
	case axisNamespace:
		principal = KindNamespace
	}
	t := p.tok()
	switch t.kind {
	case tSym:
		if t.text == "*" {
			p.pos++
			return &nodeTest{kind: principal, anyName: true}, nil
		}
	case tPrefixWild:
		uri, ok := p.lookupPrefix(t.prefix)
		if !ok {
			return nil, p.fail(t.pos, "XPST0081", "prefix "+strconv.Quote(t.prefix)+" is not bound to a namespace")
		}
		p.pos++
		return &nodeTest{kind: principal, wildLocal: true, space: uri}, nil
	case tURIWild:
		p.pos++
		return &nodeTest{kind: principal, wildLocal: true, space: t.uri}, nil
	case tLocalWild:
		p.pos++
		return &nodeTest{kind: principal, wildSpace: true, local: t.local}, nil
	case tName, tURIName:
		if t.kind == tName && t.prefix == "" && p.kindTest(t.local) && p.peek(1).is("(") {
			return p.parseKindTest()
		}
		mode := nameNoDefault
		if principal == KindElement {
			mode = nameElement
		}
		name, err := p.eqname(t, mode)
		if err != nil {
			return nil, err
		}
		p.pos++
		return &nodeTest{kind: principal, space: name.Space, local: name.Local}, nil
	}
	return nil, p.syntax("expected a node test")
}

func (p *parser) parseKindTest() (*nodeTest, *Error) {
	t := p.tok()
	p.pos += 2
	test := &nodeTest{anyName: true}
	switch t.local {
	case "node":
	case "text":
		test.kind = KindText
	case "comment":
		test.kind = KindComment
	case "namespace-node":
		if err := p.later(t, "the test namespace-node()"); err != nil {
			return nil, err
		}
		test.kind = KindNamespace
	case "processing-instruction":
		test.kind = KindProcInst
		if a := p.tok(); a.kind == tString || a.kind == tName && a.prefix == "" {
			name := a.local
			if a.kind == tString {
				name = collapse(a.text)
				if !isNCName(name) {
					return nil, p.fail(a.pos, "XPTY0004", "the target of a processing instruction must be an NCName")
				}
			}
			p.pos++
			test.anyName, test.local = false, name
		}
	case "document-node":
		test.kind = KindDocument
		if a := p.tok(); a.kind == tName && a.prefix == "" && (a.local == "element" || a.local == "schema-element") && p.peek(1).is("(") {
			inner, err := p.parseKindTest()
			if err != nil {
				return nil, err
			}
			test.docElem = inner
		}
	case "element", "attribute":
		test.kind = KindElement
		mode := nameElement
		if t.local == "attribute" {
			test.kind = KindAttribute
			mode = nameNoDefault
		}
		if !p.tok().is(")") {
			if !p.acceptSym("*") {
				if !p.isName() {
					return nil, p.syntax("expected a name or *")
				}
				name, err := p.eqname(p.tok(), mode)
				if err != nil {
					return nil, err
				}
				p.pos++
				test.anyName, test.space, test.local = false, name.Space, name.Local
			}
			if p.acceptSym(",") {
				if !p.isName() {
					return nil, p.syntax("expected a type name")
				}
				a := p.tok()
				name, err := p.eqname(a, nameElement)
				if err != nil {
					return nil, err
				}
				typ, ok := typeByName[name.Local]
				if name.Space != NamespaceXS || !ok || typ == typeNumeric {
					return nil, p.fail(a.pos, "XPST0008", "unknown type "+a.local)
				}
				p.pos++
				test.hasType, test.typ = true, typ
				if t.local == "element" {
					test.nillable = p.acceptSym("?")
				}
			}
		}
	default: // schema-element, schema-attribute: there are no declarations from a schema
		if !p.isName() {
			return nil, p.syntax("expected a name")
		}
		if _, err := p.eqname(p.tok(), nameElement); err != nil {
			return nil, err
		}
		return nil, p.fail(p.tok().pos, "XPST0008", "there is no schema declaration of "+p.tok().local)
	}
	if err := p.expectSym(")"); err != nil {
		return nil, err
	}
	return test, nil
}

// parsePostfix: a primary expression with predicates, argument lists and lookups.
func (p *parser) parsePostfix() (expr, *Error) {
	e, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		switch t := p.tok(); {
		case t.is("["), t.is("("), t.is("?"):
			if err := p.link(); err != nil {
				return nil, err
			}
		}
		switch t := p.tok(); {
		case t.is("["):
			p.pos++
			pred, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if err := p.expectSym("]"); err != nil {
				return nil, err
			}
			e = &filterExpr{e, pred}
		case t.is("("):
			if err := p.later(t, "a dynamic function call"); err != nil {
				return nil, err
			}
			args, _, err := p.parseArgs(nil)
			if err != nil {
				return nil, err
			}
			e = &dynCallExpr{e, args}
		case t.is("?"):
			if err := p.later(t, "the lookup operator ?"); err != nil {
				return nil, err
			}
			p.pos++
			if e, err = p.parseKeySpecifier(e); err != nil {
				return nil, err
			}
		default:
			return e, nil
		}
	}
}

// parseArgs reads an argument list from "("; first (if given) is the first argument (the => operator).
// The argument "?" gives nil; placeholders says whether there was at least one.
func (p *parser) parseArgs(first expr) (args []expr, placeholders bool, err *Error) {
	p.pos++
	if first != nil {
		args = append(args, first)
	}
	if p.acceptSym(")") {
		return args, false, nil
	}
	for {
		if p.tok().is("?") && (p.peek(1).is(",") || p.peek(1).is(")")) {
			if err := p.later(p.tok(), "an argument placeholder"); err != nil {
				return nil, false, err
			}
			p.pos++
			args = append(args, nil)
			placeholders = true
		} else {
			e, err := p.parseExprSingle()
			if err != nil {
				return nil, false, err
			}
			args = append(args, e)
		}
		if p.acceptSym(")") {
			return args, placeholders, nil
		}
		if err := p.expectSym(","); err != nil {
			return nil, false, err
		}
	}
}

func (p *parser) parseKeySpecifier(base expr) (expr, *Error) {
	t := p.tok()
	l := &lookupExpr{base: base}
	switch {
	case t.kind == tName && t.prefix == "":
		p.pos++
		l.key = Sequence{String(t.local)}
	case t.kind == tInteger:
		p.pos++
		v, err := parseLexical(t.text, TypeInteger, String(t.text), nil)
		if err != nil {
			return nil, p.fail(t.pos, "FOAR0002", "the integer literal is too large")
		}
		l.key = Sequence{v}
	case t.is("*"):
		p.pos++
		l.all = true
	case t.is("("):
		e, err := p.parseParenthesized()
		if err != nil {
			return nil, err
		}
		l.keyExpr = e
	default:
		return nil, p.syntax("expected a key after ?")
	}
	return l, nil
}

func (p *parser) parseParenthesized() (expr, *Error) {
	p.pos++ // "("
	if p.acceptSym(")") {
		return &literalExpr{nil}, nil
	}
	e, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if err := p.expectSym(")"); err != nil {
		return nil, err
	}
	return e, nil
}

func (p *parser) parsePrimary() (expr, *Error) {
	t := p.tok()
	switch t.kind {
	case tInteger:
		p.pos++
		v, err := parseLexical(t.text, TypeInteger, String(t.text), nil)
		if err != nil {
			return nil, p.fail(t.pos, "FOAR0002", "the integer literal is too large")
		}
		return &literalExpr{Sequence{v}}, nil
	case tDecimal:
		p.pos++
		d, ok := parseDec(t.text)
		if !ok {
			return nil, p.fail(t.pos, "FOAR0002", "the decimal literal is too long")
		}
		return &literalExpr{Sequence{decimalValue(d)}}, nil
	case tDouble:
		p.pos++
		f, err := strconv.ParseFloat(t.text, 64)
		if err != nil && !math.IsInf(f, 0) && f != 0 {
			return nil, p.fail(t.pos, "XPST0003", "bad numeric literal")
		}
		return &literalExpr{Sequence{Double(f)}}, nil
	case tString:
		p.pos++
		return &literalExpr{Sequence{String(t.text)}}, nil
	case tSym:
		switch t.text {
		case "$":
			p.pos++
			return p.varRef()
		case "(":
			return p.parseParenthesized()
		case ".":
			p.pos++
			return contextExpr{}, nil
		case "[":
			if err := p.later(t, "an array constructor"); err != nil {
				return nil, err
			}
			p.pos++
			a := &arrayExpr{square: true}
			if p.acceptSym("]") {
				return a, nil
			}
			for {
				e, err := p.parseExprSingle()
				if err != nil {
					return nil, err
				}
				a.members = append(a.members, e)
				if p.acceptSym("]") {
					return a, nil
				}
				if err := p.expectSym(","); err != nil {
					return nil, err
				}
			}
		case "?":
			if err := p.later(t, "the lookup operator ?"); err != nil {
				return nil, err
			}
			p.pos++
			return p.parseKeySpecifier(nil)
		}
	case tName, tURIName:
		next := p.peek(1)
		plain := t.kind == tName && t.prefix == ""
		if p.v20 && (next.is("#") || next.is("{") && plain && (t.local == "map" || t.local == "array")) {
			return nil, p.later(t, "a function item, map or array")
		}
		switch {
		case next.is("#"):
			return p.parseNamedFunctionRef()
		case next.is("{") && plain && t.local == "map":
			return p.parseMapConstructor()
		case next.is("{") && plain && t.local == "array":
			p.pos += 2
			a := &arrayExpr{}
			if !p.tok().is("}") {
				e, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				a.members = []expr{e}
			}
			if err := p.expectSym("}"); err != nil {
				return nil, err
			}
			return a, nil
		case next.is("("):
			if plain && t.local == "function" && !p.v20 {
				return p.parseInlineFunction()
			}
			if plain && p.reserved(t.local) {
				return nil, p.syntax(t.local + " is not a function name")
			}
			p.pos++
			args, _, err := p.parseArgs(nil)
			if err != nil {
				return nil, err
			}
			return p.staticCall(t, args)
		}
	}
	return nil, p.syntax("expected an expression")
}

// staticCall resolves a function call by name and number of arguments.
func (p *parser) staticCall(t *token, args []expr) (expr, *Error) {
	name, err := p.eqname(t, nameFunction)
	if err != nil {
		return nil, err
	}
	f, err := p.lookupFunction(t, name, len(args))
	if err != nil {
		return nil, err
	}
	if p.v20 && name == (Name{Space: NamespaceXS, Local: "QName"}) && len(args) == 1 && args[0] != nil {
		// a constructor is a cast, so it is subject to the same restriction as cast as
		return &castExpr{e: args[0], typ: TypeQName, optional: true, ns: p.nsSnapshot(), literalOnly: p.literalOnly(args[0], TypeQName)}, nil
	}
	for _, a := range args {
		if a == nil {
			return &partialExpr{fn: &funcRefExpr{f: f, static: p.static()}, args: args}, nil
		}
	}
	return p.fold(&callExpr{f: f, args: args, static: p.static()}), nil
}

func (p *parser) lookupFunction(t *token, name Name, arity int) (*builtin, *Error) {
	if f := p.host[funcKey{name, arity}]; f != nil {
		return f, nil
	}
	if p.v20 && !inXPath20(name, arity) {
		return nil, p.fail(t.pos, "XPST0017", "XPath 2.0 has no function "+t.local+" with "+strconv.Itoa(arity)+" arguments")
	}
	if f := findBuiltin(name, arity); f != nil {
		if p.v20 {
			f = signature20(f)
		}
		return f, nil
	}
	if name.Space == NamespaceXS {
		// a constructor function of an atomic type (F&O 18)
		if arity == 1 && constructorType(name.Local) {
			return constructorFunction(typeByName[name.Local], p.nsSnapshot()), nil
		}
	}
	return nil, p.fail(t.pos, "XPST0017", "there is no function "+t.local+" with "+strconv.Itoa(arity)+" arguments")
}

func (p *parser) parseNamedFunctionRef() (expr, *Error) {
	t := p.tok()
	if t.kind == tName && t.prefix == "" && p.reserved(t.local) {
		return nil, p.syntax(t.local + " is not a function name")
	}
	name, err := p.eqname(t, nameFunction)
	if err != nil {
		return nil, err
	}
	p.pos += 2
	a := p.tok()
	if a.kind != tInteger {
		return nil, p.syntax("expected the number of arguments after #")
	}
	arity, perr := strconv.Atoi(a.text)
	if perr != nil || arity > maxArity {
		if name == (Name{NamespaceFn, "concat"}) {
			// fn:concat has any number of arguments; this one exceeds the implementation limit
			return nil, p.fail(a.pos, "FOAR0002", "fn:concat with that many arguments is beyond the limit of "+strconv.Itoa(maxArity))
		}
		return nil, p.fail(a.pos, "XPST0017", "there is no function "+t.local+" with that many arguments")
	}
	p.pos++
	f, err := p.lookupFunction(t, name, arity)
	if err != nil {
		return nil, err
	}
	return &funcRefExpr{f: f, static: p.static()}, nil
}

func (p *parser) parseMapConstructor() (expr, *Error) {
	p.pos += 2
	m := &mapConsExpr{}
	if p.acceptSym("}") {
		return m, nil
	}
	for {
		k, err := p.parseExprSingle()
		if err != nil {
			return nil, err
		}
		if err := p.expectSym(":"); err != nil {
			return nil, err
		}
		v, err := p.parseExprSingle()
		if err != nil {
			return nil, err
		}
		m.keys, m.vals = append(m.keys, k), append(m.vals, v)
		if p.acceptSym("}") {
			return m, nil
		}
		if err := p.expectSym(","); err != nil {
			return nil, err
		}
	}
}

func (p *parser) parseInlineFunction() (expr, *Error) {
	p.pos += 2 // function (
	fn := &fnScope{parent: p.fn}
	savedVars, savedFn := p.vars, p.fn
	p.fn = fn
	defer func() { p.vars, p.fn = savedVars, savedFn }()
	f := &inlineExpr{ret: seqAnyItems}
	seen := map[Name]bool{}
	if !p.acceptSym(")") {
		for {
			pos := p.tok().pos
			name, err := p.varName()
			if err != nil {
				return nil, err
			}
			if seen[name] {
				return nil, p.fail(pos, "XQST0039", "two parameters have the name $"+name.Local)
			}
			seen[name] = true
			typ := seqAnyItems
			if p.acceptWord("as") {
				t, err := p.parseSeqType()
				if err != nil {
					return nil, err
				}
				typ = *t
			}
			p.declare(name)
			f.params = append(f.params, typ)
			if p.acceptSym(")") {
				break
			}
			if err := p.expectSym(","); err != nil {
				return nil, err
			}
		}
	}
	if p.acceptWord("as") {
		t, err := p.parseSeqType()
		if err != nil {
			return nil, err
		}
		f.ret = *t
	}
	if err := p.expectSym("{"); err != nil {
		return nil, err
	}
	if p.tok().is("}") {
		f.body = &literalExpr{nil}
	} else {
		body, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		f.body = body
	}
	if err := p.expectSym("}"); err != nil {
		return nil, err
	}
	f.nslots, f.captures = fn.nslots, fn.captures
	return f, nil
}

// Sequence types.

func (p *parser) parseSeqType() (*seqType, *Error) {
	if p.tok().isWord("empty-sequence") && p.peek(1).is("(") {
		p.pos += 2
		if err := p.expectSym(")"); err != nil {
			return nil, err
		}
		return &seqType{occ: 'e'}, nil
	}
	t, err := p.parseItemType()
	if err != nil {
		return nil, err
	}
	if s := p.tok(); s.kind == tSym && (s.text == "?" || s.text == "*" || s.text == "+") {
		p.pos++
		t.occ = s.text[0]
	}
	return t, nil
}

func (p *parser) parseItemType() (*seqType, *Error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()
	t := p.tok()
	if t.is("(") {
		if err := p.later(t, "a parenthesized item type"); err != nil {
			return nil, err
		}
		p.pos++
		it, err := p.parseItemType()
		if err != nil {
			return nil, err
		}
		return it, p.expectSym(")")
	}
	if !p.isName() {
		return nil, p.syntax("expected a type")
	}
	if t.kind == tName && t.prefix == "" && p.peek(1).is("(") {
		if t.local == "function" || t.local == "map" || t.local == "array" || t.local == "namespace-node" {
			if err := p.later(t, "the item type "+t.local+"()"); err != nil {
				return nil, err
			}
		}
		switch t.local {
		case "item":
			p.pos += 2
			return &seqType{kind: ikItem}, p.expectSym(")")
		case "function":
			p.pos += 2
			if p.acceptSym("*") {
				return &seqType{kind: ikFunction, any: true}, p.expectSym(")")
			}
			ft := &seqType{kind: ikFunction, params: []seqType{}}
			if !p.acceptSym(")") {
				for {
					a, err := p.parseSeqType()
					if err != nil {
						return nil, err
					}
					ft.params = append(ft.params, *a)
					if p.acceptSym(")") {
						break
					}
					if err := p.expectSym(","); err != nil {
						return nil, err
					}
				}
			}
			if err := p.expectWord("as"); err != nil {
				return nil, err
			}
			r, err := p.parseSeqType()
			if err != nil {
				return nil, err
			}
			ft.ret = r
			return ft, nil
		case "map":
			p.pos += 2
			if p.acceptSym("*") {
				return &seqType{kind: ikMap, any: true}, p.expectSym(")")
			}
			if !p.isName() {
				return nil, p.syntax("expected the type of the keys")
			}
			k, err := p.atomicType(p.tok(), false)
			if err != nil {
				return nil, err
			}
			p.pos++
			if err := p.expectSym(","); err != nil {
				return nil, err
			}
			v, err := p.parseSeqType()
			if err != nil {
				return nil, err
			}
			return &seqType{kind: ikMap, atomic: k, ret: v}, p.expectSym(")")
		case "array":
			p.pos += 2
			if p.acceptSym("*") {
				return &seqType{kind: ikArray, any: true}, p.expectSym(")")
			}
			v, err := p.parseSeqType()
			if err != nil {
				return nil, err
			}
			return &seqType{kind: ikArray, ret: v}, p.expectSym(")")
		}
		if p.kindTest(t.local) {
			test, err := p.parseKindTest()
			if err != nil {
				return nil, err
			}
			return &seqType{kind: ikNode, node: test}, nil
		}
		return nil, p.syntax("unknown item type " + t.local)
	}
	typ, err := p.atomicType(t, false)
	if err != nil {
		return nil, err
	}
	p.pos++
	return &seqType{kind: ikAtomic, atomic: typ}, nil
}

// static gives the static context needed by functions at evaluation time.
func (p *parser) static() *staticCtx {
	return &staticCtx{ns: p.nsSnapshot(), baseURI: p.opts.BaseURI, formats: p.formats, host: p.host, coll: p.coll, collURI: p.collURI}
}

// constructorType: the type with this local name in the xs namespace has a constructor function (F&O 18).
func constructorType(local string) bool {
	typ, ok := typeByName[local]
	return ok && typ != TypeAnyAtomic && typ != TypeNOTATION &&
		(typ.atomic() || typ >= TypeNMTOKENS && typ <= TypeENTITIES || typ == typeNumeric || typ == typeError)
}

// staticCtx is the part of the static context visible at evaluation time.
type staticCtx struct {
	ns      nsLookup
	baseURI string
	formats map[Name]*DecimalFormat
	// host: the functions of the caller for fn:function-lookup
	host map[funcKey]*builtin
	// coll, collURI: the default collation when it is not the codepoint one (CompileOptions.DefaultCollation)
	coll    *collator
	collURI string
}
