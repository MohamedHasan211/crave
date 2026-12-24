package cards

var kinkCards8 = map[string][]KinkCard{
	"oral": {
		{"Down on your knees and wait for me to say go.", "a", 1, "oral", []string{"kneeling", "timed"}},
		{"Do not use your hands at all tonight.", "a", 2, "oral", []string{"hands-behind"}},
		{"Tell me when you are going to stop before you stop.", "a", 2, "oral", []string{"talking"}},
		{"Do it while I stand over you and do not look up.", "a", 2, "oral", []string{"kneeling"}},
		{"Tell me what you want me to do with my mouth, and then wait.", "q", 2, "oral", []string{"talking"}},
		{"Stay there after I finish and do not get up until I say.", "a", 2, "oral", []string{"timed"}},
		{"Slower than that, and do not speed up until I tell you.", "a", 1, "oral", []string{"slow"}},
		{"Take it as deep as you can and stay there.", "a", 3, "oral", []string{"timed"}},
		{"Tell me what you are thinking while you do it.", "q", 2, "oral", []string{"talking"}},
		{"I want you to ask first, every time.", "a", 1, "oral", []string{"asking"}},
		{"Do it in the dark and do not stop when I move.", "a", 2, "oral", []string{"cannot-see"}},
		{"Hold my hips and decide the pace.", "a", 2, "oral", []string{"held"}},
		{"Tell me how it tastes.", "q", 2, "oral", []string{"talking"}},
		{"Do not stop until I tell you, even if it is a while.", "a", 2, "oral", []string{"timed"}},
		{"Kneel and put your hands behind your back first.", "a", 1, "oral", []string{"kneeling", "hands-behind"}},
		{"Let me hold your head and do not resist.", "a", 2, "oral", []string{"held"}},
		{"Say something to me with your mouth full.", "a", 2, "oral", []string{"talking"}},
		{"Stop right before and wait for me to ask.", "a", 2, "oral", []string{"teased"}},
		{"Do it with the light on and keep your eyes up.", "a", 1, "oral", []string{"visible"}},
		{"Tell me afterwards if you wanted to stop and did not.", "q", 2, "oral", []string{"aftercare"}},
	},
	"anal": {
		{"Lie on your side and hold still while I get ready.", "a", 2, "anal", []string{"slow"}},
		{"Tell me when you are ready and not before.", "a", 2, "anal", []string{"talking"}},
		{"Start slow and do not speed up until I ask.", "a", 2, "anal", []string{"slow"}},
		{"Get on all fours and do not look back at me.", "a", 2, "anal", []string{"face-down"}},
		{"Tell me what you are nervous about, honestly.", "q", 2, "anal", []string{"talking"}},
		{"Use more than you think you need.", "a", 1, "anal", []string{"slow"}},
		{"Stay still for a minute and let yourself get used to it.", "a", 2, "anal", []string{"timed"}},
		{"Talk to me the whole time, do not go quiet.", "a", 2, "anal", []string{"talking"}},
		{"Push back against me and set the pace.", "a", 2, "anal", []string{"control"}},
		{"Tell me when it is too much and I will stop straight away.", "a", 1, "anal", []string{"timed"}},
		{"Do it harder, but keep it slow.", "a", 2, "anal", []string{"slow"}},
		{"Tell me what you want me to say while it happens.", "q", 2, "anal", []string{"talking"}},
		{"Take it out and put it back in when I tell you.", "a", 2, "anal", []string{"timed"}},
		{"Hold my hand and do not let go.", "a", 1, "anal", []string{"slow"}},
		{"Tell me afterwards how it was different from what you expected.", "q", 2, "anal", []string{"aftercare"}},
		{"Face me this time, and do not look away.", "a", 2, "anal", []string{"visible"}},
		{"Use your fingers first and let me watch you do it.", "a", 2, "anal", []string{"watched"}},
		{"Ask me for it properly, and then wait.", "a", 2, "anal", []string{"asking"}},
		{"Do not move until I tell you that you can.", "a", 2, "anal", []string{"held"}},
		{"Stay close afterwards and do not get up.", "a", 1, "anal", []string{"aftercare"}},
	},
	"toys": {
		{"Get it out and put it where I tell you.", "a", 2, "toys", []string{"talking"}},
		{"Hold it there and do not move it, even when I ask.", "a", 2, "toys", []string{"held"}},
		{"Turn it up one setting each time I count.", "a", 2, "toys", []string{"counting"}},
		{"Tell me which one you are most nervous about.", "q", 1, "toys", []string{"talking"}},
		{"Use it on yourself while I talk to you about something else.", "a", 2, "toys", []string{"talking"}},
		{"You are not allowed to finish until I say, and it stays on.", "a", 2, "toys", []string{"timed"}},
		{"Put it in and go and answer the door if anyone knocks.", "a", 2, "toys", []string{"risk"}},
		{"Tell me what you want done with it that you have never asked for.", "q", 2, "toys", []string{"talking"}},
		{"Take it out with your hand only and do not look.", "a", 1, "toys", []string{"cannot-see"}},
		{"Wear it out tonight and do not tell me when you turn it on.", "a", 2, "toys", []string{"hidden"}},
		{"Use two at once and tell me which one is doing more.", "a", 2, "toys", []string{"talking"}},
		{"Tell me when you are close and then stop it completely.", "a", 2, "toys", []string{"teased"}},
		{"Give me the control and do not ask for it back.", "a", 2, "toys", []string{"control"}},
		{"Put it away and use your hands instead.", "a", 1, "toys", []string{"slow"}},
		{"Tell me what it felt like ten minutes after we stopped.", "q", 1, "toys", []string{"aftercare"}},
		{"Do it while you are tied and cannot reach it.", "a", 2, "toys", []string{"hands-behind"}},
		{"Pick the one you like least and use it anyway.", "a", 2, "toys", []string{"talking"}},
		{"Tell me what you would want me to do with it while you watch.", "q", 2, "toys", []string{"talking"}},
		{"Keep it on until I tell you, and do not complain once.", "a", 2, "toys", []string{"timed"}},
		{"Tell me one thing you would want to try next time.", "q", 1, "toys", []string{"aftercare"}},
	},
	"tease": {
		{"Come here and then stop before you touch me.", "a", 1, "tease", []string{"slow"}},
		{"Tell me what you would do if I let you, and do not do it.", "q", 2, "tease", []string{"talking"}},
		{"One more minute, and then one more after that.", "a", 2, "tease", []string{"timed"}},
		{"Take it off and then put it straight back on.", "a", 1, "tease", []string{"slow"}},
		{"You can touch everywhere except where you want to.", "a", 2, "tease", []string{"teased"}},
		{"Say please, and I will think about it later.", "a", 1, "tease", []string{"asking"}},
		{"Stop every time I say your name.", "a", 2, "tease", []string{"timed"}},
		{"Tell me how long you have been waiting.", "q", 1, "tease", []string{"talking"}},
		{"Keep your hands to yourself for the next ten minutes.", "a", 2, "tease", []string{"timed"}},
		{"Kiss me and then walk away.", "a", 1, "tease", []string{"slow"}},
		{"Get undressed and then sit there and do nothing.", "a", 2, "tease", []string{"visible"}},
		{"Tell me what you want and I will decide when you get it.", "q", 2, "tease", []string{"talking"}},
		{"I am going to stop right at the end. Do not be annoyed.", "a", 3, "tease", []string{"denied"}},
		{"Ask me three times before anything happens.", "a", 2, "tease", []string{"asking", "counting"}},
		{"Tell me what makes it worse for you.", "q", 2, "tease", []string{"talking"}},
		{"Touch me through my clothes and nothing more.", "a", 1, "tease", []string{"teased"}},
		{"Wait for me here and do not do anything while I am gone.", "a", 2, "tease", []string{"alone"}},
		{"Tell me when you almost gave in.", "q", 2, "tease", []string{"talking"}},
		{"Do it all again, and slower this time.", "a", 2, "tease", []string{"slow"}},
		{"Tell me afterwards whether you would want that again.", "q", 1, "tease", []string{"aftercare"}},
	},
	"dirtytalk": {
		{"Tell me what you want, in one sentence, no softening.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Describe what you are going to do before you do it.", "a", 1, "dirtytalk", []string{"talking"}},
		{"Say it again with my name in it.", "a", 1, "dirtytalk", []string{"talking"}},
		{"Tell me what you want me to say, word for word.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Talk to me the whole time and do not stop.", "a", 2, "dirtytalk", []string{"talking"}},
		{"Say what you are thinking, even the part you would normally keep.", "a", 2, "dirtytalk", []string{"talking"}},
		{"Tell me the last thing you wanted to say and did not.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Say it in my ear and do not laugh.", "a", 1, "dirtytalk", []string{"talking"}},
		{"Describe the room and what you want to happen in it.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Repeat after me and do not change a word.", "a", 1, "dirtytalk", []string{"talking"}},
		{"Tell me what you would say to me if I could not answer.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Say something you have never said out loud before.", "a", 2, "dirtytalk", []string{"talking"}},
		{"Tell me what you want to hear right before it happens.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Talk to me while I do this, and do not stop for anything.", "a", 2, "dirtytalk", []string{"talking"}},
		{"Say the filthiest thing you can and then look at me.", "a", 2, "dirtytalk", []string{"talking"}},
		{"Tell me what you are going to do tomorrow, in detail.", "q", 2, "dirtytalk", []string{"talking"}},
		{"Whisper it so I have to ask you to say it again.", "a", 1, "dirtytalk", []string{"talking"}},
		{"Tell me what you want me to call you.", "q", 1, "dirtytalk", []string{"talking"}},
		{"Say it out loud while you watch my face.", "a", 2, "dirtytalk", []string{"visible"}},
		{"Tell me afterwards which thing you said that you meant most.", "q", 1, "dirtytalk", []string{"aftercare"}},
	},
}

func init() { loadKinkCards8() }

func loadKinkCards8() {
	for kink, list := range kinkCards8 {
		for i, k := range list {
			id := "kk8-" + kink + "-" + itoaSmall(i)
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
