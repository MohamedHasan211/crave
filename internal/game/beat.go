package game

import (
	"math/rand"
	"strings"
	"time"

	"crave/internal/cards"
)

// beat.go: the new flow. One beat is one card that says who, does what, to
// whom, and where — built from choices the picker makes, not four unrelated
// draws. The night is a ladder: the rung decides how far the card may go, and
// chance only moves the card inside the rung.

const (
	PhTurn   = "turn"   // the picker builds the beat
	PhReveal = "reveal" // the card is face down: title only
	PhOpen   = "open"   // the card is open: details and the two buttons
)

// Beat is one turn of the night.
type Beat struct {
	Kind   string `json:"kind"`   // type id
	KindT  string `json:"kindT"`  // type title
	Scene  string `json:"scene"`  // one scene phrase
	Place  string `json:"place"`  // theme id
	PlaceT string `json:"placeT"` // theme title
	Actor  string `json:"actor"`  // host or guest
	Target string `json:"target"` // the other one
	Title  string `json:"title"`  // the face-down line
	Line   string `json:"line"`   // what the card says
	Text   string `json:"text"`   // the whole thing, opened
	Level  int    `json:"level"`
	Rung   int    `json:"rung"`
	Card   string `json:"card"`   // library card id, for the no-repeat list
	Random []bool `json:"random"` // which parts were left to chance
}

// Opt is one thing the picker can choose.
type Opt struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Line  string `json:"line,omitempty"`
}

// BeatOptions is what the build screen offers: kinds, scenes and places.
type BeatOptions struct {
	Kinds  []Opt `json:"kinds"`
	Scenes []Opt `json:"scenes"`
	Places []Opt `json:"places"`
}

func (s *State) StartBeatNight(leader string) {
	s.Phase = PhTurn
	s.Rung = 1
	s.Cost = 0
	s.BeatCard = nil
	s.Leader = leader
	if s.Names == nil {
		s.Names = map[string]string{"host": "", "guest": ""}
	}
}

// beatLevel: the rung decides the band, chance picks inside it.
func beatLevel(rung, cost int) int {
	lv := 0
	switch {
	case rung >= 9:
		lv = 2
	case rung >= 5:
		lv = 1
	default:
		lv = 0
	}
	if cost > 0 && lv < 2 {
		lv++
	}
	return lv
}

// BeatOptions builds the three rows the picker chooses from.
func (s *State) BeatOptions() BeatOptions {
	var out BeatOptions
	open := s.openTypes()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// three kinds to choose from, or chance
	for i := 0; i < 3 && len(open) > 0; i++ {
		id := open[r.Intn(len(open))]
		if t, ok := cards.TypeByID(id); ok {
			out.Kinds = append(out.Kinds, Opt{ID: t.ID, Title: t.Title, Line: t.Line})
		}
	}
	vars := varsFor("")
	for i := 0; i < 3 && len(vars) > 0; i++ {
		v := vars[r.Intn(len(vars))]
		if len(v.Opts) == 0 {
			continue
		}
		o := v.Opts[r.Intn(len(v.Opts))]
		out.Scenes = append(out.Scenes, Opt{ID: o.ID, Title: o.Title, Line: v.Title})
	}
	for i := 0; i < 3 && len(Themes) > 0; i++ {
		th := Themes[r.Intn(len(Themes))]
		out.Places = append(out.Places, Opt{ID: th.ID, Title: th.Title})
	}
	return out
}

// DealBeat builds the card from the picker's choices. An empty id means chance
// picked it, and the card records which parts were chance.
func (s *State) DealBeat(kindID, sceneID, placeID string) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	lv := beatLevel(s.Rung, s.Cost)

	// kind
	kind, ok := cards.TypeByID(kindID)
	if !ok {
		open := s.openTypes()
		if len(open) > 0 {
			kind, _ = cards.TypeByID(open[r.Intn(len(open))])
		}
	}
	// place
	var th Theme
	found := false
	for _, t := range Themes {
		if t.ID == placeID {
			th, found = t, true
			break
		}
	}
	if !found {
		th = Themes[r.Intn(len(Themes))]
	}
	// scene phrase
	scene := sceneID
	if scene == "" {
		vars := varsFor(kind.ID)
		var opts []VarOpt
		for _, v := range vars {
			opts = append(opts, v.Opts...)
		}
		if len(opts) > 0 {
			scene = opts[r.Intn(len(opts))].Title
		}
	}

	// the card itself: from their own words first, then the library, at the
	// band the rung allows
	text, id := s.pickBeatText(kind.ID, lv, r)
	actor := s.Leader
	if actor != "host" && actor != "guest" {
		actor = "host"
	}
	target := "guest"
	if actor == "guest" {
		target = "host"
	}
	b := &Beat{
		Kind: kind.ID, KindT: kind.Title,
		Scene: scene, Place: th.ID, PlaceT: th.Title,
		Actor: actor, Target: target,
		Level: lv, Rung: s.Rung, Card: id,
		Random: []bool{kindID == "", sceneID == "", placeID == ""},
	}
	b.Title = beatTitle(b)
	b.Line = text
	b.Text = beatDetail(b, text, s.Names)
	s.BeatCard = b
	s.Phase = PhReveal
	s.Pick = nil
}

func beatTitle(b *Beat) string {
	place := b.PlaceT
	if place == "" {
		place = "somewhere"
	}
	return b.KindT + ", " + strings.ToLower(place)
}

func beatDetail(b *Beat, text string, names map[string]string) string {
	who := names[b.Actor]
	if who == "" {
		who = "One of you"
	}
	to := names[b.Target]
	if to == "" {
		to = "the other"
	}
	parts := []string{text}
	parts = append(parts, "In "+strings.ToLower(b.PlaceT)+".")
	if b.Scene != "" {
		parts = append(parts, b.Scene+".")
	}
	parts = append(parts, who+" to "+to+".")
	return strings.Join(parts, " ")
}

// pickBeatText: their own cards first, then the library, at this band.
func (s *State) pickBeatText(kind string, level int, r *rand.Rand) (string, string) {
	used := map[string]bool{}
	for _, id := range s.UsedCards {
		used[id] = true
	}
	var mine []cards.Card
	for _, c := range s.Cards {
		if c.By == "cat" || c.Shared {
			mine = append(mine, c)
		}
	}
	if len(mine) > 0 {
		c := mine[r.Intn(len(mine))]
		return c.Text, c.ID
	}
	var pool []cards.Card
	for _, it := range cards.Catalogue {
		if it.Kink != kind || used["cc-"+it.ID] {
			continue
		}
		if it.Level != level {
			continue
		}
		pool = append(pool, cards.Card{ID: "cc-" + it.ID, Text: it.Text})
	}
	if len(pool) == 0 {
		for _, it := range cards.Catalogue {
			if it.Kink == kind && !used["cc-"+it.ID] {
				pool = append(pool, cards.Card{ID: "cc-" + it.ID, Text: it.Text})
			}
		}
	}
	if len(pool) > 0 {
		c := pool[r.Intn(len(pool))]
		s.UsedCards = append(s.UsedCards, c.ID)
		return c.Text, c.ID
	}
	for _, q := range cards.Questions {
		if q.Kink == kind {
			return q.Text, "qq-" + q.ID
		}
	}
	return "Say one thing you want tonight, out loud.", "fallback"
}

// BeatVerdict closes the turn. Done raises the ladder. Skipping costs: the next
// card comes in one band higher, so passing does not get anyone out of it.
func (s *State) BeatVerdict(done bool) {
	if s.BeatCard == nil {
		return
	}
	if done {
		s.Trust++
		s.Rung++
		s.Cost = 0
	} else {
		s.Skips++
		s.Cost++
		s.Rung++
	}
	// the other one picks the next card, so every turn gives both something
	s.Leader = s.BeatCard.Target
	s.BeatCard = nil
	s.Phase = PhTurn
}
