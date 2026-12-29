package xpath3

import (
	"context"
	"math"
	"math/big"
	"strconv"
	"time"
)

// Default limits of one evaluation. The values are provisional (ADR 0001, point 11): they are not measured
// yet.
const (
	// DefaultMaxSteps is the default limit on the work of one evaluation, counted in steps.
	DefaultMaxSteps = 20_000_000
	// DefaultMaxSequence is the default limit on the length of a sequence.
	DefaultMaxSequence = 1_000_000
	// DefaultMaxStringLength is the default limit, in bytes, on the length of a string built by an expression.
	DefaultMaxStringLength = 16 << 20
	// DefaultMaxCallDepth is the default limit on the nesting of function calls.
	DefaultMaxCallDepth = 512
)

// dynamic to część kontekstu dynamicznego wspólna dla całego obliczenia.
type dynamic struct {
	// counters: counters and limits; shared by evaluations with one Budget and by evaluations nested
	// through Call.Evaluate (ADR 0013)
	*counters
	// own: the counters of an evaluation without a budget (counters then points to them; no separate allocation)
	own counters
	ctx context.Context
	// opts: the part of EvalOptions needed during evaluation (no heap copy of the whole options)
	opts dynOpts
	// now: bieżąca chwila (fn:current-dateTime); tz: strefa domyślna w minutach
	now time.Time
	tz  int
	// docs: dokumenty już pobrane przez fn:doc (ten sam URI daje ten sam dokument)
	docs map[string]*Document
	// regexes: wyrażenia regularne skompilowane w tym obliczeniu (klucz: flagi, znak zerowy, wzorzec)
	regexes map[string]compiledRegex
	// texts: zasoby tekstowe już odczytane (klucz: URI i kodowanie)
	texts map[string]textResult
}

type dynOpts struct {
	Doc                    func(uri string) (*Document, error)
	Text                   func(uri string) (*TextResource, error)
	EmptyDefaultCollection bool
	State                  any
}

func dynOptsOf(o *EvalOptions) dynOpts {
	return dynOpts{Doc: o.Doc, Text: o.Text, EmptyDefaultCollection: o.EmptyDefaultCollection, State: o.State}
}

// counters: the work counters and limits of an evaluation.
type counters struct {
	steps        int
	nextCheck    int
	maxSteps     int
	maxSequence  int
	maxString    int
	maxCallDepth int
	callDepth    int
	// mem, maxMemory: the memory estimate of values made in the evaluation and its limit (ADR 0011)
	mem, maxMemory int64
}

func newCounters(opts *EvalOptions) counters {
	maxMemory := opts.MaxMemory
	if maxMemory <= 0 {
		maxMemory = math.MaxInt64
	}
	maxSteps := orDefault(opts.MaxSteps, DefaultMaxSteps)
	return counters{
		maxMemory:    maxMemory,
		nextCheck:    min(4096, maxSteps+1),
		maxSteps:     maxSteps,
		maxSequence:  orDefault(opts.MaxSequence, DefaultMaxSequence),
		maxString:    orDefault(opts.MaxStringLength, DefaultMaxStringLength),
		maxCallDepth: orDefault(opts.MaxCallDepth, DefaultMaxCallDepth),
	}
}

// evalCtx to kontekst dynamiczny jednego wyrażenia: ramka zmiennych i fokus.
type evalCtx struct {
	d    *dynamic
	vars []Sequence
	// item: element kontekstu; nil, gdy go nie ma
	item      Item
	pos, size int
}

// step dolicza pracę i co jakiś czas sprawdza limit kroków i anulowanie.
func (c *evalCtx) step(n int) error {
	d := c.d
	d.steps += n
	if d.steps < d.nextCheck {
		return nil
	}
	// następne sprawdzenie za 4096 kroków, ale nie dalej niż tuż za limitem
	d.nextCheck = min(d.steps+4096, max(d.maxSteps, d.steps)+1)
	if d.steps > d.maxSteps {
		return ownErr(CodeLimitSteps, "the evaluation took more than "+strconv.Itoa(d.maxSteps)+" steps")
	}
	if err := d.ctx.Err(); err != nil {
		e := ownErr(CodeCanceled, "the evaluation was canceled: "+err.Error())
		e.Err = err
		return e
	}
	return nil
}

// Koszt tekstu (ADR 0008): krok obejmuje też tekst, który obliczenie czyta albo buduje. Bez tego funkcja
// napisowa na napisie długości limitu kosztowałaby jeden krok, a limit kroków nie ograniczałby czasu.
const (
	// textBytesPerStep: tyle bajtów napisu liczy się jako jeden krok.
	textBytesPerStep = 8
	// itemsPerStep: w sekwencji dłuższej niż itemsPerStep tyle elementów liczy się jako jeden krok; opłaca
	// samo przejrzenie sekwencji przez chargeText.
	itemsPerStep = 64
)

// chargeText dolicza kroki za tekst wartości atomowych sekwencji.
func (c *evalCtx) chargeText(s Sequence) error {
	n := 0
	if len(s) > itemsPerStep {
		n = len(s) / itemsPerStep
	}
	for _, it := range s {
		if a, ok := it.(Atomic); ok {
			n += len(a.s) / textBytesPerStep
		}
	}
	if n == 0 {
		return nil
	}
	return c.step(n)
}

// chargeBytes dolicza kroki za n bajtów tekstu.
func (c *evalCtx) chargeBytes(n int) error {
	if n < textBytesPerStep {
		return nil
	}
	return c.step(n / textBytesPerStep)
}

// Oszacowanie pamięci (ADR 0011). Liczby to bajty na 64-bitowej architekturze, zaokrąglone w górę; licznik
// jest sumą, nie stanem sterty, więc wynik nie zależy od odśmiecania i jest ten sam przy każdym przebiegu.
const (
	// memSlot: miejsce w sekwencji (interfejs)
	memSlot = 16
	// memItem: miejsce w sekwencji z wartością atomową (Atomic w interfejsie zajmuje 80 bajtów)
	memItem = 96
	// memValue: mapa albo tablica bez wpisów
	memValue = 64
	// memEntry: wpis mapy (klucz, wartość, wpis indeksu)
	memEntry = 160
	// memMember: element tablicy (nagłówek sekwencji)
	memMember = 24
	// memNode: węzeł dokumentu zbudowanego w obliczeniu, z krótkim tekstem
	memNode = 256
)

// chargeMem dolicza n bajtów do oszacowania pamięci obliczenia.
func (c *evalCtx) chargeMem(n int64) error {
	d := c.d
	if d.maxMemory == math.MaxInt64 {
		// bez limitu pamięci nie liczymy (koszt liczenia: ok. 3% czasu oceny)
		return nil
	}
	d.mem += n
	if d.mem > d.maxMemory {
		return memoryError(d.maxMemory)
	}
	return nil
}

func memoryError(max int64) error {
	return ownErr(CodeLimitMemory, "the values of the evaluation take more than "+strconv.FormatInt(max, 10)+" bytes")
}

// checkMem sprawdza, czy n bajtów zmieści się w reszcie limitu pamięci, nie doliczając ich: wartość
// budowana w funkcji biblioteki dolicza się potem jako jej wynik.
func (c *evalCtx) checkMem(n int64) error {
	if c.d.mem+n > c.d.maxMemory {
		return memoryError(c.d.maxMemory)
	}
	return nil
}

// chargeItems dolicza miejsca sekwencji: wartość atomowa liczy się z miejscem, węzeł, funkcja, mapa
// i tablica tylko miejscem (mapy, tablice i dokumenty dolicza miejsce, które je buduje).
func (c *evalCtx) chargeItems(s Sequence) error {
	if c.d.maxMemory == math.MaxInt64 {
		return nil
	}
	var n int64
	for _, it := range s {
		if _, ok := it.(Atomic); ok {
			n += memItem
		} else {
			n += memSlot
		}
	}
	if n == 0 {
		return nil
	}
	return c.chargeMem(n)
}

// chargeResult dolicza wynik funkcji biblioteki: miejsca i tekst wartości atomowych.
func (c *evalCtx) chargeResult(s Sequence) error {
	if c.d.maxMemory == math.MaxInt64 {
		return nil
	}
	var n int64
	for _, it := range s {
		if a, ok := it.(Atomic); ok {
			n += int64(len(a.s))
		}
	}
	if n > 0 {
		if err := c.chargeMem(n); err != nil {
			return err
		}
	}
	return c.chargeItems(s)
}

// chargeAtom dolicza jedną nową wartość atomową tak jak chargeText i chargeResult jednoelementowej sekwencji.
func (c *evalCtx) chargeAtom(a Atomic) error {
	if err := c.chargeBytes(len(a.s)); err != nil {
		return err
	}
	if c.d.maxMemory == math.MaxInt64 {
		return nil
	}
	if len(a.s) > 0 {
		if err := c.chargeMem(int64(len(a.s))); err != nil {
			return err
		}
	}
	return c.chargeMem(memItem)
}

// chargeMap dolicza mapę z n wpisami, chargeArray tablicę z n elementami.
func (c *evalCtx) chargeMap(n int) error   { return c.chargeMem(memValue + int64(n)*memEntry) }
func (c *evalCtx) chargeArray(n int) error { return c.chargeMem(memValue + int64(n)*memMember) }

// add dopisuje v do out, sprawdza długość i dolicza pamięć dopisanych elementów.
func (c *evalCtx) add(out, v Sequence) (Sequence, error) {
	out = append(out, v...)
	if err := c.checkLen(len(out)); err != nil {
		return nil, err
	}
	return out, c.chargeItems(v)
}

// nodeLimit to limit węzłów dokumentu, który buduje obliczenie (parse-xml, json-to-xml, analyze-string):
// domyślny limit węzłów albo mniej, jeśli tyle węzłów nie zmieściłoby się w reszcie limitu pamięci; byMemory
// mówi, że decyduje pamięć.
func (c *evalCtx) nodeLimit() (n int, byMemory bool) {
	left := (c.d.maxMemory - c.d.mem) / memNode
	if left < DefaultMaxNodes {
		return int(max(left, 1)), true
	}
	return DefaultMaxNodes, false
}

// nodesByMemory zamienia błąd limitu węzłów w błąd limitu pamięci, gdy limit węzłów wyznaczyła pamięć.
func (c *evalCtx) nodesByMemory(err error, byMemory bool) error {
	if e, ok := err.(*Error); ok && byMemory && e.Code == CodeLimitNodes && e.Space == "" {
		return memoryError(c.d.maxMemory)
	}
	return err
}

// chargeDocument dolicza dokument zbudowany w obliczeniu.
func (c *evalCtx) chargeDocument(d *Document) error { return c.chargeMem(int64(d.count) * memNode) }

func (c *evalCtx) checkLen(n int) error {
	if n > c.d.maxSequence {
		return ownErr(CodeLimitSequence, "a sequence is longer than "+strconv.Itoa(c.d.maxSequence)+" items")
	}
	// sekwencja w budowie: jej miejsca muszą zmieścić się w reszcie limitu pamięci
	return c.checkMem(int64(n) * memSlot)
}

func (c *evalCtx) checkString(n int) error {
	if n > c.d.maxString {
		return ownErr(CodeLimitString, "a string is longer than "+strconv.Itoa(c.d.maxString)+" bytes")
	}
	return nil
}

// focus zwraca kontekst z nowym fokusem i tą samą ramką.
func (c *evalCtx) focus(item Item, pos, size int) evalCtx {
	return evalCtx{d: c.d, vars: c.vars, item: item, pos: pos, size: size}
}

func (c *evalCtx) contextItem() (Item, error) {
	if c.item == nil {
		return nil, xerr("XPDY0002", "there is no context item")
	}
	return c.item, nil
}

func (c *evalCtx) contextNode() (*Node, error) {
	if c.item == nil {
		return nil, xerr("XPDY0002", "there is no context item")
	}
	n, ok := c.item.(*Node)
	if !ok {
		return nil, xerr("XPTY0004", "the context item is not a node")
	}
	return n, nil
}

// Węzły drzewa wyrażenia.

type seqExpr struct{ items []expr }

func (e *seqExpr) eval(c *evalCtx) (Sequence, error) {
	var out Sequence
	for _, it := range e.items {
		v, err := it.eval(c)
		if err != nil {
			return nil, err
		}
		if out, err = c.add(out, v); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type literalExpr struct{ v Sequence }

func (e *literalExpr) eval(*evalCtx) (Sequence, error) { return e.v, nil }

type varExpr struct {
	slot int
	name Name
}

func (e *varExpr) eval(c *evalCtx) (Sequence, error) { return c.vars[e.slot], nil }

type contextExpr struct{}

func (contextExpr) eval(c *evalCtx) (Sequence, error) {
	it, err := c.contextItem()
	if err != nil {
		return nil, err
	}
	return Sequence{it}, nil
}

type rootExpr struct{}

func (rootExpr) eval(c *evalCtx) (Sequence, error) {
	if c.item == nil {
		return nil, xerr("XPDY0002", "there is no context item")
	}
	n, ok := c.item.(*Node)
	if !ok {
		return nil, xerr("XPTY0020", "the context item is not a node")
	}
	root := n.doc.root
	if root.kind != KindDocument {
		return nil, xerr("XPDY0050", "the root of the tree is not a document node")
	}
	return Sequence{root}, nil
}

type forExpr struct {
	slot    int
	in, ret expr
}

func (e *forExpr) eval(c *evalCtx) (Sequence, error) {
	in, err := e.in.eval(c)
	if err != nil {
		return nil, err
	}
	var out Sequence
	for i := range in {
		if err := c.step(1); err != nil {
			return nil, err
		}
		c.vars[e.slot] = in[i : i+1 : i+1]
		v, err := e.ret.eval(c)
		if err != nil {
			return nil, err
		}
		if out, err = c.add(out, v); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type letExpr struct {
	slot     int
	val, ret expr
}

func (e *letExpr) eval(c *evalCtx) (Sequence, error) {
	v, err := e.val.eval(c)
	if err != nil {
		return nil, err
	}
	c.vars[e.slot] = v
	return e.ret.eval(c)
}

type quantExpr struct {
	every   bool
	slot    int
	in, sat expr
}

func (e *quantExpr) eval(c *evalCtx) (Sequence, error) {
	in, err := e.in.eval(c)
	if err != nil {
		return nil, err
	}
	for i := range in {
		if err := c.step(1); err != nil {
			return nil, err
		}
		c.vars[e.slot] = in[i : i+1 : i+1]
		v, err := e.sat.eval(c)
		if err != nil {
			return nil, err
		}
		b, xe := ebv(v)
		if xe != nil {
			return nil, xe
		}
		if b != e.every {
			return Sequence{Boolean(b)}, nil
		}
	}
	return Sequence{Boolean(e.every)}, nil
}

type ifExpr struct{ cond, then, els expr }

func (e *ifExpr) eval(c *evalCtx) (Sequence, error) {
	b, err := evalBool(c, e.cond)
	if err != nil {
		return nil, err
	}
	if b {
		return e.then.eval(c)
	}
	return e.els.eval(c)
}

func evalBool(c *evalCtx, e expr) (bool, error) {
	if b, ok := e.(boolExpr); ok {
		return b.evalBool(c)
	}
	v, err := e.eval(c)
	if err != nil {
		return false, err
	}
	b, xe := ebv(v)
	if xe != nil {
		return false, xe
	}
	return b, nil
}

// boolExpr: wyrażenie, którego wynik to zawsze jedna wartość logiczna (albo pusta sekwencja, czyli fałsz
// w efektywnej wartości logicznej); evalBool daje ją bez budowania sekwencji (XP-017).
type boolExpr interface {
	evalBool(c *evalCtx) (bool, error)
}

type logicExpr struct {
	or   bool
	l, r expr
}

func (e *logicExpr) eval(c *evalCtx) (Sequence, error) {
	b, err := e.evalBool(c)
	if err != nil {
		return nil, err
	}
	return Sequence{Boolean(b)}, nil
}

func (e *logicExpr) evalBool(c *evalCtx) (bool, error) {
	b, err := evalBool(c, e.l)
	if err != nil || b == e.or {
		return b, err
	}
	return evalBool(c, e.r)
}

// evalAtomized oblicza wyrażenie i atomizuje wynik.
func evalAtomized(c *evalCtx, e expr) (Sequence, error) {
	v, err := e.eval(c)
	if err != nil {
		return nil, err
	}
	return atomizeCharged(c, v)
}

// atomizeCharged atomizuje v i dolicza kroki oraz pamięć nowych wartości.
func atomizeCharged(c *evalCtx, v Sequence) (Sequence, error) {
	a, xe := atomize(v)
	if xe != nil {
		return nil, xe
	}
	if len(a) > 0 && &a[0] != &v[0] {
		// atomizacja węzłów (albo tablic) zbudowała nowe napisy
		if err := c.chargeText(a); err != nil {
			return nil, err
		}
		if err := c.chargeResult(a); err != nil {
			return nil, err
		}
	}
	return a, nil
}

// evalOptional oblicza wyrażenie, atomizuje i wymaga najwyżej jednej wartości.
func evalOptional(c *evalCtx, e expr, what string) (Atomic, bool, error) {
	v, err := evalAtomized(c, e)
	if err != nil {
		return Atomic{}, false, err
	}
	switch len(v) {
	case 0:
		return Atomic{}, false, nil
	case 1:
		return v[0].(Atomic), true, nil
	}
	return Atomic{}, false, xerr("XPTY0004", what+" is a sequence of more than one item")
}

type generalCmp struct {
	op   int
	l, r expr
}

func (e *generalCmp) eval(c *evalCtx) (Sequence, error) {
	ok, err := e.evalBool(c)
	if err != nil {
		return nil, err
	}
	return Sequence{Boolean(ok)}, nil
}

func (e *generalCmp) evalBool(c *evalCtx) (bool, error) {
	var la, ra Atomic
	l, lone, err := cmpOperand(c, e.l, &la)
	if err != nil {
		return false, err
	}
	r, rone, err := cmpOperand(c, e.r, &ra)
	if err != nil {
		return false, err
	}
	nl, nr := len(l), len(r)
	if lone {
		nl = 1
	}
	if rone {
		nr = 1
	}
	if err := c.step(nl * nr); err != nil {
		return false, err
	}
	for i := range nl {
		a := la
		if !lone {
			a = l[i].(Atomic)
		}
		for j := range nr {
			b := ra
			if !rone {
				b = r[j].(Atomic)
			}
			if n := min(len(a.s), len(b.s)); n >= textBytesPerStep {
				if err := c.step(n / textBytesPerStep); err != nil {
					return false, err
				}
			}
			ok, xe := generalCompare(e.op, a, b, c.d.tz)
			if xe != nil {
				return false, xe
			}
			if ok {
				return true, nil
			}
		}
	}
	return false, nil
}

// cmpOperand oblicza i atomizuje operand porównania ogólnego. Pojedynczy węzeł bez adnotacji typu daje jedną
// wartość w *one (wtedy single), bez budowania sekwencji; kroki i pamięć liczą się tak samo jak w evalAtomized.
func cmpOperand(c *evalCtx, x expr, one *Atomic) (s Sequence, single bool, err error) {
	if st, ok := x.(*stepExpr); ok && st.axis == axisAttribute && len(st.preds) == 0 {
		// @name: atrybut wprost z węzła kontekstu, bez sekwencji z wyniku kroku
		if n, ok := c.item.(*Node); ok {
			a, found, err := c.oneAttribute(n, &st.test)
			switch {
			case err != nil:
				return nil, false, err
			case !found:
				// dwa i więcej atrybutów (test z symbolem wieloznacznym): zwykła droga
			case a == nil:
				return nil, false, nil
			case a.nodeType() == nil:
				*one = UntypedAtomic(a.value)
				return nil, true, c.chargeAtom(*one)
			default:
				s, err = atomizeCharged(c, Sequence{a})
				return s, false, err
			}
		}
	}
	v, err := x.eval(c)
	if err != nil {
		return nil, false, err
	}
	if len(v) == 1 {
		if n, ok := v[0].(*Node); ok && n.nodeType() == nil {
			switch n.kind {
			case KindDocument, KindElement, KindAttribute, KindText:
				*one = UntypedAtomic(n.StringValue())
				return nil, true, c.chargeAtom(*one)
			}
		}
	}
	s, err = atomizeCharged(c, v)
	return s, false, err
}

type valueCmp struct {
	op   int
	l, r expr
}

func (e *valueCmp) eval(c *evalCtx) (Sequence, error) {
	a, okA, err := evalOptional(c, e.l, "an operand of a value comparison")
	if err != nil {
		return nil, err
	}
	b, okB, err := evalOptional(c, e.r, "an operand of a value comparison")
	if err != nil {
		return nil, err
	}
	if !okA || !okB {
		return nil, nil
	}
	if a.typ == TypeUntypedAtomic {
		a.typ = TypeString
	}
	if b.typ == TypeUntypedAtomic {
		b.typ = TypeString
	}
	if err := c.chargeBytes(min(len(a.s), len(b.s))); err != nil {
		return nil, err
	}
	ok, xe := compareAtomic(e.op, a, b, c.d.tz)
	if xe != nil {
		return nil, xe
	}
	return Sequence{Boolean(ok)}, nil
}

type nodeCmp struct {
	op   string
	l, r expr
}

func (e *nodeCmp) eval(c *evalCtx) (Sequence, error) {
	one := func(x expr) (*Node, bool, error) {
		v, err := x.eval(c)
		if err != nil || len(v) == 0 {
			return nil, false, err
		}
		n, ok := v[0].(*Node)
		if len(v) > 1 || !ok {
			return nil, false, xerr("XPTY0004", "an operand of a node comparison must be a single node")
		}
		return n, true, nil
	}
	a, okA, err := one(e.l)
	if err != nil {
		return nil, err
	}
	b, okB, err := one(e.r)
	if err != nil {
		return nil, err
	}
	if !okA || !okB {
		return nil, nil
	}
	var res bool
	switch e.op {
	case "is":
		res = Same(a, b)
	case "<<":
		res = Before(a, b)
	default:
		res = Before(b, a)
	}
	return Sequence{Boolean(res)}, nil
}

type concatExpr struct{ l, r expr }

func (e *concatExpr) eval(c *evalCtx) (Sequence, error) {
	a, _, err := evalOptional(c, e.l, "an operand of ||")
	if err != nil {
		return nil, err
	}
	b, _, err := evalOptional(c, e.r, "an operand of ||")
	if err != nil {
		return nil, err
	}
	s := a.String() + b.String()
	if err := c.checkString(len(s)); err != nil {
		return nil, err
	}
	if err := c.chargeBytes(len(s)); err != nil {
		return nil, err
	}
	if err := c.chargeMem(int64(len(s)) + memItem); err != nil {
		return nil, err
	}
	return Sequence{String(s)}, nil
}

type rangeExpr struct{ l, r expr }

func (e *rangeExpr) eval(c *evalCtx) (Sequence, error) {
	bound := func(x expr) (Atomic, bool, error) {
		a, ok, err := evalOptional(c, x, "an operand of the range expression")
		if err != nil || !ok {
			return a, false, err
		}
		if a.typ == TypeUntypedAtomic {
			v, xe := castAtomic(a, TypeInteger, nil)
			if xe != nil {
				return a, false, xe
			}
			a = v
		}
		if !a.typ.isInteger() {
			return a, false, xerr("XPTY0004", "an operand of the range expression is "+a.typ.String()+", not xs:integer")
		}
		return a, true, nil
	}
	lo, okL, err := bound(e.l)
	if err != nil {
		return nil, err
	}
	hi, okH, err := bound(e.r)
	if err != nil {
		return nil, err
	}
	if !okL || !okH || compareDecimals(lo, hi) > 0 {
		return nil, nil
	}
	if lo.big != nil || hi.big != nil {
		// granice poza int64: liczymy na dużych liczbach, długość sekwencji i tak jest ograniczona
		diff := new(big.Int).Sub(hi.bigInt(), lo.bigInt())
		if !diff.IsInt64() || diff.Int64() >= int64(c.d.maxSequence) {
			return nil, c.checkLen(c.d.maxSequence + 1)
		}
		n := int(diff.Int64()) + 1
		if err := c.step(n); err != nil {
			return nil, err
		}
		if err := c.chargeMem(int64(n) * memItem); err != nil {
			return nil, err
		}
		out := make(Sequence, n)
		for i := range out {
			out[i] = bigInteger(new(big.Int).Add(lo.bigInt(), big.NewInt(int64(i))))
		}
		return out, nil
	}
	if hi.i-lo.i < 0 || hi.i-lo.i >= int64(c.d.maxSequence) {
		return nil, c.checkLen(c.d.maxSequence + 1)
	}
	n := int(hi.i-lo.i) + 1
	if err := c.step(n); err != nil {
		return nil, err
	}
	if err := c.chargeMem(int64(n) * memItem); err != nil {
		return nil, err
	}
	out := make(Sequence, n)
	for i := range out {
		out[i] = Integer(lo.i + int64(i))
	}
	return out, nil
}

type arithExpr struct {
	op   byte // + - * / i(div) %
	l, r expr
}

func (e *arithExpr) eval(c *evalCtx) (Sequence, error) {
	a, okA, err := evalOptional(c, e.l, "an operand of an arithmetic operator")
	if err != nil {
		return nil, err
	}
	b, okB, err := evalOptional(c, e.r, "an operand of an arithmetic operator")
	if err != nil {
		return nil, err
	}
	if !okA || !okB {
		return nil, nil
	}
	v, xe := arithmetic(e.op, a, b, c.d.tz)
	if xe != nil {
		return nil, xe
	}
	return Sequence{v}, nil
}

type unaryExpr struct {
	neg bool
	e   expr
}

func (e *unaryExpr) eval(c *evalCtx) (Sequence, error) {
	a, ok, err := evalOptional(c, e.e, "the operand of a unary operator")
	if err != nil || !ok {
		return nil, err
	}
	if a.typ == TypeUntypedAtomic {
		v, xe := castAtomic(a, TypeDouble, nil)
		if xe != nil {
			return nil, xe
		}
		a = v
	}
	if !a.typ.isNumeric() {
		return nil, xerr("XPTY0004", "the operand of a unary operator is "+a.typ.String()+", not a number")
	}
	if !e.neg {
		return Sequence{promoteBase(a)}, nil
	}
	return Sequence{negate(a)}, nil
}

// promoteBase zamienia typ pochodny liczby na typ podstawowy wyniku działań (xs:integer, xs:decimal, …).
func promoteBase(a Atomic) Atomic {
	switch {
	case a.typ.isInteger():
		a.typ = TypeInteger
	default:
		a.typ = a.typ.primitive()
	}
	return a
}

func negate(a Atomic) Atomic {
	a = promoteBase(a)
	switch a.typ {
	case TypeDouble, TypeFloat:
		a.f = -a.f
	default:
		if a.big != nil {
			a.big = new(big.Int).Neg(a.big)
		} else if a.i == math.MinInt64 {
			a.big = new(big.Int).Neg(big.NewInt(a.i))
			a.i = 0
		} else {
			a.i = -a.i
		}
	}
	return a
}

type setExpr struct {
	op   byte // | & -
	l, r expr
}

func (e *setExpr) eval(c *evalCtx) (Sequence, error) {
	nodes := func(x expr) ([]*Node, error) {
		v, err := x.eval(c)
		if err != nil {
			return nil, err
		}
		out := make([]*Node, len(v))
		for i, it := range v {
			n, ok := it.(*Node)
			if !ok {
				return nil, xerr("XPTY0004", "an operand of union, intersect or except is not a sequence of nodes")
			}
			out[i] = n
		}
		return out, nil
	}
	l, err := nodes(e.l)
	if err != nil {
		return nil, err
	}
	r, err := nodes(e.r)
	if err != nil {
		return nil, err
	}
	if err := c.step(len(l) + len(r)); err != nil {
		return nil, err
	}
	var out []*Node
	if e.op == '|' {
		out = SortUnique(append(l[:len(l):len(l)], r...))
	} else {
		l, r = SortUnique(l), SortUnique(r)
		j := 0
		for _, n := range l {
			for j < len(r) && Before(r[j], n) {
				j++
			}
			in := j < len(r) && Same(r[j], n)
			if in == (e.op == '&') {
				out = append(out, n)
			}
		}
	}
	return nodeSeq(out), nil
}

func nodeSeq(nodes []*Node) Sequence {
	if len(nodes) == 0 {
		return nil
	}
	out := make(Sequence, len(nodes))
	for i, n := range nodes {
		out[i] = n
	}
	return out
}

type instanceExpr struct {
	e expr
	t *seqType
}

func (e *instanceExpr) eval(c *evalCtx) (Sequence, error) {
	v, err := e.e.eval(c)
	if err != nil {
		return nil, err
	}
	return Sequence{Boolean(e.t.matches(v))}, nil
}

type treatExpr struct {
	e expr
	t *seqType
}

func (e *treatExpr) eval(c *evalCtx) (Sequence, error) {
	v, err := e.e.eval(c)
	if err != nil {
		return nil, err
	}
	if !e.t.matches(v) {
		return nil, xerr("XPDY0050", "the value is "+describe(v)+", not "+e.t.String())
	}
	return v, nil
}

type castExpr struct {
	e        expr
	typ      Type
	optional bool
	castable bool
	ns       nsLookup
	// literalOnly: tryb XPath 2.0, cel xs:QName, operand nie jest literałem napisowym: wartość napisowa
	// albo xs:untypedAtomic nie daje się rzutować
	literalOnly bool
}

func (e *castExpr) eval(c *evalCtx) (Sequence, error) {
	v, err := evalAtomized(c, e.e)
	if err != nil {
		if e.castable {
			if xe, ok := err.(*Error); ok && xe.Code == "FOTY0013" {
				return Sequence{Boolean(false)}, nil
			}
		}
		return nil, err
	}
	if e.literalOnly && len(v) == 1 {
		if t := v[0].(Atomic).typ; t.isStringLike() || t == TypeUntypedAtomic {
			if e.castable {
				return Sequence{Boolean(false)}, nil
			}
			return nil, xerr("XPTY0004", "in XPath 2.0 only a string literal can be cast to xs:QName")
		}
	}
	out, xe := castSequence(v, e.typ, e.optional, e.ns)
	if e.castable {
		if xe != nil && xe.Space != NamespaceErrors {
			return nil, xe
		}
		return Sequence{Boolean(xe == nil)}, nil
	}
	if xe != nil {
		return nil, xe
	}
	return out, nil
}

// castSequence rzutuje zatomizowaną sekwencję na typ prosty: atomowy, unię xs:numeric albo typ listowy.
func castSequence(v Sequence, t Type, optional bool, ns nsLookup) (Sequence, *Error) {
	switch len(v) {
	case 0:
		if optional {
			return nil, nil
		}
		return nil, xerr("XPTY0004", "cannot cast an empty sequence to "+t.String())
	case 1:
	default:
		return nil, xerr("XPTY0004", "cannot cast a sequence of more than one item to "+t.String())
	}
	a := v[0].(Atomic)
	switch t {
	case typeNumeric:
		if a.typ.isNumeric() {
			return v, nil
		}
		r, err := castAtomic(a, TypeDouble, ns)
		if err != nil {
			return nil, err
		}
		return Sequence{r}, nil
	case TypeNMTOKENS, TypeIDREFS, TypeENTITIES:
		if !a.typ.isStringLike() {
			return nil, castNotAllowed(a.typ, t)
		}
		item := map[Type]Type{TypeNMTOKENS: TypeNMTOKEN, TypeIDREFS: TypeIDREF, TypeENTITIES: TypeENTITY}[t]
		fields := xmlFields(a.s)
		if len(fields) == 0 {
			return nil, castErr(a, t)
		}
		out := make(Sequence, len(fields))
		for i, f := range fields {
			r, err := stringAs(f, item, a)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	case typeError:
		return nil, xerr("FORG0001", "no value can be cast to xs:error")
	}
	r, err := castAtomic(a, t, ns)
	if err != nil {
		return nil, err
	}
	return Sequence{r}, nil
}

type mapExpr struct{ l, r expr }

func (e *mapExpr) eval(c *evalCtx) (Sequence, error) {
	l, err := e.l.eval(c)
	if err != nil {
		return nil, err
	}
	var out Sequence
	for i, it := range l {
		if err := c.step(1); err != nil {
			return nil, err
		}
		fc := c.focus(it, i+1, len(l))
		v, err := e.r.eval(&fc)
		if err != nil {
			return nil, err
		}
		if out, err = c.add(out, v); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type pathExpr struct{ l, r expr }

func (e *pathExpr) eval(c *evalCtx) (Sequence, error) {
	l, err := e.l.eval(c)
	if err != nil {
		return nil, err
	}
	if len(l) == 1 {
		if _, ok := l[0].(*Node); !ok {
			return nil, xerr("XPTY0019", "a step of a path is applied to "+describe(l)+", not to a node")
		}
		fc := c.focus(l[0], 1, 1)
		v, err := e.r.eval(&fc)
		if err != nil || len(v) < 2 {
			return v, err
		}
		if _, ok := e.r.(*stepExpr); ok {
			return v, nil // krok osi z jednego węzła: już w kolejności dokumentu, bez powtórzeń
		}
		return pathResult(v)
	}
	var out Sequence
	for i, it := range l {
		if _, ok := it.(*Node); !ok {
			return nil, xerr("XPTY0019", "a step of a path is applied to "+describe(l[i:i+1])+", not to a node")
		}
		fc := c.focus(it, i+1, len(l))
		v, err := e.r.eval(&fc)
		if err != nil {
			return nil, err
		}
		if out, err = c.add(out, v); err != nil {
			return nil, err
		}
	}
	if err := c.step(len(out)); err != nil {
		return nil, err
	}
	return pathResult(out)
}

// pathResult: wynik ostatniego kroku to albo same węzły (kolejność dokumentu, bez powtórzeń), albo same
// wartości niebędące węzłami (kolejność obliczenia).
func pathResult(v Sequence) (Sequence, error) {
	nodes := 0
	for _, it := range v {
		if _, ok := it.(*Node); ok {
			nodes++
		}
	}
	switch nodes {
	case 0:
		return v, nil
	case len(v):
	default:
		return nil, xerr("XPTY0018", "the last step of a path returns both nodes and other values")
	}
	ns := make([]*Node, len(v))
	for i, it := range v {
		ns[i] = it.(*Node)
	}
	return nodeSeq(SortUnique(ns)), nil
}

type filterExpr struct{ e, pred expr }

func (e *filterExpr) eval(c *evalCtx) (Sequence, error) {
	v, err := e.e.eval(c)
	if err != nil {
		return nil, err
	}
	return filter(c, v, e.pred)
}

// filter stosuje predykat do sekwencji; pozycje liczone od 1 w kolejności sekwencji.
func filter(c *evalCtx, v Sequence, pred expr) (Sequence, error) {
	var lit Sequence
	switch x := pred.(type) {
	case *literalExpr:
		lit = x.v
	case *constExpr:
		lit = x.v
	}
	if len(lit) == 1 {
		// stała liczbowa: wybór pozycji bez obliczania predykatu dla każdego elementu
		if a, ok := lit[0].(Atomic); ok && a.typ.isNumeric() {
			f := a.Float64()
			if f >= 1 && f <= float64(len(v)) && f == math.Trunc(f) {
				return v[int(f)-1 : int(f) : int(f)], nil
			}
			return nil, nil
		}
	}
	if call, ok := pred.(*callExpr); ok && len(call.args) == 0 && call.f.name.Space == NamespaceFn &&
		call.f.name.Local == "last" {
		// [last()]: ostatni element (XP-015)
		if len(v) == 0 {
			return nil, nil
		}
		return v[len(v)-1 : len(v) : len(v)], nil
	}
	var out Sequence
	// jeden kontekst na cały filtr: kopia przy każdym elemencie uciekałaby na stertę (funkcja zależna od
	// fokusu zapamiętuje jego kopię, nie wskaźnik)
	var fc evalCtx
	if b, ok := pred.(boolExpr); ok {
		for i, it := range v {
			if err := c.step(1); err != nil {
				return nil, err
			}
			fc = c.focus(it, i+1, len(v))
			keep, err := b.evalBool(&fc)
			if err != nil {
				return nil, err
			}
			if keep {
				out = append(out, it)
			}
		}
		return out, nil
	}
	for i, it := range v {
		if err := c.step(1); err != nil {
			return nil, err
		}
		fc = c.focus(it, i+1, len(v))
		r, err := pred.eval(&fc)
		if err != nil {
			return nil, err
		}
		keep, xe := predicateTruth(r, i+1)
		if xe != nil {
			return nil, xe
		}
		if keep {
			out = append(out, it)
		}
	}
	return out, nil
}

// predicateTruth: liczba jako wynik predykatu znaczy „pozycja równa tej liczbie”, reszta to wartość logiczna.
func predicateTruth(r Sequence, pos int) (bool, *Error) {
	if len(r) == 1 {
		if a, ok := r[0].(Atomic); ok && a.typ.isNumeric() {
			if a.typ.isInteger() && a.big == nil {
				return a.i == int64(pos), nil
			}
			return a.Float64() == float64(pos), nil
		}
	}
	return ebv(r)
}

// Osie.
type axis uint8

const (
	axisChild axis = iota
	axisDescendant
	axisDescendantOrSelf
	axisAttribute
	axisSelf
	axisFollowingSibling
	axisFollowing
	axisNamespace
	axisParent
	axisAncestor
	axisAncestorOrSelf
	axisPrecedingSibling
	axisPreceding
)

func (a axis) reverse() bool { return a >= axisParent }

type stepExpr struct {
	axis  axis
	test  nodeTest
	preds []expr
}

func (e *stepExpr) eval(c *evalCtx) (Sequence, error) {
	if c.item == nil {
		return nil, xerr("XPDY0002", "there is no context item")
	}
	n, ok := c.item.(*Node)
	if !ok {
		return nil, xerr("XPTY0020", "the context item of an axis step is not a node")
	}
	var w walker
	w.test = &e.test
	w.walk(n, e.axis)
	if err := c.step(w.visited + 1); err != nil {
		return nil, err
	}
	if err := c.checkLen(len(w.out)); err != nil {
		return nil, err
	}
	if err := c.chargeMem(int64(len(w.out)) * memSlot); err != nil {
		return nil, err
	}
	out := w.out
	// predykaty liczą pozycje w kolejności osi
	for _, pred := range e.preds {
		v, err := filter(c, out, pred)
		if err != nil {
			return nil, err
		}
		out = v
	}
	if e.axis.reverse() && len(out) > 1 {
		if len(e.preds) > 0 {
			out = append(Sequence(nil), out...)
		}
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out, nil
}

// oneAttribute przechodzi oś atrybutów n jak stepExpr.eval i daje jej wynik, gdy ma najwyżej jeden węzeł
// (found; a == nil dla pustego); kroki i pamięć liczy tak samo. Przy dwóch i więcej węzłach found jest fałszem
// i nic nie jest doliczone.
func (c *evalCtx) oneAttribute(n *Node, test *nodeTest) (a *Node, found bool, err error) {
	visited := 0
	if test.kind == KindAttribute || test.kind == 0 {
		for _, x := range n.attrs {
			visited++
			if test.matches(x) {
				if a != nil {
					return nil, false, nil
				}
				a = x
			}
		}
	}
	if err := c.step(visited + 1); err != nil {
		return nil, false, err
	}
	if a == nil {
		return nil, true, nil
	}
	if err := c.checkLen(1); err != nil {
		return nil, false, err
	}
	return a, true, c.chargeMem(memSlot)
}

// walker zbiera węzły osi spełniające test, w kolejności osi.
type walker struct {
	test    *nodeTest
	out     Sequence
	visited int
}

func (w *walker) add(n *Node) {
	w.visited++
	if w.test.matches(n) {
		w.out = append(w.out, n)
	}
}

func (w *walker) descendants(n *Node) {
	for _, c := range n.children {
		w.add(c)
		if len(c.children) > 0 {
			w.descendants(c)
		}
	}
}

// reverseSubtree dodaje poddrzewo w odwrotnej kolejności dokumentu: potomkowie od końca, potem sam węzeł.
func (w *walker) reverseSubtree(n *Node) {
	for i := len(n.children) - 1; i >= 0; i-- {
		w.reverseSubtree(n.children[i])
	}
	w.add(n)
}

func (w *walker) walk(n *Node, ax axis) {
	switch ax {
	case axisChild:
		for _, c := range n.children {
			w.add(c)
		}
	case axisDescendant:
		w.descendants(n)
	case axisDescendantOrSelf:
		w.add(n)
		w.descendants(n)
	case axisAttribute:
		if w.test.kind == KindAttribute || w.test.kind == 0 {
			for _, a := range n.attrs {
				w.add(a)
			}
		}
	case axisSelf:
		w.add(n)
	case axisParent:
		if n.parent != nil {
			w.add(n.parent)
		}
	case axisAncestor:
		for p := n.parent; p != nil; p = p.parent {
			w.add(p)
		}
	case axisAncestorOrSelf:
		for p := n; p != nil; p = p.parent {
			w.add(p)
		}
	case axisFollowingSibling:
		if n.index >= 0 {
			for _, s := range n.parent.children[n.index+1:] {
				w.add(s)
			}
		}
	case axisPrecedingSibling:
		if n.index >= 0 {
			sibs := n.parent.children
			for i := int(n.index) - 1; i >= 0; i-- {
				w.add(sibs[i])
			}
		}
	case axisFollowing:
		cur := n
		if n.kind == KindAttribute || n.kind == KindNamespace {
			// dzieci elementu są po jego atrybutach i nie są ich potomkami
			cur = n.parent
			if cur == nil {
				return
			}
			w.descendants(cur)
		}
		for ; cur.parent != nil; cur = cur.parent {
			for _, s := range cur.parent.children[cur.index+1:] {
				w.add(s)
				w.descendants(s)
			}
		}
	case axisPreceding:
		cur := n
		if n.kind == KindAttribute || n.kind == KindNamespace {
			cur = n.parent
			if cur == nil {
				return
			}
		}
		for ; cur.parent != nil; cur = cur.parent {
			sibs := cur.parent.children
			for i := int(cur.index) - 1; i >= 0; i-- {
				w.reverseSubtree(sibs[i])
			}
		}
	case axisNamespace:
		for _, ns := range n.namespaceNodes() {
			w.add(ns)
		}
	}
}
