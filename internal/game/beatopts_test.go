package game

import "testing"

// شاشة البناء ما تعرضش نفس الزرار مرتين، ولا زرار فاضي.
func TestBeatOptionsDistinct(t *testing.T) {
	s := NewState("")
	for i := 0; i < 200; i++ {
		o := s.BeatOptions()
		if len(o.Kinds) != 3 || len(o.Scenes) != 3 || len(o.Places) != 3 {
			t.Fatalf("expected three in every row, got %d/%d/%d", len(o.Kinds), len(o.Scenes), len(o.Places))
		}
		for _, row := range [][]Opt{o.Kinds, o.Scenes, o.Places} {
			seen := map[string]bool{}
			for _, x := range row {
				if x.ID == "" || x.Title == "" {
					t.Fatalf("empty option in %v", row)
				}
				if seen[x.Title] {
					t.Fatalf("same label twice: %q", x.Title)
				}
				seen[x.Title] = true
			}
		}
	}
}
