package game

import (
	"crave/internal/cards"
	"errors"
	"strings"
	"time"
)

// الليلة: مسار مش سحبة. كل فصل فيه بابين، والباب بيفتح أو بيقفل اللي بعده.
const (
	PhLength = "length"
	PhLead   = "lead"
	PhShape  = "shape"
	PhLimit  = "limits"
	PhTypes  = "types"
	PhSecret = "secret"
	PhMap    = "map"
	PhDoor   = "door"
	PhCard   = "card"
	PhThread = "thread"
	PhEnd    = "end"
	PhAfter  = "after"
)

var chapterNames = []string{"Warm-up", "Build", "Peak", "Cool down", "After"}

type Door struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Line    string `json:"line"`
	Tone    string `json:"tone"`
	NeedT   int    `json:"needT"`
	NeedH   int    `json:"needH"`
	NeedO   int    `json:"needO"`
	NeedThr string `json:"needThr"`
	DT      int    `json:"dt"`
	DH      int    `json:"dh"`
	DO      int    `json:"do"`
	Thread  string `json:"thread"`
	Opens   string `json:"opens"`
	Closes  string `json:"closes"`
}

type Thread struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Custom bool   `json:"custom"`
	From   string `json:"from"`
}

var threadLibrary = []Thread{
	{ID: "ask", Label: "A request that went unanswered"},
	{ID: "object", Label: "An order she pushed back on"},
	{ID: "promise", Label: "A promise put off"},
	{ID: "secret", Label: "A secret told"},
	{ID: "skip", Label: "Something skipped for no reason"},
	{ID: "broke", Label: "An order broken"},
}

func threadLabel(id string) string {
	for _, t := range threadLibrary {
		if t.ID == id {
			return t.Label
		}
	}
	return id
}

// doorsFor: أبواب الفصل، بعد البوابات، مع بديل لو الاتنين مقفولين.
func (s *State) doorsFor(ch int) []Door {
	all := doorsByChapter(ch)
	out := make([]Door, 0, 2)
	for _, d := range all {
		if s.doorOpen(d) {
			out = append(out, d)
		}
	}
	if len(out) == 0 && len(all) > 0 {
		out = append(out, all[0])
	}
	if len(out) > 2 {
		out = out[:2]
	}
	tones := s.themeTones()
	rank := func(id string) int {
		for i, t := range tones {
			if t == id {
				return i
			}
		}
		return len(tones) + 1
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if rank(out[j].Tone) < rank(out[i].Tone) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func (s *State) doorOpen(d Door) bool {
	if d.NeedT > 0 && s.Trust < d.NeedT {
		return false
	}
	if d.NeedH > 0 && s.Heat < d.NeedH {
		return false
	}
	if d.NeedO > 0 && s.Open < d.NeedO {
		return false
	}
	if d.NeedThr != "" && !s.hasThread(d.NeedThr) {
		return false
	}
	return true
}

func (s *State) hasThread(id string) bool {
	for _, t := range s.Threads {
		if t.ID == id {
			return true
		}
	}
	return false
}

func doorsByChapter(ch int) []Door {
	switch ch {
	case 0:
		return []Door{
			{ID: "near", Title: "Closer", Line: "Opens talking and closeness. Closes the challenge in the next chapter.", Tone: "near", DO: 2, DH: 1, DT: 1, Thread: "secret", Opens: "talking", Closes: "challenge"},
			{ID: "chal", Title: "Harder", Line: "Raises the heat. Closes the talking a little.", Tone: "chal", DH: 3, DO: -1, DT: -1, Opens: "heat", Closes: "talking"},
		}
	case 1:
		return []Door{
			{ID: "confess", Title: "Confession", Line: "Open because something personal was said. Leaves a secret open.", Tone: "confess", NeedO: 5, DO: 2, DT: 1, Thread: "secret", Opens: "a secret", Closes: "orders"},
			{ID: "order", Title: "Orders", Line: "Open because the heat is up. Leaves a request open.", Tone: "order", NeedH: 4, DH: 2, DT: -1, Thread: "ask", Opens: "orders", Closes: "confession"},
		}
	case 2:
		return []Door{
			{ID: "fire", Title: "Fire", Line: "Open if the heat is high. Faster and harder, and it leaves a thread.", Tone: "fire", NeedH: 6, DH: 3, DT: -1, Thread: "broke", Opens: "intensity", Closes: "quiet"},
			{ID: "deep", Title: "Deep", Line: "Open if trust is high. Slower and closer, and it leaves a promise.", Tone: "deep", NeedT: 6, DO: 2, DT: 1, Thread: "promise", Opens: "closeness", Closes: "intensity"},
		}
	case 3:
		return []Door{
			{ID: "calm", Title: "Quiet", Line: "Brings the heat down and lets you breathe.", Tone: "calm", DH: -3, DT: 1, Opens: "rest", Closes: "intensity"},
			{ID: "hold", Title: "Hold", Line: "Open if a thread is hanging. It tries to close it.", Tone: "hold", NeedThr: "ask", DH: -1, DT: 2, DO: 1, Opens: "talking", Closes: "intensity"},
		}
	default:
		return []Door{
			{ID: "talk", Title: "Say it", Line: "Open if a thread is hanging. One honest sentence each.", Tone: "talk", DH: -2, DT: 2, DO: 1, Opens: "honesty", Closes: "silence"},
			{ID: "silence", Title: "Silence", Line: "Lets the night close quietly, without talking.", Tone: "silent", DT: 1, Opens: "silence", Closes: "honesty"},
		}
	}
}

// nightChapters: ليلة كاملة ٥ فصول، وليلة قصيرة ٣ (نفس الخريطة، الفصل الوسطاني بيتشال).
func nightChapters(length string) []int {
	if length == "short" {
		return []int{0, 2, 4}
	}
	return []int{0, 1, 2, 3, 4}
}

func (s *State) chapterAt() int {
	ch := nightChapters(s.Length)
	if s.ChapterIdx < 0 || s.ChapterIdx >= len(ch) {
		return 0
	}
	return ch[s.ChapterIdx]
}

func (s *State) chapterTitle() string {
	return chapterNames[s.chapterAt()]
}

// startNight: بعد الكشف، بنبدأ من أول فصل.
func (s *State) startNight() {
	if s.Shape != "" {
		s.startShape()
		return
	}
	s.Phase = PhMap
	s.ChapterIdx = 0
	s.Doors = s.doorsFor(s.chapterAt())
	s.DoorID = ""
	s.Pick = nil
	s.Round = 0
}

func (s *State) openDoor(id string) error {
	var d *Door
	for i := range s.Doors {
		if s.Doors[i].ID == id {
			d = &s.Doors[i]
		}
	}
	if d == nil {
		return errors.New("that door is not open right now")
	}
	s.DoorID = d.ID
	s.Trust = clamp10(s.Trust + d.DT)
	s.Heat = clamp10(s.Heat + d.DH)
	s.Open = clamp10(s.Open + d.DO)
	if d.Thread != "" && !s.hasThread(d.Thread) {
		s.Threads = append(s.Threads, Thread{ID: d.Thread, Label: threadLabel(d.Thread), From: s.chapterTitle()})
		s.PendingThread = d.Thread
	}
	s.Phase = PhCard
	s.dealDoor(d)
	return nil
}

func castTitle(list []cards.Cast, id string) (string, bool) {
	for _, c := range list {
		if c.ID == id {
			return c.Title, true
		}
	}
	return "", false
}

func clamp10(v int) int {
	if v < 0 {
		return 0
	}
	if v > 12 {
		return 12
	}
	return v
}

// dealDoor: كارت واحد للباب، من كروت الفصل ده، وبعدها أي كارت مناسب.
func (s *State) dealDoor(d *Door) {
	ch := s.chapterAt()
	pick := func(filter func(cards.Card) bool) *cards.Card {
		for i := range s.Cards {
			if filter(s.Cards[i]) {
				c := s.Cards[i]
				return &c
			}
		}
		return nil
	}
	c := pick(func(c cards.Card) bool { return c.Chapter == ch && c.Tone == d.Tone })
	if c == nil {
		c = pick(func(c cards.Card) bool { return c.Chapter == ch })
	}
	if c == nil {
		c = pick(func(c cards.Card) bool { return c.Chapter < 0 })
	}
	if c == nil {
		c = pick(func(c cards.Card) bool { return true })
	}
	if c == nil {
		c = s.fromCatalogue(d, ch)
	}
	if c != nil {
		s.UsedCards = append(s.UsedCards, c.ID)
		s.Played = append(s.Played, c.ID)
	}
	s.Pick = c
}

// availableThemes: الثيمات اللي لسه ما اتلعبوش.
func (s *State) availableThemes() []Theme {
	used := map[string]bool{}
	for _, id := range s.UsedThemes {
		used[id] = true
	}
	out := make([]Theme, 0, len(Themes))
	for _, t := range Themes {
		if !used[t.ID] {
			out = append(out, t)
		}
	}
	return out
}

func (s *State) themeTones() []string {
	if t, ok := ThemeByID(s.ThemeID); ok {
		return t.Tones
	}
	return nil
}

func (s *State) CatAll() bool {
	for _, it := range cards.Catalogue {
		if !s.Cat[it.ID] {
			return false
		}
	}
	return len(cards.Catalogue) > 0
}

func (s *State) allowedID(id string) bool {
	if s.Mem == nil {
		return true
	}
	return s.Mem.allowed(id)
}

func (s *State) weightID(id string) int {
	if s.Mem == nil {
		return 0
	}
	return s.Mem.weight(id)
}

func (s *State) cardUsed(id string) bool {
	for _, u := range s.UsedCards {
		if u == id {
			return true
		}
	}
	return false
}

// fromCatalogue: كارت من المكتبة اللي علّم عليها، بنفس فصل الباب.
func (s *State) fromCatalogue(d *Door, ch int) *cards.Card {
	tones := s.themeTones()
	inTheme := func(tone string) bool {
		for _, t := range tones {
			if t == tone {
				return true
			}
		}
		return false
	}
	tryQ := func() *cards.Card {
		for _, q := range cards.Questions {
			if !s.Cat["q:"+q.Group] && !s.CatAll() {
				continue
			}
			if s.cardUsed("qq-"+q.ID) || !s.allowedID("qq-"+q.ID) {
				continue
			}
			id := "qq-" + q.ID
			card := cards.Card{ID: id, Text: q.Text, Type: "q", Level: q.Level, Chapter: q.Chapter, Tone: q.Tone, By: "cat", Title: TitleOf(q.Text), Cmd: cmdOf(q.Text), Shot: shotOf(id), Kink: q.Kink}
			card.Vec = deriveVec(card)
			return &card
		}
		return nil
	}
	if c := tryQ(); c != nil {
		return c
	}
	try := func(sameTone, sameChapter bool) *cards.Card {
		for _, it := range cards.Catalogue {
			if !s.Cat[it.ID] {
				continue
			}
			if s.cardUsed("cat-"+it.ID) || !s.allowedID("cat-"+it.ID) {
				continue
			}
			if sameChapter && it.Chapter != ch {
				continue
			}
			if sameTone && it.Tone != d.Tone {
				continue
			}
			id := "cat-" + it.ID
			card := cards.Card{ID: id, Text: it.Text, Type: it.Type, Level: it.Level, Chapter: it.Chapter, Tone: it.Tone, By: "cat", Title: TitleOf(it.Text), Cmd: cmdOf(it.Text), Shot: shotOf(id), Kink: it.Kink}
			card.Vec = deriveVec(card)
			return &card
		}
		return nil
	}
	if c := try(true, true); c != nil {
		return c
	}
	if c := try(false, true); c != nil {
		return c
	}
	if c := try(false, false); c != nil {
		return c
	}
	// لو خلصت المكتبة، بنفضى الذاكرة ونبدأ من الأول.
	s.UsedCards = nil
	for _, it := range cards.Catalogue {
		if s.Cat[it.ID] && inTheme(it.Tone) {
			id := "cat-" + it.ID
			card := cards.Card{ID: id, Text: it.Text, Type: it.Type, Level: it.Level, Chapter: it.Chapter, Tone: it.Tone, By: "cat", Title: TitleOf(it.Text), Cmd: cmdOf(it.Text), Shot: shotOf(id), Kink: it.Kink}
			card.Vec = deriveVec(card)
			return &card
		}
	}
	return nil
}

// closeThread: قرار الخيط.
func (s *State) closeThread(id string, close bool) error {
	if close {
		out := make([]Thread, 0, len(s.Threads))
		found := false
		for _, t := range s.Threads {
			if t.ID == id {
				found = true
				s.Closed = append(s.Closed, t)
				continue
			}
			out = append(out, t)
		}
		if !found {
			return errors.New("No thread by that name")
		}
		s.Threads = out
		s.Trust = clamp10(s.Trust + 1)
	}
	s.PendingThread = ""
	s.nextChapter()
	return nil
}

// afterVerdict: بعد ما القرار يتاخد، بنشوف فيه خيط لازم يتقفل، وإلا الفصل اللي بعده.
func (s *State) afterVerdict(done bool) {
	if done {
		s.Trust = clamp10(s.Trust + 1)
		s.Heat = clamp10(s.Heat + 1)
		if s.Mem != nil && s.Pick != nil {
			s.Mem.note(s.Pick.ID, true, true, false)
		}
	} else {
		if s.Mem != nil && s.Pick != nil {
			s.Mem.skip(s.Pick.ID)
		}
		s.Heat = clamp10(s.Heat - 1)
		if !s.hasThread("skip") {
			s.Threads = append(s.Threads, Thread{ID: "skip", Label: threadLabel("skip"), From: s.chapterTitle()})
		}
		s.Open = clamp10(s.Open - 1)
	}
	s.Round++
	if s.Pick != nil {
		s.LastCard = s.Pick.ID
	}
	if s.Shape != "" {
		if !done && s.Shape == "trade" {
			s.Refusal = true
		}
		s.PendingThread = ""
		s.nextBeat()
		return
	}
	if s.PendingThread != "" {
		s.Phase = PhThread
		return
	}
	s.nextChapter()
}

func (s *State) nextChapter() {
	s.ChapterIdx++
	if s.ChapterIdx >= len(nightChapters(s.Length)) {
		s.finish()
		return
	}
	s.Phase = PhMap
	s.DoorID = ""
	s.Pick = nil
	s.Doors = s.doorsFor(s.chapterAt())
}

// finish: النهاية بتتحدد من الليلة كلها.
func (s *State) finish() {
	s.Phase = PhEnd
	open := len(s.Threads)
	switch {
	case open >= 2 && s.Trust <= 4:
		s.Ending = "broke"
	case s.Open >= 7 && s.Trust >= 6:
		s.Ending = "near"
	case s.Heat >= 7 && s.Trust < 6:
		s.Ending = "fire"
	default:
		s.Ending = "passed"
	}
	s.Winner = ""
}

func endingTitle(id string) string {
	switch id {
	case "near":
		return "The night you came closer"
	case "fire":
		return "The night that burned"
	case "broke":
		return "The night that broke"
	default:
		return "The night that just passed"
	}
}

func endingLine(id string) string {
	switch id {
	case "near":
		return "You said things you do not usually say, and you ended the night closer than you started."
	case "fire":
		return "It was fire, but something kept knocking and nobody said it out loud."
	case "broke":
		return "Something landed wrong, and something stayed open. It needs one honest sentence."
	default:
		return "You played and it ended, but a door stayed open and nobody walked through it."
	}
}

// countersLine: سطر واحد بالعربي بدل المؤشرات.
func (s *State) countersLine() string {
	word := func(v int, low, mid string) string {
		switch {
		case v <= 4:
			return low
		case v <= 8:
			return mid
		default:
			return "high"
		}
	}
	line := ""
	if s.ThemeName != "" {
		line = "Place: " + s.ThemeName
		if bh, ok := castTitle(cards.Bodies, s.BodyHost); ok {
			line += " · he is " + bh
		}
		if nh, ok := castTitle(cards.Nationalities, s.NatHost); ok {
			line += " · " + nh
		}
		line += " — "
	}
	line += "Trust " + word(s.Trust, "low", "steady") + " · Heat " + word(s.Heat, "low", "warm") + " · Talking " + word(s.Open, "shut", "opening")
	if len(s.Threads) > 0 {
		labels := make([]string, 0, len(s.Threads))
		for _, t := range s.Threads {
			labels = append(labels, t.Label)
		}
		line += " · open threads: " + strings.Join(labels, ", ")
	}
	return line
}

// ApplyNight: المسار الجديد. بيرجع true لو الأمر اتعالج هنا.
func (s *State) ApplyNight(actor string, a Action) (bool, error) {
	switch a.Kind {
	case "startbeat":
		leader := a.As
		dice := false
		if leader != "host" && leader != "guest" {
			dice = true
			if int(time.Now().UnixNano())%2 == 0 {
				leader = "host"
			} else {
				leader = "guest"
			}
		}
		s.StartBeatNight(leader)
		s.LeadDice = dice
		return true, nil
	case "beat":
		switch a.ID {
		case "deal":
			var kind, scene, place string
			if len(a.Choices) > 0 {
				kind = a.Choices[0]
			}
			if len(a.Choices) > 1 {
				scene = a.Choices[1]
			}
			if len(a.Choices) > 2 {
				place = a.Choices[2]
			}
			s.DealBeat(kind, scene, place)
			return true, nil
		case "open":
			if s.Phase == PhReveal {
				s.Phase = PhOpen
			}
			return true, nil
		case "done":
			s.BeatVerdict(true)
			return true, nil
		case "skip":
			s.BeatVerdict(false)
			return true, nil
		}
		return true, nil
	case "length":
		if s.Length != "" {
			return true, errors.New("The length is already set")
		}
		if a.ID != "short" && a.ID != "full" {
			return true, errors.New("Pick a short night or a full one")
		}
		s.Length = a.ID
		s.Phase = "theme"
		if s.Auto["theme"] {
			if _, err := s.ApplyNight(actor, Action{Kind: "theme", ID: "random"}); err != nil {
				return true, err
			}
			if s.Auto["lead"] {
				s.Intent["host"] = "chance"
				s.Intent["guest"] = "chance"
				s.resolveIntents()
			}
		}
		return true, nil
	case "door":
		if s.Phase != PhMap {
			return true, errors.New("Not time for a door")
		}
		return true, s.openDoor(a.ID)
	case "newnight":
		s.Phase = PhLead
		s.Pick = nil
		s.Doors = nil
		s.Shape, s.ShapeTitle, s.ShapeLine = "", "", ""
		s.Stopped = false
		s.StopNote = ""
		s.Beat = 0
		s.Round = 0
		s.Types = nil
		s.Scene = nil
		s.Master = ""
		return true, nil
	case "stop":
		if s.Shape == "" {
			return true, nil
		}
		s.stopNight()
		return true, nil
	case "verdict":
		if s.Phase != PhCard || s.Pick == nil {
			return true, errors.New("No card")
		}
		if actor != s.Master {
			return true, errors.New("Only the leader decides")
		}
		s.afterVerdict(a.Done)
		return true, nil
	case "thread":
		if s.Phase != PhThread {
			return true, errors.New("No thread right now")
		}
		closeIt := a.ID == "close"
		tid := ""
		if len(s.Threads) > 0 {
			tid = s.Threads[len(s.Threads)-1].ID
		}
		return true, s.closeThread(tid, closeIt)
	case "threadnew":
		if s.Phase != PhThread {
			return true, errors.New("No thread right now")
		}
		label := strings.TrimSpace(a.Name)
		if label == "" {
			return true, errors.New("Write the thread")
		}
		s.Threads = append(s.Threads, Thread{ID: "own-" + NewID(), Label: label, Custom: true, From: s.chapterTitle()})
		s.PendingThread = ""
		s.nextChapter()
		return true, nil
	case "lead":
		if s.Phase != PhLead {
			return true, nil
		}
		switch a.ID {
		case "host", "guest":
			s.Master = a.ID
		case "dice":
			if int(time.Now().UnixNano())%2 == 0 {
				s.Master = "host"
			} else {
				s.Master = "guest"
			}
		default:
			return true, errors.New("Pick who leads")
		}
		s.dealNight()
		return true, nil
	case "type":
		if s.Phase != PhTypes {
			return true, nil
		}
		if a.ID == "dice" {
			n := 1 + int(time.Now().UnixNano()%2)
			s.Types = nil
			start := int(time.Now().UnixNano()) % len(cards.Types)
			for i := 0; i < n; i++ {
				s.Types = append(s.Types, cards.Types[(start+i*7)%len(cards.Types)].ID)
			}
			return true, nil
		}
		if _, ok := cards.TypeByID(a.ID); !ok {
			return true, errors.New("That type does not exist")
		}
		out := s.Types[:0]
		found := false
		for _, id := range s.Types {
			if id == a.ID {
				found = true
				continue
			}
			out = append(out, id)
		}
		if !found && a.Done {
			out = append(out, a.ID)
		}
		s.Types = out
		return true, nil
	case "starttypes":
		if s.Phase != PhTypes {
			return true, nil
		}
		avail := s.availableThemes()
		if len(avail) == 0 {
			s.UsedThemes = nil
			avail = s.availableThemes()
		}
		if len(avail) > 0 {
			t := avail[int(time.Now().UnixNano())%len(avail)]
			s.ThemeID, s.ThemeName = t.ID, t.Title
			s.UsedThemes = append(s.UsedThemes, t.ID)
		}
		s.dealShape()
		if sh, ok := s.shapeDef(); ok {
			s.ShapeTitle, s.ShapeLine = sh.Title, sh.Line
		}
		s.startShape()
		return true, nil
	case "shape":
		if a.ID == "dice" {
			avail := shapesLib
			sh := avail[int(time.Now().UnixNano())%len(avail)]
			s.Shape, s.ShapeTitle, s.ShapeLine = sh.ID, sh.Title, sh.Line
		} else {
			sh, ok := shapeByID(a.ID)
			if !ok {
				return true, errors.New("Pick a kind of night")
			}
			s.Shape, s.ShapeTitle, s.ShapeLine = sh.ID, sh.Title, sh.Line
		}
		s.UsedShapes = append(s.UsedShapes, s.Shape)
		s.Beat = 0
		s.Phase = PhLimit
		return true, nil
	case "limit":
		if s.Off == nil {
			s.Off = map[string]bool{}
		}
		s.Off[a.ID] = a.Done
		return true, nil
	case "start":
		if s.Shape == "" {
			return true, errors.New("Pick a kind of night first")
		}
		s.startShape()
		return true, nil
	case "theme":
		if a.ID == "random" {
			avail := s.availableThemes()
			if len(avail) == 0 {
				s.UsedThemes = nil
				avail = s.availableThemes()
			}
			if len(avail) == 0 {
				return true, errors.New("No themes left")
			}
			s.ThemeID = avail[int(time.Now().UnixNano())%len(avail)].ID
		} else {
			if _, ok := ThemeByID(a.ID); !ok {
				return true, errors.New("That theme does not exist")
			}
			s.ThemeID = a.ID
		}
		s.UsedThemes = append(s.UsedThemes, s.ThemeID)
		if sh, ok := ThemeByID(s.ThemeID); ok {
			s.ThemeName = sh.Title
		}
		s.Phase = PhShape
		return true, nil
	case "pos":
		if s.Pos == nil {
			s.Pos = map[string]bool{}
		}
		if _, ok := cards.PositionByID(a.ID); !ok {
			return true, errors.New("That position is not on the list")
		}
		s.Pos[a.ID] = a.Done
		return true, nil
	case "posall":
		s.Pos = map[string]bool{}
		if a.ID != "none" {
			for _, p := range cards.Positions {
				s.Pos[p.ID] = true
			}
		}
		return true, nil
	case "auto":
		if s.Auto == nil {
			s.Auto = map[string]bool{}
		}
		s.Auto[a.Name] = a.Done
		return true, nil
	case "cast":
		if s.Length == "" {
			return true, errors.New("Choose the length first")
		}
		which := a.Name
		switch which {
		case "bodyHost":
			s.BodyHost = a.ID
		case "bodyGuest":
			s.BodyGuest = a.ID
		case "natHost":
			s.NatHost = a.ID
		case "natGuest":
			s.NatGuest = a.ID
		}
		return true, nil
	case "randomnight":
		// زر واحد: مكان + أجسام + جنسيات + القائد.
		if s.Length == "" {
			s.Length = "short"
		}
		avail := s.availableThemes()
		if len(avail) == 0 {
			s.UsedThemes = nil
			avail = s.availableThemes()
		}
		if len(avail) > 0 {
			s.ThemeID = avail[int(time.Now().UnixNano())%len(avail)].ID
			s.UsedThemes = append(s.UsedThemes, s.ThemeID)
		}
		n := time.Now().UnixNano()
		s.BodyHost = cards.PickCast(cards.Bodies, n).ID
		s.BodyGuest = cards.PickCast(cards.Bodies, n/7+3).ID
		s.NatHost = cards.PickCast(cards.Nationalities, n/11+5).ID
		s.NatGuest = cards.PickCast(cards.Nationalities, n/13+9).ID
		s.Intent["host"] = "chance"
		s.Intent["guest"] = "chance"
		s.resolveIntents()
		return true, nil
	case "cat":
		if s.Cat == nil {
			s.Cat = map[string]bool{}
		}
		if _, ok := cards.ItemByID(a.ID); !ok {
			return true, errors.New("That item is not in the library")
		}
		s.Cat[a.ID] = a.Done
		return true, nil
	case "catall":
		s.Cat = map[string]bool{}
		if a.ID != "none" {
			for _, it := range cards.Catalogue {
				s.Cat[it.ID] = true
			}
		}
		return true, nil
	case "mark":
		if s.Marks == nil {
			s.Marks = map[string]int{}
		}
		s.Marks[a.ID] = a.Target
		return true, nil
	case "afterdone":
		if s.Phase != PhAfter {
			return true, errors.New("Not now")
		}
		s.Phase = PhEnd
		return true, nil
	case "next":
		if s.Phase == PhMap {
			// كمّل من غير قرار باب (نادرًا)
			s.nextChapter()
		}
		return true, nil
	case "reset":
		return false, nil
	}
	return false, nil
}

// Refresh: الحقول اللي الواجهة بتقراها (عنوان الفصل، سطر العدّادات، النهاية).
func (s *State) Refresh() {
	s.ChapterTitle = s.chapterTitle()
	s.Counters = s.countersLine()
	if t, ok := ThemeByID(s.ThemeID); ok {
		s.ThemeName = t.Title
	}
	s.EndingTitle = endingTitle(s.Ending)
	s.EndingLine = endingLine(s.Ending)
}

var _ = time.Now
