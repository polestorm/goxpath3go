package xpath3

import (
	"context"
	"math"
	"strconv"
)

// Functions of the caller, the sequence type as a value, a shared budget of evaluations, maps and functions from Go (ADR 0013).

// HostFunction is a function of the caller in the static context of an expression (CompileOptions.Functions).
// An expression can call it like a function of the library: in a function call, in a named function
// reference (name#arity), in a partial application and through fn:function-lookup.
type HostFunction struct {
	// Name is the name of the function. It must have a namespace, and not one of the namespaces of the
	// library (xs, math, map, array, err). The fn namespace is allowed for a function that the library of
	// the chosen Language does not have, such as the XSLT functions current or key (docs/adr/0014).
	Name Name
	// Params are the types of the parameters; their number is the arity of the function. A nil type means
	// item()*. Arguments are converted to these types by the function conversion rules (XPath 3.1, 3.1.5.2)
	// before Call is called.
	Params []*SequenceType
	// Result is the type of the result, nil for item()*. The result of Call is converted to it by the same
	// rules; a result that does not match is the error XPTY0004.
	Result *SequenceType
	// Focus says that the function depends on the focus (context item, position and size): Call.Item gives
	// the focus of the call, and a named function reference keeps the focus of the place where it is made.
	// Without Focus the function sees no focus.
	Focus bool
	// Call computes the function. It may be called by many goroutines at once, as one Expr can be evaluated
	// by many; the state of one evaluation comes from Call.State. An error that is an *Error is reported as
	// it is; any other error gets the code CodeFunction and is kept in Error.Err.
	Call func(call *Call, args []Sequence) (Sequence, error)
}

// Call is the context of one call of a HostFunction or of a function made by NewFunction. It is valid only
// while the call runs.
type Call struct {
	c     *evalCtx
	focus bool
}

// Context returns the context of the evaluation.
func (c *Call) Context() context.Context { return c.c.d.ctx }

// Item returns the context item of the call; nil when there is none or the function does not depend on the
// focus.
func (c *Call) Item() Item {
	if !c.focus {
		return nil
	}
	return c.c.item
}

// Position returns the context position of the call; 0 when Item is nil.
func (c *Call) Position() int {
	if c.Item() == nil {
		return 0
	}
	return c.c.pos
}

// Size returns the context size of the call; 0 when Item is nil.
func (c *Call) Size() int {
	if c.Item() == nil {
		return 0
	}
	return c.c.size
}

// State returns EvalOptions.State of the evaluation.
func (c *Call) State() any { return c.c.d.opts.State }

// Evaluate evaluates another expression inside this call. The evaluation counts its work in the limits of
// the current one and continues its depth of function calls; opts must therefore not give limits
// (CodeUsage). Now, Doc, Text, State and EmptyDefaultCollection are those of the current evaluation unless
// opts gives them; Variables, Position and Size come from opts.
func (c *Call) Evaluate(e *Expr, item Item, opts EvalOptions) (Sequence, error) {
	v, _, err := e.run(c.c.d.ctx, item, opts, c.c.d)
	return v, err
}

// Invoke calls a function, a map or an array with the given arguments, inside the limits of the current
// evaluation.
func (c *Call) Invoke(f Item, args []Sequence) (Sequence, error) {
	if err := validArgs(f, args); err != nil {
		return nil, err
	}
	return callItem(c.c, f, args)
}

func validArgs(f Item, args []Sequence) error {
	if !validItem(f) {
		return ownErr(CodeUsage, "the value to call is not an item")
	}
	for _, a := range args {
		for _, it := range a {
			if !validItem(it) {
				return ownErr(CodeUsage, "an argument holds something that is not an item")
			}
		}
	}
	return nil
}

// hasLimits: opts gives some limit of the evaluation.
func (o *EvalOptions) hasLimits() bool {
	return o.MaxSteps > 0 || o.MaxSequence > 0 || o.MaxStringLength > 0 || o.MaxCallDepth > 0 || o.MaxMemory > 0
}

// inherit: a nested evaluation takes from its parent evaluation what its opts does not give.
func inherit(d, parent *dynamic) {
	o := &d.opts
	if d.now.IsZero() {
		d.now = parent.now
	}
	if o.Doc == nil {
		o.Doc = parent.opts.Doc
		// the same URI gives the same document in the whole evaluation
		if parent.docs == nil {
			parent.docs = map[string]*Document{}
		}
		d.docs = parent.docs
	}
	if o.Text == nil {
		o.Text = parent.opts.Text
		if parent.texts == nil {
			parent.texts = map[string]textResult{}
		}
		d.texts = parent.texts
	}
	if o.State == nil {
		o.State = parent.opts.State
	}
	o.EmptyDefaultCollection = o.EmptyDefaultCollection || parent.opts.EmptyDefaultCollection
}

// Budget holds the limits and the work of several evaluations, so that they count together: the steps, the
// memory estimate and the depth of function calls of every evaluation that names it in EvalOptions.Budget
// add up. A Budget must not be used by two evaluations at the same time.
type Budget struct {
	c *counters
}

// NewBudget returns a budget with the limits of opts (MaxSteps, MaxSequence, MaxStringLength, MaxCallDepth,
// MaxMemory; zero values mean the defaults, as in EvalOptions). The other fields of opts are not used.
func NewBudget(opts EvalOptions) *Budget {
	c := newCounters(&opts)
	return &Budget{&c}
}

// Charge adds work of the caller to the budget: steps and a memory estimate in bytes (zero or less for none;
// the memory counts only when the budget has a MaxMemory). Exceeding a limit gives the error that an
// evaluation would give (CodeLimitSteps, CodeLimitMemory), and the budget stays exhausted: a later evaluation
// in it ends with the same error as soon as it counts a step or a value (docs/adr/0014).
func (b *Budget) Charge(steps int, memory int64) error {
	c := b.c
	if steps > 0 {
		c.steps += steps
		if c.steps > c.maxSteps {
			return ownErr(CodeLimitSteps, "the budget took more than "+strconv.Itoa(c.maxSteps)+" steps")
		}
	}
	if memory > 0 && c.maxMemory != math.MaxInt64 {
		c.mem += memory
		if c.mem > c.maxMemory {
			return memoryError(c.maxMemory)
		}
	}
	return nil
}

// Steps returns the steps counted so far.
func (b *Budget) Steps() int { return b.c.steps }

// Memory returns the memory estimate counted so far, in bytes; zero when the budget has no MaxMemory, as
// the estimate is only made with a limit.
func (b *Budget) Memory() int64 { return b.c.mem }

// SequenceType is a compiled sequence type (XPath 3.1, 2.5.4), such as xs:integer? or element(a)*.
type SequenceType struct {
	t seqType
}

// ParseSequenceType compiles a sequence type. Prefixes are resolved by opts.Namespaces, and names of
// elements and types without a prefix are in opts.DefaultElementNamespace. opts.Language applies.
func ParseSequenceType(src string, opts CompileOptions) (*SequenceType, error) {
	toks, err := tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &parser{src: src, toks: toks, opts: &opts, max: opts.MaxDepth, fn: &fnScope{},
		v20: opts.Language != LanguageXPath31}
	if p.max <= 0 {
		p.max = DefaultMaxExprDepth
	}
	t, err := p.parseSeqType()
	if err != nil {
		return nil, err
	}
	if p.tok().kind != tEOF {
		return nil, p.syntax("unexpected text after the sequence type")
	}
	return &SequenceType{*t}, nil
}

// String returns the sequence type in the syntax of XPath; names are written as Q{uri}local.
func (t *SequenceType) String() string { return t.t.String() }

// Matches reports whether v is an instance of the type (instance of).
func (t *SequenceType) Matches(v Sequence) bool { return t.t.matches(v) }

// Convert converts v to the type by the function conversion rules (XPath 3.1, 3.1.5.2), as an argument
// of a function is converted: atomization, casting of xs:untypedAtomic, numeric promotion, coercion of
// functions. A value that cannot be converted is the error XPTY0004, or the error of the cast.
func (t *SequenceType) Convert(v Sequence) (Sequence, error) {
	for _, it := range v {
		if !validItem(it) {
			return nil, ownErr(CodeUsage, "the value holds something that is not an item")
		}
	}
	opts := EvalOptions{}
	d := &dynamic{ctx: context.Background()}
	d.own = newCounters(&opts)
	d.counters = &d.own
	c := &evalCtx{d: d}
	return convert(c, v, &t.t, func() string { return "the value" })
}

func typeOrAny(t *SequenceType) seqType {
	if t == nil {
		return seqAnyItems
	}
	return t.t
}

// reservedFunctionSpace: the namespaces of library functions, in which the caller adds no functions; in fn the
// caller may add a function that the library of the language does not have (XSLT functions, ADR 0014 point 1).
func reservedFunctionSpace(name Name, arity int, lang Language) bool {
	switch name.Space {
	case NamespaceFn:
		return libraryHas(name, arity, lang)
	case "", NamespaceXS, NamespaceMath, NamespaceMap, NamespaceArray, NamespaceErrors:
		return true
	}
	return false
}

// libraryHas reports whether the library of the language has a function with the name and number of arguments.
func libraryHas(name Name, arity int, lang Language) bool {
	if lang != LanguageXPath31 && !inXPath20(name, arity) {
		return false
	}
	return findBuiltin(name, arity) != nil || name.Space == NamespaceXS && arity == 1 && constructorType(name.Local)
}

// hostBuiltins turns the functions of the caller into functions in the form of library ones (checked at Compile).
func hostBuiltins(fns []HostFunction, lang Language) (map[funcKey]*builtin, *Error) {
	if len(fns) == 0 {
		return nil, nil
	}
	out := make(map[funcKey]*builtin, len(fns))
	for i := range fns {
		h := &fns[i]
		switch {
		case h.Name.Space == NamespaceFn && reservedFunctionSpace(h.Name, len(h.Params), lang):
			return nil, ownErr(CodeUsage, "the host function fn:"+h.Name.Local+" would replace a library function")
		case reservedFunctionSpace(h.Name, len(h.Params), lang):
			return nil, ownErr(CodeUsage, "the host function "+h.Name.Local+" must have a namespace other than those of the library")
		case h.Name.Local == "":
			return nil, ownErr(CodeUsage, "a host function has no local name")
		case h.Call == nil:
			return nil, ownErr(CodeUsage, "the host function "+h.Name.Local+" has no Call")
		case len(h.Params) > maxArity:
			return nil, ownErr(CodeUsage, "the host function "+h.Name.Local+" has too many parameters")
		}
		k := funcKey{h.Name, len(h.Params)}
		if _, ok := out[k]; ok {
			return nil, ownErr(CodeUsage, "the host function "+h.Name.Local+" with "+strconv.Itoa(len(h.Params))+" parameters is given twice")
		}
		out[k] = hostBuiltin(*h)
	}
	return out, nil
}

func hostBuiltin(h HostFunction) *builtin {
	b := &builtin{name: h.Name, params: make([]seqType, len(h.Params)), ret: typeOrAny(h.Result), focus: h.Focus, host: true}
	for i, p := range h.Params {
		b.params[i] = typeOrAny(p)
	}
	call := h.Call
	b.impl = func(c *evalCtx, _ *staticCtx, args []Sequence) (Sequence, error) {
		return callHost(c, call, h.Focus, &b.ret, h.Name.Local, args)
	}
	return b
}

// callHost calls a function from Go: call depth and cost as for a call of a function item, the result
// checked and converted to the result type.
func callHost(c *evalCtx, call func(*Call, []Sequence) (Sequence, error), focus bool, ret *seqType, name string,
	args []Sequence) (Sequence, error) {
	d := c.d
	if d.callDepth >= d.maxCallDepth {
		return nil, ownErr(CodeLimitCallDepth, "function calls are nested deeper than "+strconv.Itoa(d.maxCallDepth))
	}
	if err := c.step(callSteps); err != nil {
		return nil, err
	}
	d.callDepth++
	out, err := call(&Call{c: c, focus: focus}, args)
	d.callDepth--
	if err != nil {
		return nil, err
	}
	for _, it := range out {
		if !validItem(it) {
			return nil, ownErr(CodeUsage, "the function "+name+" returned something that is not an item")
		}
	}
	return convert(c, out, ret, func() string { return "the result of " + name + "()" })
}

// HasFunction reports whether a call of the function with the given name and number of arguments would
// compile with opts: a function of the library in opts.Language, a constructor function of a type, or a
// function of opts.Functions.
func HasFunction(name Name, arity int, opts CompileOptions) bool {
	for i := range opts.Functions {
		if opts.Functions[i].Name == name && len(opts.Functions[i].Params) == arity {
			return true
		}
	}
	return libraryHas(name, arity, opts.Language)
}

// MapEntry is an entry of a map made by NewMap.
type MapEntry struct {
	// Key is the key of the entry.
	Key Atomic
	// Value is the value of the entry.
	Value Sequence
}

// NewMap returns a map with the given entries, in their order. Keys are compared as map:merge compares them
// (op:same-key: 1 and 1.0 are the same key); a key given twice, or a value that is not an item, is an error
// with the code CodeUsage.
func NewMap(entries []MapEntry) (*Map, error) {
	m := &Map{index: make(map[string]int, len(entries))}
	for _, e := range entries {
		if err := validEntry(e.Key, e.Value); err != nil {
			return nil, err
		}
		if m.set(e.Key, e.Value) {
			return nil, ownErr(CodeUsage, "the key "+e.Key.String()+" is given twice")
		}
	}
	return m, nil
}

func validEntry(k Atomic, v Sequence) error {
	if k.typ == TypeInvalid {
		return ownErr(CodeUsage, "a map key is the zero Atomic")
	}
	for _, it := range v {
		if !validItem(it) {
			return ownErr(CodeUsage, "a map value holds something that is not an item")
		}
	}
	return nil
}

// Put returns a new map with the entry for k set to v, as map:put does; m does not change. k must not be the
// zero Atomic, and v must hold only items: Put panics otherwise.
func (m *Map) Put(k Atomic, v Sequence) *Map {
	if err := validEntry(k, v); err != nil {
		panic(err)
	}
	out := m.clone()
	out.set(k, v)
	return out
}

// NewFunction returns a function item computed by call; a zero name makes an anonymous function. params and
// result are as in HostFunction. The function sees no focus.
func NewFunction(name Name, params []*SequenceType, result *SequenceType, call func(call *Call, args []Sequence) (Sequence, error)) *Function {
	f := &Function{name: name, params: make([]seqType, len(params)), ret: typeOrAny(result)}
	for i, p := range params {
		f.params[i] = typeOrAny(p)
	}
	ret := &f.ret
	f.call = func(c *evalCtx, args []Sequence) (Sequence, error) {
		out, err := call(&Call{c: c}, args)
		if err != nil {
			return nil, err
		}
		for _, it := range out {
			if !validItem(it) {
				return nil, ownErr(CodeUsage, "the function "+name.Local+" returned something that is not an item")
			}
		}
		v, err := convert(c, out, ret, func() string { return "the result of the function" })
		if err != nil {
			return nil, err
		}
		return v, c.chargeResult(v)
	}
	return f
}

// Invoke calls the function with the given arguments, outside any evaluation: the arguments are converted
// to the types of its parameters, and the work is counted in the limits of opts (or in opts.Budget). The
// context item of the call is absent.
func (f *Function) Invoke(ctx context.Context, args []Sequence, opts EvalOptions) (Sequence, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := validArgs(f, args); err != nil {
		return nil, err
	}
	d := &dynamic{ctx: ctx, now: opts.Now, opts: dynOptsOf(&opts)}
	if opts.Budget != nil {
		if opts.hasLimits() {
			return nil, ownErr(CodeUsage, "EvalOptions gives limits together with a Budget")
		}
		d.counters = opts.Budget.c
	} else {
		d.own = newCounters(&opts)
		d.counters = &d.own
	}
	if !d.now.IsZero() {
		_, offset := d.now.Zone()
		d.tz = offset / 60
	}
	v, err := callItem(&evalCtx{d: d}, f, args)
	if err != nil {
		if _, ok := err.(*Error); !ok {
			err = &Error{Code: CodeFunction, Offset: -1, Message: err.Error(), Err: err}
		}
		return nil, err
	}
	return v, nil
}
