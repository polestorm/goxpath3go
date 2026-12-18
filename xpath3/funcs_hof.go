package xpath3

import (
	"math"
	"sort"
	"strconv"
)

func mathFn(local string, f func(float64) float64) {
	reg(NamespaceMath, local, "xs:double?", "xs:double?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		return Sequence{Double(f(a[0][0].(Atomic).f))}, nil
	})
}

// call1 wywołuje funkcję z argumentów funkcji wyższego rzędu.
func call(c *evalCtx, f Sequence, args ...Sequence) (Sequence, error) {
	return callItem(c, f[0], args)
}

func one(it Item) Sequence { return Sequence{it} }

func init() {
	// Funkcje matematyczne (F&O 4.8).
	reg(NamespaceMath, "pi", "", "xs:double", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return Sequence{Double(math.Pi)}, nil
	})
	mathFn("exp", math.Exp)
	mathFn("exp10", func(x float64) float64 { return math.Pow(10, x) })
	mathFn("log", math.Log)
	mathFn("log10", math.Log10)
	mathFn("sqrt", math.Sqrt)
	mathFn("sin", math.Sin)
	mathFn("cos", math.Cos)
	mathFn("tan", math.Tan)
	mathFn("asin", math.Asin)
	mathFn("acos", math.Acos)
	mathFn("atan", math.Atan)
	reg(NamespaceMath, "atan2", "xs:double, xs:double", "xs:double", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return Sequence{Double(math.Atan2(a[0][0].(Atomic).f, a[1][0].(Atomic).f))}, nil
	})
	reg(NamespaceMath, "pow", "xs:double?, xs:numeric", "xs:double?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		x, y := a[0][0].(Atomic).f, a[1][0].(Atomic).Float64()
		// F&O: pow(1, y) i pow(-1, ±INF) dają 1 także dla NaN, jak w IEEE 754-2008
		return Sequence{Double(math.Pow(x, y))}, nil
	})

	// Funkcje wyższego rzędu (F&O 16).
	fn("function-lookup", "xs:QName, xs:integer", "function(*)?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		q := a[0][0].(Atomic).qname()
		ar := a[1][0].(Atomic)
		if ar.big != nil || ar.i < 0 || ar.i > 1000 {
			return nil, nil
		}
		name := Name{q.space, q.local}
		f := findBuiltin(name, int(ar.i))
		if f == nil && name.Space == NamespaceXS && ar.i == 1 {
			if typ, ok := typeByName[name.Local]; ok && typ != TypeAnyAtomic && typ != TypeNOTATION &&
				(typ.atomic() || typ >= TypeNMTOKENS && typ <= TypeENTITIES || typ == typeNumeric || typ == typeError) {
				f = constructorFunction(typ, s.ns)
			}
		}
		if f == nil {
			return nil, nil
		}
		return Sequence{builtinItem(c, f, s)}, nil
	}).focus = true
	fn("function-name", "function(*)", "xs:QName?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		f, ok := a[0][0].(*Function)
		if !ok || f.name == (Name{}) {
			return nil, nil
		}
		prefix := ""
		for p, uri := range defaultPrefixes {
			if uri == f.name.Space && p != "err" {
				prefix = p
			}
		}
		return Sequence{QName(f.name.Space, f.name.Local, prefix)}, nil
	})
	fn("function-arity", "function(*)", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if f, ok := a[0][0].(*Function); ok {
			return seqInt(len(f.params)), nil
		}
		return seqInt(1), nil
	})
	fn("for-each", "item()*, function(item()) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out Sequence
		for _, it := range a[0] {
			v, err := call(c, a[1], one(it))
			if err != nil {
				return nil, err
			}
			if out, err = c.add(out, v); err != nil {
				return nil, err
			}
		}
		return out, nil
	})
	fn("filter", "item()*, function(item()) as xs:boolean", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out Sequence
		for _, it := range a[0] {
			v, err := call(c, a[1], one(it))
			if err != nil {
				return nil, err
			}
			if v[0].(Atomic).i != 0 {
				out = append(out, it)
			}
		}
		return out, nil
	})
	fn("fold-left", "item()*, item()*, function(item()*, item()) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		acc := a[1]
		for _, it := range a[0] {
			v, err := call(c, a[2], acc, one(it))
			if err != nil {
				return nil, err
			}
			acc = v
		}
		return acc, nil
	})
	fn("fold-right", "item()*, item()*, function(item(), item()*) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		acc := a[1]
		for i := len(a[0]) - 1; i >= 0; i-- {
			v, err := call(c, a[2], one(a[0][i]), acc)
			if err != nil {
				return nil, err
			}
			acc = v
		}
		return acc, nil
	})
	fn("for-each-pair", "item()*, item()*, function(item(), item()) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out Sequence
		for i := 0; i < len(a[0]) && i < len(a[1]); i++ {
			v, err := call(c, a[2], one(a[0][i]), one(a[1][i]))
			if err != nil {
				return nil, err
			}
			if out, err = c.add(out, v); err != nil {
				return nil, err
			}
		}
		return out, nil
	})
	fn("apply", "function(*), array(*)", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		arr := a[1][0].(*Array)
		if f, ok := a[0][0].(*Function); ok && len(f.params) != len(arr.members) {
			return nil, xerr("FOAP0001", "fn:apply: the function takes "+strconv.Itoa(len(f.params))+" arguments, the array has "+strconv.Itoa(len(arr.members))+" members")
		}
		return callItem(c, a[0][0], arr.members)
	})
	sortFn := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll := codepointCollator
		if len(a) > 1 && len(a[1]) > 0 {
			var err error
			if coll, err = collationArg(s, a, 1); err != nil {
				return nil, err
			}
		}
		keys := make([]Sequence, len(a[0]))
		for i, it := range a[0] {
			var k Sequence
			var err error
			if len(a) > 2 {
				k, err = call(c, a[2], one(it))
			} else {
				k = one(it)
			}
			if err != nil {
				return nil, err
			}
			at, xe := atomize(k)
			if xe != nil {
				return nil, xe
			}
			keys[i] = at
		}
		return sortByKeys(c, a[0], keys, coll)
	}
	fn("sort", "item()*", "item()*", sortFn)
	fn("sort", "item()*, xs:string?", "item()*", sortFn)
	fn("sort", "item()*, xs:string?, function(item()) as xs:anyAtomicType*", "item()*", sortFn)

	// Mapy (F&O 17.1).
	mp := func(local, params, ret string, impl implFunc) { reg(NamespaceMap, local, params, ret, impl) }
	mp("size", "map(*)", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqInt(len(a[0][0].(*Map).entries)), nil
	})
	mp("keys", "map(*)", "xs:anyAtomicType*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := a[0][0].(*Map)
		out := make(Sequence, len(m.entries))
		for i := range m.entries {
			out[i] = m.entries[i].key
		}
		return out, nil
	})
	mp("contains", "map(*), xs:anyAtomicType", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		_, ok := a[0][0].(*Map).Get(a[1][0].(Atomic))
		return seqBool(ok), nil
	})
	mp("get", "map(*), xs:anyAtomicType", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		v, _ := a[0][0].(*Map).Get(a[1][0].(Atomic))
		return v, nil
	})
	mp("put", "map(*), xs:anyAtomicType, item()*", "map(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := a[0][0].(*Map).clone()
		m.set(a[1][0].(Atomic), a[2])
		if err := c.chargeMap(len(m.entries)); err != nil {
			return nil, err
		}
		return Sequence{m}, c.step(len(m.entries))
	})
	mp("entry", "xs:anyAtomicType, item()*", "map(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := newMap(1)
		m.set(a[0][0].(Atomic), a[1])
		return Sequence{m}, c.chargeMap(1)
	})
	mp("remove", "map(*), xs:anyAtomicType*", "map(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		src := a[0][0].(*Map)
		drop := map[string]bool{}
		for _, k := range a[1] {
			drop[mapKey(k.(Atomic))] = true
		}
		m := newMap(len(src.entries))
		for _, e := range src.entries {
			if !drop[mapKey(e.key)] {
				m.set(e.key, e.value)
			}
		}
		if err := c.chargeMap(len(m.entries)); err != nil {
			return nil, err
		}
		return Sequence{m}, c.step(len(src.entries))
	})
	mp("for-each", "map(*), function(xs:anyAtomicType, item()*) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out Sequence
		for _, e := range a[0][0].(*Map).entries {
			v, err := call(c, a[1], one(e.key), e.value)
			if err != nil {
				return nil, err
			}
			if out, err = c.add(out, v); err != nil {
				return nil, err
			}
		}
		return out, nil
	})
	merge := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		dup := "use-first"
		if len(a) > 1 {
			opts := a[1][0].(*Map)
			if v, ok := opts.Get(String("duplicates")); ok {
				v, err := convert(c, v, &seqType{kind: ikAtomic, atomic: TypeString}, func() string { return "the option duplicates of map:merge" })
				if err != nil {
					return nil, err
				}
				dup = v[0].(Atomic).s
			}
		}
		switch dup {
		case "use-first", "use-last", "use-any", "combine", "reject":
		default:
			return nil, xerr("FOJS0005", "map:merge: unknown value of the option duplicates: "+strconv.Quote(dup))
		}
		m := newMap(0)
		for _, it := range a[0] {
			src := it.(*Map)
			if err := c.step(len(src.entries)); err != nil {
				return nil, err
			}
			for _, e := range src.entries {
				old, exists := m.Get(e.key)
				switch {
				case !exists || dup == "use-last":
					m.set(e.key, e.value)
				case dup == "combine":
					m.set(e.key, append(old[:len(old):len(old)], e.value...))
				case dup == "reject":
					return nil, xerr("FOJS0003", "map:merge: the key "+strconv.Quote(e.key.String())+" is in more than one map")
				}
			}
		}
		return Sequence{m}, c.chargeMap(len(m.entries))
	}
	mp("merge", "map(*)*", "map(*)", merge)
	mp("merge", "map(*)*, map(*)", "map(*)", merge)
	mp("find", "item()*, xs:anyAtomicType", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		key := a[1][0].(Atomic)
		var found []Sequence
		var walk func(v Sequence) error
		walk = func(v Sequence) error {
			if err := c.step(len(v)); err != nil {
				return err
			}
			for _, it := range v {
				switch x := it.(type) {
				case *Map:
					if r, ok := x.Get(key); ok {
						found = append(found, r)
					}
					for _, e := range x.entries {
						if err := walk(e.value); err != nil {
							return err
						}
					}
				case *Array:
					for _, m := range x.members {
						if err := walk(m); err != nil {
							return err
						}
					}
				}
			}
			return nil
		}
		if err := walk(a[0]); err != nil {
			return nil, err
		}
		if err := c.chargeArray(len(found)); err != nil {
			return nil, err
		}
		return Sequence{&Array{found}}, nil
	})

	// Tablice (F&O 17.3).
	ar := func(local, params, ret string, impl implFunc) { reg(NamespaceArray, local, params, ret, impl) }
	arr := func(a Sequence) []Sequence { return a[0].(*Array).members }
	// pos zamienia xs:integer na indeks 0…n-1 (albo 0…n, gdy end); poza zakresem FOAY0001
	pos := func(a Sequence, n int, end bool) (int, error) {
		v := a[0].(Atomic)
		limit := int64(n)
		if end {
			limit++
		}
		if v.big != nil || v.i < 1 || v.i > limit {
			return 0, xerr("FOAY0001", "position "+v.String()+" is outside the array of "+strconv.Itoa(n)+" members")
		}
		return int(v.i) - 1, nil
	}
	ar("size", "array(*)", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqInt(len(arr(a[0]))), nil
	})
	ar("get", "array(*), xs:integer", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		i, err := pos(a[1], len(m), false)
		if err != nil {
			return nil, err
		}
		return m[i], nil
	})
	ar("put", "array(*), xs:integer, item()*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		i, err := pos(a[1], len(m), false)
		if err != nil {
			return nil, err
		}
		out := append([]Sequence(nil), m...)
		out[i] = a[2]
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, c.step(len(m))
	})
	ar("append", "array(*), item()*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		if err := c.chargeArray(len(m) + 1); err != nil {
			return nil, err
		}
		return Sequence{&Array{append(m[:len(m):len(m)], a[1])}}, c.step(len(m))
	})
	subarray := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		start, err := pos(a[1], len(m), true)
		if err != nil {
			return nil, err
		}
		end := len(m)
		if len(a) > 2 {
			l := a[2][0].(Atomic)
			if l.big != nil || l.i < 0 {
				return nil, xerr("FOAY0002", "array:subarray: the length is negative")
			}
			if l.i > int64(len(m)-start) {
				return nil, xerr("FOAY0001", "array:subarray: the end is outside the array")
			}
			end = start + int(l.i)
		}
		return Sequence{&Array{m[start:end:end]}}, nil
	}
	ar("subarray", "array(*), xs:integer", "array(*)", subarray)
	ar("subarray", "array(*), xs:integer, xs:integer", "array(*)", subarray)
	ar("remove", "array(*), xs:integer*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		drop := map[int]bool{}
		for _, p := range a[1] {
			i, err := pos(one(p), len(m), false)
			if err != nil {
				return nil, err
			}
			drop[i] = true
		}
		out := make([]Sequence, 0, len(m))
		for i, v := range m {
			if !drop[i] {
				out = append(out, v)
			}
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, c.step(len(m))
	})
	ar("insert-before", "array(*), xs:integer, item()*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		i, err := pos(a[1], len(m), true)
		if err != nil {
			return nil, err
		}
		out := make([]Sequence, 0, len(m)+1)
		out = append(append(append(out, m[:i]...), a[2]), m[i:]...)
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, c.step(len(m))
	})
	ar("head", "array(*)", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		if len(m) == 0 {
			return nil, xerr("FOAY0001", "array:head: the array is empty")
		}
		return m[0], nil
	})
	ar("tail", "array(*)", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		if len(m) == 0 {
			return nil, xerr("FOAY0001", "array:tail: the array is empty")
		}
		return Sequence{&Array{m[1:]}}, nil
	})
	ar("reverse", "array(*)", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		out := make([]Sequence, len(m))
		for i, v := range m {
			out[len(m)-1-i] = v
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, c.step(len(m))
	})
	ar("join", "array(*)*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out []Sequence
		for _, it := range a[0] {
			out = append(out, it.(*Array).members...)
			if err := c.checkLen(len(out)); err != nil {
				return nil, err
			}
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, nil
	})
	ar("for-each", "array(*), function(item()*) as item()*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		m := arr(a[0])
		out := make([]Sequence, len(m))
		for i, v := range m {
			r, err := call(c, a[1], v)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, nil
	})
	ar("filter", "array(*), function(item()*) as xs:boolean", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out []Sequence
		for _, v := range arr(a[0]) {
			r, err := call(c, a[1], v)
			if err != nil {
				return nil, err
			}
			if r[0].(Atomic).i != 0 {
				out = append(out, v)
			}
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, nil
	})
	ar("fold-left", "array(*), item()*, function(item()*, item()*) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		acc := a[1]
		for _, v := range arr(a[0]) {
			r, err := call(c, a[2], acc, v)
			if err != nil {
				return nil, err
			}
			acc = r
		}
		return acc, nil
	})
	ar("fold-right", "array(*), item()*, function(item()*, item()*) as item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		acc := a[1]
		m := arr(a[0])
		for i := len(m) - 1; i >= 0; i-- {
			r, err := call(c, a[2], m[i], acc)
			if err != nil {
				return nil, err
			}
			acc = r
		}
		return acc, nil
	})
	ar("for-each-pair", "array(*), array(*), function(item()*, item()*) as item()*", "array(*)", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		x, y := arr(a[0]), arr(a[1])
		n := min(len(x), len(y))
		out := make([]Sequence, n)
		for i := 0; i < n; i++ {
			r, err := call(c, a[2], x[i], y[i])
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, nil
	})
	arraySort := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll := codepointCollator
		if len(a) > 1 && len(a[1]) > 0 {
			var err error
			if coll, err = collationArg(s, a, 1); err != nil {
				return nil, err
			}
		}
		m := arr(a[0])
		keys := make([]Sequence, len(m))
		items := make(Sequence, len(m))
		for i, v := range m {
			k := v
			if len(a) > 2 {
				var err error
				if k, err = call(c, a[2], v); err != nil {
					return nil, err
				}
			}
			at, xe := atomize(k)
			if xe != nil {
				return nil, xe
			}
			keys[i] = at
			items[i] = Integer(int64(i))
		}
		order, err := sortByKeys(c, items, keys, coll)
		if err != nil {
			return nil, err
		}
		out := make([]Sequence, len(m))
		for i, it := range order {
			out[i] = m[it.(Atomic).i]
		}
		if err := c.chargeArray(len(out)); err != nil {
			return nil, err
		}
		return Sequence{&Array{out}}, nil
	}
	ar("sort", "array(*)", "array(*)", arraySort)
	ar("sort", "array(*), xs:string?", "array(*)", arraySort)
	ar("sort", "array(*), xs:string?, function(item()*) as xs:anyAtomicType*", "array(*)", arraySort)
	ar("flatten", "item()*", "item()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out Sequence
		var walk func(v Sequence) error
		walk = func(v Sequence) error {
			for _, it := range v {
				if x, ok := it.(*Array); ok {
					for _, m := range x.members {
						if err := walk(m); err != nil {
							return err
						}
					}
					continue
				}
				out = append(out, it)
			}
			return c.checkLen(len(out))
		}
		return out, walk(a[0])
	})
}

// sortByKeys sortuje stabilnie elementy według kluczy (fn:sort, F&O 16.2.5): klucze porównywane leksykograficznie,
// pusta sekwencja i NaN przed innymi wartościami, wartości nieporównywalne dają XPTY0004.
func sortByKeys(c *evalCtx, items Sequence, keys []Sequence, coll *collator) (Sequence, error) {
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
	var failed *Error
	steps := 0
	cmpAtomic := func(x, y Atomic) int {
		if x.typ == TypeUntypedAtomic {
			x.typ = TypeString
		}
		if y.typ == TypeUntypedAtomic {
			y.typ = TypeString
		}
		if isTextType(x.typ) && isTextType(y.typ) {
			return coll.compare(x.s, y.s)
		}
		nx := numericRank(x.typ) >= 3 && math.IsNaN(x.f)
		ny := numericRank(y.typ) >= 3 && math.IsNaN(y.f)
		if nx || ny {
			switch {
			case nx && ny:
				return 0
			case nx:
				return -1
			}
			return 1
		}
		lt, err := compareAtomic(opLt, x, y, c.d.tz)
		if err != nil {
			if failed == nil {
				failed = err
			}
			return 0
		}
		if lt {
			return -1
		}
		if gt, _ := compareAtomic(opGt, x, y, c.d.tz); gt {
			return 1
		}
		return 0
	}
	sort.SliceStable(idx, func(i, j int) bool {
		steps++
		a, b := keys[idx[i]], keys[idx[j]]
		for k := 0; k < len(a) && k < len(b); k++ {
			if r := cmpAtomic(a[k].(Atomic), b[k].(Atomic)); r != 0 {
				return r < 0
			}
		}
		return len(a) < len(b)
	})
	if failed != nil {
		return nil, failed
	}
	out := make(Sequence, len(items))
	for i, j := range idx {
		out[i] = items[j]
	}
	return out, c.step(steps)
}
