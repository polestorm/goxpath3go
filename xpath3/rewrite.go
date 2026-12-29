package xpath3

// Rewriting of the `//` abbreviation (XP-014). `E//T[P]` is `E/descendant-or-self::node()/child::T[P]` (3.3.5). When no
// predicate P depends on the position, `E/descendant::T[P]` gives the same result: every descendant of a node from E is a child
// of exactly one node from descendant-or-self, and P evaluated for a single node does not depend on the parent
// from which it was selected. One step of the descendant axis does not merge results from every node of the subtree, and from one context
// node it gives document order without duplicates at once. A predicate is positional when its value can be
// a number or when it calls position() or last() for its focus; such a step stays as it is.

// descendantShortcut rewrites `l/step` when l ends with the `//` abbreviation; otherwise it returns nil.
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

// notNumeric: the value of the expression is certainly not a number, so the predicate works through the effective boolean value.
func notNumeric(e expr) bool {
	switch e := e.(type) {
	case *generalCmp, *valueCmp, *nodeCmp, *logicExpr, *instanceExpr, *stepExpr:
		return true
	case *pathExpr:
		// the last step of an axis gives nodes; another last step (e.g. `a/number()`) can give numbers
		_, ok := e.r.(*stepExpr)
		return ok
	case *callExpr:
		return e.f.ret.kind == ikAtomic && e.f.ret.atomic == TypeBoolean
	}
	return false
}

// positionFree: the expression certainly does not call position() or last() for the focus in which it is evaluated. The right-hand side
// of a path and of the `!` operator, and predicates, have their own focus. Unknown kinds of expressions are treated as dependent.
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
