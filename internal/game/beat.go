package game

import (
	"math/rand"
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
	// تلات أنواع مختلفة، من غير تكرار
	seen := map[string]bool{}
	for i := 0; i < 40 && len(out.Kinds) < 3 && len(open) > 0; i++ {
		id := open[r.Intn(len(open))]
		if seen[id] {
			continue
		}
		if t, ok := cards.TypeByID(id); ok {
			seen[id] = true
			out.Kinds = append(out.Kinds, Opt{ID: t.ID, Title: arType(t.ID, t.Title), Line: t.Line})
		}
	}
	fam := cards.SceneFamilies[r.Intn(len(cards.SceneFamilies))]
	for _, ph := range fam {
		out.Scenes = append(out.Scenes, Opt{ID: ph, Title: ph})
	}
	seenP := map[string]bool{}
	for i := 0; i < 60 && len(out.Places) < 3; i++ {
		th := Themes[r.Intn(len(Themes))]
		if seenP[th.ID] {
			continue
		}
		seenP[th.ID] = true
		out.Places = append(out.Places, Opt{ID: th.ID, Title: arTheme(th.ID, th.Title)})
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
	// scene phrase: the picker sends the phrase itself, and chance picks one
	scene := sceneID
	if v, ok := cards.SceneAr[scene]; ok {
		scene = v
	}
	if scene == "" {
		fam := cards.SceneFamilies[r.Intn(len(cards.SceneFamilies))]
		scene = fam[r.Intn(len(fam))]
	}

	// the card itself: from their own words first, then the library, at the
	// band the rung allows
	text, title, id := s.pickBeatText(kind.ID, lv, r)
	actor := s.Leader
	if actor != "host" && actor != "guest" {
		actor = "host"
	}
	target := "guest"
	if actor == "guest" {
		target = "host"
	}
	b := &Beat{
		Kind: kind.ID, KindT: arType(kind.ID, kind.Title),
		Scene: scene, Place: th.ID, PlaceT: arTheme(th.ID, th.Title),
		Actor: actor, Target: target,
		Level: lv, Rung: s.Rung, Card: id,
		Random: []bool{kindID == "", sceneID == "", placeID == ""},
	}
	b.Title = title
	if b.Title == "" {
		b.Title = beatTitle(b)
	}
	b.Line = text
	b.Text = text
	s.BeatCard = b
	s.Phase = PhReveal
	s.Pick = nil
}

func beatTitle(b *Beat) string {
	// الفallback بس: الكارت بييجي بعنوانه من المكتبة.
	if b.KindT != "" {
		return b.KindT
	}
	return "كارت"
}

// pickBeatText: كروتهم الأول، وبعدين المكتبة العربية في نفس الدرجة.
func (s *State) pickBeatText(kind string, level int, r *rand.Rand) (string, string, string) {
	used := map[string]bool{}
	for _, id := range s.UsedCards {
		used[id] = true
	}
	// كروتهم اللي بيكتبوها بنفسهم، لو من نفس النوع
	var mine []cards.Card
	for _, c := range s.Cards {
		if c.By == "cat" || !c.Shared {
			continue
		}
		if c.Kink != "" && c.Kink != kind {
			continue
		}
		// كارت من غير نوع بيتناسب مع أي كارت

		if used[c.ID] {
			continue
		}
		mine = append(mine, c)
	}
	if len(mine) > 0 {
		c := mine[r.Intn(len(mine))]
		s.UsedCards = append(s.UsedCards, c.ID)
		return c.Text, TitleOf(c.Text), c.ID
	}
	pool := cards.ArFor(kind, level)
	var fresh []cards.ARCard
	for _, c := range pool {
		if !used["ar-"+kind+"-"+c.Title] {
			fresh = append(fresh, c)
		}
	}
	if len(fresh) == 0 {
		fresh = pool
	}
	if len(fresh) == 0 {
		// نفس النوع في أي درجة
		for _, c := range cards.Arabic {
			if c.Kind == kind && !used["ar-"+kind+"-"+c.Title] {
				fresh = append(fresh, c)
			}
		}
	}
	if len(fresh) > 0 {
		c := fresh[r.Intn(len(fresh))]
		id := "ar-" + kind + "-" + c.Title
		s.UsedCards = append(s.UsedCards, id)
		return c.Text, c.Title, id
	}
	return "قول حاجة واحدة عايزها الليلة، بصوت مسموع.", "", "fallback"
}

func arType(id, fallback string) string {
	if v, ok := cards.TypeAr[id]; ok {
		return v
	}
	return fallback
}

func arTheme(id, fallback string) string {
	if v, ok := cards.ThemeAr[id]; ok {
		return v
	}
	return fallback
}

func arScene(id, fallback string) string {
	if v, ok := cards.SceneAr[id]; ok {
		return v
	}
	return fallback
}

var sceneVarAr = map[string]string{
	"hands": "الإيدين", "body": "الجسم", "sight": "النظر", "time": "الوقت",
	"alone": "لوحده ولا لأ", "does": "بيعمل إيه", "ends": "النهاية", "count": "العد",
	"after": "بعدها", "tempo": "السرعة", "where": "قريب ولا بعيد", "end": "النهاية",
}

func arSceneVar(id, fallback string) string {
	if v, ok := sceneVarAr[id]; ok {
		return v
	}
	return fallback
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
