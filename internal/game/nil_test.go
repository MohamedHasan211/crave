package game

import "testing"

// كل ليلة لازم يبقى فيها كارت، مهما كان النوع أو المكان.
func TestNightAlwaysDealsACard(t *testing.T) {
	for n := 0; n < 500; n++ {
		s := NewState("Mohamed")
		s.Names["guest"] = "Reem"
		s.Master = "host"
		s.dealNight()
		if s.Phase != PhCard {
			t.Fatalf("night %d: phase %q, no card screen", n, s.Phase)
		}
		if s.Pick == nil || s.Pick.Text == "" {
			t.Fatalf("night %d: no card dealt (shape %q, place %q)", n, s.Shape, s.ThemeName)
		}
	}
}
