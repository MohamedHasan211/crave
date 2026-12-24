package cards

var kinkCards4 = map[string][]KinkCard{
	"tease": {
		{"Get close enough to touch and then do not touch.", "a", 1, "tease", []string{"slow"}},
		{"I am going to stop right before. Do not complain.", "a", 2, "tease", []string{"timed"}},
		{"Beg for it properly and I will think about it.", "a", 2, "tease", []string{"asking"}},
		{"Not yet. Ask me again in a minute.", "a", 2, "tease", []string{"timed", "asking"}},
		{"How long do you think you can take this before you ask me to stop?", "q", 1, "tease", []string{"talking"}},
		{"Tell me exactly what you want and I decide when you get it.", "q", 1, "tease", []string{"talking"}},
		{"Keep your clothes on. Everything stays on for now.", "a", 1, "tease", []string{"visible"}},
		{"Touch me everywhere except there, and take your time.", "a", 2, "tease", []string{"teased"}},
		{"Stop when I tell you, even if it is the worst moment.", "a", 2, "tease", []string{"timed"}},
		{"Tell me what you would do if I let you.", "q", 2, "tease", []string{"talking"}},
		{"I want to hear you ask for it three times before anything happens.", "a", 2, "tease", []string{"asking", "counting"}},
		{"Sit on the other side of the room and do not come closer.", "a", 1, "tease", []string{"apart"}},
		{"Kiss me and then stop and go back to what you were doing.", "a", 1, "tease", []string{"slow"}},
		{"You can look but you cannot touch tonight.", "a", 1, "tease", []string{"watched"}},
		{"Tell me one thing that would make waiting harder.", "q", 2, "tease", []string{"talking"}},
		{"Every time you get close, stop and count to ten.", "a", 2, "tease", []string{"counting"}},
		{"Take something off, slowly, and then put it back on.", "a", 1, "tease", []string{"slow"}},
		{"Do not finish tonight. Not once.", "a", 3, "tease", []string{"denied"}},
		{"Tell me when you are close and then stop yourself.", "a", 2, "tease", []string{"timed"}},
		{"After all that, tell me whether it was worth it.", "q", 1, "tease", []string{"aftercare"}},
	},
	"anal": {
		{"Slow tonight, and tell me if anything is wrong.", "a", 2, "anal", []string{"slow"}},
		{"Lie face down and stay there. I will do the rest.", "a", 2, "anal", []string{"face-down"}},
		{"Start with something smaller and tell me when you want more.", "a", 2, "anal", []string{"slow", "talking"}},
		{"Bend over the end of the bed and hold on.", "a", 2, "anal", []string{"bent"}},
		{"Tell me before we start what you want and what you do not.", "q", 2, "anal", []string{"talking"}},
		{"How do you want it tonight: slow and long, or not slow at all?", "q", 2, "anal", []string{"talking"}},
		{"Do not move until I tell you that you can.", "a", 2, "anal", []string{"timed"}},
		{"Say it out loud while I do it. All of it.", "a", 2, "anal", []string{"talking"}},
		{"Stand up and hold the wall.", "a", 2, "anal", []string{"standing"}},
		{"Use your hand first and let me watch.", "a", 2, "anal", []string{"watched"}},
		{"Tell me the last time you thought about this.", "q", 1, "anal", []string{"talking"}},
		{"Stay still afterwards and let me hold you.", "a", 1, "anal", []string{"aftercare"}},
		{"You decide the pace tonight. I will follow it.", "a", 2, "anal", []string{"control"}},
		{"Do not be gentle about it, but do not rush either.", "a", 2, "anal", []string{"slow"}},
		{"Tell me what you want said while it happens.", "q", 2, "anal", []string{"talking"}},
		{"On your side, and hold my hand.", "a", 1, "anal", []string{"slow"}},
		{"Tell me when to stop and I will stop immediately.", "a", 1, "anal", []string{"timed"}},
		{"Ask for it properly first.", "a", 2, "anal", []string{"asking"}},
		{"Same again, and this time do not hold back.", "a", 2, "anal", []string{"fast"}},
		{"Tell me afterwards how it was, in your own words.", "q", 1, "anal", []string{"aftercare", "talking"}},
	},
	"mirror": {
		{"Stand in front of the mirror and look at yourself while I watch.", "a", 1, "mirror", []string{"visible", "watched"}},
		{"Do not close your eyes. Watch us in it.", "a", 2, "mirror", []string{"visible"}},
		{"Tell me what you see, out loud, while I do this.", "a", 2, "mirror", []string{"talking", "visible"}},
		{"Turn me round so I have to watch.", "a", 2, "mirror", []string{"visible"}},
		{"Which part of yourself do you look at first?", "q", 1, "mirror", []string{"talking"}},
		{"Do you like watching yourself, or does it make it harder?", "q", 2, "mirror", []string{"talking"}},
		{"Undress in front of it, slowly, and do not look away.", "a", 1, "mirror", []string{"slow", "visible"}},
		{"Stand behind me and make me look at the two of us.", "a", 2, "mirror", []string{"visible"}},
		{"Say what you want done to me while we both watch.", "a", 2, "mirror", []string{"talking"}},
		{"Kneel in front of it and keep your eyes open.", "a", 1, "mirror", []string{"kneeling", "visible"}},
		{"Turn the light up so we can see everything.", "a", 1, "mirror", []string{"visible"}},
		{"Tell me one thing about my body you have never said out loud.", "q", 2, "mirror", []string{"talking"}},
		{"Watch my face, not your own.", "a", 2, "mirror", []string{"visible"}},
		{"Do it facing the mirror and do not turn round.", "a", 2, "mirror", []string{"visible"}},
		{"Tell me what you want me to watch you do.", "q", 2, "mirror", []string{"talking"}},
		{"Stand there afterwards and let me look at you for a minute.", "a", 1, "mirror", []string{"aftercare", "visible"}},
		{"Cover it with something and then take it off again.", "a", 1, "mirror", []string{"slow"}},
		{"Say something to the mirror, not to me.", "a", 2, "mirror", []string{"talking"}},
		{"Keep watching until I tell you that you can stop.", "a", 2, "mirror", []string{"timed"}},
		{"Tell me afterwards what you saw that you liked.", "q", 1, "mirror", []string{"aftercare", "talking"}},
	},
	"blindfold": {
		{"Put it on and keep it on until I take it off.", "a", 1, "blindfold", []string{"cannot-see", "timed"}},
		{"Close your eyes and do not open them, even when I tell you to.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Guess what I am using before I use it.", "a", 2, "blindfold", []string{"cannot-see", "talking"}},
		{"You will not know where I am in the room. Do not try to find me.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Which is harder for you: not seeing, or not knowing what comes next?", "q", 1, "blindfold", []string{"talking"}},
		{"Tell me what you can hear right now.", "q", 1, "blindfold", []string{"talking"}},
		{"Let me move you where I want you and do not help.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Tell me what you want me to do while you cannot see it coming.", "q", 2, "blindfold", []string{"talking"}},
		{"Wait with it on while I do something else for a minute.", "a", 2, "blindfold", []string{"alone", "timed"}},
		{"Say my name when you are not sure where I am.", "a", 1, "blindfold", []string{"talking"}},
		{"Hold your hands out and let me put something in them.", "a", 1, "blindfold", []string{"cannot-see"}},
		{"Tell me the moment you want it taken off.", "q", 2, "blindfold", []string{"talking"}},
		{"I am going to touch you once and then leave the room. Describe it after.", "a", 2, "blindfold", []string{"alone"}},
		{"Keep it on and tell me what you are imagining.", "a", 2, "blindfold", []string{"talking"}},
		{"Do not take it off yourself, no matter what.", "a", 2, "blindfold", []string{"timed"}},
		{"Let me guide you into the other room with it on.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Guess how long you have been waiting.", "a", 1, "blindfold", []string{"timed"}},
		{"Tell me what you want me to do the second it comes off.", "q", 2, "blindfold", []string{"talking"}},
		{"Take it off yourself, slowly, and look at me first.", "a", 1, "blindfold", []string{"slow"}},
		{"Tell me afterwards whether you want it again next time.", "q", 1, "blindfold", []string{"aftercare"}},
	},
	"massage": {
		{"Lie face down and do not talk. I will do the rest.", "a", 1, "massage", []string{"face-down", "silent"}},
		{"Get the oil and warm it in your hands first.", "a", 1, "massage", []string{"slow"}},
		{"Start at my shoulders and do not stop until I say.", "a", 1, "massage", []string{"timed"}},
		{"Tell me where you want me to start, and be specific.", "q", 1, "massage", []string{"talking"}},
		{"How hard do you want it tonight?", "q", 1, "massage", []string{"talking"}},
		{"Go everywhere, not only where you think I want it.", "a", 2, "massage", []string{"slow"}},
		{"Stand behind me and do my neck while I sit here.", "a", 1, "massage", []string{"standing"}},
		{"Use your whole hand, not just your fingers.", "a", 1, "massage", []string{"slow"}},
		{"Do my feet and do not rush it.", "a", 1, "massage", []string{"slow"}},
		{"Turn over and let me do the front now.", "a", 1, "massage", []string{"slow"}},
		{"Tell me what you want me to do after this.", "q", 2, "massage", []string{"talking"}},
		{"Keep going even when I tell you it is enough.", "a", 2, "massage", []string{"timed"}},
		{"Do it in the dark, and do not say anything.", "a", 1, "massage", []string{"silent"}},
		{"Use something warm, not your hands.", "a", 2, "massage", []string{"slow"}},
		{"Tell me one place you never let me touch.", "q", 2, "massage", []string{"talking"}},
		{"Massage me until I fall asleep and then stop.", "a", 1, "massage", []string{"timed"}},
		{"Trade: you do me for as long as I did you.", "a", 2, "massage", []string{"timed"}},
		{"Do it slowly enough that I lose track of time.", "a", 1, "massage", []string{"slow"}},
		{"Stay afterwards and do not get up.", "a", 1, "massage", []string{"aftercare"}},
		{"Tell me what you were thinking about while you did it.", "q", 1, "massage", []string{"aftercare", "talking"}},
	},
}

func init() { loadKinkCards4() }

func loadKinkCards4() {
	for kink, list := range kinkCards4 {
		for i, k := range list {
			id := "kk4-" + kink + "-" + itoaSmall(i)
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
