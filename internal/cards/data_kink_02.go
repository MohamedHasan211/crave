package cards

var kinkCards2 = map[string][]KinkCard{
	"domsub": {
		{"Tell me one thing you want done to you tonight, and I will decide if you get it.", "q", 1, "domsub", []string{"asking"}},
		{"Kneel and wait until I touch your head. Do not say anything.", "a", 1, "domsub", []string{"kneeling", "silent"}},
		{"You do not move tonight unless I tell you to. Start by standing still.", "a", 1, "domsub", []string{"standing"}},
		{"Ask me properly for the next thing. On your knees, full sentence.", "a", 2, "domsub", []string{"kneeling", "asking"}},
		{"Say out loud that you are mine tonight, then wait for the next order.", "a", 1, "domsub", []string{"talking"}},
		{"Take something off, one thing, and then wait for me to decide the next.", "a", 1, "domsub", []string{"timed"}},
		{"Tell me what you are not allowed to do tonight, in your own words.", "q", 1, "domsub", []string{"talking"}},
		{"What order would you hate most to be given, and why?", "q", 2, "domsub", []string{"talking"}},
		{"Which do you want more: to be told everything, or to be left guessing?", "q", 1, "domsub", []string{"talking"}},
		{"Say please, and mean it, and I will think about it.", "a", 1, "domsub", []string{"asking"}},
		{"Stand in front of me with your hands at your sides and let me look at you.", "a", 1, "domsub", []string{"standing", "visible"}},
		{"You are going to thank me for each thing I do tonight. Out loud.", "a", 2, "domsub", []string{"talking"}},
		{"Give me your hands. I will decide when you get them back.", "a", 1, "domsub", []string{"held"}},
		{"Tell me one rule for tonight, and I will follow it exactly.", "q", 1, "domsub", []string{"talking"}},
		{"What does being good look like to you tonight?", "q", 1, "domsub", []string{"talking"}},
		{"Ask me for permission before you do anything at all for the next while.", "a", 2, "domsub", []string{"asking", "timed"}},
		{"I want you to give me one order tonight, and I will do it without arguing.", "a", 2, "domsub", []string{"talking"}},
		{"Wait for me in the other room. Do not start anything until I come in.", "a", 1, "domsub", []string{"alone", "timed"}},
		{"When I say stop, you stop. Everything stops, and you wait.", "a", 1, "domsub", []string{"timed"}},
		{"Tell me afterwards which part you would want again.", "q", 1, "domsub", []string{"aftercare"}},
	},
	"cuckold": {
		{"Tell me about a time you watched me and did not say anything.", "q", 1, "cuckold", []string{"talking"}},
		{"Describe out loud what you would want to see, in detail, while I listen.", "q", 2, "cuckold", []string{"talking"}},
		{"Tell me what you imagine someone else doing to me, and do not leave anything out.", "q", 2, "cuckold", []string{"talking"}},
		{"Watch me touch myself and do not move from where you are.", "a", 2, "cuckold", []string{"watched"}},
		{"Sit there and tell me what you are thinking while I do this.", "a", 2, "cuckold", []string{"watched", "talking"}},
		{"Tell me one thing you would want said to you while you watch.", "q", 2, "cuckold", []string{"talking"}},
		{"What would you want me to tell you afterwards, word for word?", "q", 2, "cuckold", []string{"talking"}},
		{"Tell me about the last time you wanted me and someone else was in the room.", "q", 2, "cuckold", []string{"talking"}},
		{"Describe me to someone who is not here, out loud, and be exact.", "a", 2, "cuckold", []string{"talking"}},
		{"Watch my face while I tell you what happened, and do not look away.", "a", 2, "cuckold", []string{"watched"}},
		{"Tell me what you would let someone else do, and what you would not.", "q", 2, "cuckold", []string{"talking"}},
		{"Say out loud what you are while you watch this.", "a", 2, "cuckold", []string{"watched", "talking"}},
		{"After this, take me back. Do not be gentle about it.", "a", 2, "cuckold", []string{"hard-end"}},
		{"Tell me you are mine, and then tell me what you let happen.", "q", 2, "cuckold", []string{"talking"}},
		{"Which is worse: watching, or hearing about it after?", "q", 1, "cuckold", []string{"talking"}},
		{"Tell me the version of tonight you would want, and I will decide how much of it is true.", "q", 2, "cuckold", []string{"talking"}},
		{"Keep your hands to yourself and tell me what you want done instead.", "a", 1, "cuckold", []string{"watched"}},
		{"Watch me get ready and do not touch me at all.", "a", 1, "cuckold", []string{"watched"}},
		{"Say something to me that you would only say if someone else could hear.", "a", 2, "cuckold", []string{"talking"}},
		{"Tell me afterwards what you want to do about it.", "q", 1, "cuckold", []string{"aftercare"}},
	},
	"spanking": {
		{"Over my knee, and do not get up until I say.", "a", 1, "spanking", []string{"kneeling", "timed"}},
		{"Bend over the bed and stay there while I decide how many.", "a", 1, "spanking", []string{"bent", "timed"}},
		{"Count every one out loud, and start again if you lose count.", "a", 2, "spanking", []string{"counting"}},
		{"Ten, and you say thank you for each one.", "a", 2, "spanking", []string{"counting", "talking"}},
		{"Tell me before we start how hard you want it.", "q", 1, "spanking", []string{"talking"}},
		{"Which do you want: my hand, or something else?", "q", 1, "spanking", []string{"talking"}},
		{"Stand against the wall with your hands on it and wait for me.", "a", 1, "spanking", []string{"standing", "timed"}},
		{"Hold still. If you move, we start again from one.", "a", 2, "spanking", []string{"counting"}},
		{"Tell me what you want me to say while I do it.", "q", 1, "spanking", []string{"talking"}},
		{"Say sorry properly, and I will decide when it is enough.", "a", 2, "spanking", []string{"talking", "asking"}},
		{"Not a sound. Not one. I will know if you make one.", "a", 2, "spanking", []string{"silent"}},
		{"Afterwards, look at it in the mirror and tell me what you see.", "a", 2, "spanking", []string{"visible", "talking"}},
		{"Tell me how it felt, honestly, not what you think I want to hear.", "q", 1, "spanking", []string{"aftercare", "talking"}},
		{"Ask me for the next one, out loud, every time.", "a", 2, "spanking", []string{"asking", "counting"}},
		{"You choose the number tonight, and then you take that many.", "q", 1, "spanking", []string{"asking"}},
		{"Kneel on the floor and wait with your hands behind your back.", "a", 1, "spanking", []string{"kneeling", "hands-behind"}},
		{"When I finish, you stay where you are until I come back for you.", "a", 1, "spanking", []string{"alone", "timed"}},
		{"Tell me one thing that would make it better for you, and I will do it.", "q", 1, "spanking", []string{"talking"}},
		{"Start with my hand and tell me when you want more.", "a", 1, "spanking", []string{"talking", "counting"}},
		{"Come here and put yourself over the end of the bed. I will not ask twice.", "a", 2, "spanking", []string{"bent"}},
	},
	"hardcore": {
		{"No talking now. Take your clothes off and get on the bed.", "a", 1, "hardcore", []string{"silent"}},
		{"Turn over and put your face in the pillow. Do not look at me.", "a", 2, "hardcore", []string{"face-down"}},
		{"Pull my hair and do not stop when I tell you to.", "a", 2, "hardcore", []string{"fast"}},
		{"Hold my wrists down and do not let me move.", "a", 2, "hardcore", []string{"held"}},
		{"Faster. Do not slow down until I say so.", "a", 2, "hardcore", []string{"fast"}},
		{"Say it again, and say it louder.", "a", 2, "hardcore", []string{"talking"}},
		{"Do not be careful with me tonight.", "a", 2, "hardcore", []string{"fast"}},
		{"Tell me what you want and I will do it without asking questions.", "q", 2, "hardcore", []string{"talking"}},
		{"How rough do you want it tonight, honestly?", "q", 2, "hardcore", []string{"talking"}},
		{"Get on top and do not stop until I tell you to.", "a", 2, "hardcore", []string{"fast"}},
		{"Bend me over and hold me there.", "a", 2, "hardcore", []string{"bent", "held"}},
		{"I want you to be loud. Do not hold anything in.", "a", 2, "hardcore", []string{"talking"}},
		{"Count to ten and do not stop moving until you reach it.", "a", 2, "hardcore", []string{"counting", "fast"}},
		{"Put your hand over my mouth and keep it there.", "a", 2, "hardcore", []string{"held"}},
		{"Tell me when you are close and then wait until I say.", "a", 2, "hardcore", []string{"timed"}},
		{"Turn around and look at me while I do this.", "a", 2, "hardcore", []string{"visible"}},
		{"Do not stop even when I ask you to.", "a", 3, "hardcore", []string{"fast"}},
		{"Hold me against the wall and do not put me down.", "a", 2, "hardcore", []string{"standing", "held"}},
		{"Take me from behind and do not say anything at all.", "a", 2, "hardcore", []string{"face-down", "silent"}},
		{"Afterwards, tell me what you wanted to do that you did not.", "q", 2, "hardcore", []string{"aftercare", "talking"}},
	},
}

func init() { loadKinkCards2() }

func loadKinkCards2() {
	for kink, list := range kinkCards2 {
		for i, k := range list {
			id := "kk2-" + kink + "-" + itoaSmall(i)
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
