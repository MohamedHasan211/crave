package server

import (
	"crave/internal/cards"
	"crave/internal/game"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

func waitFor(what string, d time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(120 * time.Millisecond)
	}
	fmt.Println("FAIL timeout:", what)
	return false
}

func RunSelfTest() int {
	fails := 0
	check := func(name string, ok bool) {
		if ok {
			fmt.Println("PASS", name)
		} else {
			fmt.Println("FAIL", name)
			fails++
		}
	}

	k1 := keyFromCode("ABC234")
	k2 := keyFromCode("abc-234")
	k3 := keyFromCode("XYZ999")
	check("same code same key", string(k1) == string(k2))
	check("game.Other code game.Other key", string(k1) != string(k3))
	ct, err := seal(k1, deflate([]byte(`{"secret":"private words"}`)))
	check("encrypt works", err == nil && len(ct) > 20)
	back, err2 := openSealed(k1, ct)
	if err2 == nil {
		back, err2 = inflate(back)
	}
	check("decrypt roundtrip", err2 == nil && strings.Contains(string(back), "private words"))
	_, err3 := openSealed(k3, ct)
	check("wrong code cannot open", err3 != nil)

	var wireMu sync.Mutex
	var wire []string
	postObserver = func(b string) {
		wireMu.Lock()
		wire = append(wire, b)
		wireMu.Unlock()
	}
	cl := NewClient("TESTROOM", "host")
	cl.Send(map[string]any{"t": "act", "a": game.Action{Kind: "cards", Cards: []cards.Card{{Text: "TOPSECRETWORDS", Type: "a", Level: 2}}}})
	wireMu.Lock()
	leak := false
	for _, w := range wire {
		if strings.Contains(w, "TOPSECRETWORDS") || strings.Contains(w, "cards") {
			leak = true
		}
	}
	n := len(wire)
	wireMu.Unlock()
	check("message posted", n >= 1)
	check("no plaintext on the wire", !leak)
	postObserver = nil

	raw := make([]byte, 9000)
	rand.Read(raw)
	big := base64.StdEncoding.EncodeToString(raw)
	c2 := NewClient("TESTROOM2", "host")
	got := make(chan map[string]any, 4)
	c2.OnMessage = func(m map[string]any) { got <- m }
	sender := NewClient("TESTROOM2", "guest")
	var parts []string
	postObserver = func(b string) { parts = append(parts, b) }
	sender.Send(map[string]any{"t": "state", "s": big})
	postObserver = nil
	check("big message chunked", len(parts) > 1)
	for _, p := range parts {
		c2.HandleOne([]byte(p))
	}
	select {
	case m := <-got:
		check("big message reassembled", fmt.Sprint(m["s"]) == big)
	case <-time.After(3 * time.Second):
		check("big message reassembled", false)
	}

	st := game.NewState("M")
	st.Names["guest"] = "S"
	for i := 0; i < 4; i++ {
		st.Apply("host", game.Action{Kind: "cards", Cards: []cards.Card{{Text: fmt.Sprintf("q %d", i), Type: "q", Level: 0}}})
		st.Apply("guest", game.Action{Kind: "cards", Cards: []cards.Card{{Text: fmt.Sprintf("a %d", i), Type: "a", Level: 0}}})
	}
	check("cards added", len(st.Cards) == 8)
	st.Apply("host", game.Action{Kind: "cards", Cards: []cards.Card{{Text: "q 0", Type: "q", Level: 0}}})
	check("no duplicates", len(st.Cards) == 8)
	check("dice rolled", st.Apply("host", game.Action{Kind: "roll"}) == nil && st.Rolled && st.Master != "")
	check("master fixed for whole session", func() bool {
		m := st.Master
		if len(st.Offer) == 0 {
			return false
		}
		st.Apply(m, game.Action{Kind: "pick", ID: st.Offer[0].ID})
		st.Apply(m, game.Action{Kind: "verdict", Done: true})
		return st.Master == m
	}())
	check("non master cannot pick", st.Apply(game.Other(st.Master), game.Action{Kind: "pick", ID: "x"}) != nil)
	check("level is master only", st.Apply(game.Other(st.Master), game.Action{Kind: "level", Level: 2}) != nil)

	if os.Getenv("BEINA_NO_NET") == "1" {
		fmt.Println("(net part skipped)")
	} else {
		host := NewApp("")
		guest := NewApp("")
		code, err := host.CreateRoom("M")
		check("room created", err == nil && len(code) == 6)
		if err == nil {
			fmt.Println("room code:", code, "topic:", topicFor(code))
			check("guest joined", guest.JoinRoom(code, "S") == nil)
			check("both connected", waitFor("connect", 30*time.Second, func() bool {
				host.mu.Lock()
				hs := host.Status
				host.mu.Unlock()
				guest.mu.Lock()
				gs := guest.Status
				guest.mu.Unlock()
				return hs == "connected" || hs == "متصل" && gs == "متصل"
			}))
			host.Act(game.Action{Kind: "cards", Cards: []cards.Card{
				{Text: "q host", Type: "q", Level: 0},
				{Text: "c host", Type: "c", Level: 0},
				{Text: "a host", Type: "a", Level: 0},
			}})
			guest.Act(game.Action{Kind: "cards", Cards: []cards.Card{{Text: "a guest", Type: "a", Level: 0}}})
			check("cards synced to host", waitFor("cards sync", 25*time.Second, func() bool {
				host.mu.Lock()
				defer host.mu.Unlock()
				return len(host.State.Cards) >= 4
			}))
			check("guest sees same cards", waitFor("guest cards", 25*time.Second, func() bool {
				guest.mu.Lock()
				defer guest.mu.Unlock()
				return guest.State != nil && len(guest.State.Cards) >= 4
			}))
			host.Act(game.Action{Kind: "roll"})
			check("dice synced to guest", waitFor("roll sync", 25*time.Second, func() bool {
				guest.mu.Lock()
				defer guest.mu.Unlock()
				return guest.State != nil && guest.State.Rolled && guest.State.Master != ""
			}))
			host.mu.Lock()
			master := host.State.Master
			offer := append([]cards.Card(nil), host.State.Offer...)
			host.mu.Unlock()
			fmt.Println("master:", master, "offer:", len(offer))
			if len(offer) > 0 {
				actorApp := host
				watcher := guest
				if master == "guest" {
					actorApp = guest
					watcher = host
				}
				actorApp.Act(game.Action{Kind: "pick", ID: offer[0].ID})
				check("pick synced", waitFor("pick sync", 25*time.Second, func() bool {
					watcher.mu.Lock()
					defer watcher.mu.Unlock()
					return watcher.State.Phase == game.PhaseCard
				}))
				actorApp.Act(game.Action{Kind: "verdict", Done: true})
				check("point synced", waitFor("points sync", 25*time.Second, func() bool {
					host.mu.Lock()
					hp := host.State.Points[master]
					host.mu.Unlock()
					guest.mu.Lock()
					gp := guest.State.Points[master]
					guest.mu.Unlock()
					return hp == 1 && gp == 1
				}))
			}
			spy := NewApp("")
			spy.JoinRoom("ZZZZZZ", "spy")
			time.Sleep(6 * time.Second)
			spy.mu.Lock()
			spyCards := 0
			if spy.State != nil {
				spyCards = len(spy.State.Cards)
			}
			spy.mu.Unlock()
			check("wrong code sees nothing", spyCards == 0)
		}
	}
	// 7) وضع محلي كامل من غير نت
	loc := NewApp("")
	check("local mode starts", loc.StartLocal("M", "S") == nil)
	loc.Act(game.Action{Kind: "cards", As: "host", Cards: []cards.Card{
		{Text: "q local", Type: "q", Level: 0},
		{Text: "c local", Type: "c", Level: 0},
		{Text: "a local", Type: "a", Level: 0},
	}})
	check("local roll", loc.Act(game.Action{Kind: "roll"}) == nil && loc.State.Rolled)
	for i := 0; i < 3 && len(loc.State.Offer) > 0; i++ {
		m := loc.State.Master
		loc.Act(game.Action{Kind: "pick", ID: loc.State.Offer[0].ID})
		loc.Act(game.Action{Kind: "verdict", Done: true})
		_ = m
	}
	loc.mu.Lock()
	localPts := loc.State.Points[loc.State.Master]
	localMaster := loc.State.Master
	loc.mu.Unlock()
	check("local play gives points", localPts >= 1)
	check("local has no network client", loc.cl == nil)

	// 8) الاستكمال من الملف المحفوظ
	check("saved session exists", loc.HasSaved())
	res := NewApp("")
	code2, errR := res.ResumeLast()
	check("resume opens a new room with same game", errR == nil && len(code2) == 6)
	res.mu.Lock()
	resumedPts := res.State.Points[localMaster]
	resumedMaster := res.State.Master
	res.mu.Unlock()
	fmt.Println("DEBUG local master/points:", localMaster, localPts, "resumed:", resumedMaster, resumedPts)
	check("resume keeps points and master", resumedPts == localPts && resumedMaster == localMaster)

	// 9) لو النت قطع: بنكمّل على نفس الجهاز بنفس الحالة
	res.SwitchLocal()
	res.mu.Lock()
	swOK := res.Mode == "local" && res.State.Rolled && res.cl == nil
	res.mu.Unlock()
	check("switch to local keeps the game", swOK)

	// 10) قائمة بدائل للخدمة
	check("more than one relay available", len(relays) >= 2)

	// 11) الميكانيكا الجديدة: أفعال وعدّاد وسلم إجباري وكشف متدرج ولقطة
	m := game.NewState("M")
	m.Names["guest"] = "S"
	m.Apply("host", game.Action{Kind: "cards", Cards: []cards.Card{
		{Text: "كارت طويل شوية عشان العنوان يتقص ويتعرف", Type: "q", Level: 0},
		{Text: "اختيار قصير", Type: "c", Level: 0},
		{Text: "فعل قصير", Type: "a", Level: 0},
	}})
	hasTitle, hasShot := true, true
	for _, c := range m.Cards {
		if c.Title == "" {
			hasTitle = false
		}
		if c.Shot == "" {
			hasShot = false
		}
	}
	check("every card has a title", hasTitle)
	check("every card has a shot", hasShot)
	longTxt := "Kneel down right now and put your hands behind your back, then wait for my next word without saying a single thing tonight."
	check("title is shorter than long text", game.TitleOf(longTxt) != longTxt && game.TitleOf(longTxt) != "")
	m.Apply("host", game.Action{Kind: "roll"})
	check("theme picked", m.Theme != "")
	check("chapter starts at 0", m.Chapter == 0)
	master := m.Master
	sub := game.Other(master)
	check("master order raises bank", m.Apply(master, game.Action{Kind: "move", ID: "order"}) == nil && m.Bank == 1)
	check("sub obey raises sub bank", m.Apply(sub, game.Action{Kind: "move", ID: "obey"}) == nil && m.SubBank == 1)
	check("big request needs 2", m.Apply(sub, game.Action{Kind: "move", ID: "request"}) != nil)
	check("master cannot use sub moves", m.Apply(master, game.Action{Kind: "move", ID: "obey"}) != nil)
	check("sub cannot use master moves", m.Apply(sub, game.Action{Kind: "move", ID: "order"}) != nil)
	check("no manual level jump", m.Apply(master, game.Action{Kind: "level", Level: 2}) != nil)
	lv0 := m.Level
	for i := 0; i < 2; i++ {
		if len(m.Offer) > 0 {
			m.Apply(master, game.Action{Kind: "pick", ID: m.Offer[0].ID})
			m.Apply(master, game.Action{Kind: "verdict", Done: true})
		}
	}
	check("ladder promotes after two", m.Level == lv0+1)
	check("closing question saved", m.Apply(master, game.Action{Kind: "closeq", Name: "إيه اللي هيفضل في دماغك؟"}) == nil && m.ClosedQ != "")

	// 12) المؤقت: أمر بوقت، ورفض قبل الوقت، ونتيجة بعد الوقت
	t := game.NewState("M")
	t.Names["guest"] = "S"
	t.Apply("host", game.Action{Kind: "cards", Cards: []cards.Card{
		{Text: "q t", Type: "q", Level: 0}, {Text: "c t", Type: "c", Level: 0}, {Text: "a t", Type: "a", Level: 0},
	}})
	t.Apply("host", game.Action{Kind: "roll"})
	mt := t.Master
	check("order sets a deadline", t.Apply(mt, game.Action{Kind: "move", ID: "order", Target: 1}) == nil && t.Deadline > 0)
	check("cannot expire early", t.Apply(mt, game.Action{Kind: "expire"}) != nil)
	time.Sleep(1300 * time.Millisecond)
	check("expire after time works", t.Apply(mt, game.Action{Kind: "expire"}) == nil && t.Expired)

	// 13) المحرك التحليلي
	en := game.NewState("M")
	en.Names["guest"] = "S"
	en.Apply("host", game.Action{Kind: "cards", Cards: []cards.Card{
		{Text: "سؤال هادي عن يومنا", Type: "q", Level: 0},
		{Text: "سؤال صريح جريء", Type: "q", Level: 2},
		{Text: "فعل جريء", Type: "a", Level: 1},
		{Text: "فعل صريح", Type: "a", Level: 2},
		{Text: "اختيار خفيف", Type: "c", Level: 0},
	}})
	check("every card got a derived vector", func() bool {
		for _, c := range en.Cards {
			if c.Vec.Tension == 0 && c.Vec.Arousal == 0 {
				return false
			}
		}
		return true
	}())
	check("level 2 vector stronger than level 0", func() bool {
		var l0, l2 cards.Vars
		for _, c := range en.Cards {
			if c.Type == "q" && c.Level == 0 {
				l0 = c.Vec
			}
			if c.Type == "q" && c.Level == 2 {
				l2 = c.Vec
			}
		}
		return l2.Closeness > l0.Closeness && l2.Tension > l0.Tension
	}())
	cfg := game.DefaultCfg()
	check("tension curve rises then releases", game.TensionTarget(0.1, cfg) < game.TensionTarget(0.5, cfg) &&
		game.TensionTarget(0.5, cfg) < game.TensionTarget(0.85, cfg) && game.TensionTarget(1.0, cfg) < game.TensionTarget(0.85, cfg))
	en.Vars.Novelty = 40
	pick, why := en.EnginePick(en.OfferPool(), 0.3)
	check("novelty cap forces a familiar card", pick.Vec.Novelty <= 5 && why == "Novelty cap: familiar card")
	en.Vars.Novelty = 0
	en.Vars.Tension = 88
	en.HighTensionFor = 800
	pick, why = en.EnginePick(en.OfferPool(), 0.5)
	relBefore := en.Vars.Tension
	en.AfterCard(pick, true)
	check("long high tension releases", why == "Release after long tension" && en.Vars.Tension < relBefore-40)
	en.Refusals = 2
	en.HighTensionFor = 0
	pick, why = en.EnginePick(en.OfferPool(), 0.5)
	check("refusals go back to a familiar low card", pick.Vec.Tension <= 4 && pick.Vec.Novelty <= 5)
	en.Refusals = 0
	en.FlatArousal = 2
	pick, why = en.EnginePick(en.OfferPool(), 0.5)
	check("flat arousal switches axis to questions", pick.Type == "q" && why == "Axis switch: closeness over intensity")
	en.FlatArousal = 0
	before := en.Vars
	en.AfterCard(en.Cards[0], true)
	check("done raises the variables", en.Vars.Closeness > before.Closeness)
	afterDone := en.Vars.Tension
	en.AfterCard(en.Cards[0], false)
	check("skip lowers tension and counts refusals", en.Vars.Tension < afterDone && en.Refusals == 1)
	en.Cfg.SessionMinutes = 30
	en.StartedAt = time.Now().Unix() - 15*60
	check("config changes progress", en.Progress(time.Now().Unix()) > 0.4 && en.Progress(time.Now().Unix()) < 0.6)

	fmt.Println("---")
	if fails == 0 {
		fmt.Println("SELFTEST PASS")
		return 0
	}
	fmt.Println("SELFTEST FAIL", fails)
	return 1
}
