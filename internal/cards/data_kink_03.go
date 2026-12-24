package cards

var kinkCards3 = map[string][]KinkCard{
	"oral": {
		{"On your knees. Do not start until I tell you.", "a", 1, "oral", []string{"kneeling", "timed"}},
		{"Take your time with it. Do not rush and do not stop.", "a", 2, "oral", []string{"slow"}},
		{"Look at me while you do it.", "a", 1, "oral", []string{"visible"}},
		{"Use your mouth and nothing else. Your hands stay where I can see them.", "a", 2, "oral", []string{"hands-behind"}},
		{"Tell me what you want me to do with my mouth before I do it.", "q", 1, "oral", []string{"talking"}},
		{"How long do you think you could keep going without a break?", "q", 1, "oral", []string{"timed"}},
		{"Do not stop when I tell you to. Keep going.", "a", 2, "oral", []string{"timed"}},
		{"Hold my head and decide the pace yourself.", "a", 2, "oral", []string{"held"}},
		{"Get under the table and stay there until I am finished.", "a", 2, "oral", []string{"alone", "timed"}},
		{"Say my name with your mouth full, or try to.", "a", 2, "oral", []string{"talking"}},
		{"Tell me the last time you thought about doing this, and where we were.", "q", 1, "oral", []string{"talking"}},
		{"Kneel in front of me and wait while I decide.", "a", 1, "oral", []string{"kneeling", "timed"}},
		{"Slow down. Much slower than that.", "a", 1, "oral", []string{"slow"}},
		{"Do it with the light on and your eyes open.", "a", 1, "oral", []string{"visible"}},
		{"Tell me what you want me to say while you are down there.", "q", 1, "oral", []string{"talking"}},
		{"Do not swallow until I tell you to.", "a", 3, "oral", []string{"timed"}},
		{"Start again, and this time do not stop until I say.", "a", 2, "oral", []string{"timed"}},
		{"Teach me how you want it. Say it while I do it.", "a", 2, "oral", []string{"talking"}},
		{"Sit on the edge of the bed and let me do the work.", "a", 1, "oral", []string{"slow"}},
		{"Afterwards, kiss me and do not wipe your mouth first.", "a", 2, "oral", []string{"hard-end"}},
	},
	"toys": {
		{"Pick one thing out of the drawer and bring it to me. I decide how it is used.", "a", 1, "toys", []string{"asking"}},
		{"Hold it there and do not move it until I say.", "a", 2, "toys", []string{"timed"}},
		{"You hold the control tonight. I do not get a say.", "a", 2, "toys", []string{"control"}},
		{"Use it on me while I tell you what to do with it.", "a", 2, "toys", []string{"talking"}},
		{"Tell me which one you want used on you, and why.", "q", 1, "toys", []string{"talking"}},
		{"What is the most you have used at once?", "q", 1, "toys", []string{"talking"}},
		{"Put it in and then sit with me and talk like nothing is happening.", "a", 2, "toys", []string{"timed", "talking"}},
		{"Turn it up each time I ask you a question and you answer wrong.", "a", 2, "toys", []string{"counting"}},
		{"Use it on yourself while I watch and do not stop early.", "a", 2, "toys", []string{"watched"}},
		{"Hide it in your hand and decide when I get it.", "a", 2, "toys", []string{"timed"}},
		{"Tell me what you would want done with it that we have not done.", "q", 2, "toys", []string{"talking"}},
		{"Leave it in while you make me something to drink.", "a", 2, "toys", []string{"timed"}},
		{"You choose. I do not want to know which one until it is on me.", "a", 2, "toys", []string{"cannot-see"}},
		{"Hold it against me and do not move it, no matter what I say.", "a", 2, "toys", []string{"held"}},
		{"Put it away when I tell you, not before.", "a", 1, "toys", []string{"timed"}},
		{"Tell me one thing you want to try with it that you have not said out loud.", "q", 2, "toys", []string{"talking"}},
		{"Let me watch you choose one, and then use it exactly as I say.", "a", 2, "toys", []string{"watched"}},
		{"Take it out and put it back in whenever I tell you, all evening.", "a", 2, "toys", []string{"timed"}},
		{"No hands tonight. Only what is in the drawer.", "a", 2, "toys", []string{"hands-behind"}},
		{"Tell me afterwards which part you would want again.", "q", 1, "toys", []string{"aftercare"}},
	},
	"roleplay": {
		{"We are strangers tonight. You do not know me yet. Start the conversation.", "a", 1, "roleplay", []string{"talking"}},
		{"You are the one in charge of this room. Tell me what to do first.", "a", 2, "roleplay", []string{"talking"}},
		{"I am someone who works for you. Give me my first instruction.", "a", 1, "roleplay", []string{"talking"}},
		{"Stay in character no matter what I say. Do not break.", "a", 2, "roleplay", []string{"talking"}},
		{"Pick a name for me tonight and only use that.", "a", 1, "roleplay", []string{"talking"}},
		{"What is the scene you have thought about but never said?", "q", 2, "roleplay", []string{"talking"}},
		{"Who are you tonight, and what do you want from me?", "q", 1, "roleplay", []string{"talking"}},
		{"We are somewhere we should not be. Act like someone could walk in.", "a", 2, "roleplay", []string{"risk"}},
		{"You are being kept after. Explain yourself.", "a", 2, "roleplay", []string{"talking"}},
		{"I am going to ask you questions and you will answer as someone else.", "a", 1, "roleplay", []string{"talking"}},
		{"Tell me what happens next in the scene, out loud, before we do it.", "q", 2, "roleplay", []string{"talking"}},
		{"You are not allowed to use my real name tonight.", "a", 1, "roleplay", []string{"talking"}},
		{"Start in the middle of the scene, as if we have been at it for an hour.", "a", 2, "roleplay", []string{"talking"}},
		{"Keep the character even when I ask you something real.", "a", 2, "roleplay", []string{"talking"}},
		{"Tell me what you want me to be tonight, and I will be it.", "q", 1, "roleplay", []string{"talking"}},
		{"You are going to be told off, and you are going to take it.", "a", 2, "roleplay", []string{"talking"}},
		{"Dress for the part before you come in.", "a", 1, "roleplay", []string{"visible"}},
		{"Say the first line of the scene and wait for mine.", "a", 1, "roleplay", []string{"talking"}},
		{"When the scene ends, tell me which part was real.", "q", 1, "roleplay", []string{"aftercare", "talking"}},
		{"Choose the scene and do not tell me what it is. I will work it out.", "a", 2, "roleplay", []string{"cannot-see"}},
	},
	"exhibition": {
		{"Open the window and leave it open.", "a", 2, "exhibition", []string{"risk"}},
		{"Stand on the balcony for a minute and then come back in.", "a", 2, "exhibition", []string{"risk", "standing"}},
		{"Leave the light on and the curtains open.", "a", 1, "exhibition", []string{"visible"}},
		{"Take a photo of me like this and show it to me.", "a", 2, "exhibition", []string{"visible"}},
		{"Tell me what you would do if someone could see us right now.", "q", 2, "exhibition", []string{"talking"}},
		{"Which is worse for you: being seen, or being heard?", "q", 1, "exhibition", []string{"talking"}},
		{"Do it in the car, parked, and do not stop when a car goes past.", "a", 2, "exhibition", []string{"risk"}},
		{"Describe me out loud as if you were telling someone else.", "a", 2, "exhibition", []string{"talking"}},
		{"Be louder than you would normally be.", "a", 1, "exhibition", []string{"talking"}},
		{"Stand at the window and do not move away from it.", "a", 2, "exhibition", []string{"standing", "visible"}},
		{"Tell me the last time you wanted to be caught.", "q", 1, "exhibition", []string{"talking"}},
		{"Take something off outside and bring it back in.", "a", 2, "exhibition", []string{"risk"}},
		{"Leave the door unlocked tonight.", "a", 1, "exhibition", []string{"risk"}},
		{"Let me take a photo and then decide whether we keep it.", "a", 2, "exhibition", []string{"visible"}},
		{"Tell me what you would want someone to see.", "q", 2, "exhibition", []string{"talking"}},
		{"Do it with the lights on and the door open a little.", "a", 1, "exhibition", []string{"risk", "visible"}},
		{"Say something out loud that you would only say if someone could hear.", "a", 2, "exhibition", []string{"talking"}},
		{"Stand outside the door for a minute before you come in.", "a", 1, "exhibition", []string{"alone"}},
		{"Tell me afterwards whether you wanted more of it.", "q", 1, "exhibition", []string{"aftercare"}},
		{"Choose somewhere outside the house and tell me what you would do there.", "q", 2, "exhibition", []string{"talking"}},
	},
}

func init() { loadKinkCards3() }

func loadKinkCards3() {
	for kink, list := range kinkCards3 {
		for i, k := range list {
			id := "kk3-" + kink + "-" + itoaSmall(i)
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
