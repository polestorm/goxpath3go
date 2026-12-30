package xpath3

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

type implFunc = func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error)

// reg registers a library function. params are the parameter types separated by commas, ret the result type,
// both in the syntax of XPath sequence types.
func reg(space, local, params, ret string, impl implFunc) *builtin {
	f := &builtin{name: Name{space, local}, params: mustSeqTypes(params), impl: impl}
	f.ret = mustSeqTypes(ret)[0]
	key := funcKey{f.name, len(f.params)}
	if _, dup := builtins[key]; dup {
		panic("xpath3: function registered twice: " + local + "#" + strconv.Itoa(len(f.params)))
	}
	builtins[key] = f
	return f
}

func fn(local, params, ret string, impl implFunc) *builtin {
	return reg(NamespaceFn, local, params, ret, impl)
}

// mustSeqTypes reads a list of sequence types from text (the signatures of library functions).
func mustSeqTypes(s string) []seqType {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	toks, err := tokenize(s)
	if err != nil {
		panic(err)
	}
	p := &parser{src: s, toks: toks, opts: &CompileOptions{}, max: 64, fn: &fnScope{}}
	var out []seqType
	for {
		t, err := p.parseSeqType()
		if err != nil {
			panic(err)
		}
		out = append(out, *t)
		if !p.acceptSym(",") {
			break
		}
	}
	if p.tok().kind != tEOF {
		panic("xpath3: bad signature " + s)
	}
	return out
}

func seqBool(b bool) Sequence  { return Sequence{Boolean(b)} }
func seqStr(s string) Sequence { return Sequence{String(s)} }
func seqInt(i int) Sequence    { return Sequence{Integer(int64(i))} }

// str returns the string from an xs:string? argument; the empty sequence is the empty string.
func str(a Sequence) string {
	if len(a) == 0 {
		return ""
	}
	return a[0].(Atomic).s
}

// focusItem returns the context item or the argument of a function that without an argument uses the context item.
func focusNode(c *evalCtx, a []Sequence) (*Node, bool, error) {
	if len(a) == 0 {
		n, err := c.contextNode()
		return n, err == nil, err
	}
	if len(a[0]) == 0 {
		return nil, false, nil
	}
	return a[0][0].(*Node), true, nil
}

// constructorFunction makes the constructor function of a type (F&O 18): xs:T($arg) works like "$arg cast as xs:T?".
func constructorFunction(t Type, ns nsLookup) *builtin {
	return &builtin{
		name:   Name{NamespaceXS, t.Local()},
		params: []seqType{{kind: ikAtomic, atomic: TypeAnyAtomic, occ: '?'}},
		ret:    constructorResult(t),
		impl: func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			v, err := castSequence(a[0], t, true, ns)
			if err != nil {
				return nil, err
			}
			return v, nil
		},
	}
}

func constructorResult(t Type) seqType {
	switch {
	case t >= TypeNMTOKENS && t <= TypeENTITIES:
		return seqType{kind: ikAtomic, atomic: map[Type]Type{TypeNMTOKENS: TypeNMTOKEN, TypeIDREFS: TypeIDREF, TypeENTITIES: TypeENTITY}[t], occ: '*'}
	case t == typeNumeric:
		return seqType{kind: ikAtomic, atomic: TypeAnyAtomic, occ: '?'}
	}
	return seqType{kind: ikAtomic, atomic: t, occ: '?'}
}

func fnConcat(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
	var b strings.Builder
	for _, arg := range a {
		if len(arg) == 1 {
			b.WriteString(arg[0].(Atomic).String())
		}
		if err := c.checkString(b.Len()); err != nil {
			return nil, err
		}
	}
	return seqStr(b.String()), nil
}

func init() {
	// Accessors (F&O 2).
	nodeName := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil || !ok {
			return nil, err
		}
		switch n.kind {
		case KindElement, KindAttribute:
			return Sequence{QName(n.space, n.local, n.prefix)}, nil
		case KindProcInst, KindNamespace:
			if n.local == "" {
				return nil, nil
			}
			return Sequence{QName("", n.local, "")}, nil
		}
		return nil, nil
	}
	fn("node-name", "", "xs:QName?", nodeName).focus = true
	fn("node-name", "node()?", "xs:QName?", nodeName)
	nilled := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil || !ok || n.kind != KindElement {
			return nil, err
		}
		return seqBool(n.Nilled()), nil
	}
	fn("nilled", "", "xs:boolean?", nilled).focus = true
	fn("nilled", "node()?", "xs:boolean?", nilled)
	fn("string", "", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		it, err := c.contextItem()
		if err != nil {
			return nil, err
		}
		v, xe := itemString(it)
		if xe != nil {
			return nil, xe
		}
		return seqStr(v), nil
	}).focus = true
	fn("string", "item()?", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return seqStr(""), nil
		}
		v, xe := itemString(a[0][0])
		if xe != nil {
			return nil, xe
		}
		return seqStr(v), nil
	})
	fn("data", "", "xs:anyAtomicType*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		it, err := c.contextItem()
		if err != nil {
			return nil, err
		}
		v, xe := atomize(Sequence{it})
		if xe != nil {
			return nil, xe
		}
		return v, nil
	}).focus = true
	fn("data", "item()*", "xs:anyAtomicType*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		v, xe := atomize(a[0])
		if xe != nil {
			return nil, xe
		}
		return v, nil
	})
	documentURI := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil || !ok || n.kind != KindDocument || n.doc.uri == "" || n.doc.noURI {
			return nil, err
		}
		return Sequence{Atomic{typ: TypeAnyURI, s: n.doc.uri}}, nil
	}
	fn("document-uri", "", "xs:anyURI?", documentURI).focus = true
	fn("document-uri", "node()?", "xs:anyURI?", documentURI)

	// Errors and tracing (F&O 3).
	raise := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		e := &Error{Code: "FOER0000", Space: NamespaceErrors, Offset: -1, Message: "error raised by fn:error"}
		if len(a) > 0 {
			if len(a[0]) == 1 {
				q := a[0][0].(Atomic).qname()
				e.Code, e.Space = q.local, q.space
			}
		}
		if len(a) > 1 {
			e.Message = str(a[1])
		}
		if len(a) > 2 {
			e.Value = a[2]
		}
		return nil, e
	}
	fn("error", "", "item()*", raise)
	fn("error", "xs:QName?", "item()*", raise)
	fn("error", "xs:QName?, xs:string", "item()*", raise)
	fn("error", "xs:QName?, xs:string, item()*", "item()*", raise)
	trace := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) { return a[0], nil }
	fn("trace", "item()*", "item()*", trace)
	fn("trace", "item()*, xs:string", "item()*", trace)

	// Booleans (F&O 7).
	fn("true", "", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) { return seqBool(true), nil })
	fn("false", "", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) { return seqBool(false), nil })
	fn("boolean", "item()*", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		b, xe := ebv(a[0])
		if xe != nil {
			return nil, xe
		}
		return seqBool(b), nil
	})
	fn("not", "item()*", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		b, xe := ebv(a[0])
		if xe != nil {
			return nil, xe
		}
		return seqBool(!b), nil
	})

	// Numbers (F&O 4).
	fn("abs", "xs:numeric?", "xs:numeric?", numericUnary(math.Abs, func(d dec) dec { return d.abs() }))
	fn("ceiling", "xs:numeric?", "xs:numeric?", numericUnary(math.Ceil, func(d dec) dec { return d.round(0, roundCeiling) }))
	fn("floor", "xs:numeric?", "xs:numeric?", numericUnary(math.Floor, func(d dec) dec { return d.round(0, roundFloor) }))
	fn("round", "xs:numeric?", "xs:numeric?", roundFunc(roundHalfUp))
	fn("round", "xs:numeric?, xs:integer", "xs:numeric?", roundFunc(roundHalfUp))
	fn("round-half-to-even", "xs:numeric?", "xs:numeric?", roundFunc(roundHalfEven))
	fn("round-half-to-even", "xs:numeric?, xs:integer", "xs:numeric?", roundFunc(roundHalfEven))
	number := func(a Sequence) Sequence {
		if len(a) == 1 {
			if v, ok := a[0].(Atomic); ok {
				if r, err := castAtomic(v, TypeDouble, nil); err == nil {
					return Sequence{r}
				}
			}
		}
		return Sequence{Double(math.NaN())}
	}
	fn("number", "", "xs:double", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		it, err := c.contextItem()
		if err != nil {
			return nil, err
		}
		v, xe := atomize(Sequence{it})
		if xe != nil {
			return nil, xe
		}
		return number(v), nil
	}).focus = true
	fn("number", "xs:anyAtomicType?", "xs:double", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return number(a[0]), nil
	})

	// Context (F&O 15).
	fn("position", "", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if c.item == nil {
			return nil, xerr("XPDY0002", "there is no context item")
		}
		return seqInt(c.pos), nil
	}).focus = true
	fn("last", "", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if c.item == nil {
			return nil, xerr("XPDY0002", "there is no context item")
		}
		return seqInt(c.size), nil
	}).focus = true
	fn("static-base-uri", "", "xs:anyURI?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if s.baseURI == "" {
			return nil, nil
		}
		return Sequence{Atomic{typ: TypeAnyURI, s: s.baseURI}}, nil
	})
	fn("default-collation", "", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if s != nil && s.collURI != "" {
			return seqStr(s.collURI), nil
		}
		return seqStr(collationCodepoint), nil
	})
	fn("default-language", "", "xs:language", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return Sequence{Atomic{typ: TypeLanguage, s: "en"}}, nil
	})

	// Sequences (F&O 14).
	fn("empty", "item()*", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqBool(len(a[0]) == 0), nil
	})
	fn("exists", "item()*", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqBool(len(a[0]) != 0), nil
	})
	fn("head", "item()*", "item()?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		return a[0][:1:1], nil
	})
	fn("tail", "item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) < 2 {
			return nil, nil
		}
		return a[0][1:], nil
	})
	fn("count", "item()*", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqInt(len(a[0])), nil
	})
	fn("insert-before", "item()*, xs:integer, item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		target, ins := a[0], a[2]
		pos := clampPos(a[1][0].(Atomic), len(target)+1)
		if pos < 1 {
			pos = 1
		}
		if err := c.checkLen(len(target) + len(ins)); err != nil {
			return nil, err
		}
		out := make(Sequence, 0, len(target)+len(ins))
		out = append(out, target[:pos-1]...)
		out = append(out, ins...)
		return append(out, target[pos-1:]...), nil
	})
	fn("remove", "item()*, xs:integer", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		target := a[0]
		p := a[1][0].(Atomic)
		if p.big != nil || p.i < 1 || p.i > int64(len(target)) {
			return target, nil
		}
		out := make(Sequence, 0, len(target)-1)
		out = append(out, target[:p.i-1]...)
		return append(out, target[p.i:]...), nil
	})
	fn("reverse", "item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in := a[0]
		out := make(Sequence, len(in))
		for i, it := range in {
			out[len(in)-1-i] = it
		}
		return out, nil
	})
	subsequence := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in := a[0]
		start := roundHalf(a[1][0].(Atomic).f)
		end := math.Inf(1)
		if len(a) > 2 {
			end = start + roundHalf(a[2][0].(Atomic).f)
		}
		// the items at positions p for which start <= p < end; NaN gives the empty sequence
		if math.IsNaN(start) || math.IsNaN(end) {
			return nil, nil
		}
		lo, hi := 1, len(in)+1
		if start > float64(lo) {
			if start > float64(hi) {
				return nil, nil
			}
			lo = int(start)
		}
		if end < float64(hi) {
			if end < float64(lo) {
				return nil, nil
			}
			hi = int(end)
		}
		if lo >= hi {
			return nil, nil
		}
		return in[lo-1 : hi-1 : hi-1], nil
	}
	fn("subsequence", "item()*, xs:double", "item()*", subsequence)
	fn("subsequence", "item()*, xs:double, xs:double", "item()*", subsequence)
	fn("unordered", "item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) { return a[0], nil })
	fn("zero-or-one", "item()*", "item()?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) > 1 {
			return nil, xerr("FORG0003", "fn:zero-or-one is called with a sequence of more than one item")
		}
		return a[0], nil
	})
	fn("one-or-more", "item()*", "item()+", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, xerr("FORG0004", "fn:one-or-more is called with an empty sequence")
		}
		return a[0], nil
	})
	fn("exactly-one", "item()*", "item()", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) != 1 {
			return nil, xerr("FORG0005", "fn:exactly-one is called with "+describe(a[0]))
		}
		return a[0], nil
	})
	distinct := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 1)
		if err != nil {
			return nil, err
		}
		// Equality eq is not transitive for numbers of different types (xs:decimal 1.2 eq xs:float 1.2), so numbers
		// go into buckets by their xs:float value, and within a bucket a pairwise comparison decides.
		seen := make(map[string][]Atomic, len(a[0]))
		var out Sequence
		for _, it := range a[0] {
			v := it.(Atomic)
			var key string
			switch {
			case v.typ.isStringLike():
				key = "s" + coll.key(v.s)
			case v.typ.isNumeric():
				f := float64(float32(v.Float64()))
				if f != f {
					key = "nNaN"
				} else {
					key = "n" + formatDouble(f+0, 32) // +0 merges -0 with 0
				}
			case isTemporal(v.typ.primitive()) && v.typ.primitive() != TypeDuration:
				// date equality takes the default time zone into account, unlike op:same-key
				key = "t" + strconv.Itoa(int(v.typ.primitive())) + strconv.FormatInt(v.dateTime().instant(c.d.tz), 10)
			default:
				key = mapKey(v)
			}
			bucket, found := seen[key]
			if found && v.typ.isNumeric() && key != "nNaN" {
				found = false
				if err := c.step(len(bucket)); err != nil {
					return nil, err
				}
				for _, o := range bucket {
					if atomicEqual(v, o, coll, c.d.tz) {
						found = true
						break
					}
				}
			}
			if !found {
				seen[key] = append(bucket, v)
				out = append(out, v)
			}
		}
		return out, c.step(len(a[0]))
	}
	fn("distinct-values", "xs:anyAtomicType*", "xs:anyAtomicType*", distinct)
	fn("distinct-values", "xs:anyAtomicType*, xs:string", "xs:anyAtomicType*", distinct)
	indexOf := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 2)
		if err != nil {
			return nil, err
		}
		target := a[1][0].(Atomic)
		var out Sequence
		for i, it := range a[0] {
			if atomicEqual(it.(Atomic), target, coll, c.d.tz) {
				out = append(out, Integer(int64(i+1)))
			}
		}
		return out, c.step(len(a[0]))
	}
	fn("index-of", "xs:anyAtomicType*, xs:anyAtomicType", "xs:integer*", indexOf)
	fn("index-of", "xs:anyAtomicType*, xs:anyAtomicType, xs:string", "xs:integer*", indexOf)
	deepEqual := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 2)
		if err != nil {
			return nil, err
		}
		eq, err := deepEqualSeq(c, a[0], a[1], coll)
		if err != nil {
			return nil, err
		}
		return seqBool(eq), nil
	}
	fn("deep-equal", "item()*, item()*", "xs:boolean", deepEqual)
	fn("deep-equal", "item()*, item()*, xs:string", "xs:boolean", deepEqual)

	// Aggregates (F&O 14.4).
	fn("sum", "xs:anyAtomicType*", "xs:anyAtomicType", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return sum(c, a[0], Sequence{Integer(0)})
	})
	fn("sum", "xs:anyAtomicType*, xs:anyAtomicType?", "xs:anyAtomicType?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return sum(c, a[0], a[1])
	})
	fn("avg", "xs:anyAtomicType*", "xs:anyAtomicType?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		total, err := sum(c, a[0], nil)
		if err != nil {
			return nil, err
		}
		v, xe := arithmetic('/', total[0].(Atomic), Integer(int64(len(a[0]))), c.d.tz)
		if xe != nil {
			return nil, xe
		}
		return Sequence{v}, nil
	})
	fn("min", "xs:anyAtomicType*", "xs:anyAtomicType?", extreme(opLt))
	fn("min", "xs:anyAtomicType*, xs:string", "xs:anyAtomicType?", extreme(opLt))
	fn("max", "xs:anyAtomicType*", "xs:anyAtomicType?", extreme(opGt))
	fn("max", "xs:anyAtomicType*, xs:string", "xs:anyAtomicType?", extreme(opGt))
}

// roundHalf rounds like fn:round for xs:double: half toward +∞.
func roundHalf(f float64) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return f
	}
	r := math.Floor(f)
	if f-r >= 0.5 {
		r++
	}
	if r == 0 && math.Signbit(f) {
		return math.Copysign(0, -1)
	}
	return r
}

// clampPos turns an xs:integer into a position in the range [0, max].
func clampPos(a Atomic, max int) int {
	if a.big != nil {
		if a.big.Sign() < 0 {
			return 0
		}
		return max
	}
	if a.i < 0 {
		return 0
	}
	if a.i > int64(max) {
		return max
	}
	return int(a.i)
}

// numericUnary makes a function of one number that keeps the type (abs, ceiling, floor).
func numericUnary(ff func(float64) float64, fd func(dec) dec) implFunc {
	return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		v := promoteBase(a[0][0].(Atomic))
		switch v.typ {
		case TypeDouble:
			return Sequence{Double(ff(v.f))}, nil
		case TypeFloat:
			return Sequence{Atomic{typ: TypeFloat, f: ff(v.f)}}, nil
		case TypeInteger:
			if v.big == nil && v.i != math.MinInt64 {
				d := fd(decFromInt(v.i))
				return Sequence{Integer(d.c.Int64())}, nil
			}
			return Sequence{bigInteger(fd(v.dec()).c)}, nil
		}
		return Sequence{decimalValue(fd(v.dec()))}, nil
	}
}

func roundFunc(mode int) implFunc {
	return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		v := promoteBase(a[0][0].(Atomic))
		prec := int32(0)
		if len(a) > 1 {
			p := a[1][0].(Atomic)
			switch {
			case p.big != nil && p.big.Sign() < 0 || p.big == nil && p.i < -maxDigits:
				prec = -maxDigits
			case p.big != nil || p.i > maxDigits:
				prec = maxDigits
			default:
				prec = int32(p.i)
			}
		}
		switch v.typ {
		case TypeDouble, TypeFloat:
			f := v.f
			if math.IsNaN(f) || math.IsInf(f, 0) || f == 0 {
				return Sequence{v}, nil
			}
			var r float64
			if prec == 0 && mode == roundHalfUp {
				r = roundHalf(f)
			} else {
				d := decFromFloat(f)
				if prec >= d.scale {
					return Sequence{v}, nil
				}
				r = d.round(prec, mode).float64()
				if r == 0 && f < 0 {
					r = math.Copysign(0, -1)
				}
			}
			if v.typ == TypeFloat {
				r = float64(float32(r))
			}
			return Sequence{Atomic{typ: v.typ, f: r}}, nil
		case TypeInteger:
			if prec >= 0 {
				return Sequence{v}, nil
			}
			return Sequence{bigInteger(v.dec().round(prec, mode).c)}, nil
		}
		return Sequence{decimalValue(v.dec().round(prec, mode))}, nil
	}
}

// atomicEqual: an eq comparison in which incomparable values are different, and NaN equals nothing.
func atomicEqual(a, b Atomic, coll *collator, tz int) bool {
	if a.typ.isStringLike() && b.typ.isStringLike() {
		return coll.compare(a.s, b.s) == 0
	}
	if a.typ == TypeUntypedAtomic {
		a.typ = TypeString
	}
	if b.typ == TypeUntypedAtomic {
		b.typ = TypeString
	}
	eq, err := compareAtomic(opEq, a, b, tz)
	return err == nil && eq
}

// sum adds the values; zero is the result for the empty sequence (nil: none).
func sum(c *evalCtx, in, zero Sequence) (Sequence, error) {
	if len(in) == 0 {
		return zero, nil
	}
	if err := c.step(len(in)); err != nil {
		return nil, err
	}
	var total Atomic
	for i, it := range in {
		v := it.(Atomic)
		if v.typ == TypeUntypedAtomic {
			r, xe := castAtomic(v, TypeDouble, nil)
			if xe != nil {
				return nil, xe
			}
			v = r
		}
		if !v.typ.isNumeric() && !v.typ.DerivesFrom(TypeDayTimeDuration) && !v.typ.DerivesFrom(TypeYearMonthDuration) {
			return nil, xerr("FORG0006", "fn:sum is called with a value of type "+v.typ.String())
		}
		if i == 0 {
			total = v
			continue
		}
		if total.typ.isNumeric() != v.typ.isNumeric() {
			return nil, xerr("FORG0006", "fn:sum is called with numbers and durations")
		}
		r, xe := arithmetic('+', total, v, c.d.tz)
		if xe != nil {
			if xe.Code == "XPTY0004" {
				xe = xerr("FORG0006", "fn:sum is called with values of different types")
			}
			return nil, xe
		}
		total = r
	}
	return Sequence{total}, nil
}

// extreme makes fn:min (op == opLt) and fn:max (op == opGt).
func extreme(op int) implFunc {
	return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 1)
		if err != nil {
			return nil, err
		}
		in := a[0]
		if len(in) == 0 {
			return nil, nil
		}
		if err := c.step(len(in)); err != nil {
			return nil, err
		}
		vals := make([]Atomic, len(in))
		rank := 0
		for i, it := range in {
			v := it.(Atomic)
			if v.typ == TypeUntypedAtomic {
				r, xe := castAtomic(v, TypeDouble, nil)
				if xe != nil {
					return nil, xe
				}
				v = r
			}
			vals[i] = v
			rank = max(rank, numericRank(v.typ))
		}
		hasString, hasURI := false, false
		for _, v := range vals {
			hasString = hasString || v.typ.primitive() == TypeString
			hasURI = hasURI || v.typ.primitive() == TypeAnyURI
		}
		if hasString && hasURI {
			// xs:anyURI is promoted to xs:string
			for i, v := range vals {
				if v.typ.primitive() == TypeAnyURI {
					vals[i] = String(v.s)
				}
			}
		}
		best := vals[0]
		if rank > 0 {
			// numbers: the common type after promotion; NaN wins
			for i, v := range vals {
				if !v.typ.isNumeric() {
					return nil, xerr("FORG0006", "fn:min and fn:max are called with values of different types")
				}
				switch rank {
				case 4:
					v = Double(v.Float64())
				case 3:
					v = Atomic{typ: TypeFloat, f: float64(float32(v.Float64()))}
				case 2:
					if v.typ.isInteger() {
						v.typ = TypeDecimal
					}
				}
				if rank >= 3 && math.IsNaN(v.f) {
					for _, o := range vals[i+1:] {
						if !o.typ.isNumeric() {
							return nil, xerr("FORG0006", "fn:min and fn:max are called with values of different types")
						}
					}
					return Sequence{v}, nil
				}
				if i == 0 {
					best = v
					continue
				}
				if better, _ := compareAtomic(op, v, best, c.d.tz); better {
					best = v
				}
			}
			if rank <= 2 {
				// the result has the primitive type of the chosen value, not the type after promotion
				for _, v := range vals {
					if eq, _ := compareAtomic(opEq, v, best, c.d.tz); eq {
						return Sequence{v}, nil
					}
				}
			}
			return Sequence{best}, nil
		}
		for _, v := range vals[1:] {
			var better bool
			if isTextType(v.typ) && isTextType(best.typ) {
				cmp := coll.compare(v.s, best.s)
				better = op == opLt && cmp < 0 || op == opGt && cmp > 0
			} else {
				b, xe := compareAtomic(op, v, best, c.d.tz)
				if xe != nil {
					return nil, xerr("FORG0006", "fn:min and fn:max are called with values that cannot be compared: "+xe.Message)
				}
				better = b
			}
			if better {
				best = v
			}
		}
		// a single value must be comparable with itself (e.g. xs:QName has no ordering)
		if _, xe := compareAtomic(op, best, best, c.d.tz); xe != nil {
			return nil, xerr("FORG0006", "fn:min and fn:max are called with a value of type "+best.typ.String())
		}
		return Sequence{best}, nil
	}
}

// isTextType: xs:string or xs:anyURI (compared by collation).
func isTextType(t Type) bool {
	p := t.primitive()
	return p == TypeString || p == TypeAnyURI
}

// deepEqualSeq: fn:deep-equal (F&O 14.2.2).
func deepEqualSeq(c *evalCtx, a, b Sequence, coll *collator) (bool, error) {
	if len(a) != len(b) {
		return false, nil
	}
	if err := c.step(len(a)); err != nil {
		return false, err
	}
	for i := range a {
		eq, err := deepEqualItem(c, a[i], b[i], coll)
		if err != nil || !eq {
			return false, err
		}
	}
	return true, nil
}

func deepEqualItem(c *evalCtx, a, b Item, coll *collator) (bool, error) {
	switch x := a.(type) {
	case Atomic:
		y, ok := b.(Atomic)
		if !ok {
			return false, nil
		}
		if numericRank(x.typ) >= 3 && numericRank(y.typ) >= 3 && math.IsNaN(x.f) && math.IsNaN(y.f) {
			return true, nil
		}
		return atomicEqual(x, y, coll, c.d.tz), nil
	case *Node:
		y, ok := b.(*Node)
		return ok && deepEqualNode(x, y, coll), nil
	case *Map:
		y, ok := b.(*Map)
		if !ok || len(x.entries) != len(y.entries) {
			return false, nil
		}
		for _, e := range x.entries {
			v, found := y.Get(e.key)
			if !found {
				return false, nil
			}
			eq, err := deepEqualSeq(c, e.value, v, coll)
			if err != nil || !eq {
				return false, err
			}
		}
		return true, nil
	case *Array:
		y, ok := b.(*Array)
		if !ok || len(x.members) != len(y.members) {
			return false, nil
		}
		for i := range x.members {
			eq, err := deepEqualSeq(c, x.members[i], y.members[i], coll)
			if err != nil || !eq {
				return false, err
			}
		}
		return true, nil
	}
	return false, xerr("FOTY0015", "fn:deep-equal is called with a function")
}

func deepEqualNode(a, b *Node, coll *collator) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case KindText, KindComment:
		return coll.compare(a.value, b.value) == 0
	case KindAttribute:
		return a.local == b.local && a.space == b.space && coll.compare(a.value, b.value) == 0
	case KindProcInst, KindNamespace:
		return a.local == b.local && coll.compare(a.value, b.value) == 0
	case KindElement:
		if a.local != b.local || a.space != b.space || len(a.attrs) != len(b.attrs) {
			return false
		}
		for _, x := range a.attrs {
			found := false
			for _, y := range b.attrs {
				if x.local == y.local && x.space == y.space {
					found = coll.compare(x.value, y.value) == 0
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	// children without comments and processing instructions
	i, j := 0, 0
	skip := func(n *Node) bool { return n.kind == KindComment || n.kind == KindProcInst }
	for {
		for i < len(a.children) && skip(a.children[i]) {
			i++
		}
		for j < len(b.children) && skip(b.children[j]) {
			j++
		}
		if i == len(a.children) || j == len(b.children) {
			return i == len(a.children) && j == len(b.children)
		}
		if !deepEqualNode(a.children[i], b.children[j], coll) {
			return false
		}
		i++
		j++
	}
}

var _ = big.NewInt
