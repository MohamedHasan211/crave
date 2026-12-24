package game

import (
	"crave/internal/cards"
	"fmt"
	"testing"
)

func TestPrivateNeverDealt(t *testing.T) {
	s := NewState("")
	s.Mem = NewMemory()
	s.Types = []string{"domsub"}
	s.Shape = "one"
	s.Cards = []cards.Card{
		{ID: "p1", Text: "PRIVATE kneel and wait", Type: "a", Level: 1, By: "host", Kink: "domsub", Tags: []string{"kneeling"}},
		{ID: "s1", Text: "SHARED kneel and hold my hand", Type: "a", Level: 1, By: "guest", Kink: "domsub", Tags: []string{"kneeling"}, Shared: true},
	}
	got := map[string]int{}
	for i := 0; i < 20; i++ {
		c := s.dealShapeCard()
		if c == nil {
			got["nil"]++
			continue
		}
		got[c.ID]++
	}
	fmt.Println("dealt:", got)
	if got["p1"] > 0 {
		t.Fatal("a private card was dealt")
	}
	if got["s1"] == 0 {
		t.Fatal("a shared card was never dealt")
	}
}
