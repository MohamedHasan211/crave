package game

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestDealerPreview(t *testing.T) {
	s := NewState("")
	s.Mem = NewMemory()
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 3; i++ {
		n := s.buildNight(r)
		fmt.Printf("NIGHT %d\ntype: %s (%s)\nscene: %v\nplace: %s\npacing: %s\ncards eligible: %d\n\n", i+1, n.Type, n.TypeLine, n.Scene, n.Place, n.Pacing, n.Cards)
	}
}
