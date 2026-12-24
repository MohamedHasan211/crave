package cards

import "testing"

// The library is the game's substance: every type has to be deep enough to
// carry a night, and nothing may appear twice.
func TestLibraryDepth(t *testing.T) {
	per := map[string]int{}
	seen := map[string]bool{}
	total := 0
	for _, it := range Catalogue {
		per[it.Kink]++
		key := it.Text
		if seen[key] {
			t.Fatalf("duplicate card: %q", key)
		}
		seen[key] = true
		total++
	}
	for _, q := range Questions {
		per[q.Kink]++
		key := q.Text
		if seen[key] {
			t.Fatalf("duplicate card: %q", key)
		}
		seen[key] = true
		total++
	}
	if len(Types) != 29 {
		t.Fatalf("types: got %d, want 29", len(Types))
	}
	for _, ty := range Types {
		if per[ty.ID] < 32 {
			t.Errorf("type %s has %d cards, want at least 32", ty.ID, per[ty.ID])
		}
	}
	if total < 1000 {
		t.Fatalf("library total %d, want at least 1000", total)
	}
	t.Logf("%d cards over %d types", total, len(Types))
}

// Every card has a type the dealer can gate on, and no card is outside the
// vocabulary.
func TestEveryCardIsTagged(t *testing.T) {
	known := map[string]bool{}
	for _, ty := range Types {
		known[ty.ID] = true
	}
	for _, it := range Catalogue {
		if !known[it.Kink] {
			t.Fatalf("card %q has unknown type %q", it.Text, it.Kink)
		}
	}
	for _, q := range Questions {
		if !known[q.Kink] {
			t.Fatalf("question %q has unknown type %q", q.Text, q.Kink)
		}
	}
}
