package game

import (
	"crave/internal/cards"
	"strconv"
	"time"
)

// shapes.go: الليلة ليها شكل بيتسحب مع المكان. الشكل هو اللي بيحدد Pace،
// عدد الضربات، الكروت المسموحة في كل ضربة، وإزاي الليلة تخلص.

type Shape struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Line  string `json:"line"`
}

var shapesLib = []Shape{
	{"fuse", "A short fuse", "Already hot. Four beats and it is over."},
	{"slow", "A slow one", "Nothing hot early. It has to be earned."},
	{"talk", "All talk", "No acts tonight. The cards only open talking."},
	{"never", "Never arrives", "It climbs and stops before the end."},
	{"one", "One hand", "One of you decides the whole night."},
	{"trade", "Trade", "Whatever one does, the other does back."},
}

func shapeByID(id string) (Shape, bool) {
	for _, s := range shapesLib {
		if s.ID == id {
			return s, true
		}
	}
	return Shape{}, false
}

func (s *State) shapeDef() (Shape, bool) { return shapeByID(s.Shape) }

// dealShape: شكل جديد، مش متكرر قبل ما تخلص الأشكال.
func (s *State) dealShape() {
	used := map[string]bool{}
	for _, id := range s.UsedShapes {
		used[id] = true
	}
	avail := make([]Shape, 0, len(shapesLib))
	for _, sh := range shapesLib {
		if !used[sh.ID] {
			avail = append(avail, sh)
		}
	}
	if len(avail) == 0 {
		s.UsedShapes = nil
		avail = shapesLib
	}
	sh := avail[int(time.Now().UnixNano())%len(avail)]
	s.Shape = sh.ID
	s.Beat = 0
	s.UsedShapes = append(s.UsedShapes, sh.ID)
}

// allowed: الكارت ده مسموح في الضربة دي؟
// kinkOK: الكارت تابع لنوع مختار، والفرع كمان لو فيه فروع.
func (s *State) kinkOK(c cards.Card) bool {
	if len(s.Types) == 0 {
		return true
	}
	if c.Kink == "" {
		return s.typeAllows(c)
	}
	ok := false
	for _, t := range s.Types {
		if t == c.Kink {
			ok = true
			break
		}
	}
	if !ok {
		return false
	}
	if len(s.Subs) == 0 {
		return true
	}
	for _, key := range s.Subs {
		parts := splitKey(key)
		if len(parts) == 2 && parts[0] == c.Kink {
			return true
		}
	}
	return false
}

func (s *State) allowed(c cards.Card) bool {
	if !s.kinkOK(c) {
		return false
	}
	// A card that carries a kink has already been checked against the night's
	// types. The word-list test is only for cards with no kink of their own.
	if c.Kink == "" && !s.typeAllows(c) {
		return false
	}
	if !s.subAllows(c) {
		return false
	}
	if s.Off != nil {
		switch c.Type {
		case "a":
			if s.Off["acts"] {
				return false
			}
		case "q":
			if s.Off["questions"] {
				return false
			}
		case "c":
			if s.Off["choices"] {
				return false
			}
		}
		if c.Level >= 2 && s.Off["hard"] {
			return false
		}
	}
	switch s.Shape {
	case "fuse":
		return c.Type == "a" && c.Level >= 1
	case "slow":
		if s.Trust < 4 {
			return c.Level <= 1
		}
		if s.Trust < 7 {
			return c.Level <= 2
		}
		return true
	case "talk":
		return c.Type == "q" || (c.Type == "c" && c.Level == 0)
	case "never":
		if s.Heat >= 8 {
			return c.Type == "q" || c.Type == "c"
		}
		return c.Type != "a" || c.Level <= 1
	case "one":
		return true
	case "trade":
		return true
	}
	return true
}

// dealShapeCard: كارت واحد للضربة، من كروتهم، وما يتكررش.
func (s *State) dealShapeCard() *cards.Card {
	seen := map[string]bool{}
	for _, id := range s.UsedCards {
		seen[id] = true
	}
	try := func(strict bool) *cards.Card {
		for i := range s.Cards {
			c := s.Cards[i]
			// مع بعض: المشترك بس. كارت واحد منعّم على "ليا وحدي" ما بيتلعبش.
			if c.By != "cat" && !c.Shared {
				continue
			}
			if seen[c.ID] || !s.allowed(c) {
				continue
			}
			if strict && s.Shape == "trade" && s.TradeBack && c.ID != s.LastCard {
				continue
			}
			cc := c
			return &cc
		}
		return nil
	}
	c := try(true)
	if c == nil {
		c = try(false)
	}
	if c == nil {
		d := Door{Tone: "near"}
		if s.Shape == "fuse" {
			d = Door{Tone: "fire"}
		}
		if s.Shape == "talk" {
			d = Door{Tone: "confess"}
		}
		c = s.fromCatalogue(&d, 0)
	}
	if c == nil {
		// لو مكتبتهم لسه فاضية، بنسحب من الكتالوج من غير ما نشترط تعليمهم عليه.
		startA := int(time.Now().UnixNano()) % len(cards.Catalogue)
		for i := 0; i < len(cards.Catalogue); i++ {
			it := cards.Catalogue[(startA+i)%len(cards.Catalogue)]
			cand := cards.Card{ID: "cc-" + it.ID, Text: it.Text, Type: it.Type, Level: it.Level, Tone: it.Tone, By: "cat", Title: TitleOf(it.Text), Cmd: cmdOf(it.Text), Kink: it.Kink}
			if !s.allowed(cand) || s.cardUsed(cand.ID) {
				continue
			}
			c = &cand
			break
		}
	}
	if c == nil {
		// لو مكتبتهم لسه فاضية ومفيش حاجة متعلمة، لازم برضه يبقى فيه كارت.
		start := int(time.Now().UnixNano()) % len(cards.Questions)
		for i := 0; i < len(cards.Questions); i++ {
			q := cards.Questions[(start+i)%len(cards.Questions)]
			cand := cards.Card{ID: "qq-" + q.ID, Text: q.Text, Type: "q", Level: q.Level, Tone: q.Tone, By: "cat", Title: TitleOf(q.Text), Cmd: cmdOf(q.Text), Kink: q.Kink}
			if !s.allowed(cand) || s.cardUsed(cand.ID) {
				continue
			}
			c = &cand
			break
		}
	}
	if c == nil {
		// آخر خط: أي كارت مسموح، بأي نوع وبأي مستوى. الليلة ما تقفش أبدًا.
		startA := int(time.Now().UnixNano()) % len(cards.Catalogue)
		for i := 0; i < len(cards.Catalogue); i++ {
			it := cards.Catalogue[(startA+i)%len(cards.Catalogue)]
			cand := cards.Card{ID: "cc-" + it.ID, Text: it.Text, Type: it.Type, Level: it.Level, Tone: it.Tone, By: "cat", Title: TitleOf(it.Text), Cmd: cmdOf(it.Text), Kink: it.Kink}
			if !s.allowed(cand) {
				continue
			}
			c = &cand
			break
		}
	}
	if c == nil {
		// كل حاجة ممنوعة: كارت واحد محايد عشان مايتقفلش اللعب.
		txt := "Say one thing you want tonight, out loud, and then wait for an answer."
		c = &cards.Card{ID: "fallback-" + strconv.FormatInt(time.Now().UnixNano(), 36), Text: txt, Type: "q", Level: 1, By: "cat", Title: TitleOf(txt), Cmd: cmdOf(txt)}
	}
	if c != nil {
		s.UsedCards = append(s.UsedCards, c.ID)
		s.Played = append(s.Played, c.ID)
	}
	return c
}

// nextBeat: الضربة اللي بعدها على طول، من غير شاشة في النص.
func (s *State) nextBeat() {
	if s.Shape == "" {
		s.nextChapter()
		return
	}
	s.Beat++
	if s.Shape == "trade" {
		s.TradeBack = !s.TradeBack
	}
	s.Phase = PhCard
	s.DoorID = ""
	s.PendingThread = ""
	c := s.dealShapeCard()
	if c == nil {
		txt := "Say one thing you want tonight, out loud, and then wait for an answer."
		c = &cards.Card{ID: "fallback-" + strconv.FormatInt(time.Now().UnixNano(), 36), Text: txt, Type: "q", Level: 1, By: "cat", Title: TitleOf(txt), Cmd: cmdOf(txt)}
	}
	s.Pick = c
}

// startShape: أول ضربة في الليلة، ولو فيه أمر معلّق من الليلة اللي فاتت بيبدأ بيه.
func (s *State) startShape() {
	s.Beat = 0
	s.ChapterIdx = 0
	s.Round = 0
	s.Pick = nil
	s.Doors = nil
	if s.Hanging != "" {
		c := cards.Card{ID: "hanging-" + strconv.Itoa(int(time.Now().UnixNano())), Text: s.Hanging, Type: "a", Level: 1, Title: TitleOf(s.Hanging), Cmd: cmdOf(s.Hanging), By: "carry"}
		s.Cards = append(s.Cards, c)
		s.Hanging = ""
	}
	s.nextBeat()
}

// stopNight: هم وقفوا. بنسجل وقفوا فين، ومفيش نهاية بتتفرض عليهم.
func (s *State) stopNight() {
	s.Stopped = true
	s.StopNote = "Stopped here."
	if s.Shape == "never" && s.Pick != nil {
		s.Hanging = s.Pick.Text
	}
	s.Phase = PhCard
}

// finishShape: كل شكل بيقفل بطريقته.
func (s *State) finishShape() {
	s.Phase = PhEnd
	switch s.Shape {
	case "never":
		last := ""
		if s.Pick != nil {
			last = s.Pick.Text
		}
		if last == "" && len(s.Threads) > 0 {
			last = s.Threads[len(s.Threads)-1].Label
		}
		s.Hanging = last
		s.Ending = "hanging"
	case "trade":
		if s.Refusal {
			s.Ending = "traded_out"
		} else if s.Trust >= 7 {
			s.Ending = "near"
		} else {
			s.Ending = "passed"
		}
	case "talk":
		if s.Open >= 6 {
			s.Ending = "near"
		} else {
			s.Ending = "passed"
		}
	case "fuse":
		if s.Heat >= 7 && s.Trust < 5 {
			s.Ending = "fire"
		} else if s.Trust >= 6 {
			s.Ending = "near"
		} else {
			s.Ending = "passed"
		}
	default:
		if s.Trust >= 7 && s.Heat >= 5 {
			s.Ending = "near"
		} else if s.Heat >= 7 && s.Trust < 6 {
			s.Ending = "fire"
		} else if len(s.Threads) >= 3 {
			s.Ending = "broke"
		} else {
			s.Ending = "passed"
		}
	}
	s.EndingTitle = endingTitle(s.Ending)
	s.Winner = ""
}
