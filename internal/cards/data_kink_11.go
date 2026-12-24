package cards

var kinkCards11 = map[string][]KinkCard{
	"roleplay": {
		{"Start the scene from the middle, as if we have been at it for an hour.", "a", 2, "roleplay", []string{"talking"}},
		{"Choose who you are tonight and tell me in one line.", "q", 1, "roleplay", []string{"talking"}},
		{"Stay in it until I say it is over, whatever I do.", "a", 2, "roleplay", []string{"talking"}},
		{"You are meeting me for the first time. Say the first thing you would say.", "a", 1, "roleplay", []string{"talking"}},
		{"Tell me what you want me to call you tonight.", "q", 1, "roleplay", []string{"talking"}},
		{"I am going to give you an instruction in character. Take it seriously.", "a", 2, "roleplay", []string{"talking"}},
		{"Dress for it before you come in, and do not explain.", "a", 1, "roleplay", []string{"visible"}},
		{"Tell me the scene you would want if nothing could go wrong.", "q", 2, "roleplay", []string{"talking"}},
		{"You are not allowed to use my real name for the rest of the night.", "a", 1, "roleplay", []string{"talking"}},
		{"Say the line that starts it, and wait for mine.", "a", 1, "roleplay", []string{"talking"}},
		{"Break character for one sentence, then go straight back in.", "a", 2, "roleplay", []string{"talking"}},
		{"Tell me what part of the scene is real for you.", "q", 2, "roleplay", []string{"talking"}},
		{"You are in trouble and you know it. Explain yourself.", "a", 2, "roleplay", []string{"talking"}},
		{"Set it somewhere we have never been and describe the room first.", "a", 1, "roleplay", []string{"talking"}},
		{"Keep the character even when I ask you something real.", "a", 2, "roleplay", []string{"talking"}},
		{"Tell me what you want me to be, and I will be it.", "q", 1, "roleplay", []string{"talking"}},
		{"You are going to be told off, and you will take it properly.", "a", 2, "roleplay", []string{"talking"}},
		{"When it ends, tell me which part you want to keep.", "q", 1, "roleplay", []string{"aftercare"}},
		{"Do the voice. Do not laugh.", "a", 1, "roleplay", []string{"talking"}},
		{"Choose the scene and do not tell me what it is. Let me work it out.", "a", 2, "roleplay", []string{"cannot-see"}},
	},
	"blindfold": {
		{"Put it on and do not take it off until I do.", "a", 1, "blindfold", []string{"cannot-see", "timed"}},
		{"Keep your eyes shut even when I tell you to open them.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Guess what I am holding before I use it.", "a", 2, "blindfold", []string{"cannot-see", "talking"}},
		{"Do not try to work out where I am.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Which is harder: not seeing, or not knowing?", "q", 1, "blindfold", []string{"talking"}},
		{"Tell me everything you can hear.", "q", 1, "blindfold", []string{"talking"}},
		{"Let me move you and do not help at all.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Tell me what you want done while you cannot see it coming.", "q", 2, "blindfold", []string{"talking"}},
		{"Wait with it on while I do something else.", "a", 2, "blindfold", []string{"alone", "timed"}},
		{"Say my name when you are not sure where I am.", "a", 1, "blindfold", []string{"talking"}},
		{"Hold your hands out and do not ask what it is.", "a", 1, "blindfold", []string{"cannot-see"}},
		{"Tell me the moment you want it off.", "q", 2, "blindfold", []string{"talking"}},
		{"I will touch you once and leave the room. Describe it after.", "a", 2, "blindfold", []string{"alone"}},
		{"Tell me what you are imagining while you wait.", "a", 2, "blindfold", []string{"talking"}},
		{"Do not take it off yourself, whatever happens.", "a", 2, "blindfold", []string{"timed"}},
		{"Let me walk you into the other room with it on.", "a", 2, "blindfold", []string{"cannot-see"}},
		{"Guess how long you have been standing there.", "a", 1, "blindfold", []string{"timed"}},
		{"Tell me what you want the second it comes off.", "q", 2, "blindfold", []string{"talking"}},
		{"Take it off slowly and look at me before anything else.", "a", 1, "blindfold", []string{"slow"}},
		{"Tell me afterwards if you want it again next time.", "q", 1, "blindfold", []string{"aftercare"}},
	},
	"sensation": {
		{"Something soft down your back and you do not know when it stops.", "a", 1, "sensation", []string{"cannot-see"}},
		{"Teeth on my neck, gently first.", "a", 2, "sensation", []string{"slow"}},
		{"Nails down my back and no apology.", "a", 2, "sensation", []string{"fast"}},
		{"Three things on you, blindfolded. Name them.", "a", 2, "sensation", []string{"cannot-see", "talking"}},
		{"Cold or warm tonight?", "q", 1, "sensation", []string{"talking"}},
		{"Tell me the last thing that made you shiver.", "q", 1, "sensation", []string{"talking"}},
		{"Feather, then something rougher. Tell me the difference.", "a", 2, "sensation", []string{"talking"}},
		{"Hold still and do not make a sound.", "a", 2, "sensation", []string{"silent"}},
		{"Ice, then your mouth on the same place.", "a", 2, "sensation", []string{"slow"}},
		{"Bite me where nobody will see.", "a", 2, "sensation", []string{"fast"}},
		{"Tell me where you want to be touched that I never touch.", "q", 2, "sensation", []string{"talking"}},
		{"Eyes closed and guess what is touching you.", "a", 2, "sensation", []string{"cannot-see", "talking"}},
		{"Nails, slowly, all the way down.", "a", 1, "sensation", []string{"slow"}},
		{"Something cold on the back of my neck when I am not ready.", "a", 1, "sensation", []string{"cannot-see"}},
		{"Teeth and lips, no hands.", "a", 2, "sensation", []string{"hands-behind"}},
		{"Tell me what you want done to the back of my neck.", "q", 1, "sensation", []string{"talking"}},
		{"Trace a word on my skin and make me guess.", "a", 1, "sensation", []string{"cannot-see"}},
		{"Do not stop until I say it is too much.", "a", 2, "sensation", []string{"timed"}},
		{"Warm oil, then your mouth.", "a", 2, "sensation", []string{"slow"}},
		{"Tell me which one you would want again.", "q", 1, "sensation", []string{"aftercare"}},
	},
	"outdoors": {
		{"Outside in five minutes, and do not put much on.", "a", 1, "outdoors", []string{"risk"}},
		{"In the car, and do not stop when someone walks past.", "a", 2, "outdoors", []string{"risk"}},
		{"Take me somewhere outside where nobody can see.", "a", 2, "outdoors", []string{"risk"}},
		{"Stand in the garden with me and do not go in.", "a", 1, "outdoors", []string{"standing"}},
		{"What is the most exposed place you would do it?", "q", 2, "outdoors", []string{"talking"}},
		{"Where would you take me if everywhere was empty?", "q", 1, "outdoors", []string{"talking"}},
		{"Against the car, in the dark, quietly.", "a", 2, "outdoors", []string{"risk", "silent"}},
		{"Keep your hand there the whole way back.", "a", 2, "outdoors", []string{"risk"}},
		{"Sit outside and let me tell you what I would do here.", "a", 1, "outdoors", []string{"talking"}},
		{"Leave something of yours outside.", "a", 1, "outdoors", []string{"risk"}},
		{"What would you do if nobody knew us here?", "q", 2, "outdoors", []string{"talking"}},
		{"Out on the balcony until I come and get you.", "a", 1, "outdoors", []string{"alone", "standing"}},
		{"In the water, where it is cold.", "a", 2, "outdoors", []string{"risk"}},
		{"Tell me what you can hear out here.", "q", 1, "outdoors", []string{"talking"}},
		{"Kiss me where the light is on us.", "a", 1, "outdoors", []string{"visible"}},
		{"Take me to the car and do not start it.", "a", 2, "outdoors", []string{"risk"}},
		{"Tell me one place outside you have thought about.", "q", 1, "outdoors", []string{"talking"}},
		{"Ten minutes outside and nothing else.", "a", 1, "outdoors", []string{"timed"}},
		{"Come back in and do not tell me what you were thinking.", "a", 1, "outdoors", []string{"silent"}},
		{"Tell me afterwards if you were scared or excited.", "q", 1, "outdoors", []string{"aftercare", "talking"}},
	},
	"obedience": {
		{"Do what I say and do not ask why.", "a", 1, "obedience", []string{"talking"}},
		{"Say it back to me before you do it.", "a", 1, "obedience", []string{"talking"}},
		{"Stand there until I give you the next thing.", "a", 1, "obedience", []string{"timed"}},
		{"One thing tonight, no hesitating. Start now.", "a", 2, "obedience", []string{"talking"}},
		{"How hard is it for you to do as you are told?", "q", 1, "obedience", []string{"talking"}},
		{"Tell me something you would refuse, and I will not ask.", "q", 2, "obedience", []string{"talking"}},
		{"Put this where I tell you.", "a", 2, "obedience", []string{"talking"}},
		{"Again, slower, exactly as I said.", "a", 1, "obedience", []string{"slow"}},
		{"Do not speak unless I ask you something.", "a", 2, "obedience", []string{"silent"}},
		{"Ask for the next instruction and wait.", "a", 1, "obedience", []string{"asking"}},
		{"Tell me what you would want to be told to do.", "q", 2, "obedience", []string{"talking"}},
		{"Get it wrong on purpose and tell me why.", "q", 2, "obedience", []string{"talking"}},
		{"Keep doing it until I say stop, even when it is boring.", "a", 2, "obedience", []string{"timed"}},
		{"One minute. Go.", "a", 2, "obedience", []string{"timed"}},
		{"Do the opposite of what you want, and tell me after.", "a", 2, "obedience", []string{"talking"}},
		{"Say yes to the next three things, whatever they are.", "a", 2, "obedience", []string{"talking"}},
		{"Kneel and wait for the instruction.", "a", 1, "obedience", []string{"kneeling"}},
		{"Tell me when you nearly broke.", "q", 1, "obedience", []string{"talking"}},
		{"Stay exactly as you are until I come back.", "a", 1, "obedience", []string{"alone", "timed"}},
		{"Tell me afterwards whether you wanted to disobey.", "q", 1, "obedience", []string{"aftercare", "talking"}},
	},
}

func init() { loadKinkCards11() }

func loadKinkCards11() {
	for kink, list := range kinkCards11 {
		for i, k := range list {
			id := "kk11-" + kink + "-" + itoaSmall(i)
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
