package server

import (
	"crave/internal/cards"
	"crave/internal/game"
	"fmt"
	"os"
	"time"
)

// runRelayTest: غرفتين حقيقيتين عبر الخدمات العامة، بإيقاع واقعي (مش سريع).
func RunRelayTest() int {
	fails := 0
	check := func(name string, ok bool) {
		if ok {
			fmt.Println("PASS", name)
		} else {
			fmt.Println("FAIL", name)
			fails++
		}
	}
	wait := func(name string, d time.Duration, f func() bool) bool {
		deadline := time.Now().Add(d)
		for time.Now().Before(deadline) {
			if f() {
				return true
			}
			time.Sleep(300 * time.Millisecond)
		}
		fmt.Println("FAIL timeout:", name)
		return false
	}
	fresh := func() *App {
		if d, err := os.MkdirTemp("", "crave-relay"); err == nil {
			os.Setenv("HOME", d)
		}
		return NewApp("")
	}
	host := fresh()
	code, err := host.CreateRoom("M")
	check("relay room created", err == nil && code != "")
	if err != nil {
		fmt.Println("RELAY FAIL")
		return 1
	}
	fmt.Println("relay room:", code)
	time.Sleep(6 * time.Second) // وقت طبيعي زي ما الاتنين بيفتحوا البرنامج
	guest := fresh()
	check("guest joined relay room", guest.JoinRoom(code, "S") == nil)
	check("guest connected", wait("connect", 40*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		return guest.Status == "Connected"
	}))
	time.Sleep(4 * time.Second)
	host.Act(game.Action{Kind: "cards", Cards: []cards.Card{
		{Text: "q host", Type: "q", Level: 0},
		{Text: "c host", Type: "c", Level: 0},
		{Text: "a host", Type: "a", Level: 0},
	}})
	time.Sleep(5 * time.Second)
	guest.Act(game.Action{Kind: "cards", Cards: []cards.Card{{Text: "a guest", Type: "a", Level: 0}}})
	check("cards both ways", wait("cards", 40*time.Second, func() bool {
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
	time.Sleep(4 * time.Second)
	host.Act(game.Action{Kind: "intent", ID: "lead"})
	time.Sleep(3 * time.Second)
	guest.Act(game.Action{Kind: "intent", ID: "serve"})
	check("intent reveal reached guest", wait("intent", 30*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		return guest.State != nil && guest.State.Rolled && guest.State.Master == "host"
	}))
	time.Sleep(3 * time.Second)
	host.mu.Lock()
	offer := append([]cards.Card(nil), host.State.Offer...)
	host.mu.Unlock()
	if len(offer) > 0 {
		host.Act(game.Action{Kind: "pick", ID: offer[0].ID})
		check("pick reached guest", wait("pick", 30*time.Second, func() bool {
			guest.mu.Lock()
			defer guest.mu.Unlock()
			return guest.State != nil && guest.State.Phase == game.PhaseCard
		}))
		time.Sleep(4 * time.Second)
		host.Act(game.Action{Kind: "verdict", Done: true})
		check("point reached guest", wait("points", 30*time.Second, func() bool {
			guest.mu.Lock()
			defer guest.mu.Unlock()
			return guest.State != nil && guest.State.Points["host"] >= 1
		}))
	}
	// الليلة الجديدة عبر الغرفة
	host.Act(game.Action{Kind: "startbeat", As: "host"})
	check("beat night started on guest", wait("beat start", 30*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		return guest.State != nil && guest.State.Phase == game.PhTurn && guest.State.Rung == 1
	}))
	time.Sleep(2 * time.Second)
	host.Act(game.Action{Kind: "beat", ID: "deal", Choices: []string{"", "", ""}})
	var title string
	check("beat card reached guest", wait("beat deal", 30*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		if guest.State != nil && guest.State.Phase == game.PhReveal && guest.State.BeatCard != nil {
			title = guest.State.BeatCard.Title
			return title != ""
		}
		return false
	}))
	time.Sleep(2 * time.Second)
	host.Act(game.Action{Kind: "beat", ID: "open"})
	check("the same card, open, on the guest", wait("beat open", 30*time.Second, func() bool {
		guest.mu.Lock()
		defer guest.mu.Unlock()
		return guest.State != nil && guest.State.Phase == game.PhOpen &&
			guest.State.BeatCard != nil && guest.State.BeatCard.Title == title
	}))
	time.Sleep(2 * time.Second)
	guest.Act(game.Action{Kind: "beat", ID: "done"})
	check("the guest can close the card", wait("beat done", 30*time.Second, func() bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return host.State != nil && host.State.Phase == game.PhTurn && host.State.Rung == 2
	}))
	other := fresh()
	other.JoinRoom("ZZZZZZ", "X")
	time.Sleep(6 * time.Second)
	other.mu.Lock()
	leak := other.State
	other.mu.Unlock()
	check("wrong code sees nothing", leak == nil || len(leak.Cards) == 0)
	fmt.Println("---")
	if fails == 0 {
		fmt.Println("RELAY TEST PASS")
		return 0
	}
	fmt.Println("RELAY TEST FAIL", fails)
	return 1
}
