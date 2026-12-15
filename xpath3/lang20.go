package xpath3

// Tryb XPath 2.0 (CompileOptions.Language, ADR 0007): tablica funkcji F&O 2.0 i sprawdzenie podzbioru dla
// alternatyw typu XSD 1.1.

// arities20: funkcje przestrzeni fn z rekomendacji „XQuery 1.0 and XPath 2.0 Functions and Operators (Second
// Edition)" z 14 grudnia 2010 r. z dopuszczalnymi liczbami argumentów, spisane z sygnatur w jej tekście.
// fn:concat (co najmniej dwa argumenty) jest obsłużone osobno. fn:id z zerem argumentów, które wyszło
// z automatycznego odczytu, nie istnieje w rekomendacji i tu go nie ma.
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

// functions20: arities20 jako zbiór par (nazwa, liczba argumentów).
var functions20 = func() map[funcKey20]bool {
	m := map[funcKey20]bool{}
	for name, arities := range arities20 {
		for _, a := range arities {
			m[funcKey20{name, a}] = true
		}
	}
	return m
}()

// functions20Missing: funkcje F&O 2.0, których biblioteka nie ma (poza zakresem, ADR 0001); w trybie 2.0 ich
// wywołanie jest błędem XPST0017 jak w trybie 3.1.
var functions20Missing = map[string]bool{}

// inXPath20: funkcja o tej nazwie i liczbie argumentów należy do XPath 2.0: funkcja przestrzeni fn z tablicy
// albo konstruktor typu wbudowanego (XSD 1.1 wymaga konstruktorów także typów dodanych w XSD 1.1).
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

// signature20 zwraca funkcję z sygnaturą F&O 2.0 tam, gdzie F&O 3.0 ją zmieniło (porównanie sygnatur obu
// rekomendacji): fn:error z jednym argumentem wymagał xs:QName (potem xs:QName?), a fn:string-join przyjmował
// xs:string* (potem xs:anyAtomicType*).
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

// notInSubset to błąd wyrażenia spoza podzbioru alternatyw typu.
func notInSubset(what string) *Error {
	return ownErr(CodeSubset, what+" is outside the subset of XPath that XML Schema 1.1 requires for type alternatives")
}

// checkTypeAlternative sprawdza, czy drzewo wyrażenia należy do wymaganego podzbioru XPath z XSD 1.1,
// część 1, 3.12.6 (produkcja Test): or, and, nawiasy, fn:not(Test), porównania ogólne wartości, z których
// każda to atrybut albo literał, opcjonalnie rzutowany na typ wbudowany operatorem cast as albo funkcją
// konstruktora. Nawiasy nie zostawiają śladu w drzewie, więc sprawdzenie jest na drzewie, nie na tekście.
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

// checkAlternativeValue: produkcja ValueExpr.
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

// checkAlternativeSimple: produkcja SimpleValue, czyli atrybut elementu kontekstu albo literał.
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
