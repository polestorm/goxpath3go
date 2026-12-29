package xpath3

import (
	"strconv"
)

// builtin is a library function with a fixed number of arguments.
type builtin struct {
	name   Name
	params []seqType
	ret    seqType
	// impl gets the arguments already converted to the parameter types
	impl func(c *evalCtx, s *staticCtx, args []Sequence) (Sequence, error)
	// focus: the function depends on the focus (context item, position, size); a reference to it remembers the focus
	focus bool
	// host: a function of the caller (CompileOptions.Functions, ADR 0013)
	host bool
}

type funcKey struct {
	name  Name
	arity int
}

var builtins = map[funcKey]*builtin{}

// findBuiltin looks up a library function; fn:concat has any number of arguments from two up.
func findBuiltin(name Name, arity int) *builtin {
	if f, ok := builtins[funcKey{name, arity}]; ok {
		return f
	}
	if name.Space == NamespaceFn && name.Local == "concat" && arity >= 2 {
		params := make([]seqType, arity)
		for i := range params {
			params[i] = seqType{kind: ikAtomic, atomic: TypeAnyAtomic, occ: '?'}
		}
		return &builtin{name: name, params: params, ret: seqType{kind: ikAtomic, atomic: TypeString}, impl: fnConcat}
	}
	return nil
}

// convert applies the rules for converting a function argument to the expected type (XPath 3.1, 3.1.5.2).
func convert(c *evalCtx, v Sequence, t *seqType, what func() string) (Sequence, error) {
	if t.kind == ikItem && t.occ == '*' {
		return v, nil
	}
	if t.kind == ikAtomic && t.occ != 'e' {
		a, xe := atomize(v)
		if xe != nil {
			return nil, xe
		}
		v = a
		var out Sequence // copy only at the first change
		for i, it := range v {
			x := it.(Atomic)
			changed := false
			switch {
			case x.typ == TypeUntypedAtomic && t.atomic != TypeUntypedAtomic && t.atomic != TypeAnyAtomic:
				target := t.atomic
				if target == typeNumeric {
					target = TypeDouble
				}
				if target == TypeQName || target == TypeNOTATION {
					return nil, xerr("XPTY0117", what()+": xs:untypedAtomic cannot be converted to "+target.String())
				}
				r, xe := castAtomic(x, target, nil)
				if xe != nil {
					return nil, xe
				}
				x, changed = r, true
			case t.atomic == TypeDouble && x.typ.isNumeric() && x.typ.primitive() != TypeDouble:
				x, changed = Double(x.Float64()), true
			case t.atomic == TypeFloat && x.typ.primitive() == TypeDecimal:
				x, changed = Atomic{typ: TypeFloat, f: float64(float32(x.Float64()))}, true
			case t.atomic == TypeString && x.typ.primitive() == TypeAnyURI:
				x, changed = String(x.s), true
			}
			if changed {
				if out == nil {
					out = append(make(Sequence, 0, len(v)), v[:i]...)
				}
			}
			if out != nil {
				out = append(out, x)
			}
		}
		if out != nil {
			v = out
		}
	} else if t.kind == ikFunction && !t.any {
		// function coercion: a function with the same number of arguments gets the expected signature
		var out Sequence
		for i, it := range v {
			if t.matchesItem(it) {
				if out != nil {
					out = append(out, it)
				}
				continue
			}
			f, ok := coerceFunction(it, t)
			if !ok {
				return nil, xerr("XPTY0004", what()+" is "+describe(v[i:i+1])+", not "+t.String())
			}
			if out == nil {
				out = append(make(Sequence, 0, len(v)), v[:i]...)
			}
			out = append(out, f)
		}
		if out != nil {
			v = out
		}
	}
	if !t.matches(v) {
		return nil, xerr("XPTY0004", what()+" is "+describe(v)+", not "+t.String())
	}
	return v, nil
}

// coerceFunction wraps a function (also a map and an array) in a function with signature t.
func coerceFunction(it Item, t *seqType) (*Function, bool) {
	arity := -1
	switch f := it.(type) {
	case *Function:
		arity = len(f.params)
	case *Map, *Array:
		arity = 1
	}
	if arity != len(t.params) {
		return nil, false
	}
	ret := *t.ret
	return &Function{
		params: t.params,
		ret:    ret,
		call: func(c *evalCtx, args []Sequence) (Sequence, error) {
			v, err := callItem(c, it, args)
			if err != nil {
				return nil, err
			}
			return convert(c, v, &ret, func() string { return "the result of the function" })
		},
	}, true
}

// callSteps: the number of steps a call of an item that is a function costs (measurement: ADR 0008).
const callSteps = 4

// callItem calls a function, map or array with ready arguments (XPath 3.1, 3.2.2).
func callItem(c *evalCtx, f Item, args []Sequence) (Sequence, error) {
	switch fn := f.(type) {
	case *Function:
		if len(args) != len(fn.params) {
			return nil, xerr("XPTY0004", "a function with "+strconv.Itoa(len(fn.params))+" parameters is called with "+strconv.Itoa(len(args))+" arguments")
		}
		if !fn.raw {
			conv := make([]Sequence, len(args))
			for i := range args {
				v, err := convert(c, args[i], &fn.params[i], func() string { return "argument " + strconv.Itoa(i+1) + " of the function" })
				if err != nil {
					return nil, err
				}
				conv[i] = v
			}
			args = conv
		}
		for _, a := range args {
			if err := c.chargeText(a); err != nil {
				return nil, err
			}
		}
		d := c.d
		if d.callDepth >= d.maxCallDepth {
			return nil, ownErr(CodeLimitCallDepth, "function calls are nested deeper than "+strconv.Itoa(d.maxCallDepth))
		}
		// a function call (frame, conversion of arguments and result) costs more than a plain step
		if err := c.step(callSteps); err != nil {
			return nil, err
		}
		d.callDepth++
		v, err := fn.call(c, args)
		d.callDepth--
		if err != nil {
			return nil, err
		}
		return v, c.chargeText(v)
	case *Map:
		k, err := singleKey(args, "a map")
		if err != nil {
			return nil, err
		}
		v, _ := fn.Get(k)
		return v, nil
	case *Array:
		k, err := singleKey(args, "an array")
		if err != nil {
			return nil, err
		}
		return arrayMember(fn, k)
	}
	return nil, xerr("XPTY0004", "the value called as a function is "+describe(Sequence{f}))
}

func singleKey(args []Sequence, what string) (Atomic, error) {
	if len(args) != 1 {
		return Atomic{}, xerr("XPTY0004", what+" is called with "+strconv.Itoa(len(args))+" arguments, not one")
	}
	a, xe := atomize(args[0])
	if xe != nil {
		return Atomic{}, xe
	}
	if len(a) != 1 {
		return Atomic{}, xerr("XPTY0004", "the argument of "+what+" called as a function must be one atomic value")
	}
	return a[0].(Atomic), nil
}

func arrayMember(a *Array, k Atomic) (Sequence, error) {
	if k.typ == TypeUntypedAtomic {
		v, xe := castAtomic(k, TypeInteger, nil)
		if xe != nil {
			return nil, xe
		}
		k = v
	}
	if !k.typ.isInteger() {
		return nil, xerr("XPTY0004", "the position in an array is "+k.typ.String()+", not xs:integer")
	}
	if k.big != nil || k.i < 1 || k.i > int64(len(a.members)) {
		return nil, xerr("FOAY0001", "position "+k.String()+" is outside the array of "+strconv.Itoa(len(a.members))+" members")
	}
	return a.members[k.i-1], nil
}

// evalArgs evaluates the arguments of a call.
func evalArgs(c *evalCtx, args []expr) ([]Sequence, error) {
	out := make([]Sequence, len(args))
	for i, a := range args {
		v, err := a.eval(c)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// callExpr: a call of a library function known at compile time.
type callExpr struct {
	f      *builtin
	args   []expr
	static *staticCtx
}

func (e *callExpr) eval(c *evalCtx) (Sequence, error) {
	args, err := evalArgs(c, e.args)
	if err != nil {
		return nil, err
	}
	return callBuiltin(c, e.f, e.static, args)
}

func callBuiltin(c *evalCtx, f *builtin, s *staticCtx, args []Sequence) (Sequence, error) {
	for i := range args {
		v, err := convert(c, args[i], &f.params[i], func() string {
			return "argument " + strconv.Itoa(i+1) + " of " + f.name.Local + "()"
		})
		if err != nil {
			return nil, err
		}
		args[i] = v
		if err := c.chargeText(v); err != nil {
			return nil, err
		}
	}
	if err := c.step(1); err != nil {
		return nil, err
	}
	out, err := f.impl(c, s, args)
	if err != nil {
		return nil, err
	}
	if err := c.chargeResult(out); err != nil {
		return nil, err
	}
	return out, c.chargeText(out)
}

// funcRefExpr: a reference to a library function by name (name#arity).
type funcRefExpr struct {
	f      *builtin
	static *staticCtx
}

func (e *funcRefExpr) eval(c *evalCtx) (Sequence, error) {
	return Sequence{builtinItem(c, e.f, e.static)}, nil
}

// builtinItem makes a function item from a library function; a function dependent on the focus remembers the focus
// from the moment of creation (XPath 3.1, 3.1.6).
func builtinItem(c *evalCtx, f *builtin, s *staticCtx) *Function {
	fn := &Function{name: f.name, params: f.params, ret: f.ret}
	if f.focus {
		saved := *c
		fn.call = func(c *evalCtx, args []Sequence) (Sequence, error) {
			fc := evalCtx{d: c.d, vars: c.vars, item: saved.item, pos: saved.pos, size: saved.size}
			out, err := f.impl(&fc, s, args)
			if err != nil {
				return nil, err
			}
			return out, c.chargeResult(out)
		}
	} else {
		fn.call = func(c *evalCtx, args []Sequence) (Sequence, error) {
			out, err := f.impl(c, s, args)
			if err != nil {
				return nil, err
			}
			return out, c.chargeResult(out)
		}
	}
	return fn
}

// dynCallExpr: a dynamic call F(args); a nil argument is an argument placeholder (partial application).
type dynCallExpr struct {
	fn   expr
	args []expr
}

func (e *dynCallExpr) eval(c *evalCtx) (Sequence, error) {
	for _, a := range e.args {
		if a == nil {
			return (&partialExpr{fn: e.fn, args: e.args}).eval(c)
		}
	}
	f, err := e.fn.eval(c)
	if err != nil {
		return nil, err
	}
	if len(f) != 1 {
		return nil, xerr("XPTY0004", "the value called as a function is "+describe(f))
	}
	args, err := evalArgs(c, e.args)
	if err != nil {
		return nil, err
	}
	return callItem(c, f[0], args)
}

// partialExpr: partial application of a function (XPath 3.1, 3.2.2.1 and 3.1.5.1).
type partialExpr struct {
	fn   expr
	args []expr
}

func (e *partialExpr) eval(c *evalCtx) (Sequence, error) {
	f, err := e.fn.eval(c)
	if err != nil {
		return nil, err
	}
	if len(f) != 1 {
		return nil, xerr("XPTY0004", "the value called as a function is "+describe(f))
	}
	var params []seqType
	ret := seqAnyItems
	switch fn := f[0].(type) {
	case *Function:
		if len(fn.params) != len(e.args) {
			return nil, xerr("XPTY0004", "a function with "+strconv.Itoa(len(fn.params))+" parameters is given "+strconv.Itoa(len(e.args))+" arguments")
		}
		params, ret = fn.params, fn.ret
	case *Map, *Array:
		if len(e.args) != 1 {
			return nil, xerr("XPTY0004", "a map or an array takes one argument")
		}
		params = []seqType{{kind: ikAtomic, atomic: TypeAnyAtomic}}
	default:
		return nil, xerr("XPTY0004", "the value called as a function is "+describe(f))
	}
	fixed := make([]Sequence, len(e.args))
	var open []int
	var openParams []seqType
	for i, a := range e.args {
		if a == nil {
			open = append(open, i)
			openParams = append(openParams, params[i])
			continue
		}
		v, err := a.eval(c)
		if err != nil {
			return nil, err
		}
		if v, err = convert(c, v, &params[i], func() string { return "argument " + strconv.Itoa(i+1) + " of the function" }); err != nil {
			return nil, err
		}
		fixed[i] = v
	}
	target := f[0]
	return Sequence{&Function{
		params: openParams,
		ret:    ret,
		call: func(c *evalCtx, args []Sequence) (Sequence, error) {
			all := append([]Sequence(nil), fixed...)
			for i, pos := range open {
				all[pos] = args[i]
			}
			return callItem(c, target, all)
		},
	}}, nil
}

// inlineExpr: an inline function (XPath 3.1, 3.1.7).
type inlineExpr struct {
	params   []seqType
	ret      seqType
	body     expr
	nslots   int
	captures []capture
}

func (e *inlineExpr) eval(c *evalCtx) (Sequence, error) {
	// closure: the values of variables from the outer scope at the moment the function is created
	closed := make([]Sequence, len(e.captures))
	for i, cp := range e.captures {
		closed[i] = c.vars[cp.outer]
	}
	return Sequence{&Function{
		params: e.params,
		ret:    e.ret,
		call: func(c *evalCtx, args []Sequence) (Sequence, error) {
			frame := make([]Sequence, e.nslots)
			copy(frame, args)
			for i, cp := range e.captures {
				frame[cp.inner] = closed[i]
			}
			// the function body has no focus
			fc := evalCtx{d: c.d, vars: frame}
			v, err := e.body.eval(&fc)
			if err != nil {
				return nil, err
			}
			return convert(c, v, &e.ret, func() string { return "the result of the function" })
		},
	}}, nil
}

// mapConsExpr: a map constructor.
type mapConsExpr struct{ keys, vals []expr }

func (e *mapConsExpr) eval(c *evalCtx) (Sequence, error) {
	if err := c.chargeMap(len(e.keys)); err != nil {
		return nil, err
	}
	m := newMap(len(e.keys))
	for i := range e.keys {
		k, ok, err := evalOptional(c, e.keys[i], "a key of a map")
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, xerr("XPTY0004", "a key of a map is an empty sequence")
		}
		v, err := e.vals[i].eval(c)
		if err != nil {
			return nil, err
		}
		if m.set(k, v) {
			return nil, xerr("XQDY0137", "two entries of a map constructor have the key "+strconv.Quote(k.String()))
		}
	}
	return Sequence{m}, nil
}

// arrayExpr: an array constructor; the square one has a member per expression, the curly one per result item.
type arrayExpr struct {
	square  bool
	members []expr
}

func (e *arrayExpr) eval(c *evalCtx) (Sequence, error) {
	if e.square {
		if err := c.chargeArray(len(e.members)); err != nil {
			return nil, err
		}
		members := make([]Sequence, len(e.members))
		for i, m := range e.members {
			v, err := m.eval(c)
			if err != nil {
				return nil, err
			}
			members[i] = v
		}
		return Sequence{&Array{members}}, nil
	}
	if len(e.members) == 0 {
		return Sequence{&Array{}}, nil
	}
	v, err := e.members[0].eval(c)
	if err != nil {
		return nil, err
	}
	if err := c.chargeArray(len(v)); err != nil {
		return nil, err
	}
	members := make([]Sequence, len(v))
	for i := range v {
		members[i] = v[i : i+1 : i+1]
	}
	return Sequence{&Array{members}}, nil
}

// lookupExpr: lookup in a map or an array (the ? operator); base == nil is the unary form.
type lookupExpr struct {
	base    expr
	key     Sequence
	keyExpr expr
	all     bool
}

func (e *lookupExpr) eval(c *evalCtx) (Sequence, error) {
	var base Sequence
	if e.base == nil {
		it, err := c.contextItem()
		if err != nil {
			return nil, err
		}
		base = Sequence{it}
	} else {
		v, err := e.base.eval(c)
		if err != nil {
			return nil, err
		}
		base = v
	}
	keys := e.key
	if e.keyExpr != nil {
		v, err := evalAtomized(c, e.keyExpr)
		if err != nil {
			return nil, err
		}
		keys = v
	}
	var out Sequence
	for _, it := range base {
		switch t := it.(type) {
		case *Map:
			if e.all {
				for _, en := range t.entries {
					out = append(out, en.value...)
				}
				break
			}
			for _, k := range keys {
				v, _ := t.Get(k.(Atomic))
				out = append(out, v...)
			}
		case *Array:
			if e.all {
				for _, m := range t.members {
					out = append(out, m...)
				}
				break
			}
			for _, k := range keys {
				v, err := arrayMember(t, k.(Atomic))
				if err != nil {
					return nil, err
				}
				out = append(out, v...)
			}
		default:
			return nil, xerr("XPTY0004", "the lookup operator is applied to "+describe(Sequence{it})+", not to a map or an array")
		}
		if err := c.checkLen(len(out)); err != nil {
			return nil, err
		}
	}
	return out, nil
}
