package game

import "crave/internal/cards"

import (
	"math/rand"
	"strings"
	"time"
)

// dealer.go: بيوزّع الليلة كلها — النوع، متغيّرات المشهد، المكان، الإيقاع —
// ومحدش بيختار حاجة غير مين يقود.

type VarOpt struct {
	ID    string
	Title string
	Tags  []string
}

type SceneVar struct {
	ID    string
	Title string
	Opts  []VarOpt
}

// sceneVars: متغيّرات المشهد لكل نوع. bondage مكتوب كامل، والباقي لسه عام.
var sceneVars = map[string][]SceneVar{
	"bondage": {
		{"hands", "The hands", []VarOpt{
			{"front", "in front", []string{"hands-front"}},
			{"behind", "behind the back", []string{"hands-behind"}},
			{"overhead", "overhead", []string{"hands-overhead", "open"}},
			{"spread", "spread to the sides", []string{"hands-spread", "open"}},
		}},
		{"body", "The body", []VarOpt{
			{"standing", "standing", []string{"standing"}},
			{"kneel", "kneeling", []string{"kneeling"}},
			{"down", "face down", []string{"face-down"}},
			{"up", "face up", []string{"face-up", "visible"}},
			{"air", "off the ground", []string{"suspended"}},
		}},
		{"sight", "The sight", []VarOpt{
			{"see", "able to see", []string{"can-see"}},
			{"blind", "blindfolded", []string{"cannot-see"}},
			{"shut", "eyes closed on command", []string{"cannot-see"}},
		}},
		{"time", "The time", []VarOpt{
			{"say", "until she says", []string{"open-ended"}},
			{"count", "counted minutes", []string{"timed"}},
			{"ask", "until he asks twice", []string{"timed", "asking"}},
			{"whole", "the whole scene", []string{"open-ended"}},
		}},
		{"alone", "Alone or not", []VarOpt{
			{"left", "left alone for a few minutes", []string{"alone"}},
			{"stays", "she stays the whole time", []string{"watched"}},
			{"back", "she leaves and comes back", []string{"alone", "return"}},
		}},
		{"does", "What she does", []VarOpt{
			{"watch", "nothing but watch", []string{"watched"}},
			{"talk", "talks to him", []string{"talking"}},
			{"near", "touches everywhere except there", []string{"teased"}},
			{"other", "uses something else on him", []string{"toys"}},
		}},
		{"ends", "How it ends", []VarOpt{
			{"slow", "untied slowly", []string{"quiet-end"}},
			{"fast", "untied fast and taken", []string{"hard-end"}},
			{"herself", "left tied while she finishes herself", []string{"watched", "hard-end"}},
			{"held", "untied and held", []string{"aftercare"}},
		}},
	},
	"spanking": {
		{"body", "The body", []VarOpt{{"kneel", "over her knee", []string{"kneeling"}}, {"bent", "bent over something", []string{"bent"}}, {"standing", "standing, holding still", []string{"standing"}}}},
		{"count", "The counting", []VarOpt{{"loud", "counted out loud", []string{"counting"}}, {"silent", "not a word", []string{"silent"}}, {"lost", "until he loses count", []string{"counting"}}}},
		{"after", "After", []VarOpt{{"hold", "held", []string{"aftercare"}}, {"look", "told to look at it", []string{"visible"}}, {"more", "more, without a pause", []string{"escalate"}}}},
	},
}

var genericVars = []SceneVar{
	{"tempo", "The tempo", []VarOpt{{"slow", "slow", []string{"slow"}}, {"steady", "steady", []string{"steady"}}, {"fast", "no patience", []string{"fast"}}}},
	{"where", "Where you are", []VarOpt{{"close", "close, breathing", []string{"close"}}, {"apart", "apart, looking", []string{"apart"}}, {"held", "held, not moving", []string{"held"}}}},
	{"end", "How it ends", []VarOpt{{"quiet", "quietly", []string{"quiet-end"}}, {"hard", "hard", []string{"hard-end"}}, {"open", "left hanging", []string{"open-end"}}}},
}

type Night struct {
	Type     string
	TypeLine string
	Scene    []string
	Place    string
	Pacing   string
	Cards    int
}

// dealNight: بيوزّع الليلة كلها ويبدأ أول كارت. مفيش سؤال غير مين يقود.
func (s *State) dealNight() Night {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	n := s.buildNight(r)
	for _, t := range cards.Types {
		if t.Title == n.Type {
			s.Types = []string{t.ID}
			break
		}
	}
	for _, sh := range shapesLib {
		if sh.Title == n.Pacing {
			s.Shape, s.ShapeTitle, s.ShapeLine = sh.ID, sh.Title, sh.Line
			break
		}
	}
	for _, th := range Themes {
		if th.Title == n.Place {
			s.ThemeID, s.ThemeName = th.ID, th.Title
			s.UsedThemes = append(s.UsedThemes, th.ID)
			break
		}
	}
	s.Scene = n.Scene
	s.UsedShapes = append(s.UsedShapes, s.Shape)
	s.startShape()
	return n
}

func varsFor(t string) []SceneVar {
	if v, ok := sceneVars[t]; ok {
		return v
	}
	return genericVars
}

// buildNight: توزيع ليلة كاملة. بيرجع ليلة متسقة أو يعيد السحب.
func (s *State) buildNight(r *rand.Rand) Night {
	open := s.openTypes()
	for attempt := 0; attempt < 40; attempt++ {
		t := open[r.Intn(len(open))]
		def, _ := cards.TypeByID(t)
		vars := varsFor(t)
		var scene []string
		tags := map[string]bool{}
		for _, v := range vars {
			if len(v.Opts) == 0 {
				continue
			}
			o := v.Opts[r.Intn(len(v.Opts))]
			scene = append(scene, o.Title)
			for _, tg := range o.Tags {
				tags[tg] = true
			}
		}
		// couplings
		if tags["suspended"] && tags["standing"] {
			continue
		}
		// coverage: فيه كروت كفاية للنوع ده؟
		n := 0
		for _, it := range cards.Catalogue {
			if it.Kink == t {
				n++
			}
		}
		for _, q := range cards.Questions {
			if q.Kink == t {
				n++
			}
		}
		if n < 4 {
			continue
		}
		place := s.pickPlace(r, tags)
		pacing := s.pickPacing(r, t, tags)
		return Night{Type: def.Title, TypeLine: def.Line, Scene: scene, Place: place, Pacing: pacing, Cards: n}
	}
	return Night{Type: "sensual", TypeLine: "Slow and warm.", Scene: []string{"slow", "close", "quietly"}, Place: "The house", Pacing: "A slow one", Cards: 12}
}

func (s *State) openTypes() []string {
	var out []string
	for _, t := range cards.Types {
		if s.Off != nil && s.Off["kink:"+t.ID] {
			continue
		}
		out = append(out, t.ID)
	}
	if len(out) == 0 {
		for _, t := range cards.Types {
			out = append(out, t.ID)
		}
	}
	return out
}

func (s *State) pickPlace(r *rand.Rand, tags map[string]bool) string {
	var cands []Theme
	for _, th := range Themes {
		title := strings.ToLower(th.Title)
		if tags["suspended"] && (strings.Contains(title, "kitchen") || strings.Contains(title, "bed")) {
			continue
		}
		if tags["visible"] && strings.Contains(title, "dark") {
			continue
		}
		cands = append(cands, th)
	}
	if len(cands) == 0 {
		cands = Themes
	}
	return cands[r.Intn(len(cands))].Title
}

func (s *State) pickPacing(r *rand.Rand, t string, tags map[string]bool) string {
	var cands []Shape
	for _, sh := range shapesLib {
		if sh.ID == "talk" && tags["fast"] {
			continue
		}
		if sh.ID == "fuse" && tags["slow"] {
			continue
		}
		cands = append(cands, sh)
	}
	if len(cands) == 0 {
		cands = shapesLib
	}
	return cands[r.Intn(len(cands))].Title
}
