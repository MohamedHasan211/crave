package cards

import (
	"strings"
	"testing"
	"unicode"
)

func TestArabicDeck(t *testing.T) {
	if len(Arabic) < 200 {
		t.Fatalf("deck too thin: %d", len(Arabic))
	}
	seen := map[string]bool{}
	for _, c := range Arabic {
		if _, ok := TypeAr[c.Kind]; !ok {
			t.Fatalf("kind without an Arabic name: %s", c.Kind)
		}
		if c.Title == "" || c.Text == "" {
			t.Fatalf("empty card: %+v", c)
		}
		if c.Level < 0 || c.Level > 2 {
			t.Fatalf("level out of range: %+v", c)
		}
		if seen[c.Kind+c.Title] {
			t.Fatalf("duplicate title %q in %s", c.Title, c.Kind)
		}
		seen[c.Kind+c.Title] = true
		for _, r := range c.Title + c.Text {
			if r < 128 && unicode.IsLetter(r) {
				t.Fatalf("latin letters in %q: %q", c.Title, c.Text)
			}
		}
		if strings.Contains(c.Text, "·") {
			t.Fatalf("separator inside card text: %q", c.Title)
		}
	}
	for _, tp := range Types {
		for lv := 0; lv < 3; lv++ {
			if n := len(ArFor(tp.ID, lv)); n < 3 {
				t.Fatalf("%s level %d has %d cards", tp.ID, lv, n)
			}
		}
	}
}
