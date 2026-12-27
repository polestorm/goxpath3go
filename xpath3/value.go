package xpath3

import (
	"math"
	"strconv"
)

// Function is a function item (XDM 3.1, section 2.8.1): a function of the library, an inline function of an
// expression, or a function with some arguments already given.
type Function struct {
	// name: nazwa funkcji; pusta dla funkcji bez nazwy
	name   Name
	params []seqType
	ret    seqType
	// call wykonuje funkcję dla argumentów już sprawdzonych i przekształconych do typów parametrów
	call func(c *evalCtx, args []Sequence) (Sequence, error)
	// raw: argumenty nie są przekształcane przed wywołaniem (funkcja biblioteki robi to sama)
	raw bool
}

func (*Function) isItem() {}

// Name returns the name of the function; the zero Name for an anonymous function.
func (f *Function) Name() Name { return f.name }

// Arity returns the number of arguments the function takes.
func (f *Function) Arity() int { return len(f.params) }

// Array is an array (XDM 3.1, section 2.8.3): a sequence of members, each of which is a sequence.
type Array struct {
	members []Sequence
}

func (*Array) isItem() {}

// NewArray returns an array with the given members. The array keeps the slice.
func NewArray(members []Sequence) *Array { return &Array{members} }

// Len returns the number of members.
func (a *Array) Len() int { return len(a.members) }

// Member returns the member at position i, from 0.
func (a *Array) Member(i int) Sequence { return a.members[i] }

func (a *Array) membersMatch(t *seqType) bool {
	for _, m := range a.members {
		if !t.matches(m) {
			return false
		}
	}
	return true
}

type mapEntry struct {
	key   Atomic
	value Sequence
}

// Map is a map (XDM 3.1, section 2.8.2): atomic keys with a sequence for each. The entries keep the order in
// which the keys were first added, so that everything derived from a map (map:keys, serialization) is the
// same on every run.
type Map struct {
	entries []mapEntry
	index   map[string]int
}

func (*Map) isItem() {}

// Len returns the number of entries.
func (m *Map) Len() int { return len(m.entries) }

// Get returns the value of the entry with the key k.
func (m *Map) Get(k Atomic) (Sequence, bool) {
	i, ok := m.index[mapKey(k)]
	if !ok {
		return nil, false
	}
	return m.entries[i].value, true
}

// Keys returns the keys in the order in which they were added.
func (m *Map) Keys() []Atomic {
	out := make([]Atomic, len(m.entries))
	for i := range m.entries {
		out[i] = m.entries[i].key
	}
	return out
}

func newMap(n int) *Map { return &Map{index: make(map[string]int, n)} }

// set dopisuje albo zastępuje wpis; tylko przy budowie mapy, zanim ktokolwiek ją zobaczy.
func (m *Map) set(k Atomic, v Sequence) (replaced bool) {
	key := mapKey(k)
	if i, ok := m.index[key]; ok {
		// nowy wpis zastępuje stary razem z kluczem (map:put, map:merge z use-last)
		m.entries[i] = mapEntry{k, v}
		return true
	}
	m.index[key] = len(m.entries)
	m.entries = append(m.entries, mapEntry{k, v})
	return false
}

func (m *Map) clone() *Map {
	c := newMap(len(m.entries) + 1)
	c.entries = append(make([]mapEntry, 0, len(m.entries)+1), m.entries...)
	for k, v := range m.index {
		c.index[k] = v
	}
	return c
}

// valuesMatch: wartości mapy należą do typu t; optional dopuszcza też pustą sekwencję (mapa jako funkcja).
func (m *Map) valuesMatch(t *seqType, optional bool) bool {
	for _, e := range m.entries {
		if optional && len(e.value) == 0 {
			continue
		}
		if !t.matches(e.value) {
			return false
		}
	}
	return true
}

// mapKey daje klucz porównania op:same-key (F&O 17.1.1): napisy, liczby o tej samej wartości, wartości
// logiczne, nazwy, daty i dane binarne trafiają do osobnych przestrzeni.
func mapKey(k Atomic) string {
	switch k.typ.primitive() {
	case TypeString, TypeAnyURI, TypeUntypedAtomic:
		return "s" + k.s
	case TypeBoolean:
		return "b" + strconv.FormatInt(k.i, 10)
	case TypeDecimal:
		if k.scale == 0 && k.big == nil {
			return "n" + strconv.FormatInt(k.i, 10)
		}
		return "n" + k.dec().String()
	case TypeDouble, TypeFloat:
		switch {
		case math.IsNaN(k.f):
			return "nNaN"
		case math.IsInf(k.f, 0):
			return "n" + formatDouble(k.f, 64)
		case k.f == 0:
			return "n0"
		}
		return "n" + decFromFloat(k.f).String()
	case TypeQName, TypeNOTATION:
		q := k.qname()
		return "q{" + q.space + "}" + q.local
	case TypeHexBinary:
		return "x" + k.s
	case TypeBase64Binary:
		return "y" + k.s
	}
	return "t" + strconv.Itoa(int(k.typ.primitive())) + temporalKey(k)
}

// typedValue zwraca wartość typowaną węzła (XDM 5.15): dla węzłów bez typu ze schematu xs:untypedAtomic,
// dla komentarza, instrukcji przetwarzania i węzła przestrzeni nazw xs:string.
// Węzeł z typem od wywołującego (NodeType) daje wartość, którą ten podał; element o zawartości tylko
// elementowej nie ma wartości typowanej (FOTY0012).
func typedValue(n *Node) (Sequence, *Error) {
	switch n.kind {
	case KindComment, KindProcInst, KindNamespace:
		return Sequence{String(n.value)}, nil
	}
	if t := n.nodeType(); t != nil {
		switch t.kind {
		case ValueTyped:
			return t.value, nil
		case ValueAbsent:
			return nil, xerr("FOTY0012", "element "+n.QName()+" has element-only content and no typed value")
		}
	}
	return Sequence{UntypedAtomic(n.StringValue())}, nil
}

// atomize zamienia sekwencję na sekwencję wartości atomowych (XPath 3.1, 2.6.2).
func atomize(s Sequence) (Sequence, *Error) {
	if len(s) == 1 {
		if n, ok := s[0].(*Node); ok {
			// jeden węzeł: jego wartość bez kopii (pojemność obcięta, żeby append jej nie nadpisał)
			tv, err := typedValue(n)
			return tv[:len(tv):len(tv)], err
		}
	}
	// szybka ścieżka: same wartości atomowe
	plain := true
	for _, it := range s {
		if _, ok := it.(Atomic); !ok {
			plain = false
			break
		}
	}
	if plain {
		return s, nil
	}
	out := make(Sequence, 0, len(s))
	return atomizeInto(out, s)
}

func atomizeInto(out, s Sequence) (Sequence, *Error) {
	for _, it := range s {
		switch v := it.(type) {
		case Atomic:
			out = append(out, v)
		case *Node:
			tv, err := typedValue(v)
			if err != nil {
				return nil, err
			}
			out = append(out, tv...)
		case *Array:
			for _, m := range v.members {
				var err *Error
				if out, err = atomizeInto(out, m); err != nil {
					return nil, err
				}
			}
		default:
			return nil, xerr("FOTY0013", "a function or a map has no atomic value")
		}
	}
	return out, nil
}

// ebv liczy efektywną wartość logiczną (XPath 3.1, 2.4.3).
func ebv(s Sequence) (bool, *Error) {
	if len(s) == 0 {
		return false, nil
	}
	if _, ok := s[0].(*Node); ok {
		return true, nil
	}
	if len(s) == 1 {
		if a, ok := s[0].(Atomic); ok {
			switch a.typ.primitive() {
			case TypeBoolean:
				return a.i != 0, nil
			case TypeString, TypeAnyURI, TypeUntypedAtomic:
				return a.s != "", nil
			case TypeDouble, TypeFloat:
				return a.f != 0 && !math.IsNaN(a.f), nil
			case TypeDecimal:
				return a.big != nil || a.i != 0, nil
			}
		}
	}
	return false, xerr("FORG0006", "the value has no effective boolean value")
}

// itemString zwraca wartość napisową elementu sekwencji (fn:string).
func itemString(it Item) (string, *Error) {
	switch v := it.(type) {
	case Atomic:
		return v.String(), nil
	case *Node:
		return v.StringValue(), nil
	}
	return "", xerr("FOTY0014", "a function, a map or an array has no string value")
}

// describe opisuje wartość w komunikacie błędu.
func describe(s Sequence) string {
	if len(s) == 0 {
		return "an empty sequence"
	}
	if len(s) > 1 {
		return "a sequence of " + strconv.Itoa(len(s)) + " items"
	}
	switch v := s[0].(type) {
	case Atomic:
		return v.typ.String()
	case *Node:
		return "a node (" + v.kind.String() + ")"
	case *Map:
		return "a map"
	case *Array:
		return "an array"
	}
	return "a function"
}
