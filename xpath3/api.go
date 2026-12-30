package xpath3

import (
	"context"
	"strconv"
	"time"
)

// NamespaceAxis says whether an expression may use the namespace axis, which XPath has deprecated since
// version 2.0 and which a host language need not support.
type NamespaceAxis uint8

const (
	// NamespaceAxisDefault is the default of this version of the package: the axis is supported. A later
	// version may change the default to NamespaceAxisOff; a caller that depends on the axis sets
	// NamespaceAxisOn.
	NamespaceAxisDefault NamespaceAxis = iota
	// NamespaceAxisOn supports the namespace axis.
	NamespaceAxisOn
	// NamespaceAxisOff makes an expression that uses the namespace axis an error (XPST0010).
	NamespaceAxisOff
)

// Language is a version of the XPath language, or a subset of one that a host language defines.
type Language uint8

const (
	// LanguageXPath31 is XPath 3.1, the default.
	LanguageXPath31 Language = iota
	// LanguageXPath20 is XPath 2.0: the syntax added by XPath 3.0 and 3.1 (maps, arrays, inline functions
	// and other function items, let, the operators ||, ! and =>, names written as Q{uri}local) is a static
	// error (XPST0003), and so is a call of a function that the function library of XPath 2.0 does not
	// have (XPST0017). The built-in types of XML Schema 1.1 and their constructor functions stay, as XML
	// Schema 1.1 requires for its assertions. Where XPath 3.1 defines a result differently from XPath 2.0,
	// the result is that of XPath 3.1; docs/adr/0007 lists the differences.
	LanguageXPath20
	// LanguageXSDTypeAlternative is the subset of XPath 2.0 that XML Schema 1.1 requires every processor
	// to support in the test of a type alternative (part 1, section 3.12.6): comparisons of attributes of
	// the context element and literals, optionally cast to a built-in type, combined with and, or and
	// fn:not. An expression of XPath 2.0 outside the subset is an error with the code CodeSubset.
	LanguageXSDTypeAlternative
)

// Expr is a compiled expression. It never changes: one Expr can be evaluated by any number of goroutines.
type Expr struct {
	src    string
	root   expr
	nslots int
	vars   []Name
}

// String returns the text of the expression.
func (e *Expr) String() string { return e.src }

// Compile compiles an XPath 3.1 expression in the static context given by opts.
func Compile(src string, opts CompileOptions) (*Expr, error) {
	return compile(src, opts, true)
}

// compile: fold enables constant folding (XP-016); the tests compare the result with the result without folding.
func compile(src string, opts CompileOptions, fold bool) (*Expr, error) {
	toks, err := tokenize(src)
	if err != nil {
		return nil, err
	}
	formats, ferr := decimalFormats(opts.DecimalFormats)
	if ferr != nil {
		return nil, ferr
	}
	host, herr := hostBuiltins(opts.Functions, opts.Language)
	if herr != nil {
		return nil, herr
	}
	p := &parser{src: src, toks: toks, opts: &opts, max: opts.MaxDepth, fn: &fnScope{}, formats: formats,
		folding: fold && opts.Language != LanguageXSDTypeAlternative, host: host}
	if uri := opts.DefaultCollation; uri != "" {
		if !isAbsoluteURI(uri) && opts.BaseURI != "" {
			uri = resolveURI(uri, opts.BaseURI)
		}
		coll, cerr := findCollation(uri)
		if cerr != nil {
			return nil, cerr
		}
		if coll != codepointCollator {
			p.coll, p.collURI = coll, uri
		}
	}
	switch opts.Language {
	case LanguageXPath31:
	case LanguageXPath20, LanguageXSDTypeAlternative:
		p.v20 = true
		for i := range toks {
			if toks[i].kind == tURIName || toks[i].kind == tURIWild {
				return nil, p.later(&toks[i], "a name written as Q{uri}local")
			}
		}
	default:
		return nil, ownErr(CodeUsage, "unknown CompileOptions.Language")
	}
	if p.max <= 0 {
		p.max = DefaultMaxExprDepth
	}
	for _, v := range opts.Variables {
		p.declare(v)
	}
	root, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.tok().kind != tEOF {
		return nil, p.syntax("unexpected text after the expression")
	}
	if opts.Language == LanguageXSDTypeAlternative {
		if err := checkTypeAlternative(root); err != nil {
			return nil, err
		}
	}
	return &Expr{src: src, root: root, nslots: p.fn.nslots, vars: append([]Name(nil), opts.Variables...)}, nil
}

// EvalOptions are the dynamic context of one evaluation (XPath 3.1, section 2.1.2) and its limits. The zero
// value is the default.
type EvalOptions struct {
	// Variables gives the values of the variables declared in CompileOptions.Variables. A declared variable
	// without a value is an error when the evaluation starts.
	Variables map[Name]Sequence
	// Position and Size are the context position and size; both zero mean 1 and 1 when there is a context
	// item.
	Position, Size int
	// Now is the current date and time (fn:current-dateTime); its zone is the implicit timezone, which
	// applies to dates and times written without a timezone. The zero value means the time when Evaluate
	// is called, in UTC.
	Now time.Time
	// Doc returns the document with the given absolute URI for fn:doc; nil means that no document is
	// available. The package itself never opens a file or a connection.
	Doc func(uri string) (*Document, error)
	// Text returns the resource with the given absolute URI for fn:unparsed-text, fn:unparsed-text-lines,
	// fn:unparsed-text-available and fn:json-doc; nil, or a nil result, means that no resource is available.
	// The package itself never opens a file or a connection.
	Text func(uri string) (*TextResource, error)
	// EmptyDefaultCollection makes the default collection the empty sequence: fn:collection and
	// fn:uri-collection without an argument, or with the empty sequence, return the empty sequence. False
	// means that there is no default collection (FODC0002). Collections with a URI are never available
	// (FODC0002) either way. XML Schema 1.1 requires this for assertions and type alternatives
	// (part 1, 3.13.4.1).
	EmptyDefaultCollection bool
	// MaxSteps limits the work of the evaluation; zero or negative means DefaultMaxSteps. A step is roughly
	// one operation on one item; text counts too, one step for every 8 bytes of a string that the
	// evaluation reads or builds, so that work on long strings is limited as well.
	MaxSteps int
	// MaxSequence limits the length of a sequence; zero or negative means DefaultMaxSequence.
	MaxSequence int
	// MaxStringLength limits the length of a string built by the expression, in bytes; zero or negative
	// means DefaultMaxStringLength.
	MaxStringLength int
	// MaxCallDepth limits the nesting of function calls; zero or negative means DefaultMaxCallDepth.
	MaxCallDepth int
	// MaxMemory limits the memory, in bytes, of the values that the evaluation creates: sequences, strings,
	// maps, arrays and the documents built by fn:parse-xml, fn:json-to-xml and fn:analyze-string. Zero or
	// negative means no limit beyond the others. The package estimates the memory from the sizes of the
	// values, not from the heap, so that the limit gives the same result on every run. The estimate adds up
	// every value created, including values no longer in use, so it is not below the memory that the values
	// hold at any one time; the heap can still grow to about twice the estimate before the garbage collector
	// runs. An expression that copies a large map or array many times reaches the limit sooner than its
	// memory would suggest. For expressions from an untrusted source, 64 MiB is a reasonable value.
	// Exceeding it is CodeLimitMemory.
	MaxMemory int64
	// Budget makes the evaluation count its steps, memory estimate and depth of function calls in a budget
	// shared with other evaluations, and take its limits from there (docs/adr/0013). Limits given above as
	// well apply to this evaluation only, counted from the state of the budget when it starts; the
	// evaluation ends at whichever limit comes first (docs/adr/0014). Nil means a budget of its own.
	Budget *Budget
	// State is a value of the caller for this evaluation, given to its host functions by Call.State.
	State any
}

// TextResource is a resource that EvalOptions.Text returns: its octets and what is known about them from
// outside. The functions decode UTF-8, UTF-16, ISO-8859-1 and US-ASCII.
type TextResource struct {
	// Data holds the octets of the resource.
	Data []byte
	// Encoding is the name of the encoding when it is known from outside the resource, such as the charset
	// parameter of an HTTP header; empty when it is not known. It takes precedence over the encoding that
	// the expression asks for.
	Encoding string
	// MediaType is the media type of the resource, if known. For an XML media type the encoding is read
	// from the resource as XML defines it (byte order mark, XML declaration, otherwise UTF-8).
	MediaType string
}

func orDefault(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

// Evaluate evaluates the expression. item is the context item; nil means that there is none. The context
// stops a running evaluation when it is canceled.
func (e *Expr) Evaluate(ctx context.Context, item Item, opts EvalOptions) (Sequence, error) {
	v, _, err := e.evaluate(ctx, item, opts)
	return v, err
}

// usage: the usage of an evaluation (budget measurement, budget_test.go).
type usage struct {
	steps int
	mem   int64
}

// evaluate is Evaluate that also returns the usage: steps and the memory estimate.
func (e *Expr) evaluate(ctx context.Context, item Item, opts EvalOptions) (Sequence, usage, error) {
	return e.run(ctx, item, opts, nil)
}

// run evaluates the expression; parent is the evaluation that calls Call.Evaluate (nil for Evaluate): the
// counters, current time, resources and state that opts does not give come from it (ADR 0013).
func (e *Expr) run(ctx context.Context, item Item, opts EvalOptions, parent *dynamic) (Sequence, usage, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	d := &dynamic{ctx: ctx, now: opts.Now, opts: dynOptsOf(&opts)}
	var outer *counters
	switch {
	case parent != nil:
		outer = parent.counters
		inherit(d, parent)
	case opts.Budget != nil:
		outer = opts.Budget.c
	}
	switch {
	case outer == nil:
		d.own = newCounters(&opts)
		d.counters = &d.own
	case opts.hasLimits():
		// limits of this evaluation inside the budget (ADR 0014 point 7)
		d.own = outer.within(&opts)
		d.counters = &d.own
		defer outer.absorb(&d.own)
	default:
		d.counters = outer
	}
	if !d.now.IsZero() {
		_, offset := d.now.Zone()
		d.tz = offset / 60
	}
	c := &evalCtx{d: d, vars: make([]Sequence, e.nslots)}
	for i, name := range e.vars {
		v, ok := opts.Variables[name]
		if !ok {
			return nil, usage{}, e.wrap(ownErr(CodeUsage, "variable $"+name.Local+" has no value"))
		}
		for _, it := range v {
			if !validItem(it) {
				return nil, usage{}, e.wrap(ownErr(CodeUsage, "the value of variable $"+name.Local+" holds something that is not an item"))
			}
		}
		c.vars[i] = v
	}
	if item != nil {
		if !validItem(item) {
			return nil, usage{}, e.wrap(ownErr(CodeUsage, "the context item is not an item"))
		}
		c.item, c.pos, c.size = item, opts.Position, opts.Size
		if c.pos == 0 && c.size == 0 {
			c.pos, c.size = 1, 1
		}
		if c.pos < 1 || c.size < c.pos {
			return nil, usage{}, e.wrap(ownErr(CodeUsage, "context position "+strconv.Itoa(c.pos)+" is not within context size "+strconv.Itoa(c.size)))
		}
	}
	if err := ctx.Err(); err != nil {
		x := ownErr(CodeCanceled, "the evaluation was canceled: "+err.Error())
		x.Err = err
		return nil, usage{}, e.wrap(x)
	}
	v, err := e.root.eval(c)
	if err != nil {
		return nil, usage{d.steps, d.mem}, e.wrap(err)
	}
	return v, usage{d.steps, d.mem}, nil
}

// validItem: the value from the caller is a valid item (not a zero value, not nil in an interface).
func validItem(it Item) bool {
	switch v := it.(type) {
	case Atomic:
		return v.typ != TypeInvalid
	case *Node:
		return v != nil
	case *Map:
		return v != nil
	case *Array:
		return v != nil
	case *Function:
		return v != nil && v.call != nil
	}
	return false
}

// wrap appends the text of the expression to the error; it wraps an error from outside the package.
func (e *Expr) wrap(err error) error {
	x, ok := err.(*Error)
	if !ok {
		x = &Error{Code: CodeFunction, Offset: -1, Message: err.Error(), Err: err}
	}
	if x.Expr == "" {
		c := *x
		c.Expr = e.src
		x = &c
	}
	return x
}

// EffectiveBoolean returns the effective boolean value of a sequence (XPath 3.1, section 2.4.3): false for
// the empty sequence, true for a sequence that starts with a node, and for a single boolean, string, URI,
// untyped or numeric value what fn:boolean gives (zero and NaN are false, the empty string is false). Any
// other sequence has no effective boolean value: the error is FORG0006.
func EffectiveBoolean(s Sequence) (bool, error) {
	v, err := ebv(s)
	if err != nil {
		return false, err
	}
	return v, nil
}

// EvaluateBool evaluates the expression as Evaluate does and returns the effective boolean value of the
// result. This is how XML Schema 1.1 reads an assertion and the test of a type alternative.
func (e *Expr) EvaluateBool(ctx context.Context, item Item, opts EvalOptions) (bool, error) {
	v, err := e.Evaluate(ctx, item, opts)
	if err != nil {
		return false, err
	}
	return EffectiveBoolean(v)
}
