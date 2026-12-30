package xpath3

import (
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
	"github.com/polestorm/goxmlgo/xmltree"
)

// Default limits of a document. A document takes about 200 bytes of memory per node plus its text
// (docs/adr/0004-limits-from-budget.md).
const (
	// DefaultMaxNodes is the default limit on the number of nodes of one document.
	DefaultMaxNodes = 2_000_000
	// DefaultMaxTreeDepth is the default limit on the nesting of elements in one document.
	DefaultMaxTreeDepth = 512
)

// BuildOptions configure a Builder. The zero value is the default.
type BuildOptions struct {
	// URI is the address of the document, returned by Document.URI and by fn:document-uri. The package never
	// reads it.
	URI string
	// BaseURI, when not empty, is the base URI of the document node (fn:base-uri) apart from URI, which then
	// may be empty: a temporary tree of XSLT has a base URI and no document URI (docs/adr/0014). Empty means
	// that URI is also the base URI.
	BaseURI string
	// Sequence orders the document among other documents (see Before): nodes of a document with a smaller
	// Sequence come first. A caller that works with several documents numbers them in the order it makes
	// them, so that results do not depend on anything else.
	Sequence int
	// MaxNodes limits the number of nodes (the root, elements, attributes, text nodes, comments, processing
	// instructions); zero or a negative value means DefaultMaxNodes. Exceeding it is CodeLimitNodes.
	MaxNodes int
	// MaxDepth limits the nesting of elements; zero or a negative value means DefaultMaxTreeDepth. Exceeding
	// it is CodeLimitTreeDepth.
	MaxDepth int
	// MaxText limits the total length, in bytes, of the text nodes and attribute values given to the
	// Builder; zero or a negative value means no limit. Exceeding it is CodeLimitText. A caller that copies
	// a part of an untrusted document into a tree sets it together with MaxNodes.
	MaxText int
	// ElementRoot makes a tree without a document node: its root is the one element added at the top
	// level, which has no parent. XML Schema 1.1 evaluates assertions and the tests of type alternatives
	// on such a tree, so that an expression cannot reach outside the element. Anything else at the top
	// level (a second element, a comment, a processing instruction), or no element at all, is an error
	// (CodeBuild) when the document is finished. In such a tree the expression "/" is an error (XPDY0050).
	// The root element has no ancestors to inherit namespaces from: give StartElement every namespace
	// that is in scope on the element in its document, not only those it declares itself, or
	// fn:in-scope-prefixes and fn:resolve-QName will not see them. For an assertion, XML Schema 1.1 also
	// wants the root element itself left untyped (its attributes and descendants carry their types).
	ElementRoot bool
}

// Builder makes a Document node by node, in document order: every call adds at the end, so the document
// order of the nodes is the order in which they were added and no node ever moves. The zero Builder is not
// usable; make one with NewBuilder. A Builder must not be used from several goroutines at once.
//
// After the first error the document is not usable: Document returns that error.
type Builder struct {
	doc      *Document
	cur      *Node
	depth    int
	maxNodes int
	maxDepth int
	// maxText, textBytes: the limit and counter of bytes of text and attribute values (0: no limit)
	maxText, textUsed int
	// text waiting to be appended to cur: adjacent pieces join into one node (XDM 6.7). One
	// piece lies in text, the next ones in buf, so that joining many pieces is not quadratic.
	text        string
	buf         []byte
	hasText     bool // there is waiting text
	joined      bool // the waiting text lies in buf, not in text
	textLine    int
	textColumn  int
	textSource  *xmltree.Node
	withSources bool
	elementRoot bool
	err         error
	done        bool
}

// NewBuilder returns a Builder of a new document that holds only its root node.
func NewBuilder(opts BuildOptions) *Builder {
	b := &Builder{doc: newDocument(opts.URI, opts.Sequence), maxNodes: opts.MaxNodes, maxDepth: opts.MaxDepth,
		elementRoot: opts.ElementRoot, maxText: max(opts.MaxText, 0)}
	if opts.BaseURI != "" {
		b.doc.base, b.doc.hasBase = opts.BaseURI, true
	}
	if b.maxNodes <= 0 {
		b.maxNodes = DefaultMaxNodes
	}
	// order numbers and positions among siblings fit in int32
	b.maxNodes = min(b.maxNodes, math.MaxInt32)
	if b.maxDepth <= 0 {
		b.maxDepth = DefaultMaxTreeDepth
	}
	b.cur = b.doc.root
	return b
}

func (b *Builder) fail(err error) error {
	if b.err == nil {
		b.err = err
	}
	return err
}

func (b *Builder) usable() error {
	if b.err != nil {
		return b.err
	}
	if b.done {
		return buildErr(CodeBuild, "the document is finished")
	}
	return nil
}

// newNode allocates a node with the next order number and enforces the node limit.
func (b *Builder) newNode(kind Kind, line, column int) (*Node, error) {
	d := b.doc
	if d.count >= b.maxNodes {
		return nil, b.fail(buildErr(CodeLimitNodes, "the document has more than "+strconv.Itoa(b.maxNodes)+" nodes"))
	}
	n := d.alloc()
	n.kind = kind
	n.index = -1
	n.order = d.count
	n.doc = d
	n.line, n.column = int32(min(line, math.MaxInt32)), int32(min(column, math.MaxInt32))
	d.count++
	return n, nil
}

// chargeText adds n bytes of text or attribute value to the MaxText limit.
func (b *Builder) chargeText(n int) error {
	if b.maxText == 0 {
		return nil
	}
	b.textUsed += n
	if b.textUsed > b.maxText {
		return b.fail(buildErr(CodeLimitText, "the text of the document is longer than "+strconv.Itoa(b.maxText)+" bytes"))
	}
	return nil
}

func (b *Builder) appendChild(n *Node) {
	n.parent = b.cur
	n.index = int32(len(b.cur.children))
	b.cur.children = append(b.cur.children, n)
}

func (b *Builder) setSource(n *Node, src *xmltree.Node) {
	if !b.withSources {
		return
	}
	for len(b.doc.sources) <= n.order {
		b.doc.sources = append(b.doc.sources, nil)
	}
	b.doc.sources[n.order] = src
}

// flush turns the waiting text into a text node of the current parent.
func (b *Builder) flush() error {
	if !b.hasText {
		return nil
	}
	n, err := b.newNode(KindText, b.textLine, b.textColumn)
	if err != nil {
		return err
	}
	if b.joined {
		n.value = string(b.buf)
		if cap(b.buf) > 1<<16 {
			b.buf = nil
		}
	} else {
		n.value = b.text
	}
	b.text, b.hasText, b.joined = "", false, false
	b.appendChild(n)
	b.setSource(n, b.textSource)
	b.textSource = nil
	return nil
}

// reopen takes the last text child back into the waiting text, so that the next piece of text
// joins it (after Current, which had to show finished children).
func (b *Builder) reopen() {
	k := len(b.cur.children)
	if b.hasText || k == 0 || b.cur.children[k-1].kind != KindText {
		return
	}
	last := b.cur.children[k-1]
	b.text, b.hasText, b.joined = last.value, true, false
	b.textLine, b.textColumn = int(last.line), int(last.column)
	if b.withSources {
		b.textSource = b.doc.sources[last.order]
	}
	b.cur.children[k-1] = nil
	b.cur.children = b.cur.children[:k-1]
	// it was the last numbered node, so its number and place in the block go back to the pool
	b.doc.count--
	b.doc.slab = b.doc.slab[:len(b.doc.slab)-1]
}

// StartElement adds an element and makes it the current one: what is added next becomes its content, until
// EndElement. space is the namespace name, prefix the prefix to write the name with; decls are the namespace
// declarations of the element (the Builder keeps the slice; do not change it afterwards). The Builder does not
// check that prefix is bound to space in decls or in an outer element: a caller that serializes the document
// decides what to declare.
func (b *Builder) StartElement(space, local, prefix string, decls []Binding) error {
	_, err := b.startElement(space, local, prefix, decls, 0, 0)
	return err
}

func (b *Builder) startElement(space, local, prefix string, decls []Binding, line, column int) (*Node, error) {
	if err := b.usable(); err != nil {
		return nil, err
	}
	if b.depth >= b.maxDepth {
		return nil, b.fail(buildErr(CodeLimitTreeDepth, "elements are nested deeper than "+strconv.Itoa(b.maxDepth)))
	}
	if err := b.flush(); err != nil {
		return nil, err
	}
	el, err := b.newNode(KindElement, line, column)
	if err != nil {
		return nil, err
	}
	el.space, el.local, el.prefix, el.decls = space, local, prefix, decls
	b.appendChild(el)
	b.cur = el
	b.depth++
	return el, nil
}

// EndElement closes the current element; its parent becomes the current node again.
func (b *Builder) EndElement() error {
	if err := b.usable(); err != nil {
		return err
	}
	if b.depth == 0 {
		return buildErr(CodeBuild, "EndElement without an open element")
	}
	if err := b.flush(); err != nil {
		return err
	}
	b.cur = b.cur.parent
	b.depth--
	return nil
}

// NewNode returns a node without a parent, the root of a tree of its own (XDM 3.1 allows such nodes; XSLT makes
// them, for example with xsl:attribute in a variable): an attribute, a text node, a comment, a processing
// instruction or a namespace node (docs/adr/0014). Elements and documents come from a Builder.
//
// name is the name of an attribute (Local may carry a prefix, "p:local", for an attribute in a namespace), the
// target of a processing instruction (Local only) or the prefix of a namespace node (Local; empty for the default
// namespace); for a text node and a comment it must be zero. value is the value, text or data, or the namespace
// URI of a namespace node, which is not empty when there is a prefix. A text node may be empty, unlike a text
// node made by a Builder. opts gives URI, BaseURI, Sequence and MaxText; a wrong kind or name is CodeBuild.
// From such a node the expression "/" is an error (XPDY0050), and Builder.Copy copies it as it copies a node
// of the same kind inside a tree.
func NewNode(kind Kind, name Name, value string, opts BuildOptions) (*Node, error) {
	prefix, local := "", name.Local
	switch kind {
	case KindAttribute:
		if p, l, ok := strings.Cut(local, ":"); ok {
			prefix, local = p, l
		}
		if local == "" || prefix != "" && name.Space == "" {
			return nil, buildErr(CodeBuild, "an attribute needs a local name, and a prefix only with a namespace")
		}
	case KindProcInst:
		if local == "" || name.Space != "" || strings.EqualFold(local, "xml") {
			return nil, buildErr(CodeBuild, "a processing instruction needs a target without a namespace other than xml")
		}
	case KindNamespace:
		if name.Space != "" || local != "" && value == "" {
			return nil, buildErr(CodeBuild, "a namespace node has a prefix without a namespace and a URI when it has a prefix")
		}
	case KindText, KindComment:
		if name != (Name{}) {
			return nil, buildErr(CodeBuild, "a text node or a comment has no name")
		}
	default:
		return nil, buildErr(CodeBuild, "NewNode makes attributes, text nodes, comments, processing instructions and namespace nodes")
	}
	if opts.MaxText > 0 && len(value) > opts.MaxText {
		return nil, buildErr(CodeLimitText, "the text of the node is longer than "+strconv.Itoa(opts.MaxText)+" bytes")
	}
	d := newDocument(opts.URI, opts.Sequence)
	if opts.BaseURI != "" {
		d.base, d.hasBase = opts.BaseURI, true
	}
	// the node takes the place of the document node, as the root element of BuildOptions.ElementRoot does
	n := d.root
	n.kind = kind
	n.space, n.local, n.prefix, n.value = name.Space, local, prefix, value
	return n, nil
}

// SetUnparsedEntity gives the document an unparsed entity (Document.UnparsedEntity). As in a DTD, the first
// declaration of a name counts and a later one is ignored. An empty name or system identifier is CodeBuild.
func (b *Builder) SetUnparsedEntity(name, systemID, publicID string) error {
	if err := b.usable(); err != nil {
		return err
	}
	if name == "" || systemID == "" {
		return b.fail(buildErr(CodeBuild, "an unparsed entity needs a name and a system identifier"))
	}
	if _, ok := b.doc.unparsed[name]; ok {
		return nil
	}
	if b.doc.unparsed == nil {
		b.doc.unparsed = map[string][2]string{}
	}
	b.doc.unparsed[name] = [2]string{systemID, publicID}
	return nil
}

// canDecorate: an attribute or a namespace declaration may be added only to an element without children.
func (b *Builder) canDecorate(what string) error {
	if err := b.usable(); err != nil {
		return err
	}
	if b.depth == 0 {
		return buildErr(CodeBuild, what+" is not inside an element")
	}
	if b.hasText || len(b.cur.children) > 0 {
		return buildErr(CodeBuild, what+" is added after children of element "+b.cur.QName())
	}
	return nil
}

// Attribute adds an attribute to the current element. An attribute with the same namespace name and local
// name that the element already has is replaced: it keeps its place and takes the new prefix and value.
// Adding an attribute outside an element, or to an element that already has children, is an error with the
// code CodeBuild that leaves the Builder usable.
func (b *Builder) Attribute(space, local, prefix, value string) error {
	if err := b.canDecorate("attribute " + local); err != nil {
		return err
	}
	for _, a := range b.cur.attrs {
		if a.local == local && a.space == space {
			a.prefix, a.value = prefix, value
			return nil
		}
	}
	_, err := b.addAttribute(space, local, prefix, value, 0, 0)
	return err
}

// SetElementType gives the current element (the one opened last and not yet ended) its type annotation and
// typed value, as schema validation determined them. Without it an element is untyped. A NodeType that is
// not consistent is an error with the code CodeBuild that leaves the Builder usable. Builder.Copy does not
// copy the types of the nodes it copies. An element that is nilled has Nilled, the kind ValueTyped and an
// empty Value; any other combination with Nilled is refused.
func (b *Builder) SetElementType(t NodeType) error {
	if err := b.usable(); err != nil {
		return err
	}
	if b.depth == 0 {
		return buildErr(CodeBuild, "a type is given outside an element")
	}
	return b.setType(b.cur, t)
}

// SetAttributeType gives the attribute of the current element with the given namespace name and local name
// its type annotation and typed value. The attribute must have been added already. An attribute of type xs:ID
// becomes the identifier of its element (IsID, ElementByID, fn:id), and one of type xs:IDREF or xs:IDREFS
// has the is-idrefs property (fn:idref); an element of type xs:ID does not make an identifier.
func (b *Builder) SetAttributeType(space, local string, t NodeType) error {
	if err := b.usable(); err != nil {
		return err
	}
	if b.depth != 0 {
		for _, a := range b.cur.attrs {
			if a.local == local && a.space == space {
				return b.setType(a, t)
			}
		}
	}
	return buildErr(CodeBuild, "a type is given to attribute "+local+", which the current element does not have")
}

func (b *Builder) setType(n *Node, t NodeType) error {
	bad := func(msg string) error { return buildErr(CodeBuild, "the type of "+n.QName()+": "+msg) }
	if t.Type >= numTypes || t.Type == typeNumeric || t.Type == typeError {
		return bad("not a type that can annotate a node")
	}
	attr := n.kind == KindAttribute
	switch {
	case t.Kind > ValueAbsent:
		return bad("unknown ValueKind")
	case t.Kind != ValueTyped && len(t.Value) != 0:
		return bad("a Value needs the kind ValueTyped")
	case t.Nilled && (attr || t.Kind != ValueTyped || len(t.Value) != 0):
		return bad("only an element can be nilled, and it has the kind ValueTyped with an empty Value")
	case attr && (t.Kind == ValueAbsent || t.Type == TypeUntyped || t.Type == TypeAnyType):
		return bad("an attribute has a simple type and a typed value")
	}
	value := make(Sequence, len(t.Value))
	for i, a := range t.Value {
		if a.typ == TypeInvalid {
			return bad("Value holds the zero Atomic")
		}
		value[i] = a
	}
	if b.doc.types == nil {
		b.doc.types = map[*Node]*nodeType{}
	}
	b.doc.types[n] = &nodeType{typ: t.Type, kind: t.Kind, value: value, nilled: t.Nilled}
	n.flags |= flagTyped
	if attr {
		// is-id and is-idrefs follow from the type (XDM 6.3.1); the last call wins
		n.flags &^= flagID | flagIDREF
		switch {
		case t.Type.DerivesFrom(TypeID):
			n.flags |= flagID
			b.doc.setID(collapse(n.value), n.parent)
		case t.Type.DerivesFrom(TypeIDREF) || t.Type == TypeIDREFS:
			n.flags |= flagIDREF
		}
	}
	return nil
}

// addAttribute appends an attribute without looking for duplicates (the XML reader guarantees there are none).
func (b *Builder) addAttribute(space, local, prefix, value string, line, column int) (*Node, error) {
	if err := b.chargeText(len(value)); err != nil {
		return nil, err
	}
	a, err := b.newNode(KindAttribute, line, column)
	if err != nil {
		return nil, err
	}
	a.space, a.local, a.prefix, a.value = space, local, prefix, value
	a.parent = b.cur
	b.cur.attrs = append(b.cur.attrs, a)
	return a, nil
}

// Namespace adds a namespace declaration to the current element, after those it already has; a later
// declaration of the same prefix wins. Like Attribute it must come before the children of the element.
func (b *Builder) Namespace(prefix, uri string) error {
	if err := b.canDecorate("namespace declaration"); err != nil {
		return err
	}
	// copy on append: the slice given in StartElement belongs to the caller and may be shared
	b.cur.decls = append(b.cur.decls[:len(b.cur.decls):len(b.cur.decls)], Binding{prefix, uri})
	return nil
}

// Text adds text to the current node. Text added in pieces becomes one text node, and empty text adds
// nothing (XDM 6.7). Text directly under the root is kept: the tree of an XSLT result may have it.
func (b *Builder) Text(s string) error {
	if err := b.usable(); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	if err := b.chargeText(len(s)); err != nil {
		return err
	}
	b.reopen()
	switch {
	case !b.hasText:
		b.text, b.hasText = s, true
		b.textLine, b.textColumn = 0, 0
	default:
		b.join()
		b.buf = append(b.buf, s...)
	}
	return nil
}

// textBytes is Text for a piece from the reader: no intermediate string when the piece joins the previous one.
func (b *Builder) textBytes(data []byte, line, column int, src *xmltree.Node) {
	if len(data) == 0 {
		return
	}
	switch {
	case !b.hasText:
		b.text, b.hasText = string(data), true
		b.textLine, b.textColumn, b.textSource = line, column, src
	default:
		b.join()
		b.buf = append(b.buf, data...)
	}
}

// join moves the waiting text into the buffer before the next piece is joined.
func (b *Builder) join() {
	if !b.joined {
		b.buf = append(b.buf[:0], b.text...)
		b.text, b.joined = "", true
	}
}

// Comment adds a comment node. The Builder does not check that the text can be written as an XML comment.
func (b *Builder) Comment(text string) error {
	_, err := b.leaf(KindComment, "", text, 0, 0)
	return err
}

// ProcInst adds a processing instruction with the given target and data.
func (b *Builder) ProcInst(target, data string) error {
	_, err := b.leaf(KindProcInst, target, data, 0, 0)
	return err
}

func (b *Builder) leaf(kind Kind, local, value string, line, column int) (*Node, error) {
	if err := b.usable(); err != nil {
		return nil, err
	}
	if err := b.flush(); err != nil {
		return nil, err
	}
	n, err := b.newNode(kind, line, column)
	if err != nil {
		return nil, err
	}
	n.local, n.value = local, value
	b.appendChild(n)
	return n, nil
}

// Copy adds a deep copy of n, a node of any document, at the end of the current node: an element with its
// attributes, its content and the namespaces in scope on it (declared on the copy, without the prefix xml);
// the root as its children; a text node as Text does; an attribute as Attribute does; a namespace node as
// Namespace does. Identifiers (ElementByID) and the types given by SetElementType and SetAttributeType are
// not copied: the copy is untyped.
func (b *Builder) Copy(n *Node) error {
	switch n.kind {
	case KindDocument:
		for _, c := range n.children {
			if err := b.Copy(c); err != nil {
				return err
			}
		}
	case KindElement:
		scope := n.InScopeNamespaces()
		decls := scope[:0]
		for _, d := range scope {
			if d.Prefix != "xml" {
				decls = append(decls, d)
			}
		}
		if err := b.copyElement(n, decls); err != nil {
			return err
		}
	case KindAttribute:
		return b.Attribute(n.space, n.local, n.prefix, n.value)
	case KindText:
		return b.Text(n.value)
	case KindComment:
		return b.Comment(n.value)
	case KindProcInst:
		return b.ProcInst(n.local, n.value)
	case KindNamespace:
		return b.Namespace(n.local, n.value)
	}
	return nil
}

// copyElement copies an element with the given declarations; descendants get only their own declarations, because
// the scope is rebuilt from the copy of the ancestor.
func (b *Builder) copyElement(n *Node, decls []Binding) error {
	if len(decls) == 0 {
		decls = nil
	}
	if _, err := b.startElement(n.space, n.local, n.prefix, decls, 0, 0); err != nil {
		return err
	}
	for _, a := range n.attrs {
		if _, err := b.addAttribute(a.space, a.local, a.prefix, a.value, 0, 0); err != nil {
			return err
		}
	}
	for _, c := range n.children {
		var err error
		if c.kind == KindElement {
			err = b.copyElement(c, c.decls)
		} else {
			err = b.Copy(c)
		}
		if err != nil {
			return err
		}
	}
	return b.EndElement()
}

// Current returns the node that the next call adds to: the innermost open element, or the root. It is for
// reading (its kind, name, attributes and the children added so far) while the document is being built, on
// the goroutine of the Builder.
func (b *Builder) Current() *Node {
	if b.err == nil && !b.done {
		// the waiting text becomes a node, so that the children are complete; the next call reports the node limit
		_ = b.flush()
	}
	return b.cur
}

// Document finishes the document and returns it. It is an error (CodeBuild) to finish with an element still
// open. After Document the Builder adds nothing more; calling Document again returns the same document.
func (b *Builder) Document() (*Document, error) {
	if b.err != nil {
		return nil, b.err
	}
	if b.done {
		return b.doc, nil
	}
	if b.depth != 0 {
		return nil, buildErr(CodeBuild, "element "+b.cur.QName()+" is still open")
	}
	if err := b.flush(); err != nil {
		return nil, err
	}
	if b.elementRoot {
		top := b.doc.root.children
		if len(top) != 1 || top[0].kind != KindElement {
			return nil, b.fail(buildErr(CodeBuild, "a tree with an element as its root needs exactly one element at the top level and nothing else"))
		}
		// the element becomes the root: without a parent; the document node is no longer reachable
		top[0].parent = nil
		top[0].index = -1
		b.doc.root.children = nil
		b.doc.root = top[0]
	}
	b.done = true
	return b.doc, nil
}

// ParseOptions configure Parse, ReadDocument and FromTree. The zero value is the default.
type ParseOptions struct {
	// URI is the address of the document, returned by Document.URI. The package never reads it.
	URI string
	// BaseURI is the base URI apart from URI; see BuildOptions.BaseURI.
	BaseURI string
	// Sequence orders the document among other documents; see BuildOptions.Sequence.
	Sequence int
	// MaxNodes limits the number of nodes; see BuildOptions.MaxNodes.
	MaxNodes int
	// MaxDepth limits the nesting of elements; see BuildOptions.MaxDepth. The reader has its own limit
	// with the same default (Reader.MaxDepth, 512), which Parse meets first: to read a deeper document, raise
	// both.
	MaxDepth int
	// Reader are the limits of the XML reader that Parse creates (depth, names, attributes, text size, entity
	// expansion). Zero fields mean the defaults of goxmlgo; a limit can be raised but not turned off, so
	// a negative value also means the default. ReadDocument and FromTree do not use it.
	Reader xmlreader.Limits
	// IDAttributes are local names of attributes in no namespace that are identifiers for id() and
	// ElementByID, such as "Id", in addition to attributes of type ID declared in the DTD and to xml:id.
	IDAttributes []string
}

func (o ParseOptions) builder() *Builder {
	return NewBuilder(BuildOptions{URI: o.URI, BaseURI: o.BaseURI, Sequence: o.Sequence, MaxNodes: o.MaxNodes, MaxDepth: o.MaxDepth})
}

func (o ParseOptions) isID(space, local, typ string) bool {
	if typ == xmlreader.AttrTypeID || (space == NamespaceXML && local == "id") {
		return true
	}
	if space != "" {
		return false
	}
	for _, name := range o.IDAttributes {
		if name == local {
			return true
		}
	}
	return false
}

// markID records the is-id and is-idrefs properties of an attribute and the identifier of the element.
func (b *Builder) markID(a, el *Node, typ string, opts *ParseOptions) {
	switch {
	case opts.isID(a.space, a.local, typ):
		a.flags |= flagID
		if a.space == NamespaceXML {
			// xml:id (the xml:id recommendation, point 4): the value is normalized like the ID type
			a.value = collapse(a.value)
		}
		b.doc.setID(collapse(a.value), el)
	case typ == xmlreader.AttrTypeIDREF || typ == xmlreader.AttrTypeIDREFS:
		a.flags |= flagIDREF
	}
}

// positive turns a negative value ("no limit" in goxmlgo) into zero, that is the default limit.
func positive(v int) int { return max(v, 0) }

// Parse reads an XML document from r and builds its data model directly from the tokens of the goxmlgo
// reader, without a tree in between: adjacent text and CDATA sections become one text node, attributes become
// nodes, and every node gets its place in document order as it is added. White space is kept as it is.
//
// The reader checks well-formedness and namespaces, reads no external entities and applies its limits
// (ParseOptions.Reader). An error of the reader, or of r, is returned as an *Error with the code CodeDocument
// that wraps it (errors.As finds the *xmlreader.Error with its line and column).
func Parse(r io.Reader, opts ParseOptions) (*Document, error) {
	return ReadDocument(xmlreader.New(r, xmlreader.Options{Limits: opts.limits()}), opts)
}

// newStringReader: a reader of XML text with the default limits (fn:parse-xml).
func newStringReader(s string) xmlreader.TokenReader {
	return xmlreader.New(strings.NewReader(s), xmlreader.Options{Limits: ParseOptions{}.limits()})
}

func (o ParseOptions) limits() xmlreader.Limits {
	l := o.Reader
	return xmlreader.Limits{
		MaxDepth: positive(l.MaxDepth), MaxNameLength: positive(l.MaxNameLength), MaxAttributes: positive(l.MaxAttributes),
		MaxTextSize: positive(l.MaxTextSize), MaxEntityExpansion: positive(l.MaxEntityExpansion),
		MaxEntityDepth: positive(l.MaxEntityDepth), MaxDTDSize: positive(l.MaxDTDSize),
		MaxElements: positive(l.MaxElements), MaxNamespaces: positive(l.MaxNamespaces),
	}
}

// ReadDocument builds a document from any source of the tokens of a whole document, as Parse does from
// a reader: a filter, a validating reader, a tree. The limits that apply are those of the source and
// MaxNodes and MaxDepth of opts. The source must resolve namespaces.
func ReadDocument(src xmlreader.TokenReader, opts ParseOptions) (*Document, error) {
	return readTokens(src, opts, false)
}

// readTokens builds a document from tokens; fragment: the source gives the content wrapped in one element, which
// does not go into the tree, and text directly under the root is kept (fn:parse-xml-fragment).
func readTokens(src xmlreader.TokenReader, opts ParseOptions, fragment bool) (*Document, error) {
	b := opts.builder()
	// level: the depth of elements in the source
	level := 0
	for {
		t, err := src.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, &Error{Code: CodeDocument, Offset: -1, Message: "cannot read the document: " + err.Error(), Err: err}
		}
		switch t.Kind {
		case xmlreader.KindStartElement:
			level++
			if fragment && level == 1 {
				continue
			}
			var decls []Binding
			if len(t.Namespaces) > 0 {
				decls = make([]Binding, len(t.Namespaces))
				for i, d := range t.Namespaces {
					decls[i] = Binding{d.Prefix, d.URI}
				}
			}
			el, err := b.startElement(t.Name.Space, t.Name.Local, t.Name.Prefix, decls, t.Line, t.Column)
			if err != nil {
				return nil, err
			}
			if len(t.Attrs) > 0 {
				el.attrs = make([]*Node, 0, len(t.Attrs))
			}
			for i := range t.Attrs {
				a := &t.Attrs[i]
				an, err := b.addAttribute(a.Name.Space, a.Name.Local, a.Name.Prefix, a.Value, a.Line, a.Column)
				if err != nil {
					return nil, err
				}
				b.markID(an, el, a.Type, &opts)
			}
		case xmlreader.KindEndElement:
			level--
			if fragment && level == 0 {
				continue
			}
			if b.depth == 0 {
				return nil, &Error{Code: CodeDocument, Offset: -1, Message: "the token source gave an end tag without a start tag"}
			}
			if err := b.EndElement(); err != nil {
				return nil, err
			}
		case xmlreader.KindText:
			// the root has only an element, comments and instructions (XDM 6.1): white space outside the element is skipped
			if b.depth > 0 || fragment && level == 1 {
				b.textBytes(t.Data, t.Line, t.Column, nil)
			}
		case xmlreader.KindComment:
			if _, err := b.leaf(KindComment, "", string(t.Data), t.Line, t.Column); err != nil {
				return nil, err
			}
		case xmlreader.KindProcInst:
			if _, err := b.leaf(KindProcInst, t.Name.Local, string(t.Data), t.Line, t.Column); err != nil {
				return nil, err
			}
		}
	}
	if b.depth != 0 {
		return nil, &Error{Code: CodeDocument, Offset: -1, Message: "the token source ended inside element " + b.cur.QName()}
	}
	return b.Document()
}

// FromTree builds the data model of a goxmlgo tree, for callers that already hold one. The tree is only
// read; every node of the result leads back to the node it was made from (Node.Source), so a result of an
// expression can be found in the tree, and changed there. A change of the tree is not seen by the Document:
// build a new one.
func FromTree(src *xmltree.Document, opts ParseOptions) (*Document, error) {
	b := opts.builder()
	b.withSources = true
	b.setSource(b.doc.root, src.Node())
	if err := b.fromTree(src.Node(), &opts); err != nil {
		return nil, err
	}
	return b.Document()
}

func (b *Builder) fromTree(from *xmltree.Node, opts *ParseOptions) error {
	for c := from.FirstChild(); c != nil; c = c.NextSibling() {
		switch c.Kind() {
		case xmltree.KindElement:
			name := c.Name()
			var decls []Binding
			if ns := c.Namespaces(); len(ns) > 0 {
				decls = make([]Binding, len(ns))
				for i, d := range ns {
					decls[i] = Binding{d.Prefix, d.URI}
				}
			}
			el, err := b.startElement(name.Space, name.Local, name.Prefix, decls, c.Line(), c.Column())
			if err != nil {
				return err
			}
			b.setSource(el, c)
			for i := 0; i < c.NumAttrs(); i++ {
				a := c.AttrAt(i)
				an, err := b.addAttribute(a.Name.Space, a.Name.Local, a.Name.Prefix, a.Value, a.Line, a.Column)
				if err != nil {
					return err
				}
				b.markID(an, el, a.Type, opts)
			}
			if err := b.fromTree(c, opts); err != nil {
				return err
			}
			if err := b.EndElement(); err != nil {
				return err
			}
		case xmltree.KindText:
			if b.depth > 0 {
				if s := c.Data(); s != "" {
					if !b.hasText {
						b.textLine, b.textColumn, b.textSource = c.Line(), c.Column(), c
						b.text, b.hasText = s, true
					} else if err := b.Text(s); err != nil {
						return err
					}
				}
			}
		case xmltree.KindComment:
			n, err := b.leaf(KindComment, "", c.Data(), c.Line(), c.Column())
			if err != nil {
				return err
			}
			b.setSource(n, c)
		case xmltree.KindProcInst:
			n, err := b.leaf(KindProcInst, c.Name().Local, c.Data(), c.Line(), c.Column())
			if err != nil {
				return err
			}
			b.setSource(n, c)
		}
	}
	return nil
}
