package xpath3

// XPath 2.0 mode (CompileOptions.Language, ADR 0007): the table of F&O 2.0 functions and the subset check for
// XSD 1.1 type alternatives.

// arities20: the functions of the fn namespace from the recommendation "XQuery 1.0 and XPath 2.0 Functions and Operators (Second
// Edition)" of 14 December 2010 with the allowed numbers of arguments, taken from the signatures in its text.
// fn:concat (at least two arguments) is handled separately. fn:id with zero arguments, which came out
// of the automatic extraction, does not exist in the recommendation and is not here.
var arities20 = map[string][]int{
	"QName":                       {2},
	"abs":                         {1},
	"adjust-date-to-timezone":     {1, 2},
	"adjust-dateTime-to-timezone": {1, 2},
	"adjust-time-to-timezone":     {1, 2},
	"avg":                         {1},
	"base-uri":                    {0, 1},
	"boolean":                     {1},
	"ceiling":                     {1},
	"codepoint-equal":             {2},
	"codepoints-to-string":        {1},
	"collection":                  {0, 1},
	"compare":                     {2, 3},
	"contains":                    {2, 3},
	"count":                       {1},
	"current-date":                {0},
	"current-dateTime":            {0},
	"current-time":                {0},
	"data":                        {1},
	"dateTime":                    {2},
	"day-from-date":               {1},
	"day-from-dateTime":           {1},
	"days-from-duration":          {1},
	"deep-equal":                  {2, 3},
	"default-collation":           {0},
	"distinct-values":             {1, 2},
	"doc":                         {1},
	"doc-available":               {1},
	"document-uri":                {1},
	"element-with-id":             {1, 2},
	"empty":                       {1},
	"encode-for-uri":              {1},
	"ends-with":                   {2, 3},
	"error":                       {0, 1, 2, 3},
	"escape-html-uri":             {1},
	"exactly-one":                 {1},
	"exists":                      {1},
	"false":                       {0},
	"floor":                       {1},
	"hours-from-dateTime":         {1},
	"hours-from-duration":         {1},
	"hours-from-time":             {1},
	"id":                          {1, 2},
	"idref":                       {1, 2},
	"implicit-timezone":           {0},
	"in-scope-prefixes":           {1},
	"index-of":                    {2, 3},
	"insert-before":               {3},
	"iri-to-uri":                  {1},
	"lang":                        {1, 2},
	"last":                        {0},
	"local-name":                  {0, 1},
	"local-name-from-QName":       {1},
	"lower-case":                  {1},
	"matches":                     {2, 3},
	"max":                         {1, 2},
	"min":                         {1, 2},
	"minutes-from-dateTime":       {1},
	"minutes-from-duration":       {1},
	"minutes-from-time":           {1},
	"month-from-date":             {1},
	"month-from-dateTime":         {1},
	"months-from-duration":        {1},
	"name":                        {0, 1},
	"namespace-uri":               {0, 1},
	"namespace-uri-for-prefix":    {2},
	"namespace-uri-from-QName":    {1},
	"nilled":                      {1},
	"node-name":                   {1},
	"normalize-space":             {0, 1},
	"normalize-unicode":           {1, 2},
	"not":                         {1},
	"number":                      {0, 1},
	"one-or-more":                 {1},
	"position":                    {0},
	"prefix-from-QName":           {1},
	"remove":                      {2},
	"replace":                     {3, 4},
	"resolve-QName":               {2},
	"resolve-uri":                 {1, 2},
	"reverse":                     {1},
	"root":                        {0, 1},
	"round":                       {1},
	"round-half-to-even":          {1, 2},
	"seconds-from-dateTime":       {1},
	"seconds-from-duration":       {1},
	"seconds-from-time":           {1},
	"starts-with":                 {2, 3},
	"static-base-uri":             {0},
	"string":                      {0, 1},
	"string-join":                 {2},
	"string-length":               {0, 1},
	"string-to-codepoints":        {1},
	"subsequence":                 {2, 3},
	"substring":                   {2, 3},
	"substring-after":             {2, 3},
	"substring-before":            {2, 3},
	"sum":                         {1, 2},
	"timezone-from-date":          {1},
	"timezone-from-dateTime":      {1},
	"timezone-from-time":          {1},
	"tokenize":                    {2, 3},
	"trace":                       {2},
	"translate":                   {3},
	"true":                        {0},
	"unordered":                   {1},
	"upper-case":                  {1},
	"year-from-date":              {1},
	"year-from-dateTime":          {1},
	"years-from-duration":         {1},
	"zero-or-one":                 {1},
}

type funcKey20 struct {
	name  string
	arity int
}

// functions20: arities20 as a set of pairs (name, number of arguments).
var functions20 = func() map[funcKey20]bool {
	m := map[funcKey20]bool{}
	for name, arities := range arities20 {
		for _, a := range arities {
			m[funcKey20{name, a}] = true
		}
	}
	return m
}()

// functions20Missing: F&O 2.0 functions that the library does not have (out of scope, ADR 0001); in 2.0 mode a
// call of them is the error XPST0017 as in 3.1 mode.
var functions20Missing = map[string]bool{}

// inXPath20: the function with this name and number of arguments belongs to XPath 2.0: a function of the fn namespace from the table
// or a constructor of a built-in type (XSD 1.1 requires constructors also of the types added in XSD 1.1).
func inXPath20(name Name, arity int) bool {
	switch name.Space {
	case NamespaceFn:
		return functions20[funcKey20{name.Local, arity}] || name.Local == "concat" && arity >= 2
	case NamespaceXS:
		t, ok := typeByName[name.Local]
		return ok && arity == 1 && t != typeNumeric
	}
	return false
}

// signature20 returns the function with the F&O 2.0 signature where F&O 3.0 changed it (a comparison of the signatures of both
// recommendations): fn:error with one argument required xs:QName (later xs:QName?), and fn:string-join accepted
// xs:string* (later xs:anyAtomicType*).
func signature20(f *builtin) *builtin {
	if f.name.Space != NamespaceFn {
		return f
	}
	switch {
	case f.name.Local == "error" && len(f.params) == 1:
		g := *f
		g.params = []seqType{f.params[0]}
		g.params[0].occ = 0
		return &g
	case f.name.Local == "string-join" && len(f.params) == 2:
		g := *f
		g.params = []seqType{f.params[0], f.params[1]}
		g.params[0].atomic = TypeString
		return &g
	}
	return f
}

// notInSubset is the error of an expression outside the type alternative subset.
func notInSubset(what string) *Error {
	return ownErr(CodeSubset, what+" is outside the subset of XPath that XML Schema 1.1 requires for type alternatives")
}

// checkTypeAlternative checks whether the expression tree belongs to the required XPath subset of XSD 1.1,
// part 1, 3.12.6 (production Test): or, and, parentheses, fn:not(Test), general comparisons of values, each of
// which is an attribute or a literal, optionally cast to a built-in type with the cast as operator or a
// constructor function. Parentheses leave no trace in the tree, so the check is on the tree, not on the text.
func checkTypeAlternative(e expr) *Error {
	switch v := e.(type) {
	case *logicExpr:
		if err := checkTypeAlternative(v.l); err != nil {
			return err
		}
		return checkTypeAlternative(v.r)
	case *callExpr:
		if v.f.name == (Name{Space: NamespaceFn, Local: "not"}) && len(v.args) == 1 {
			return checkTypeAlternative(v.args[0])
		}
	case *generalCmp:
		if err := checkAlternativeValue(v.l); err != nil {
			return err
		}
		return checkAlternativeValue(v.r)
	}
	return checkAlternativeValue(e)
}

// checkAlternativeValue: the production ValueExpr.
func checkAlternativeValue(e expr) *Error {
	switch v := e.(type) {
	case *castExpr:
		if v.castable {
			return notInSubset("castable as")
		}
		return checkAlternativeSimple(v.e)
	case *callExpr:
		if v.f.name.Space == NamespaceXS && len(v.args) == 1 {
			return checkAlternativeSimple(v.args[0])
		}
		return notInSubset("a call of " + v.f.name.Local + "()")
	}
	return checkAlternativeSimple(e)
}

// checkAlternativeSimple: the production SimpleValue, that is, an attribute of the context element or a literal.
func checkAlternativeSimple(e expr) *Error {
	switch v := e.(type) {
	case *literalExpr:
		return nil
	case *stepExpr:
		if v.axis == axisAttribute && v.test.kind == KindAttribute && !v.test.hasType && len(v.preds) == 0 {
			return nil
		}
		return notInSubset("a step other than an attribute of the context element")
	}
	return notInSubset("an operand that is neither an attribute nor a literal")
}
