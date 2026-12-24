package server

import (
	"crave/internal/cards"
	"crave/internal/game"
	"fmt"
	"time"
)

// runDirectTest: غرفتين حقيقيتين بيتكلموا على شبكة حقيقية (HTTP + SSE)، من غير أي خدمة في النص.
func RunDirectTest() int {
	fails := 0
	check := func(name string, ok bool) {
		if ok {
			fmt.Println("PASS", name)
		} else {
			fmt.Println("FAIL", name)
			fails++
		}
	}
	host := NewApp("")
	code, addr, err := host.StartServer("M", "127.0.0.1:0")
	check("server mode starts", err == nil && code != "" && addr != "")
	if err != nil {
		fmt.Println("DIRECT SELFTEST FAIL", fails)
		return 1
	}
	fmt.Println("direct room:", code, "at", addr)
	guest := NewApp("")
	check("guest joins directly", guest.JoinDirect("http://"+addr, code, "S") == nil)
	check("both connected", waitFor("connect", 20*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		return guest.Status == "Connected"
	}))
	host.Act(game.Action{Kind: "cards", Cards: []cards.Card{
		{Text: "q host", Type: "q", Level: 0},
		{Text: "c host", Type: "c", Level: 0},
		{Text: "a host", Type: "a", Level: 0},
	}})
	time.Sleep(1500 * time.Millisecond)
	guest.Act(game.Action{Kind: "cards", Cards: []cards.Card{{Text: "a guest", Type: "a", Level: 0}}})
	check("cards synced both ways", waitFor("cards", 20*time.Second, func() bool {
		host.mu.Lock()
		hc := len(host.State.Cards)
		host.mu.Unlock()
		guest.mu.Lock()
		gc := 0
		if guest.State != nil {
			gc = len(guest.State.Cards)
		}
		guest.mu.Unlock()
		return hc >= 4 && gc >= 4
	}))
	time.Sleep(1200 * time.Millisecond)
	host.Act(game.Action{Kind: "roll"})
	check("dice synced", waitFor("roll", 20*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		return guest.State != nil && guest.State.Rolled
	}))
	host.mu.Lock()
	master := host.State.Master
	offer := append([]cards.Card(nil), host.State.Offer...)
	host.mu.Unlock()
	if len(offer) > 0 {
		actor := host
		watcher := guest
		if master == "guest" {
			actor = guest
			watcher = host
		}
		time.Sleep(1200 * time.Millisecond)
		actor.Act(game.Action{Kind: "pick", ID: offer[0].ID})
		check("pick synced", waitFor("pick", 20*time.Second, func() bool {
			watcher.mu.Lock()
			defer watcher.mu.Unlock()
			return watcher.State.Phase == game.PhaseCard
		}))
		time.Sleep(1200 * time.Millisecond)
		actor.Act(game.Action{Kind: "verdict", Done: true})
		check("point synced", waitFor("points", 20*time.Second, func() bool {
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
	spy.JoinDirect("http://"+addr, "ZZZZZZ", "spy")
	time.Sleep(3 * time.Second)
	spy.mu.Lock()
	spyCards := 0
	if spy.State != nil {
		spyCards = len(spy.State.Cards)
	}
	spy.mu.Unlock()
	check("wrong code sees nothing", spyCards == 0)
	if fails == 0 {
		fmt.Println("DIRECT SELFTEST PASS")
		return 0
	}
	fmt.Println("DIRECT SELFTEST FAIL", fails)
	return 1
}
