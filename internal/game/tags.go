package game

import "crave/internal/cards"

// typeAllows: لو فيه أنواع مختارة، الكارت لازم يخص واحد منها على الأقل.
func (s *State) typeAllows(c cards.Card) bool {
	if len(s.Types) == 0 {
		return true
	}
	for _, id := range s.Types {
		t, ok := cards.TypeByID(id)
		if !ok {
			continue
		}
		if cards.TypeMatch(t, c.Text) {
			return true
		}
	}
	return false
}
