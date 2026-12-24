package cards

var kinkCards5 = map[string][]KinkCard{
	"sensation": {
		{"Something soft across your back, and you do not know when it stops.", "a", 1, "sensation", []string{"cannot-see"}},
		{"Teeth on my neck, gently first, then not gently.", "a", 2, "sensation", []string{"slow"}},
		{"Nails down my back and do not apologise for it.", "a", 2, "sensation", []string{"fast"}},
		{"Blindfolded, and I use three different things on you. Name them.", "a", 2, "sensation", []string{"cannot-see", "talking"}},
		{"Which do you like more: cold or warm?", "q", 1, "sensation", []string{"talking"}},
		{"Tell me the last thing that made you shiver.", "q", 1, "sensation", []string{"talking"}},
		{"Feather first, then something rougher, and tell me the difference.", "a", 2, "sensation", []string{"talking"}},
		{"Hold still while I do this and do not make a sound.", "a", 2, "sensation", []string{"silent"}},
		{"Ice on your neck, then my mouth on the same place.", "a", 2, "sensation", []string{"slow"}},
		{"Bite me somewhere nobody will see.", "a", 2, "sensation", []string{"fast"}},
		{"Tell me where you want to be touched that I never touch.", "q", 2, "sensation", []string{"talking"}},
		{"Keep your eyes closed and guess what is touching you.", "a", 2, "sensation", []string{"cannot-see", "talking"}},
		{"Use your nails, slowly, the whole way down.", "a", 1, "sensation", []string{"slow"}},
		{"Something cold on the back of my neck while I am not expecting it.", "a", 1, "sensation", []string{"cannot-see"}},
		{"Teeth and lips, no hands at all.", "a", 2, "sensation", []string{"hands-behind"}},
		{"Tell me what you want done to the back of your neck.", "q", 1, "sensation", []string{"talking"}},
		{"Trace something on my skin and make me guess the word.", "a", 1, "sensation", []string{"cannot-see"}},
		{"Do not stop until I tell you it is too much.", "a", 2, "sensation", []string{"timed"}},
		{"Warm oil, then your mouth, in that order.", "a", 2, "sensation", []string{"slow"}},
		{"Tell me afterwards which one you would want again.", "q", 1, "sensation", []string{"aftercare"}},
	},
	"obedience": {
		{"Do exactly what I say, and do not ask why.", "a", 1, "obedience", []string{"talking"}},
		{"Repeat the instruction back to me before you do it.", "a", 1, "obedience", []string{"talking"}},
		{"Stand there and wait until I give you the next thing.", "a", 1, "obedience", []string{"timed"}},
		{"You are going to do one thing I ask tonight without hesitating. Start now.", "a", 2, "obedience", []string{"talking"}},
		{"How hard is it for you to do as you are told?", "q", 1, "obedience", []string{"talking"}},
		{"Tell me something you would refuse, and I will not ask for it.", "q", 2, "obedience", []string{"talking"}},
		{"Take this and put it where I tell you.", "a", 2, "obedience", []string{"talking"}},
		{"Do it again, slower, exactly the way I said it.", "a", 1, "obedience", []string{"slow"}},
		{"Do not speak unless I ask you something.", "a", 2, "obedience", []string{"silent"}},
		{"Ask me for the next instruction and wait.", "a", 1, "obedience", []string{"asking"}},
		{"Tell me what you would want to be told to do.", "q", 2, "obedience", []string{"talking"}},
		{"Get it wrong on purpose and tell me why.", "q", 2, "obedience", []string{"talking"}},
		{"Keep doing it until I say stop, even when it is boring.", "a", 2, "obedience", []string{"timed"}},
		{"You have one minute to do what I asked. Go.", "a", 2, "obedience", []string{"timed"}},
		{"Do the opposite of what you want to do, and tell me after.", "a", 2, "obedience", []string{"talking"}},
		{"Say yes to the next three things I ask, whatever they are.", "a", 2, "obedience", []string{"talking"}},
		{"Kneel and wait for the instruction.", "a", 1, "obedience", []string{"kneeling"}},
		{"Tell me when you nearly broke and did not.", "q", 1, "obedience", []string{"talking"}},
		{"Stay exactly as you are until I come back.", "a", 1, "obedience", []string{"alone", "timed"}},
		{"Tell me afterwards whether you wanted to disobey.", "q", 1, "obedience", []string{"aftercare", "talking"}},
	},
	"confession": {
		{"Tell me something you have never told me about wanting.", "q", 2, "confession", []string{"talking"}},
		{"What did you think about the last time you touched yourself?", "q", 2, "confession", []string{"talking"}},
		{"Tell me something you did that I do not know about.", "q", 2, "confession", []string{"talking"}},
		{"Say the thing you usually stop yourself from saying.", "a", 2, "confession", []string{"talking"}},
		{"Trade one: I tell you one, you tell me one.", "a", 2, "confession", []string{"talking"}},
		{"Tell me what you want that you think I would say no to.", "q", 2, "confession", []string{"talking"}},
		{"What is the most you have wanted me, and where were we?", "q", 1, "confession", []string{"talking"}},
		{"Tell me one thing you would want done to you that we have never done.", "q", 2, "confession", []string{"talking"}},
		{"Say it again, but this time do not soften it.", "a", 2, "confession", []string{"talking"}},
		{"Tell me something you thought about while we were doing it.", "q", 2, "confession", []string{"talking"}},
		{"What is the one thing you want to be asked for?", "q", 1, "confession", []string{"talking"}},
		{"Tell me the truth about what you want tonight, no polite version.", "q", 2, "confession", []string{"talking"}},
		{"Confess something small first. Then something bigger.", "a", 2, "confession", []string{"talking"}},
		{"Tell me what you would do if I said yes to anything.", "q", 2, "confession", []string{"talking"}},
		{"Say it looking at me, not at the wall.", "a", 1, "confession", []string{"visible"}},
		{"Tell me one thing you have never asked for because you were embarrassed.", "q", 2, "confession", []string{"talking"}},
		{"What do you want me to do about what you just said?", "q", 1, "confession", []string{"talking"}},
		{"Say it again tomorrow, if you still mean it.", "a", 1, "confession", []string{"aftercare"}},
		{"Tell me the thing you almost said and then did not.", "q", 2, "confession", []string{"talking"}},
		{"Tell me what you want to do about it right now.", "q", 1, "confession", []string{"talking"}},
	},
	"feet": {
		{"Kneel down and take my shoes off slowly.", "a", 1, "feet", []string{"kneeling", "slow"}},
		{"Kiss my feet and do not rush it.", "a", 1, "feet", []string{"slow"}},
		{"Rub my feet until I tell you to stop.", "a", 1, "feet", []string{"timed"}},
		{"Sit on the floor and put my feet in your lap.", "a", 1, "feet", []string{"kneeling"}},
		{"Tell me what you want to do with them.", "q", 1, "feet", []string{"talking"}},
		{"Does it do anything for you, honestly?", "q", 1, "feet", []string{"talking"}},
		{"Kiss each toe and count them out loud.", "a", 1, "feet", []string{"counting"}},
		{"Put them where you want them and tell me why.", "a", 2, "feet", []string{"talking"}},
		{"Keep my feet where they are and use your mouth.", "a", 2, "feet", []string{"slow"}},
		{"Stand on the bed and let me look up at you.", "a", 2, "feet", []string{"standing", "visible"}},
		{"Tell me what you would want me to do with them while you watch.", "q", 2, "feet", []string{"talking"}},
		{"Leave your shoes on and nothing else.", "a", 1, "feet", []string{"visible"}},
		{"Put your foot on my chest and hold it there.", "a", 2, "feet", []string{"held"}},
		{"Wash them first, slowly, and then we carry on.", "a", 1, "feet", []string{"slow"}},
		{"Tell me the last time you looked at mine.", "q", 1, "feet", []string{"talking"}},
		{"Rub them while we watch something and do not stop.", "a", 1, "feet", []string{"timed"}},
		{"Kiss the inside of my ankle and work up.", "a", 1, "feet", []string{"slow"}},
		{"Tell me if you want them bare or not.", "q", 1, "feet", []string{"talking"}},
		{"Do it again, and this time do not look at me.", "a", 1, "feet", []string{"cannot-see"}},
		{"Tell me afterwards whether you liked it more than you expected.", "q", 1, "feet", []string{"aftercare"}},
	},
	"photography": {
		{"Take one photo of me like this, and show me before you keep it.", "a", 1, "photography", []string{"visible"}},
		{"Tell me how to stand and then take it.", "a", 1, "photography", []string{"standing", "talking"}},
		{"Record a minute of this, and we watch it together after.", "a", 2, "photography", []string{"watched"}},
		{"Take it without my face in it.", "a", 1, "photography", []string{"visible"}},
		{"Tell me what you want a photo of, and I will decide.", "q", 2, "photography", []string{"talking"}},
		{"What would you want to look at later?", "q", 1, "photography", []string{"talking"}},
		{"Hold the camera yourself and do not stop recording.", "a", 2, "photography", []string{"visible"}},
		{"Take three, and delete two in front of me.", "a", 1, "photography", []string{"visible"}},
		{"Tell me where to put my hands for the photo.", "a", 1, "photography", []string{"talking"}},
		{"Set it up so we are both in it.", "a", 2, "photography", []string{"visible"}},
		{"Tell me what you would want me to send you when you are away.", "q", 2, "photography", []string{"talking"}},
		{"Take one now and keep it for yourself.", "a", 2, "photography", []string{"visible"}},
		{"Pose me. Do not ask, just move me.", "a", 2, "photography", []string{"visible"}},
		{"Film it and do not look at the screen.", "a", 2, "photography", []string{"watched"}},
		{"Tell me one thing you want recorded that we have never recorded.", "q", 2, "photography", []string{"talking"}},
		{"Delete everything at the end of the night.", "a", 1, "photography", []string{"aftercare"}},
		{"Take it in the mirror so we are both in the frame.", "a", 1, "photography", []string{"visible"}},
		{"Tell me how it feels to be looked at through it.", "q", 1, "photography", []string{"talking"}},
		{"Keep the camera down and just watch me instead.", "a", 1, "photography", []string{"watched"}},
		{"Tell me afterwards whether you want to do that again.", "q", 1, "photography", []string{"aftercare"}},
	},
}

func init() { loadKinkCards5() }

func loadKinkCards5() {
	for kink, list := range kinkCards5 {
		for i, k := range list {
			id := "kk5-" + kink + "-" + itoaSmall(i)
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
