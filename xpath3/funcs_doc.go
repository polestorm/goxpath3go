package xpath3

import (
	"math"
	"strconv"
)

// baseURI gives the base URI of a node (XDM 3.1, 5.2): the URI of the document changed by xml:base of the ancestors.
func (n *Node) baseURI() string {
	switch n.kind {
	case KindNamespace:
		return ""
	case KindAttribute, KindText, KindComment, KindProcInst:
		if n.parent == nil {
			return ""
		}
		return n.parent.baseURI()
	}
	// xml:base from the root down
	var chain []string
	doc := ""
	for e := n; e != nil; e = e.parent {
		if e.kind == KindElement {
			if v, ok := e.Attr(NamespaceXML, "base"); ok {
				chain = append(chain, v)
			}
		}
		if e.parent == nil && e.doc != nil {
			doc = e.doc.baseURI()
		}
	}
	base := doc
	for i := len(chain) - 1; i >= 0; i-- {
		if base == "" || isAbsoluteURI(chain[i]) {
			base = chain[i]
		} else {
			base = resolveURI(chain[i], base)
		}
	}
	return base
}

func seqURI(s string) Sequence { return Sequence{Atomic{typ: TypeAnyURI, s: s}} }

// loadDoc: the document for fn:doc and fn:doc-available; in one evaluation the same URI gives the same document.
func loadDoc(c *evalCtx, s *staticCtx, href string) (*Document, error) {
	if !validURIRef(href) {
		return nil, xerr("FODC0005", "fn:doc: "+strconv.Quote(href)+" is not a valid URI")
	}
	uri := href
	if !isAbsoluteURI(href) {
		if s.baseURI == "" {
			return nil, xerr("FODC0002", "fn:doc: the URI "+strconv.Quote(href)+" is relative and there is no static base URI")
		}
		uri = resolveURI(href, s.baseURI)
	}
	if d, ok := c.d.docs[uri]; ok {
		return d, nil
	}
	var d *Document
	if c.d.opts.Doc != nil {
		var err error
		if d, err = c.d.opts.Doc(uri); err != nil {
			e := xerr("FODC0002", "fn:doc: cannot get the document "+strconv.Quote(uri)+": "+err.Error())
			e.Err = err
			return nil, e
		}
	}
	if d == nil {
		return nil, xerr("FODC0002", "fn:doc: there is no document "+strconv.Quote(uri))
	}
	if c.d.docs == nil {
		c.d.docs = map[string]*Document{}
	}
	c.d.docs[uri] = d
	return d, nil
}

func init() {
	baseURI := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil || !ok {
			return nil, err
		}
		if b := n.baseURI(); b != "" || n.kind == KindDocument || n.kind == KindElement {
			if b == "" {
				return nil, nil
			}
			return seqURI(b), nil
		}
		return nil, nil
	}
	fn("base-uri", "", "xs:anyURI?", baseURI).focus = true
	fn("base-uri", "node()?", "xs:anyURI?", baseURI)

	resolve := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		ref, base := str(a[0]), s.baseURI
		if !validURIRef(ref) {
			return nil, xerr("FORG0002", "fn:resolve-uri: "+strconv.Quote(ref)+" is not a valid URI reference")
		}
		if isAbsoluteURI(ref) {
			return seqURI(ref), nil
		}
		if len(a) > 1 {
			base = str(a[1])
		} else if base == "" {
			return nil, xerr("FONS0005", "fn:resolve-uri: there is no static base URI")
		}
		if b := splitURI(base); !validURIRef(base) || b.scheme == "" || b.hasFragment || !b.hasAuthority && b.path != "" && b.path[0] != '/' {
			return nil, xerr("FORG0002", "fn:resolve-uri: the base "+strconv.Quote(base)+" is not an absolute URI")
		}
		return seqURI(resolveURI(ref, base)), nil
	}
	fn("resolve-uri", "xs:string?", "xs:anyURI?", resolve)
	fn("resolve-uri", "xs:string?, xs:string", "xs:anyURI?", resolve)

	fn("doc", "xs:string?", "document-node()?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		d, err := loadDoc(c, s, str(a[0]))
		if err != nil {
			return nil, err
		}
		return Sequence{d.root}, nil
	})
	fn("doc-available", "xs:string?", "xs:boolean", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return seqBool(false), nil
		}
		_, err := loadDoc(c, s, str(a[0]))
		return seqBool(err == nil), nil
	})
	// There are no collections: every URI is unknown (ADR 0001); there is no default one either, unless
	// EvalOptions.EmptyDefaultCollection makes it the empty sequence (XSD 1.1, part 1, 3.13.4.1).
	noCollection := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a) == 0 || len(a[0]) == 0 {
			if c.d.opts.EmptyDefaultCollection {
				return nil, nil
			}
			return nil, xerr("FODC0002", "there is no default collection")
		}
		if !validURIRef(str(a[0])) {
			return nil, xerr("FODC0004", "the collection URI "+strconv.Quote(str(a[0]))+" is not valid")
		}
		return nil, xerr("FODC0002", "there is no collection "+strconv.Quote(str(a[0])))
	}
	fn("collection", "", "item()*", noCollection)
	fn("collection", "xs:string?", "item()*", noCollection)
	fn("uri-collection", "", "xs:anyURI*", noCollection)
	fn("uri-collection", "xs:string?", "xs:anyURI*", noCollection)

	// We do not expose environment variables: the library does not read the environment of the process.
	fn("environment-variable", "xs:string", "xs:string?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return nil, nil
	})
	fn("available-environment-variables", "", "xs:string*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return nil, nil
	})

	// fn:id, fn:element-with-id, fn:idref (F&O 14.5).
	docOf := func(c *evalCtx, a []Sequence, name string) (*Node, error) {
		var n *Node
		if len(a) > 1 {
			n = a[1][0].(*Node)
		} else {
			var err error
			if n, err = c.contextNode(); err != nil {
				return nil, err
			}
		}
		for n.parent != nil {
			n = n.parent
		}
		if n.kind != KindDocument {
			return nil, xerr("FODC0001", "fn:"+name+": the node is not in a document")
		}
		return n, nil
	}
	id := func(name string) implFunc {
		return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			root, err := docOf(c, a, name)
			if err != nil {
				return nil, err
			}
			var nodes []*Node
			for _, it := range a[0] {
				for _, tok := range xmlFields(it.(Atomic).s) {
					if el := root.doc.ids[tok]; el != nil {
						nodes = append(nodes, el)
					}
				}
			}
			if err := c.step(len(nodes)); err != nil {
				return nil, err
			}
			return nodeSeq(SortUnique(nodes)), nil
		}
	}
	fn("id", "xs:string*", "element()*", id("id")).focus = true
	fn("id", "xs:string*, node()", "element()*", id("id"))
	fn("element-with-id", "xs:string*", "element()*", id("element-with-id")).focus = true
	fn("element-with-id", "xs:string*, node()", "element()*", id("element-with-id"))
	idref := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		root, err := docOf(c, a, "idref")
		if err != nil {
			return nil, err
		}
		want := map[string]bool{}
		for _, it := range a[0] {
			want[collapse(it.(Atomic).s)] = true
		}
		var out Sequence
		var walk func(n *Node) error
		walk = func(n *Node) error {
			if err := c.step(1 + len(n.attrs)); err != nil {
				return err
			}
			for _, at := range n.attrs {
				if at.flags&flagIDREF == 0 {
					continue
				}
				for _, tok := range xmlFields(at.value) {
					if want[tok] {
						out = append(out, at)
						break
					}
				}
			}
			for _, ch := range n.children {
				if ch.kind == KindElement {
					if err := walk(ch); err != nil {
						return err
					}
				}
			}
			return nil
		}
		return out, walkErr(walk(root), &out)
	}
	fn("idref", "xs:string*", "node()*", idref).focus = true
	fn("idref", "xs:string*, node()", "node()*", idref)

	// fn:random-number-generator (F&O 16.1.1): the sequence depends only on the seed, so the result is repeatable.
	rng := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var seed uint64 = 0x9E3779B97F4A7C15
		if len(a) > 0 && len(a[0]) > 0 {
			for _, b := range []byte(a[0][0].(Atomic).String()) {
				seed = (seed ^ uint64(b)) * 0x100000001B3
			}
		}
		return Sequence{randomMap(seed)}, nil
	}
	fn("random-number-generator", "", "map(xs:string, item())", rng)
	fn("random-number-generator", "xs:anyAtomicType?", "map(xs:string, item())", rng)
}

func walkErr(err error, out *Sequence) error {
	if err != nil {
		*out = nil
	}
	return err
}

// splitmix64: the next state and number.
func splitmix64(state uint64) (uint64, uint64) {
	state += 0x9E3779B97F4A7C15
	z := state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return state, z ^ (z >> 31)
}

var (
	rngNextType    = mustSeqTypes("map(xs:string, item())")[0]
	rngPermuteArgs = mustSeqTypes("item()*")
)

func randomMap(state uint64) *Map {
	next, v := splitmix64(state)
	m := newMap(3)
	m.set(String("number"), Sequence{Double(float64(v>>11) / math.Exp2(53))})
	m.set(String("next"), Sequence{&Function{ret: rngNextType, call: func(c *evalCtx, args []Sequence) (Sequence, error) {
		return Sequence{randomMap(next)}, nil
	}}})
	m.set(String("permute"), Sequence{&Function{params: rngPermuteArgs, ret: rngPermuteArgs[0], call: func(c *evalCtx, args []Sequence) (Sequence, error) {
		out := append(Sequence(nil), args[0]...)
		st := next
		for i := len(out) - 1; i > 0; i-- {
			var r uint64
			st, r = splitmix64(st)
			j := int(r % uint64(i+1))
			out[i], out[j] = out[j], out[i]
		}
		return out, c.step(len(out))
	}}})
	return m
}
