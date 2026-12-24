package game

import (
	"crave/internal/cards"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math/big"
	"sort"
	"strings"
	"time"
)

const (
	PhaseLobby = "lobby"
	PhasePlay  = "play"
	PhaseCard  = "card"
	PhaseEnd   = "end"
)

type State struct {
	V                 int               `json:"v"`
	Phase             string            `json:"phase"`
	Shape             string            `json:"shape"`
	ShapeTitle        string            `json:"shapeTitle"`
	ShapeLine         string            `json:"shapeLine"`
	Beat              int               `json:"beat"`
	UsedShapes        []string          `json:"usedShapes"`
	Hanging           string            `json:"hanging"`
	TradeBack         bool              `json:"tradeBack"`
	Refusal           bool              `json:"refusal"`
	Stopped           bool              `json:"stopped"`
	Off               map[string]bool   `json:"off"`
	Types             []string          `json:"types"`
	Scene             []string          `json:"scene"`
	Subs              []string          `json:"subs"`
	StopNote          string            `json:"stopNote"`
	LastCard          string            `json:"lastCard"`
	Rung              int               `json:"rung"`
	Cost              int               `json:"cost"`
	Skips             int               `json:"skips"`
	Leader            string            `json:"leader"`
	BeatCard          *Beat             `json:"beatCard,omitempty"`
	Names             map[string]string `json:"names"`
	Master            string            `json:"master"`
	Dice              int               `json:"dice"`
	LeadDice          bool              `json:"leadDice"`
	Rolled            bool              `json:"rolled"`
	Round             int               `json:"round"`
	Level             int               `json:"level"`
	Points            map[string]int    `json:"points"`
	Target            int               `json:"target"`
	Cards             []cards.Card      `json:"cards"`
	Offer             []cards.Card      `json:"offer"`
	Pick              *cards.Card       `json:"pick"`
	FlipReq           string            `json:"flipReq"`
	Seq               int               `json:"seq"`
	Deadline          int64             `json:"deadline"`
	OrderSecs         int               `json:"orderSecs"`
	Expired           bool              `json:"expired"`
	Cfg               Cfg               `json:"cfg"`
	Vars              cards.Vars        `json:"vars"`
	HighSince         int64             `json:"highSince"`
	HighTensionFor    float64           `json:"highTensionFor"`
	Refusals          int               `json:"refusals"`
	FlatArousal       int               `json:"flatArousal"`
	Peak1             float64           `json:"peak1"`
	Peak2             float64           `json:"peak2"`
	StartedAt         int64             `json:"startedAt"`
	EngineWhy         string            `json:"engineWhy"`
	ReleaseNext       bool              `json:"releaseNext"`
	Cooling           bool              `json:"cooling"`
	CooldownStep      int               `json:"cooldownStep"`
	AxisCooldownUntil int64             `json:"axisCooldownUntil"`
	Note              string            `json:"note"`
	Theme             string            `json:"theme"`
	Chapter           int               `json:"chapter"`
	LevelRounds       int               `json:"levelRounds"`
	Bank              int               `json:"bank"`
	SubBank           int               `json:"subBank"`
	LastMove          string            `json:"lastMove"`
	ClosedQ           string            `json:"closedQ"`
	Winner            string            `json:"winner"`
	Intent            map[string]string `json:"intent"`
	IntentRevealed    bool              `json:"intentRevealed"`
	IntentNote        string            `json:"intentNote"`
	Mood              string            `json:"mood"`
	Length            string            `json:"length"`
	ChapterIdx        int               `json:"chapterIdx"`
	Trust             int               `json:"trust"`
	Heat              int               `json:"heat"`
	Open              int               `json:"open"`
	Doors             []Door            `json:"doors"`
	DoorID            string            `json:"doorId"`
	Threads           []Thread          `json:"threads"`
	Closed            []Thread          `json:"closed"`
	Ending            string            `json:"ending"`
	PendingThread     string            `json:"pendingThread"`
	Cat               map[string]bool   `json:"cat"`
	Played            []string          `json:"played"`
	Marks             map[string]int    `json:"marks"`
	Shared            bool              `json:"shared"`
	Mem               *Memory           `json:"-"`
	Pos               map[string]bool   `json:"pos"`
	Auto              map[string]bool   `json:"auto"`
	ThemeID           string            `json:"themeId"`
	ThemeName         string            `json:"themeName"`
	BodyHost          string            `json:"bodyHost"`
	BodyGuest         string            `json:"bodyGuest"`
	NatHost           string            `json:"natHost"`
	NatGuest          string            `json:"natGuest"`
	UsedThemes        []string          `json:"usedThemes"`
	UsedCards         []string          `json:"usedCards"`
	ChapterTitle      string            `json:"chapterTitle"`
	Counters          string            `json:"counters"`
	EndingTitle       string            `json:"endingTitle"`
	EndingLine        string            `json:"endingLine"`
	LastVoice         string            `json:"lastVoice"`
}

type Action struct {
	Kind    string       `json:"kind"`
	Tone    string       `json:"tone,omitempty"`
	Choices []string     `json:"choices,omitempty"`
	Voice   string       `json:"voice,omitempty"`
	ID      string       `json:"id,omitempty"`
	Done    bool         `json:"done,omitempty"`
	Level   int          `json:"level,omitempty"`
	Cards   []cards.Card `json:"cards,omitempty"`
	Name    string       `json:"name,omitempty"`
	Target  int          `json:"target,omitempty"`
	As      string       `json:"as,omitempty"`
}

func NewState(hostName string) *State {
	c := DefaultCfg()
	return &State{
		V: 1, Phase: PhLead, Level: 0, Target: 10, Cfg: c,
		Trust: 4, Heat: 2, Open: 3,
		Vars:   cards.Vars{Tension: c.StartTension, Arousal: c.StartArousal, Closeness: c.StartCloseness, Submission: c.StartSubmission, Novelty: c.StartNovelty},
		Names:  map[string]string{"host": hostName, "guest": ""},
		Points: map[string]int{"host": 0, "guest": 0},
		Intent: map[string]string{"host": "", "guest": ""},
		Cards:  []cards.Card{},
	}
}

var themes = []string{"Palace", "Cell", "Clinic", "Ship"}
var moods = []string{"hard", "warm", "playful"}

var shots = []string{
	"close · from below · dim light · still camera",
	"wide · from above · side light · camera pushing in",
	"very close · eye level · low light · still camera",
	"medium · from the side · shadow · camera turning slowly",
	"wide · from behind · light from the door · still camera",
	"close · from below · candlelight · camera easing back",
}

func TitleOf(text string) string {
	s := cmdOf(text)
	r := []rune(s)
	if len(r) <= 70 {
		return s
	}
	cut := 70
	for i := 70; i > 0; i-- {
		if r[i-1] == ' ' {
			cut = i - 1
			break
		}
	}
	return strings.TrimSpace(string(r[:cut])) + "…"
}

// knownVoice: the clip must be one of the recorded lines, otherwise no voice.
func knownVoice(id string) string {
	switch id {
	case "l01", "l02", "l03", "l04", "l05", "l06", "l07", "l08", "l09", "l10":
		return id
	}
	return ""
}

func cmdOf(text string) string {
	cut := len(text)
	for i, r := range text {
		if r == '.' || r == '!' || r == '?' || r == ':' || r == '؟' {
			cut = i + 1
			break
		}
	}
	s := strings.TrimSpace(text[:cut])
	if len([]rune(s)) > 64 {
		s = strings.TrimSpace(string([]rune(s)[:64]))
	}
	return s
}

func shotOf(id string) string {
	var h int
	for _, r := range id {
		h = (h*31 + int(r)) % 1000
	}
	return shots[h%len(shots)]
}

func chapterOf(round int) int {
	c := round / 5
	if c > 4 {
		c = 4
	}
	return c
}

func Other(p string) string {
	if p == "host" {
		return "guest"
	}
	return "host"
}

func rollDice() int {
	n, err := rand.Int(rand.Reader, big.NewInt(6))
	if err != nil {
		return 1
	}
	return int(n.Int64()) + 1
}

func NewID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// cleanChoices: خيارات الكارت، من غير فراغات، وبحد أقصى ١٢.
func cleanChoices(in []string) []string {
	out := make([]string, 0, len(in))
	for _, c := range in {
		t := strings.TrimSpace(strings.ReplaceAll(c, "\n", " "))
		if t == "" {
			continue
		}
		if len([]rune(t)) > 120 {
			t = string([]rune(t)[:120])
		}
		out = append(out, t)
		if len(out) == 12 {
			break
		}
	}
	return out
}

// poolAt: cards at one level, optionally one type.
func (s *State) poolAt(level int, typ string) []cards.Card {
	var out []cards.Card
	for _, c := range s.Cards {
		if c.Level == level && (typ == "" || c.Type == typ) {
			out = append(out, c)
		}
	}
	return out
}

// nearestLevel: the closest level that still has cards, current level first.
func (s *State) nearestLevel() int {
	return s.nearestLevelFor("")
}

func (s *State) nearestLevelFor(typ string) int {
	for d := 0; d <= 2; d++ {
		for _, lv := range []int{s.Level + d, s.Level - d} {
			if lv < 0 || lv > 2 {
				continue
			}
			if len(s.poolAt(lv, typ)) > 0 {
				return lv
			}
		}
	}
	return -1
}

func (s *State) deal() {
	s.Offer = nil
	s.Pick = nil
	if s.Phase != PhasePlay {
		return
	}
	s.Tick(time.Now().Unix())
	prog := s.Progress(time.Now().Unix())
	why := ""
	for _, t := range []string{"q", "c", "a"} {
		pool := s.poolAt(s.Level, t)
		if len(pool) == 0 {
			if near := s.nearestLevelFor(t); near >= 0 {
				pool = s.poolAt(near, t)
			}
		}
		if len(pool) == 0 {
			continue
		}
		card, r := s.EnginePick(pool, prog)
		if card.ID == "" {
			card = pool[0]
		}
		if why == "" {
			why = r
		}
		s.Offer = append(s.Offer, card)
	}
	s.EngineWhy = why
}

func (s *State) beginSession(master string) {
	s.Master = master
	s.Rolled = true
	s.Phase = PhasePlay
	s.Round = 1
	s.Chapter = 0
	s.LevelRounds = 0
	s.Bank = 0
	s.SubBank = 0
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(themes))))
	s.Theme = themes[n.Int64()]
	if m, err := rand.Int(rand.Reader, big.NewInt(int64(len(moods)))); err == nil {
		s.Mood = moods[m.Int64()]
	} else {
		s.Mood = moods[0]
	}
	s.StartedAt = time.Now().Unix()
	s.Vars = cards.Vars{Tension: s.Cfg.StartTension, Arousal: s.Cfg.StartArousal, Closeness: s.Cfg.StartCloseness, Submission: s.Cfg.StartSubmission, Novelty: s.Cfg.StartNovelty}
	s.Peak1, s.Peak2, s.Refusals, s.FlatArousal, s.HighSince, s.HighTensionFor = 0, 0, 0, 0, 0, 0
	s.startNight()
}

// doRoll: the dice path, used when the two leave it to luck.
func (s *State) doRoll() {
	s.Dice = rollDice()
	if s.Dice <= 3 {
		s.beginSession("host")
	} else {
		s.beginSession("guest")
	}
}

// resolveIntents: turns the two secret picks into a leader, or hands it to the dice.
func (s *State) resolveIntents() {
	a, b := s.Intent["host"], s.Intent["guest"]
	master, note := "", ""
	switch {
	case a == "lead" && b == "serve":
		master, note = "host", "He asked to lead, she asked to follow."
	case b == "lead" && a == "serve":
		master, note = "guest", "She asked to lead, he asked to follow."
	case a == "chance" && b == "lead":
		master, note = "guest", "He left it to luck, she asked to lead."
	case a == "chance" && b == "serve":
		master, note = "host", "He left it to luck, she asked to follow."
	case b == "chance" && a == "lead":
		master, note = "host", "She left it to luck, he asked to lead."
	case b == "chance" && a == "serve":
		master, note = "guest", "She left it to luck, he asked to follow."
	default:
		master, note = "", "You both asked for the same thing. The dice decide."
	}
	s.IntentRevealed = true
	s.IntentNote = note
	if master == "" {
		s.doRoll()
		return
	}
	s.Dice = 0
	s.beginSession(master)
}

func (s *State) Apply(actor string, a Action) error {
	if a.Kind != "cards" && a.Kind != "editcard" && a.Kind != "delcard" && a.Kind != "name" && a.Kind != "target" {
		if handled, err := s.ApplyNight(actor, a); handled {
			return err
		}
	}
	if s.Names == nil {
		s.Names = map[string]string{"host": "", "guest": ""}
	}
	switch a.Kind {
	case "name":
		n := strings.TrimSpace(a.Name)
		if len([]rune(n)) > 16 {
			n = string([]rune(n)[:16])
		}
		s.Names[actor] = n
		return nil
	case "target":
		if a.Target >= 3 && a.Target <= 30 {
			s.Target = a.Target
		}
		return nil
	case "cards":
		for _, c := range a.Cards {
			txt := strings.TrimSpace(strings.ReplaceAll(c.Text, "\n", " "))
			if txt == "" {
				continue
			}
			if len([]rune(txt)) > 220 {
				txt = string([]rune(txt)[:220])
			}
			t := c.Type
			if t != "q" && t != "c" && t != "a" {
				t = "a"
			}
			lv := c.Level
			if lv < 0 || lv > 2 {
				lv = 0
			}
			dup := false
			for _, e := range s.Cards {
				if e.Text == txt {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			id := NewID()
			ch := c.Chapter
			if ch < 0 || ch > 4 {
				ch = 0
			}
			card := cards.Card{ID: id, Text: txt, Type: t, Level: lv, By: actor, Title: TitleOf(txt), Shot: shotOf(id), Chapter: ch, Tone: c.Tone}
			card.Cmd = cmdOf(txt)
			card.Choices = cleanChoices(c.Choices)
			card.Shared = c.Shared
			card.Kink = c.Kink
			card.Tags = c.Tags
			card.Voice = knownVoice(a.Voice)
			card.Vec = deriveVec(card)
			card.Dur = int(s.Cfg.CardMinutes[lv])
			s.Cards = append(s.Cards, card)
		}
		return nil
	case "editcard":
		txt := strings.TrimSpace(strings.ReplaceAll(a.Name, "\n", " "))
		if txt == "" {
			return errors.New("The card needs text")
		}
		if len([]rune(txt)) > 220 {
			txt = string([]rune(txt)[:220])
		}
		lv := a.Level
		if lv < 0 || lv > 2 {
			lv = 0
		}
		for i := range s.Cards {
			if s.Cards[i].ID == a.ID && s.Cards[i].By == actor {
				s.Cards[i].Text = txt
				s.Cards[i].Level = lv
				if a.Target >= 0 && a.Target <= 4 {
					s.Cards[i].Chapter = a.Target
				}
				s.Cards[i].Tone = a.Tone
				s.Cards[i].Title = TitleOf(txt)
				s.Cards[i].Cmd = cmdOf(txt)
				s.Cards[i].Choices = cleanChoices(a.Choices)
				s.Cards[i].Voice = knownVoice(a.Voice)
				s.Cards[i].Vec = deriveVec(s.Cards[i])
				return nil
			}
		}
		return errors.New("No such card")
	case "delcard":
		out := make([]cards.Card, 0, len(s.Cards))
		for _, c := range s.Cards {
			if !(c.ID == a.ID && c.By == actor) {
				out = append(out, c)
			}
		}
		s.Cards = out
		return nil
	case "intent":
		if s.Rolled {
			return errors.New("Already decided")
		}
		if actor != "host" && actor != "guest" {
			return errors.New("Pick for yourself")
		}
		want := a.ID
		if want == "" {
			if s.Intent != nil {
				s.Intent[actor] = ""
			}
			return nil
		}
		if want != "lead" && want != "serve" && want != "chance" {
			return errors.New("Unknown choice")
		}
		if s.Intent == nil {
			s.Intent = map[string]string{"host": "", "guest": ""}
		}
		s.Intent[actor] = want
		if s.Intent["host"] != "" && s.Intent["guest"] != "" {
			s.resolveIntents()
		}
		return nil
	case "roll":
		if actor != "host" {
			return errors.New("Only the room owner rolls")
		}
		if s.Rolled {
			return errors.New("Dice already rolled")
		}
		s.doRoll()
		return nil
	case "level":
		return errors.New("Ladder is fixed: every level twice before you move up")
	case "pick":
		if s.Phase != PhasePlay || !s.Rolled {
			return errors.New("Not time to pick")
		}
		if actor != s.Master {
			return errors.New("Only the master picks")
		}
		for i := range s.Offer {
			if s.Offer[i].ID == a.ID {
				c := s.Offer[i]
				s.Pick = &c
				s.Phase = PhaseCard
				return nil
			}
		}
		return errors.New("That card is not in hand")
	case "verdict":
		if s.Phase != PhaseCard || s.Pick == nil {
			return errors.New("No card")
		}
		if actor != s.Master {
			return errors.New("Only the master decides")
		}
		s.AfterCard(*s.Pick, a.Done)
		if a.Done {
			s.Points[s.Master]++
			s.Bank++
			s.LevelRounds++
			if s.LevelRounds >= 2 && s.Level < 2 {
				s.Level++
				s.LevelRounds = 0
			}
		}
		s.Chapter = chapterOf(s.Round)
		s.Pick = nil
		s.Offer = nil
		s.Deadline = 0
		s.Expired = false
		s.Round++
		if s.Points[s.Master] >= s.Target {
			s.Winner = s.Master
			s.Phase = PhaseEnd
			return nil
		}
		s.Phase = PhasePlay
		s.deal()
		return nil
	case "move":
		if !s.Rolled {
			return errors.New("No master yet")
		}
		master := s.Master
		if actor == master {
			switch a.ID {
			case "order", "raise", "block", "reward":
				s.Bank++
				if a.ID == "order" {
					secs := a.Target
					if secs <= 0 {
						secs = 90
					}
					s.OrderSecs = secs
					s.Deadline = time.Now().Unix() + int64(secs)
					s.Expired = false
				}
				s.LastMove = actor + ":" + a.ID
				if a.ID == "block" {
					s.Pick = nil
					s.Phase = PhasePlay
					s.deal()
				}
				return nil
			}
			return errors.New("That move belongs to the obedient one")
		}
		switch a.ID {
		case "obey", "ask", "object", "request":
			if a.ID == "request" {
				if s.SubBank < 2 {
					return errors.New("Needs 2 in the bank for a big request")
				}
				s.SubBank -= 2
			} else {
				s.SubBank++
			}
			s.LastMove = actor + ":" + a.ID
			if a.ID == "object" {
				s.Pick = nil
				s.Phase = PhasePlay
				s.deal()
			}
			return nil
		}
		return errors.New("That move belongs to the master")
	case "stop":
		s.Cooling = true
		s.CooldownStep = 0
		s.Note = "Cooling after a stop"
		s.Pick = nil
		s.Phase = PhasePlay
		s.deal()
		return nil
	case "expire":
		if s.Deadline == 0 || s.Expired {
			return nil
		}
		if time.Now().Unix() < s.Deadline {
			return errors.New("Time is not up")
		}
		s.Expired = true
		s.Deadline = 0
		s.LastMove = "expired"
		s.Pick = nil
		s.Phase = PhasePlay
		s.deal()
		return nil
	case "closeq":
		if actor != s.Master {
			return errors.New("The closing question is the master's")
		}
		s.ClosedQ = strings.TrimSpace(a.Name)
		return nil
	case "flipreq":
		if !s.Rolled {
			return errors.New("No master yet")
		}
		s.FlipReq = actor
		return nil
	case "flipagree":
		if s.FlipReq == "" || s.FlipReq == actor {
			return errors.New("The other one has to agree")
		}
		s.FlipReq = ""
		s.doRoll()
		return nil
	case "reset":
		if actor != "host" {
			return errors.New("Only the room owner resets")
		}
		cards := s.Cards
		names := s.Names
		target := s.Target
		ns := NewState(names["host"])
		ns.Names = names
		ns.Cards = cards
		ns.Target = target
		*s = *ns
		return nil
	}
	return errors.New("Unknown action")
}

func (s *State) sortedCards() []cards.Card {
	out := append([]cards.Card(nil), s.Cards...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level < out[j].Level
		}
		if out[i].Type != out[j].Type {
			return out[i].Type < out[j].Type
		}
		return out[i].Text < out[j].Text
	})
	return out
}
