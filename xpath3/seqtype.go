package xpath3

import "strings"

// nodeTest to test węzła: test nazwy w kroku ścieżki albo test rodzaju (XPath 3.1, 2.5.5 i 3.3.2.2).
type nodeTest struct {
	// kind: wymagany rodzaj węzła; 0 dla node()
	kind Kind
	// nazwa: anyName pomija porównanie; wildSpace to *:local, wildLocal to prefix:*
	anyName              bool
	wildSpace, wildLocal bool
	space, local         string
	// typ w element(n, T) i attribute(n, T); hasType, gdy podany
	hasType bool
	typ     Type
	// docElem: test elementu w document-node(element(...))
	docElem *nodeTest
}

func (t *nodeTest) matches(n *Node) bool {
	if t.kind != 0 && n.kind != t.kind {
		return false
	}
	if !t.anyName {
		if !t.wildLocal && n.local != t.local {
			return false
		}
		if !t.wildSpace && n.space != t.space {
			return false
		}
	}
	if t.hasType {
		// węzły nie mają typów ze schematu: element ma xs:untyped, atrybut xs:untypedAtomic
		ann := typeUntyped
		if n.kind == KindAttribute {
			ann = TypeUntypedAtomic
		}
		if !ann.DerivesFrom(t.typ) {
			return false
		}
	}
	if t.docElem != nil {
		// dokument z dokładnie jednym elementem wśród dzieci (i bez tekstu), który spełnia test
		var el *Node
		for _, c := range n.children {
			switch c.kind {
			case KindElement:
				if el != nil {
					return false
				}
				el = c
			case KindText:
				return false
			}
		}
		return el != nil && t.docElem.matches(el)
	}
	return true
}

func (t *nodeTest) String() string {
	name := "*"
	if !t.anyName {
		name = t.local
		if t.wildLocal {
			name = "*"
		}
		if t.wildSpace {
			name = "*:" + name
		} else if t.space != "" {
			name = "Q{" + t.space + "}" + name
		}
	}
	switch t.kind {
	case 0:
		return "node()"
	case KindDocument:
		if t.docElem != nil {
			return "document-node(" + t.docElem.String() + ")"
		}
		return "document-node()"
	case KindElement, KindAttribute:
		s := t.kind.String() + "(" + name
		if t.hasType {
			s += ", " + t.typ.String()
		}
		return s + ")"
	case KindProcInst:
		if !t.anyName {
			return "processing-instruction(" + t.local + ")"
		}
		return "processing-instruction()"
	case KindNamespace:
		return "namespace-node()"
	}
	return t.kind.String() + "()"
}

// Rodzaje typów elementu sekwencji.
type itemKind uint8

const (
	ikItem itemKind = iota // item()
	ikAtomic
	ikNode
	ikFunction // function(*) albo function(T, …) as R
	ikMap      // map(*) albo map(K, V)
	ikArray    // array(*) albo array(T)
)

// seqType to typ sekwencji (XPath 3.1, 2.5.4).
type seqType struct {
	kind itemKind
	// occ: 0 dokładnie jeden, '?', '*', '+'; 'e' to empty-sequence()
	occ    byte
	atomic Type
	node   *nodeTest
	// any: function(*), map(*), array(*)
	any    bool
	params []seqType // function(T, …)
	ret    *seqType  // function(…) as R; typ wartości mapy; typ elementu tablicy
}

var (
	seqAnyItems = seqType{kind: ikItem, occ: '*'}
	seqOneItem  = seqType{kind: ikItem}
)

func (t *seqType) String() string {
	if t.occ == 'e' {
		return "empty-sequence()"
	}
	var s string
	switch t.kind {
	case ikItem:
		s = "item()"
	case ikAtomic:
		s = t.atomic.String()
	case ikNode:
		s = t.node.String()
	case ikFunction:
		if t.any {
			s = "function(*)"
		} else {
			parts := make([]string, len(t.params))
			for i := range t.params {
				parts[i] = t.params[i].String()
			}
			s = "function(" + strings.Join(parts, ", ") + ") as " + t.ret.String()
			if t.occ != 0 {
				s = "(" + s + ")"
			}
		}
	case ikMap:
		if t.any {
			s = "map(*)"
		} else {
			s = "map(" + t.atomic.String() + ", " + t.ret.String() + ")"
		}
	case ikArray:
		if t.any {
			s = "array(*)"
		} else {
			s = "array(" + t.ret.String() + ")"
		}
	}
	if t.occ != 0 {
		s += string(t.occ)
	}
	return s
}

// matchesItem: element sekwencji należy do typu elementu (bez wskaźnika liczności).
func (t *seqType) matchesItem(it Item) bool {
	switch t.kind {
	case ikItem:
		return true
	case ikAtomic:
		a, ok := it.(Atomic)
		return ok && a.typ.DerivesFrom(t.atomic)
	case ikNode:
		n, ok := it.(*Node)
		return ok && t.node.matches(n)
	case ikFunction:
		switch f := it.(type) {
		case *Function:
			if t.any {
				return true
			}
			if len(f.params) != len(t.params) {
				return false
			}
			// parametry kontrawariantnie, wynik kowariantnie (XPath 3.1, 2.5.6.2)
			for i := range t.params {
				if !subtype(&t.params[i], &f.params[i]) {
					return false
				}
			}
			return subtype(&f.ret, t.ret)
		case *Map:
			if t.any {
				return true
			}
			// mapa jest funkcją function(xs:anyAtomicType) as V?
			if len(t.params) != 1 || !subtype(&t.params[0], &seqType{kind: ikAtomic, atomic: TypeAnyAtomic}) {
				return false
			}
			// brak klucza daje pustą sekwencję, więc typ wyniku musi ją dopuszczać
			return occBits(t.ret.occ)&1 != 0 && f.valuesMatch(t.ret, true)
		case *Array:
			if t.any {
				return true
			}
			if len(t.params) != 1 || !subtype(&t.params[0], &seqType{kind: ikAtomic, atomic: TypeInteger}) {
				return false
			}
			return f.membersMatch(t.ret)
		}
		return false
	case ikMap:
		m, ok := it.(*Map)
		if !ok {
			return false
		}
		if t.any {
			return true
		}
		for _, e := range m.entries {
			if !e.key.typ.DerivesFrom(t.atomic) {
				return false
			}
		}
		return m.valuesMatch(t.ret, false)
	case ikArray:
		a, ok := it.(*Array)
		return ok && (t.any || a.membersMatch(t.ret))
	}
	return false
}

// matches: sekwencja należy do typu sekwencji.
func (t *seqType) matches(s Sequence) bool {
	if t.occ == 'e' {
		return len(s) == 0
	}
	switch {
	case len(s) == 0:
		if t.occ != '?' && t.occ != '*' {
			return false
		}
	case len(s) > 1:
		if t.occ != '*' && t.occ != '+' {
			return false
		}
	}
	if t.kind == ikItem {
		return true
	}
	for _, it := range s {
		if !t.matchesItem(it) {
			return false
		}
	}
	return true
}

// occurs: zbiór liczności dopuszczanych przez wskaźnik jako bity: 1 pusta, 2 jeden, 4 wiele.
func occBits(occ byte) int {
	switch occ {
	case 'e':
		return 1
	case '?':
		return 3
	case '*':
		return 7
	case '+':
		return 6
	}
	return 2
}

// subtype: każdy element typu a należy do typu b (XPath 3.1, 2.5.6).
func subtype(a, b *seqType) bool {
	if a.kind == ikAtomic && a.atomic == typeError && a.occ != 0 && a.occ != '+' {
		// xs:error nie ma wartości, więc xs:error? i xs:error* to pusta sekwencja
		a = &seqType{occ: 'e'}
	}
	ab, bb := occBits(a.occ), occBits(b.occ)
	if ab&^bb != 0 {
		return false
	}
	if a.occ == 'e' {
		return true
	}
	if b.occ == 'e' {
		return false
	}
	return itemSubtype(a, b)
}

func itemSubtype(a, b *seqType) bool {
	switch b.kind {
	case ikItem:
		return true
	case ikAtomic:
		return a.kind == ikAtomic && a.atomic.DerivesFrom(b.atomic)
	case ikNode:
		if a.kind != ikNode {
			return false
		}
		return nodeTestSubtype(a.node, b.node)
	case ikFunction:
		switch a.kind {
		case ikFunction:
			if b.any {
				return true
			}
			if a.any || len(a.params) != len(b.params) {
				return false
			}
			for i := range a.params {
				if !subtype(&b.params[i], &a.params[i]) {
					return false
				}
			}
			return subtype(a.ret, b.ret)
		case ikMap:
			if b.any {
				return true
			}
			if len(b.params) != 1 || !subtype(&b.params[0], &seqType{kind: ikAtomic, atomic: TypeAnyAtomic}) {
				return false
			}
			// map(K, V) jest function(xs:anyAtomicType) as V?
			v := seqType{kind: ikItem, occ: '*'}
			if !a.any {
				v = *a.ret
				if occBits(v.occ)&1 == 0 {
					if v.occ == 0 {
						v.occ = '?'
					} else {
						v.occ = '*'
					}
				}
			}
			return subtype(&v, b.ret)
		case ikArray:
			if b.any {
				return true
			}
			if len(b.params) != 1 || !subtype(&b.params[0], &seqType{kind: ikAtomic, atomic: TypeInteger}) {
				return false
			}
			v := seqType{kind: ikItem, occ: '*'}
			if !a.any {
				v = *a.ret
			}
			return subtype(&v, b.ret)
		}
		return false
	case ikMap:
		if a.kind != ikMap {
			return false
		}
		if b.any {
			return true
		}
		return !a.any && a.atomic.DerivesFrom(b.atomic) && subtype(a.ret, b.ret)
	case ikArray:
		if a.kind != ikArray {
			return false
		}
		if b.any {
			return true
		}
		return !a.any && subtype(a.ret, b.ret)
	}
	return false
}

func nodeTestSubtype(a, b *nodeTest) bool {
	if b.kind == 0 {
		return true
	}
	if a.kind != b.kind {
		return false
	}
	if !b.anyName {
		if a.anyName || a.wildLocal != b.wildLocal && !b.wildLocal || a.wildSpace != b.wildSpace && !b.wildSpace {
			return false
		}
		if !b.wildLocal && a.local != b.local || !b.wildSpace && a.space != b.space {
			return false
		}
	}
	if b.hasType {
		ann := typeUntyped
		if a.kind == KindAttribute {
			ann = TypeUntypedAtomic
		}
		at := typeAnyType
		if a.hasType {
			at = a.typ
		}
		// a bez typu dopuszcza każdy typ; wystarczy, że adnotacja węzłów bez schematu pasuje do b
		if !a.hasType && !ann.DerivesFrom(b.typ) || a.hasType && !at.DerivesFrom(b.typ) {
			return false
		}
	}
	if b.docElem != nil {
		return a.docElem != nil && nodeTestSubtype(a.docElem, b.docElem)
	}
	return true
}
