package cards

var kinkCards13 = map[string][]KinkCard{
	"photography": {
		{"One photo, and you show me before you keep it.", "a", 1, "photography", []string{"visible"}},
		{"Tell me how to stand and then take it.", "a", 1, "photography", []string{"standing", "talking"}},
		{"Record a minute and we watch it back together.", "a", 2, "photography", []string{"watched"}},
		{"Take it without my face.", "a", 1, "photography", []string{"visible"}},
		{"What do you want a photo of?", "q", 2, "photography", []string{"talking"}},
		{"What would you want to look at later?", "q", 1, "photography", []string{"talking"}},
		{"Hold it yourself and keep recording.", "a", 2, "photography", []string{"visible"}},
		{"Three photos, then delete two in front of me.", "a", 1, "photography", []string{"visible"}},
		{"Where should my hands be for it?", "q", 1, "photography", []string{"talking"}},
		{"Set it up so we are both in it.", "a", 2, "photography", []string{"visible"}},
		{"What would you want me to send you when you are away?", "q", 2, "photography", []string{"talking"}},
		{"Take one now and keep it for yourself.", "a", 2, "photography", []string{"visible"}},
		{"Move me into place. Do not ask.", "a", 2, "photography", []string{"visible"}},
		{"Film it and do not look at the screen.", "a", 2, "photography", []string{"watched"}},
		{"What have we never recorded that you want to?", "q", 2, "photography", []string{"talking"}},
		{"Delete everything at the end of the night.", "a", 1, "photography", []string{"aftercare"}},
		{"Take it in the mirror so we are both in the frame.", "a", 1, "photography", []string{"visible"}},
		{"How does it feel being looked at through that?", "q", 1, "photography", []string{"talking"}},
		{"Put it down and just watch me instead.", "a", 1, "photography", []string{"watched"}},
		{"Would you want to do that again?", "q", 1, "photography", []string{"aftercare"}},
	},
	"exhibition": {
		{"Open the window and leave it open.", "a", 2, "exhibition", []string{"risk"}},
		{"Stand on the balcony for a minute and come back in.", "a", 2, "exhibition", []string{"risk", "standing"}},
		{"Light on and curtains open.", "a", 1, "exhibition", []string{"visible"}},
		{"Take a photo of me and show it to me.", "a", 2, "exhibition", []string{"visible"}},
		{"What would you do if someone could see us?", "q", 2, "exhibition", []string{"talking"}},
		{"Being seen or being heard: which is worse?", "q", 1, "exhibition", []string{"talking"}},
		{"In the car, parked, and do not stop when a car goes by.", "a", 2, "exhibition", []string{"risk"}},
		{"Describe me as if you were telling someone else.", "a", 2, "exhibition", []string{"talking"}},
		{"Louder than you would normally be.", "a", 1, "exhibition", []string{"talking"}},
		{"At the window and do not step back.", "a", 2, "exhibition", []string{"standing", "visible"}},
		{"When did you last want to be caught?", "q", 1, "exhibition", []string{"talking"}},
		{"Take something off outside and bring it back.", "a", 2, "exhibition", []string{"risk"}},
		{"Leave the door unlocked tonight.", "a", 1, "exhibition", []string{"risk"}},
		{"Let me take one, then decide together whether we keep it.", "a", 2, "exhibition", []string{"visible"}},
		{"What would you want someone to see?", "q", 2, "exhibition", []string{"talking"}},
		{"Lights on and the door open a little.", "a", 1, "exhibition", []string{"risk", "visible"}},
		{"Say something you would only say if someone could hear.", "a", 2, "exhibition", []string{"talking"}},
		{"Stand outside the door for a minute before you come in.", "a", 1, "exhibition", []string{"alone"}},
		{"Did you want more of that?", "q", 1, "exhibition", []string{"aftercare"}},
		{"Choose somewhere outside and tell me what you would do there.", "q", 2, "exhibition", []string{"talking"}},
	},
	"threesome": {
		{"Who would you want in this room, and why?", "q", 2, "threesome", []string{"talking"}},
		{"Describe what the two of us would be doing to you.", "q", 2, "threesome", []string{"talking"}},
		{"What would you want to watch me do with someone else?", "q", 2, "threesome", []string{"talking"}},
		{"Talk me through it as if they were here.", "a", 2, "threesome", []string{"talking"}},
		{"What would you want them to say to you?", "q", 2, "threesome", []string{"talking"}},
		{"Would you watch, or be in the middle of it?", "q", 2, "threesome", []string{"talking"}},
		{"Describe the room and where everyone is.", "q", 2, "threesome", []string{"talking"}},
		{"Who would be in charge with three of us?", "q", 2, "threesome", []string{"talking"}},
		{"What would you want done to me while you watched?", "q", 2, "threesome", []string{"talking"}},
		{"What would you not want to happen? I will not say it again.", "q", 2, "threesome", []string{"talking"}},
		{"Keep talking about it and do not stop.", "a", 2, "threesome", []string{"talking"}},
		{"The version where you are watching.", "q", 2, "threesome", []string{"talking"}},
		{"The version where I am watching you.", "q", 2, "threesome", []string{"talking"}},
		{"Say their name once, then tell me how that felt.", "a", 2, "threesome", []string{"talking"}},
		{"What would we do afterwards, all three of us?", "q", 2, "threesome", []string{"aftercare"}},
		{"How would you want to be touched by two people at once?", "q", 2, "threesome", []string{"talking"}},
		{"What about it would you not want to be real?", "q", 2, "threesome", []string{"talking"}},
		{"Tell it as a story, from the start.", "a", 2, "threesome", []string{"talking"}},
		{"Would you want it again after tonight?", "q", 1, "threesome", []string{"aftercare"}},
		{"What should I be doing while you tell me that?", "q", 2, "threesome", []string{"talking"}},
	},
}

func init() { loadKinkCards13() }

func loadKinkCards13() {
	for kink, list := range kinkCards13 {
		for i, k := range list {
			id := "kk13-" + kink + "-" + itoaSmall(i)
			dup := false
			for _, it := range Catalogue {
				if it.ID == id {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			Catalogue = append(Catalogue, CatItem{ID: id, Group: kink, Text: k.Text, Type: k.Type, Level: k.Level, Kink: kink, Tags: k.Tags})
		}
	}
}
