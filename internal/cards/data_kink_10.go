package cards

var kinkCards10 = map[string][]KinkCard{
	"mirror": {
		{"Stand in front of it with me behind you and do not look away.", "a", 2, "mirror", []string{"visible"}},
		{"Tell me what you want to see in it.", "q", 1, "mirror", []string{"talking"}},
		{"Keep your eyes on it the whole time.", "a", 2, "mirror", []string{"visible", "timed"}},
		{"Take something off in front of it and then stand still.", "a", 1, "mirror", []string{"slow", "standing"}},
		{"Tell me what you notice about me that you have never said.", "q", 2, "mirror", []string{"talking"}},
		{"Turn me to face it and hold me there.", "a", 2, "mirror", []string{"held", "visible"}},
		{"Say something to me while we both watch.", "a", 1, "mirror", []string{"talking"}},
		{"Which part of yourself do you avoid looking at?", "q", 2, "mirror", []string{"talking"}},
		{"Kneel in front of it and stay there for a minute.", "a", 1, "mirror", []string{"kneeling", "timed"}},
		{"Do it with your eyes open and your hands where I can see them.", "a", 2, "mirror", []string{"visible"}},
		{"Tell me what you see when you look at yourself right now.", "q", 2, "mirror", []string{"talking"}},
		{"Stand behind me and make me watch what you do.", "a", 2, "mirror", []string{"watched"}},
		{"Turn the light up and do not turn it off.", "a", 1, "mirror", []string{"visible"}},
		{"Tell me one thing you would want to do in front of it.", "q", 2, "mirror", []string{"talking"}},
		{"Watch yourself finish and do not close your eyes.", "a", 2, "mirror", []string{"visible"}},
		{"Cover it up and then tell me why you wanted to.", "a", 1, "mirror", []string{"talking"}},
		{"Sit on the edge of the bed facing it and wait.", "a", 1, "mirror", []string{"timed"}},
		{"Tell me what you want me to do while you watch us.", "q", 2, "mirror", []string{"talking"}},
		{"Stand there afterwards and let me look at you properly.", "a", 1, "mirror", []string{"aftercare", "visible"}},
		{"Tell me whether that was better or worse than you expected.", "q", 1, "mirror", []string{"aftercare"}},
	},
	"praise": {
		{"Tell me one thing I did tonight that you want again.", "q", 1, "praise", []string{"talking"}},
		{"Say out loud that I am good, and say why.", "a", 1, "praise", []string{"talking"}},
		{"Tell me what you like about how I look right now.", "q", 1, "praise", []string{"talking"}},
		{"Keep saying it while you do that.", "a", 2, "praise", []string{"talking"}},
		{"Tell me the last time you were proud of me and did not say.", "q", 2, "praise", []string{"talking"}},
		{"Say well done properly, not as a joke.", "a", 1, "praise", []string{"talking"}},
		{"Tell me what I am good at that nobody else knows about.", "q", 2, "praise", []string{"talking"}},
		{"Praise me for something small that I did today.", "a", 1, "praise", []string{"talking"}},
		{"Tell me what you would want to hear when you get it right.", "q", 2, "praise", []string{"talking"}},
		{"Say it quietly, close to my ear.", "a", 1, "praise", []string{"talking"}},
		{"Tell me one thing about my body that you think about.", "q", 2, "praise", []string{"talking"}},
		{"Thank me for something specific, out loud.", "a", 1, "praise", []string{"talking"}},
		{"Tell me what you would say about me to someone who asked.", "q", 2, "praise", []string{"talking"}},
		{"Say it while looking at me and do not look away.", "a", 1, "praise", []string{"visible"}},
		{"Tell me the thing you thought but did not say out loud.", "q", 2, "praise", []string{"talking"}},
		{"Keep telling me while I finish, and do not stop.", "a", 2, "praise", []string{"talking"}},
		{"Say my name and then say something good about me.", "a", 1, "praise", []string{"talking"}},
		{"Tell me one thing you want to tell me more often.", "q", 1, "praise", []string{"talking"}},
		{"Say it again tomorrow morning, if you still mean it.", "a", 1, "praise", []string{"aftercare"}},
		{"Tell me afterwards one thing that was good tonight.", "q", 1, "praise", []string{"aftercare", "talking"}},
	},
	"wax": {
		{"Hold the flame over me and let me watch it.", "a", 2, "wax", []string{"visible"}},
		{"Pour it where I can see it coming.", "a", 2, "wax", []string{"visible"}},
		{"Do not warn me first.", "a", 2, "wax", []string{"cannot-see"}},
		{"Ice on the same spot straight after.", "a", 2, "wax", []string{"slow"}},
		{"How many do you want tonight?", "q", 1, "wax", []string{"talking"}},
		{"Tell me where you would want the first one.", "q", 1, "wax", []string{"talking"}},
		{"Count them with me, out loud.", "a", 2, "wax", []string{"counting"}},
		{"Hold still and do not move a muscle.", "a", 2, "wax", []string{"held"}},
		{"Peel it off yourself and do not rush it.", "a", 1, "wax", []string{"slow"}},
		{"Warm the wax in your hand first and let me feel it.", "a", 1, "wax", []string{"slow"}},
		{"Tell me what you are thinking about right now.", "q", 1, "wax", []string{"talking"}},
		{"Do it in the dark with only the flame.", "a", 2, "wax", []string{"cannot-see"}},
		{"Ask me before every single one.", "a", 1, "wax", []string{"asking"}},
		{"Tell me what you would want straight after.", "q", 2, "wax", []string{"talking"}},
		{"Do it somewhere that will not show tomorrow.", "a", 2, "wax", []string{"slow"}},
		{"Say stop if it is too much and I will stop at once.", "a", 1, "wax", []string{"timed"}},
		{"Look at it afterwards and tell me what you think.", "a", 1, "wax", []string{"aftercare", "visible"}},
		{"Tell me if you want more than last time.", "q", 1, "wax", []string{"talking"}},
		{"Stay still while I look at what I did.", "a", 1, "wax", []string{"aftercare"}},
		{"Tell me afterwards whether it was better than you thought.", "q", 1, "wax", []string{"aftercare"}},
	},
	"humiliation": {
		{"Say what you are, and do not say it quietly.", "a", 2, "humiliation", []string{"talking"}},
		{"Kneel and ask properly, and keep asking.", "a", 2, "humiliation", []string{"kneeling", "asking"}},
		{"Tell me one thing you are ashamed of wanting.", "q", 2, "humiliation", []string{"talking"}},
		{"Say please, and then say it again like you mean it.", "a", 2, "humiliation", []string{"asking"}},
		{"Say it while you watch yourself in the mirror.", "a", 2, "humiliation", []string{"visible"}},
		{"Tell me what you think you deserve tonight.", "q", 2, "humiliation", []string{"talking"}},
		{"Beg and do not stop until I say.", "a", 2, "humiliation", []string{"asking"}},
		{"Thank me for something you did not enjoy.", "a", 2, "humiliation", []string{"talking"}},
		{"Tell me what would sting if I said it.", "q", 2, "humiliation", []string{"talking"}},
		{"Stay on the floor and do not get up until I say.", "a", 2, "humiliation", []string{"kneeling", "timed"}},
		{"Say it louder, and then louder again.", "a", 2, "humiliation", []string{"talking"}},
		{"Ask me to be kind to you and see what happens.", "a", 2, "humiliation", []string{"asking"}},
		{"Tell me one thing you would never want said in front of anyone.", "q", 2, "humiliation", []string{"talking"}},
		{"Say it so only I can hear it.", "a", 2, "humiliation", []string{"talking"}},
		{"Tell me how that felt, straight away.", "q", 2, "humiliation", []string{"talking"}},
		{"Take it without answering back.", "a", 2, "humiliation", []string{"silent"}},
		{"Say out loud that you asked for it.", "a", 2, "humiliation", []string{"talking"}},
		{"Tell me the moment it stopped being fun.", "q", 2, "humiliation", []string{"aftercare"}},
		{"Say one good thing about yourself afterwards.", "q", 1, "humiliation", []string{"aftercare"}},
		{"Tell me what you want me to say to put you back together.", "q", 1, "humiliation", []string{"aftercare"}},
	},
	"lingerie": {
		{"Put it on and come back in, and do not say anything.", "a", 1, "lingerie", []string{"visible"}},
		{"Wear it all evening and do not tell me until I notice.", "a", 2, "lingerie", []string{"hidden"}},
		{"Take it off slowly and do not turn away.", "a", 1, "lingerie", []string{"slow", "visible"}},
		{"Tell me what you would want me in.", "q", 1, "lingerie", []string{"talking"}},
		{"What have you never worn for me?", "q", 2, "lingerie", []string{"talking"}},
		{"Put it on and leave it on until I take it off.", "a", 2, "lingerie", []string{"timed"}},
		{"Choose something and leave it out for me.", "a", 1, "lingerie", []string{"talking"}},
		{"Wear it under your clothes and let me find it.", "a", 2, "lingerie", []string{"hidden"}},
		{"Tell me what you want once it is off.", "q", 2, "lingerie", []string{"talking"}},
		{"Keep the stockings on and nothing else.", "a", 2, "lingerie", []string{"visible"}},
		{"Let me take it off and do not help me.", "a", 1, "lingerie", []string{"slow"}},
		{"Wear it to bed and see if I notice.", "a", 1, "lingerie", []string{"hidden"}},
		{"Tell me which one you like best on me.", "q", 1, "lingerie", []string{"talking"}},
		{"Put it on in front of me and do not hurry.", "a", 1, "lingerie", []string{"slow", "visible"}},
		{"Take one thing off and leave the rest.", "a", 1, "lingerie", []string{"visible"}},
		{"Tell me what it does to you when I wear it.", "q", 2, "lingerie", []string{"talking"}},
		{"Choose something for me you would not choose for yourself.", "a", 2, "lingerie", []string{"talking"}},
		{"Keep it on the whole time and do not let me take it off.", "a", 2, "lingerie", []string{"timed"}},
		{"Tell me what you want me to wear next time.", "q", 1, "lingerie", []string{"aftercare"}},
		{"Undress me properly, not fast.", "a", 1, "lingerie", []string{"slow"}},
	},
}

func init() { loadKinkCards10() }

func loadKinkCards10() {
	for kink, list := range kinkCards10 {
		for i, k := range list {
			id := "kk10-" + kink + "-" + itoaSmall(i)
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
