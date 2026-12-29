package xpath3

import (
	"context"
	"strings"
	"testing"
)

// REQ: FO-016
func TestRegexFunctions(t *testing.T) {
	// rows that depend on the engine (back-references, large counters): regex_re2_test.go, regex_goregexgo_test.go
	runRows(t, nil, CompileOptions{}, engineRegexRows)
	runRows(t, nil, CompileOptions{}, []row{
		{`matches("abracadabra", "bra"), matches("abracadabra", "^a.*a$"), matches("abracadabra", "^bra"), matches((), "^$")`, `true true false true`},
		{`matches("a` + "\n" + `b", "a.b"), matches("a` + "\n" + `b", "a.b", "s"), matches("a` + "\n" + `b", "^b$", "m"), matches("KIKI", "kiki", "i"), matches("helloworld", "hello world", "x"), matches("a.b", ".", "q")`, `false true true true true true`},
		{`matches("żółw", "^\p{L}+$"), matches("x1", "^\i\c*$"), matches("αβ", "^\p{IsGreek}+$"), matches("b", "[a-z-[aeiou]]"), matches("e", "[a-z-[aeiou]]")`, `true true true true false`},
		{`replace("abracadabra", "bra", "*"), replace("abracadabra", "a.*a", "*"), replace("abracadabra", "a.*?a", "*"), replace("abracadabra", "a", ""), replace("abracadabra", "a(.)", "a$1$1")`, `"a*cada*" "*" "*c*bra" "brcdbr" "abbraccaddabbra"`},
		{`replace("AAAA", "A+?", "b"), replace("darted", "^(.*?)d(.*)$", "$1c$2"), replace("abcd", "(ab)|(a)", "[1=$1][2=$2]"), replace("a/b", "/", "$", "q"), replace("a.b", ".", "\$\\")`, `"bbbb" "carted" "[1=ab][2=]cd" "a$b" "$\$\$\"`},
		{`replace("abc", "(a)(b)", "$2$1$3$10"), replace((), "a", "b"), replace("ab", "B", "x", "i")`, `"baa0c" "" "ax"`},
		{`replace("abracadabra", ".*?", "$1")`, `error FORX0003`},
		{`replace("a", "a", "$")`, `error FORX0004`},
		{`replace("a", "a", "\x")`, `error FORX0004`},
		{`tokenize("The cat sat", "\s+"), tokenize("1,15,,24,", ","), tokenize("abracadabra", "(ab)|(a)"), tokenize("", ","), tokenize((), ","), tokenize("12.3", ".", "q")`, `"The" "cat" "sat" "1" "15" "" "24" "" "" "r" "c" "d" "r" "" "12" "3"`},
		{`tokenize("Some <br> HTML <BR> text", "\s*<br>\s*", "i")`, `"Some" "HTML" "text"`},
		{`tokenize("abba", ".?")`, `error FORX0003`},
		{`matches("a", "(")`, `error FORX0002`},
		{`matches("a", "\p{IsNoSuchBlock}")`, `error FORX0002`},
		{`matches("a", "a", "z")`, `error FORX0001`},
		{`count(analyze-string("The cat sat on the mat.", "\w+")/*), string(analyze-string("The cat sat.", "\w+")), analyze-string((), "a")/*`, `12 "The cat sat."`},
		{`analyze-string("2008-12-03", "^(\d+)\-(\d+)\-(\d+)$")/fn:match/fn:group/(@nr || "=" || .)`, `"1=2008" "2=12" "3=03"`},
		{`analyze-string("banana", "(a(n?))")/fn:match[last()]/fn:group/(count(fn:group), string(fn:group/@nr)), analyze-string("ab", "(a)(x?)")/fn:match/fn:group/string(@nr), analyze-string("ab", "b")/*/local-name()`, `1 "2" "1" "2" "non-match" "match"`},
		{`analyze-string("ba", "(a|(b))+")/fn:match/fn:group/string(@nr), namespace-uri(analyze-string("a", "a")), analyze-string("a", "a") instance of element(fn:analyze-string-result)`, `"1" "http://www.w3.org/2005/xpath-functions" true`},
		{`analyze-string("a", "a*")`, `error FORX0003`},
		{`function-lookup(xs:QName("fn:matches"), 2)("abc", "b"), "a b" => tokenize(" ") => count()`, `true 2`},
	})
}

// REQ: SAFE-008
func TestRegexLimits(t *testing.T) {
	// linear time: an expression that is exponential in a backtracking engine
	e, err := Compile(`matches($s, "^(a+)+$")`, CompileOptions{Variables: []Name{{Local: "s"}}})
	if err != nil {
		t.Fatal(err)
	}
	in := strings.Repeat("a", 100_000) + "b"
	v, err := e.Evaluate(context.Background(), nil, EvalOptions{Variables: map[Name]Sequence{{Local: "s"}: {String(in)}}})
	if err != nil || show(v) != "false" {
		t.Fatalf("got %s %v", show(v), err)
	}
	for _, tc := range []struct {
		src  string
		opts EvalOptions
		want string
	}{
		{`replace(string-join((1 to 2000) ! "a"), "a", "0123456789")`, EvalOptions{MaxStringLength: 10_000}, CodeLimitString},
		{`tokenize(string-join((1 to 2000) ! "a,"), ",")`, EvalOptions{MaxSequence: 1000}, CodeLimitSequence},
		{engineLimitCase, EvalOptions{}, engineLimitCode},
	} {
		if got := evalCode(tc.src, tc.opts); got != tc.want {
			t.Errorf("%s: got %q, want %s", tc.src, got, tc.want)
		}
	}
}
