package xpath3

import "testing"

// The predicate `[last()]` selects the last item without evaluating the predicate for every item (XP-015). The reference is
// `[position() = last()]`, to which the shortcut does not apply.

// REQ: XP-005 XP-015
func TestLastPredicate(t *testing.T) {
	d := doc(t, descendantDoc)
	for _, src := range []string{
		`//item[last()]`,
		`/r/item[last()]`,
		`/r/item/item[last()]`,
		`/r/*[last()]`,
		`/r/node()[last()]`,
		`/r/nothing[last()]`,
		`(1, 2, 3)[last()]`,
		`()[last()]`,
		`(//name)[last()]`,
		`//item[@n > 1][last()]`,
		`/r/item[last()][1]`,
		`//item/ancestor::*[last()]`,
		`//name/preceding::item[last()]`,
		`(1 to 10)[. mod 3 = 0][last()]`,
	} {
		long := src[:len(src)-len("[last()]")] + "[position() = last()]"
		if i := len(src) - len("[last()][1]"); i > 0 && src[i:] == "[last()][1]" {
			long = src[:i] + "[position() = last()][1]"
		}
		got, err := eval(t, d, src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		want, err := eval(t, d, long)
		if err != nil {
			t.Errorf("%s: %v", long, err)
			continue
		}
		if got != want {
			t.Errorf("%s = %s, %s = %s", src, got, long, want)
		}
	}
}
