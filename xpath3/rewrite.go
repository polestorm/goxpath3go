package xpath3

// Przepisanie skrótu `//` (XP-014). `E//T[P]` to `E/descendant-or-self::node()/child::T[P]` (3.3.5). Gdy żaden
// predykat P nie zależy od pozycji, ten sam wynik daje `E/descendant::T[P]`: każdy potomek węzła z E jest dzieckiem
// dokładnie jednego węzła z descendant-or-self, a P liczone dla pojedynczego węzła nie zależy od tego, z którego
// rodzica go wybrano. Jeden krok osi descendant nie składa wyników z każdego węzła poddrzewa i z jednego węzła
// kontekstu daje od razu kolejność dokumentu bez powtórzeń. Predykat jest pozycyjny, gdy jego wartość może być
// liczbą albo gdy woła position() lub last() dla swojego fokusu; taki krok zostaje, jak jest.

// descendantShortcut przepisuje `l/step`, gdy l kończy się skrótem `//`; w przeciwnym razie zwraca nil.
func descendantShortcut(l expr, step expr) expr {
	p, ok := l.(*pathExpr)
	if !ok || p.r != descendantOrSelfNode {
		return nil
	}
	s, ok := step.(*stepExpr)
	if !ok || s.axis != axisChild {
		return nil
	}
	for _, pred := range s.preds {
		if !notNumeric(pred) || !positionFree(pred) {
			return nil
		}
	}
	return &pathExpr{p.l, &stepExpr{axis: axisDescendant, test: s.test, preds: s.preds}}
}

// notNumeric: wartość wyrażenia na pewno nie jest liczbą, więc predykat działa przez efektywną wartość logiczną.
func notNumeric(e expr) bool {
	switch e := e.(type) {
	case *generalCmp, *valueCmp, *nodeCmp, *logicExpr, *instanceExpr, *stepExpr:
		return true
	case *pathExpr:
		// ostatni krok osi daje węzły; inny ostatni krok (np. `a/number()`) może dać liczby
		_, ok := e.r.(*stepExpr)
		return ok
	case *callExpr:
		return e.f.ret.kind == ikAtomic && e.f.ret.atomic == TypeBoolean
	}
	return false
}

// positionFree: wyrażenie na pewno nie woła position() ani last() dla fokusu, w którym jest obliczane. Prawa strona
// ścieżki i operatora `!` oraz predykaty mają własny fokus. Nieznane rodzaje wyrażeń traktujemy jak zależne.
func positionFree(e expr) bool {
	switch e := e.(type) {
	case *literalExpr, *constExpr, *varExpr, contextExpr, *contextExpr, rootExpr, *rootExpr, *stepExpr:
		return true
	case *pathExpr:
		return positionFree(e.l)
	case *mapExpr:
		return positionFree(e.l)
	case *filterExpr:
		return positionFree(e.e)
	case *generalCmp:
		return positionFree(e.l) && positionFree(e.r)
	case *valueCmp:
		return positionFree(e.l) && positionFree(e.r)
	case *nodeCmp:
		return positionFree(e.l) && positionFree(e.r)
	case *logicExpr:
		return positionFree(e.l) && positionFree(e.r)
	case *arithExpr:
		return positionFree(e.l) && positionFree(e.r)
	case *setExpr:
		return positionFree(e.l) && positionFree(e.r)
	case *concatExpr:
		return positionFree(e.l) && positionFree(e.r)
	case *unaryExpr:
		return positionFree(e.e)
	case *instanceExpr:
		return positionFree(e.e)
	case *castExpr:
		return positionFree(e.e)
	case *callExpr:
		if e.f.name.Space == NamespaceFn && (e.f.name.Local == "position" || e.f.name.Local == "last") {
			return false
		}
		if e.f.host && e.f.focus {
			// a function of the caller with the focus can read the position and size (Call.Position, Call.Size)
			return false
		}
		for _, a := range e.args {
			if !positionFree(a) {
				return false
			}
		}
		return true
	}
	return false
}
