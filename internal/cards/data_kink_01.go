package cards

// KinkCards is a second, larger card set keyed by play type, with scene tags on
// every card. It is not wired into the dealer yet: the live library is Catalogue
// plus Questions. It is kept here because it is the set the next version will
// deal from once the scene tags are finished, and it is already reviewed.

// kink_cards.go: كروت لكل نوع، متكتّبة على متغيّرات المشهد.

type KinkCard struct {
	Text  string
	Type  string
	Level int
	Kink  string
	Tags  []string
}

var KinkCards = map[string][]KinkCard{
	"bondage": {
		{"Put your hands behind your back and keep them there while I walk around you.", "a", 1, "bondage", []string{"hands-behind", "standing"}},
		{"Kneel, hands behind, and look at me while I decide what happens next.", "a", 1, "bondage", []string{"hands-behind", "kneeling", "can-see"}},
		{"Hands overhead. Do not bring them down until I say your name.", "a", 2, "bondage", []string{"hands-overhead", "timed"}},
		{"Sit on the floor with your back to me and your hands behind. I will be right here.", "a", 1, "bondage", []string{"hands-behind", "watched"}},
		{"You are blindfolded tonight. Everything you get, you get without seeing it coming.", "a", 2, "bondage", []string{"cannot-see"}},
		{"Lie face down and do not turn over. I want to watch your back while I talk to you.", "a", 1, "bondage", []string{"face-down", "talking"}},
		{"Stand with your hands spread against the wall and your feet apart.", "a", 1, "bondage", []string{"hands-spread", "standing"}},
		{"I am going to leave the room for two minutes. Do not move, and do not make a sound.", "a", 2, "bondage", []string{"alone", "timed"}},
		{"Count out loud while I touch you everywhere except there. Do not lose count.", "a", 2, "bondage", []string{"counting", "teased"}},
		{"Ask me twice before I let your hands go. Both times, properly.", "q", 2, "bondage", []string{"asking", "hands-behind"}},
		{"Tell me what you want me to do while you cannot move. Say it clearly.", "q", 2, "bondage", []string{"cannot-see", "talking"}},
		{"What is harder for you: not being able to move, or not being able to see?", "q", 1, "bondage", []string{"cannot-see"}},
		{"How long do you think you could stay like this before you asked me to stop?", "q", 1, "bondage", []string{"timed"}},
		{"Say the position you want to be left in, and I will decide if you get it.", "q", 1, "bondage", []string{"asking"}},
		{"Do you want me to stay in the room, or leave you alone for a while?", "q", 1, "bondage", []string{"alone"}},
		{"Which is worse for you: being watched while you cannot move, or being left with the door shut?", "q", 2, "bondage", []string{"watched", "alone"}},
		{"Untie me slowly, then do not let go of me for a minute.", "a", 1, "bondage", []string{"quiet-end", "aftercare"}},
		{"When you let me go, I want to be taken straight away, no pause.", "a", 2, "bondage", []string{"hard-end"}},
		{"Leave me tied and finish yourself in front of me. Do not touch me at all.", "a", 2, "bondage", []string{"watched", "hard-end"}},
		{"Tie me however you want tonight, and do not tell me the plan first.", "a", 2, "bondage", []string{"open-ended"}},
	},
}

func init() { loadKinkCards() }

func loadKinkCards() {
	n := 0
	for kink, list := range KinkCards {
		for i, k := range list {
			id := "kk-" + kink + "-" + itoaSmall(i)
			exists := false
			for _, it := range Catalogue {
				if it.ID == id {
					exists = true
					break
				}
			}
			if exists {
				continue
			}
			Catalogue = append(Catalogue, CatItem{
				ID: id, Group: kink, Text: k.Text, Type: k.Type,
				Level: k.Level, Kink: kink, Tags: k.Tags,
			})
			n++
		}
	}
	_ = n
}

func itoaSmall(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}
