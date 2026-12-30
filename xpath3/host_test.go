package xpath3

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Functions of the caller, the sequence type as a value, a shared budget of evaluations, maps and functions from Go (ADR 0013).

const hostNS = "urn:host"

func mustType(t testing.TB, src string) *SequenceType {
	t.Helper()
	st, err := ParseSequenceType(src, CompileOptions{Namespaces: Namespaces{"h": hostNS}})
	if err != nil {
		t.Fatalf("ParseSequenceType(%q): %v", src, err)
	}
	return st
}

// hostFunctions: h:add(xs:integer, xs:integer) as xs:integer, h:ctx() as item()? (with the focus), h:nofocus() without
// the focus, h:state() as xs:string, h:bad() with a result of a wrong type, h:fail() with an error from outside
// the package, h:xerr() with an *Error, h:apply(function(*), item()*) through Call.Invoke.
func hostFunctions(t testing.TB) []HostFunction {
	ints := []*SequenceType{mustType(t, "xs:integer"), mustType(t, "xs:integer")}
	return []HostFunction{
		{Name: Name{hostNS, "add"}, Params: ints, Result: mustType(t, "xs:integer"),
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				a, b := args[0][0].(Atomic), args[1][0].(Atomic)
				return Sequence{Integer(a.i + b.i)}, nil
			}},
		{Name: Name{hostNS, "ctx"}, Result: mustType(t, "item()*"), Focus: true,
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				if c.Item() == nil {
					return nil, nil
				}
				return Sequence{c.Item(), Integer(int64(c.Position())), Integer(int64(c.Size()))}, nil
			}},
		{Name: Name{hostNS, "nofocus"}, Result: mustType(t, "xs:boolean"),
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return Sequence{Boolean(c.Item() == nil)}, nil
			}},
		{Name: Name{hostNS, "state"}, Result: mustType(t, "xs:string"),
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				s, _ := c.State().(string)
				return Sequence{String(s)}, nil
			}},
		{Name: Name{hostNS, "bad"}, Result: mustType(t, "xs:integer"),
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return Sequence{String("x")}, nil
			}},
		{Name: Name{hostNS, "fail"},
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return nil, errors.New("host failure")
			}},
		{Name: Name{hostNS, "xerr"},
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return nil, &Error{Code: "XTDE0001", Space: NamespaceErrors, Offset: -1, Message: "from the host"}
			}},
		{Name: Name{hostNS, "apply"}, Params: []*SequenceType{mustType(t, "function(*)"), nil},
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return c.Invoke(args[0][0], args[1:])
			}},
	}
}

func hostEval(t testing.TB, src string, item Item, opts EvalOptions) (string, error) {
	t.Helper()
	e, err := Compile(src, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: hostFunctions(t)})
	if err != nil {
		return "", err
	}
	v, err := e.Evaluate(context.Background(), item, opts)
	if err != nil {
		return "", err
	}
	return show(v), nil
}

// REQ: XP-018
func TestHostFunctions(t *testing.T) {
	d := doc(t, `<r n="4"><a/><a/></r>`)
	root := d.Root().FirstChild()
	for _, c := range []struct{ src, want string }{
		{`h:add(1, 2)`, "3"},
		{`h:add(@n, 1)`, "5"}, // xs:untypedAtomic becomes xs:integer
		{`h:add#2(2, 3)`, "5"},
		{`h:add(?, 10)(1)`, "11"},
		{`function-lookup(xs:QName('h:add'), 2)(4, 5)`, "9"},
		{`exists(function-lookup(xs:QName('h:add'), 3))`, "false"},
		{`function-name(h:add#2) eq xs:QName('h:add')`, "true"},
		{`function-arity(h:add#2)`, "2"},
		{`h:apply(h:add#2, (1, 2))`, "XPTY0004"}, // one argument with two values
		{`h:apply(function($x) { $x * 2 }, 21)`, "42"},
		{`h:add('a', 1)`, "XPTY0004"},
		{`h:add((), 1)`, "XPTY0004"},
		{`h:bad()`, "XPTY0004"},
		{`h:nofocus()`, "true"},
		{`a[2] ! h:ctx()[1] is /r/a[2]`, "true"},
		{`string-join(a ! h:ctx()[position() gt 1], ',')`, `"1,2,2,2"`},
		{`let $f := a[2] ! h:ctx#0 return $f()[1] is /r/a[2]`, "true"}, // the reference keeps the focus
		{`h:xerr()`, "XTDE0001"},
	} {
		got, err := hostEval(t, c.src, root, EvalOptions{})
		if err != nil {
			got = code(err)
		}
		if got != c.want {
			t.Errorf("%s = %s, want %s", c.src, got, c.want)
		}
	}
	// an error from outside the package gets CodeFunction and stays in Err
	_, err := hostEval(t, `h:fail()`, nil, EvalOptions{})
	var x *Error
	if !errors.As(err, &x) || x.Code != CodeFunction || x.Err == nil || x.Err.Error() != "host failure" {
		t.Errorf("h:fail(): %v", err)
	}
	// without a focus a function with Focus sees nil
	if got, err := hostEval(t, `empty(h:ctx())`, nil, EvalOptions{}); err != nil || got != "true" {
		t.Errorf("h:ctx() without focus = %s, %v", got, err)
	}
}

// REQ: XP-018
func TestHostFunctionsCompile(t *testing.T) {
	one := func(name Name, arity int) HostFunction {
		return HostFunction{Name: name, Params: make([]*SequenceType, arity),
			Call: func(*Call, []Sequence) (Sequence, error) { return nil, nil }}
	}
	for _, c := range []struct {
		fns  []HostFunction
		src  string
		want string
	}{
		{[]HostFunction{one(Name{NamespaceFn, "count"}, 1)}, `1`, CodeUsage},
		{[]HostFunction{one(Name{NamespaceFn, "mine"}, 0)}, `1`, ""},
		{[]HostFunction{one(Name{NamespaceXS, "mine"}, 0)}, `1`, CodeUsage},
		{[]HostFunction{one(Name{"", "mine"}, 0)}, `1`, CodeUsage},
		{[]HostFunction{one(Name{hostNS, "f"}, 1), one(Name{hostNS, "f"}, 1)}, `1`, CodeUsage},
		{[]HostFunction{{Name: Name{hostNS, "f"}}}, `1`, CodeUsage}, // no Call
		{[]HostFunction{one(Name{hostNS, "f"}, 1), one(Name{hostNS, "f"}, 2)}, `h:f(1) , h:f(1, 2)`, ""},
		{[]HostFunction{one(Name{hostNS, "f"}, 1)}, `h:f()`, "XPST0017"},
		{nil, `h:f(1)`, "XPST0017"},
	} {
		_, err := Compile(c.src, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: c.fns})
		if got := code(err); got != c.want {
			t.Errorf("%s with %d functions: %s, want %q", c.src, len(c.fns), got, c.want)
		}
	}
	// in XPath 2.0 too (assertions can be given functions of the caller)
	if _, err := Compile(`h:f(1)`, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Language: LanguageXPath20,
		Functions: []HostFunction{one(Name{hostNS, "f"}, 1)}}); err != nil {
		t.Errorf("XPath 2.0: %v", err)
	}
}

// REQ: XP-018
func TestHostFunctionState(t *testing.T) {
	e, err := Compile(`h:state()`, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: hostFunctions(t)})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			want := "s" + strconv.Itoa(i)
			for range 200 {
				v, err := e.Evaluate(context.Background(), nil, EvalOptions{State: want})
				if err != nil || show(v) != strconv.Quote(want) {
					t.Errorf("state %s: %s, %v", want, show(v), err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// Mutual recursion through closures: h:even and h:odd, compiled after the signatures, call each other through
// Call.Evaluate; the depth is counted across nested evaluations.
//
// REQ: XP-018 XP-020
func TestHostFunctionRecursion(t *testing.T) {
	var even, odd *Expr
	n := Name{"", "n"}
	param := []*SequenceType{mustType(t, "xs:integer")}
	fns := []HostFunction{
		{Name: Name{hostNS, "even"}, Params: param, Result: mustType(t, "xs:boolean"),
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return c.Evaluate(even, nil, EvalOptions{Variables: map[Name]Sequence{n: args[0]}})
			}},
		{Name: Name{hostNS, "odd"}, Params: param, Result: mustType(t, "xs:boolean"),
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return c.Evaluate(odd, nil, EvalOptions{Variables: map[Name]Sequence{n: args[0]}})
			}},
	}
	opts := CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: fns, Variables: []Name{n}}
	var err error
	if even, err = Compile(`$n eq 0 or h:odd($n - 1)`, opts); err != nil {
		t.Fatal(err)
	}
	if odd, err = Compile(`$n ne 0 and h:even($n - 1)`, opts); err != nil {
		t.Fatal(err)
	}
	top, err := Compile(`h:even(10), h:odd(7), h:even(7)`, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: fns})
	if err != nil {
		t.Fatal(err)
	}
	v, err := top.Evaluate(context.Background(), nil, EvalOptions{})
	if err != nil || show(v) != "true true false" {
		t.Errorf("even/odd = %s, %v", show(v), err)
	}
	deep, _ := Compile(`h:even(100)`, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: fns})
	if _, err := deep.Evaluate(context.Background(), nil, EvalOptions{MaxCallDepth: 50}); code(err) != CodeLimitCallDepth {
		t.Errorf("depth limit through Call.Evaluate: %v", err)
	}
	if v, err := deep.Evaluate(context.Background(), nil, EvalOptions{MaxCallDepth: 200}); err != nil || show(v) != "true" {
		t.Errorf("h:even(100) = %s, %v", show(v), err)
	}
}

// REQ: XP-019
func TestSequenceType(t *testing.T) {
	d := doc(t, `<r n="7"><a/></r>`)
	r := d.Root().FirstChild()
	attr := r.AttrAt(0)
	for _, c := range []struct {
		src     string
		v       Sequence
		matches bool
		convert string
	}{
		{"xs:integer", Sequence{Integer(1)}, true, "1"},
		{"xs:integer", Sequence{attr}, false, "7"},
		{"xs:double", Sequence{Integer(2)}, false, "double(2)"},
		{"xs:integer", Sequence{String("1")}, false, "XPTY0004"},
		{"xs:integer?", nil, true, ""},
		{"xs:integer", nil, false, "XPTY0004"},
		{"xs:integer+", Sequence{Integer(1), Integer(2)}, true, "1 2"},
		{"element()*", Sequence{r}, true, "r"},
		{"element(a)", Sequence{r}, false, "XPTY0004"},
		{"empty-sequence()", nil, true, ""},
		{"item()*", Sequence{Integer(1), r}, true, "1 r"},
		{"h:t", nil, false, ""}, // unknown type: an error of ParseSequenceType, checked below
	} {
		if c.src == "h:t" {
			if _, err := ParseSequenceType(c.src, CompileOptions{Namespaces: Namespaces{"h": hostNS}}); code(err) != "XPST0051" {
				t.Errorf("ParseSequenceType(h:t): %v", err)
			}
			continue
		}
		st := mustType(t, c.src)
		if again := mustType(t, st.String()); again.String() != st.String() {
			t.Errorf("String() of %s does not parse back: %s, %s", c.src, st.String(), again.String())
		}
		if got := st.Matches(c.v); got != c.matches {
			t.Errorf("%s matches %s = %v", c.src, show(c.v), got)
		}
		v, err := st.Convert(c.v)
		got := show(v)
		if err != nil {
			got = code(err)
		} else {
			got = ""
			for i, it := range v {
				if i > 0 {
					got += " "
				}
				if n, ok := it.(*Node); ok {
					got += n.Local()
				} else {
					got += show(Sequence{it})
				}
			}
		}
		if got != c.convert {
			t.Errorf("%s convert %s = %s, want %s", c.src, show(c.v), got, c.convert)
		}
	}
	for _, bad := range []string{"", "xs:integer xs:string", "x:y", "element(", "1"} {
		if _, err := ParseSequenceType(bad, CompileOptions{}); err == nil {
			t.Errorf("ParseSequenceType(%q) succeeded", bad)
		}
	}
}

// REQ: XP-020
func TestBudget(t *testing.T) {
	d := doc(t, `<r><a/><a/><a/></r>`)
	one, _ := Compile(`count(//a)`, CompileOptions{})
	two, _ := Compile(`string-join(for $i in 1 to 50 return string($i))`, CompileOptions{})
	_, u1, _ := one.evaluate(context.Background(), d.Root(), EvalOptions{MaxMemory: 1 << 30})
	_, u2, _ := two.evaluate(context.Background(), nil, EvalOptions{MaxMemory: 1 << 30})
	b := NewBudget(EvalOptions{MaxMemory: 1 << 30})
	if _, err := one.Evaluate(context.Background(), d.Root(), EvalOptions{Budget: b}); err != nil {
		t.Fatal(err)
	}
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: b}); err != nil {
		t.Fatal(err)
	}
	if b.Steps() != u1.steps+u2.steps || b.Memory() != u1.mem+u2.mem {
		t.Errorf("budget %d steps, %d bytes; separately %d+%d, %d+%d", b.Steps(), b.Memory(), u1.steps, u2.steps, u1.mem, u2.mem)
	}
	// shared limit: two evaluations fit separately, not together
	small := NewBudget(EvalOptions{MaxSteps: u2.steps + u2.steps/2})
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: small}); err != nil {
		t.Fatal(err)
	}
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: small}); code(err) != CodeLimitSteps {
		t.Errorf("second evaluation in a small budget: %v", err)
	}
	mem := NewBudget(EvalOptions{MaxMemory: u2.mem + u2.mem/2})
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: mem}); err != nil {
		t.Fatal(err)
	}
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: mem}); code(err) != CodeLimitMemory {
		t.Errorf("second evaluation in a small memory budget: %v", err)
	}
	big2, _ := Compile(`count(1 to 100)`, CompileOptions{})
	// limits in both places: those of EvalOptions apply to the one evaluation inside the budget (ADR 0014)
	before := b.Steps()
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: b, MaxSteps: u2.steps / 2}); code(err) != CodeLimitSteps {
		t.Errorf("a step limit of one evaluation inside a budget: %v", err)
	}
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: b, MaxSteps: u2.steps + 1}); err != nil {
		t.Errorf("an evaluation within its own limit inside a budget: %v", err)
	}
	if got := b.Steps() - before; got < u2.steps+u2.steps/2 {
		t.Errorf("the budget counted %d steps of the two evaluations, want at least %d", got, u2.steps+u2.steps/2)
	}
	if _, err := two.Evaluate(context.Background(), nil, EvalOptions{Budget: mem, MaxMemory: 1 << 40}); code(err) != CodeLimitMemory {
		t.Errorf("a large limit of one evaluation does not lift the limit of the budget: %v", err)
	}
	if _, err := big2.Evaluate(context.Background(), nil, EvalOptions{Budget: b, MaxSequence: 10}); code(err) != CodeLimitSequence {
		t.Errorf("a sequence limit of one evaluation inside a budget: %v", err)
	}
	// the sequence limit of the budget works
	seq := NewBudget(EvalOptions{MaxSequence: 10})
	big := big2
	if _, err := big.Evaluate(context.Background(), nil, EvalOptions{Budget: seq}); code(err) != CodeLimitSequence {
		t.Errorf("sequence limit from the budget: %v", err)
	}
}

// REQ: XP-021
func TestValuesFromGo(t *testing.T) {
	m, err := NewMap([]MapEntry{{String("a"), Sequence{Integer(1)}}, {Integer(2), Sequence{Integer(2), Integer(3)}}})
	if err != nil {
		t.Fatal(err)
	}
	mv := Name{"", "m"}
	fv := Name{"", "f"}
	f := NewFunction(Name{hostNS, "twice"}, []*SequenceType{mustType(t, "xs:integer")}, mustType(t, "xs:integer"),
		func(c *Call, args []Sequence) (Sequence, error) {
			return Sequence{Integer(2 * args[0][0].(Atomic).i)}, nil
		})
	anon := NewFunction(Name{}, nil, nil, func(c *Call, args []Sequence) (Sequence, error) {
		return Sequence{Boolean(c.Item() == nil)}, nil
	})
	put := m.Put(String("c"), nil)
	vars := map[Name]Sequence{mv: {m}, fv: {f}, {"", "p"}: {put}, {"", "anon"}: {anon}}
	opts := CompileOptions{Variables: []Name{mv, fv, {"", "p"}, {"", "anon"}}}
	for _, c := range []struct{ src, want string }{
		{`deep-equal($m, map{'a': 1, 2: (2, 3)})`, "true"},
		{`map:size($m)`, "2"},
		{`$m(2.0)`, "2 3"},
		{`map:size($p), map:contains($p, 'c'), map:size($m)`, "3 true 2"},
		{`$f(21)`, "42"},
		{`$f(xs:untypedAtomic('4'))`, "8"},
		{`$f('x')`, "XPTY0004"},
		{`function-name($f) eq QName('urn:host', 'twice')`, "true"},
		{`empty(function-name($anon))`, "true"},
		{`(1, 2) ! $anon()`, "true true"},
		{`$anon()`, "true"},
		{`for-each((1, 2), $f)`, "2 4"},
	} {
		e, err := Compile(c.src, opts)
		got := ""
		if err == nil {
			var v Sequence
			v, err = e.Evaluate(context.Background(), nil, EvalOptions{Variables: vars})
			got = show(v)
		}
		if err != nil {
			got = code(err)
		}
		if got != c.want {
			t.Errorf("%s = %s, want %s", c.src, got, c.want)
		}
	}
	// a repeated key (1 and 1.0 are the same key) and a zero value as a key
	if _, err := NewMap([]MapEntry{{Integer(1), nil}, {Double(1), nil}}); code(err) != CodeUsage {
		t.Errorf("duplicate key: %v", err)
	}
	if _, err := NewMap([]MapEntry{{Atomic{}, nil}}); code(err) != CodeUsage {
		t.Errorf("zero key: %v", err)
	}
	// Function.Invoke from Go: a function from an expression and a function from Go
	inline, _ := Compile(`function($x as xs:integer) { $x + 1 }`, CompileOptions{})
	v, err := inline.Evaluate(context.Background(), nil, EvalOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fn := v[0].(*Function)
	if r, err := fn.Invoke(context.Background(), []Sequence{{Integer(1)}}, EvalOptions{}); err != nil || show(r) != "2" {
		t.Errorf("Invoke inline = %s, %v", show(r), err)
	}
	if _, err := fn.Invoke(context.Background(), nil, EvalOptions{}); code(err) != "XPTY0004" {
		t.Errorf("Invoke with no arguments: %v", err)
	}
	if r, err := f.Invoke(context.Background(), []Sequence{{Integer(5)}}, EvalOptions{}); err != nil || show(r) != "10" {
		t.Errorf("Invoke Go function = %s, %v", show(r), err)
	}
	b := NewBudget(EvalOptions{})
	if _, err := f.Invoke(context.Background(), []Sequence{{Integer(5)}}, EvalOptions{Budget: b}); err != nil || b.Steps() == 0 {
		t.Errorf("Invoke in a budget: %d steps, %v", b.Steps(), err)
	}
}

// REQ: XP-018
func TestHasFunction(t *testing.T) {
	opts := CompileOptions{Functions: hostFunctions(t)}
	for _, c := range []struct {
		name  Name
		arity int
		lang  Language
		want  bool
	}{
		{Name{NamespaceFn, "concat"}, 3, LanguageXPath31, true},
		{Name{NamespaceFn, "concat"}, 1, LanguageXPath31, false},
		{Name{NamespaceFn, "count"}, 1, LanguageXPath31, true},
		{Name{NamespaceFn, "head"}, 1, LanguageXPath31, true},
		{Name{NamespaceFn, "head"}, 1, LanguageXPath20, false},
		{Name{NamespaceXS, "integer"}, 1, LanguageXPath31, true},
		{Name{NamespaceXS, "integer"}, 2, LanguageXPath31, false},
		{Name{hostNS, "add"}, 2, LanguageXPath31, true},
		{Name{hostNS, "add"}, 1, LanguageXPath31, false},
		{Name{hostNS, "none"}, 0, LanguageXPath31, false},
	} {
		o := opts
		o.Language = c.lang
		if got := HasFunction(c.name, c.arity, o); got != c.want {
			t.Errorf("HasFunction(%v, %d, %d) = %v", c.name, c.arity, c.lang, got)
		}
	}
}

// A predicate with a function of the caller that depends on the focus is positional: `//` does not become the
// descendant axis (XP-014), because the function sees the position.
//
// REQ: XP-014 XP-018
func TestHostFunctionDescendant(t *testing.T) {
	d := doc(t, `<r><a/><b><a/><a/></b><a/></r>`)
	for _, src := range []string{`//a[h:ctx()[2] = 1]`, `//a[h:ctx()[3] = 2]`, `count(//a[h:nofocus()])`} {
		long := strings.Replace(src, "//", "/descendant-or-self::node()/child::", 1)
		got, err := hostEval(t, src, d.Root(), EvalOptions{})
		want, werr := hostEval(t, long, d.Root(), EvalOptions{})
		if err != nil || werr != nil || got != want {
			t.Errorf("%s = %s (%v), %s = %s (%v)", src, got, err, long, want, werr)
		}
	}
}
