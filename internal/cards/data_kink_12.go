package cards

var kinkCards12 = map[string][]KinkCard{
	"sleep": {
		{"Wake me at three and do not explain.", "a", 2, "sleep", []string{"talking"}},
		{"Come to bed and start something while I am barely awake.", "a", 2, "sleep", []string{"slow"}},
		{"Quietly, in the dark, and do not put the light on.", "a", 1, "sleep", []string{"cannot-see", "silent"}},
		{"What do you want to wake up to?", "q", 1, "sleep", []string{"talking"}},
		{"What were you thinking about before you fell asleep?", "q", 1, "sleep", []string{"talking"}},
		{"Stay awake until I am asleep and then do what you want.", "a", 2, "sleep", []string{"alone"}},
		{"You decide when I am allowed to sleep tonight.", "a", 2, "sleep", []string{"timed"}},
		{"What would you do if I was asleep and you wanted me?", "q", 2, "sleep", []string{"talking"}},
		{"Get in and hold me until I wake up.", "a", 1, "sleep", []string{"aftercare"}},
		{"Set an alarm for the middle of the night and say nothing about it.", "a", 2, "sleep", []string{"timed"}},
		{"Tell me the last thing you wanted at three in the morning.", "q", 1, "sleep", []string{"talking"}},
		{"Start it and stop when I am nearly awake.", "a", 2, "sleep", []string{"teased"}},
		{"Whisper it while I am still half under.", "a", 2, "sleep", []string{"talking"}},
		{"Do not wake me. Let me find you.", "a", 1, "sleep", []string{"slow"}},
		{"Tell me exactly how you want to be woken.", "q", 2, "sleep", []string{"talking"}},
		{"Lie still and do not move until I do something.", "a", 1, "sleep", []string{"held"}},
		{"Say my name until I wake, then say it again.", "a", 1, "sleep", []string{"talking"}},
		{"In the morning, before either of us speaks.", "a", 1, "sleep", []string{"silent"}},
		{"Would you want me to wake you like that?", "q", 1, "sleep", []string{"talking"}},
		{"Tell me afterwards if you were awake the whole time.", "q", 1, "sleep", []string{"aftercare"}},
	},
	"confession": {
		{"Tell me one thing you want that you have never said.", "q", 2, "confession", []string{"talking"}},
		{"What did you think about the last time you were alone?", "q", 2, "confession", []string{"talking"}},
		{"Tell me something you did that I do not know.", "q", 2, "confession", []string{"talking"}},
		{"Say the thing you stop yourself from saying.", "a", 2, "confession", []string{"talking"}},
		{"One each. You start.", "a", 2, "confession", []string{"talking"}},
		{"What do you want that you think I would refuse?", "q", 2, "confession", []string{"talking"}},
		{"When did you want me most, and where were we?", "q", 1, "confession", []string{"talking"}},
		{"Tell me one thing we have never done that you want.", "q", 2, "confession", []string{"talking"}},
		{"Say it again without softening it.", "a", 2, "confession", []string{"talking"}},
		{"What were you thinking about while we were doing it?", "q", 2, "confession", []string{"talking"}},
		{"What is the one thing you want to be asked for?", "q", 1, "confession", []string{"talking"}},
		{"The truth about tonight, no polite version.", "q", 2, "confession", []string{"talking"}},
		{"Something small first, then something bigger.", "a", 2, "confession", []string{"talking"}},
		{"What would you do if I said yes to anything?", "q", 2, "confession", []string{"talking"}},
		{"Say it to my face, not the wall.", "a", 1, "confession", []string{"visible"}},
		{"What have you never asked for because you were embarrassed?", "q", 2, "confession", []string{"talking"}},
		{"What do you want me to do about what you just said?", "q", 1, "confession", []string{"talking"}},
		{"Tell me tomorrow if you still mean it.", "a", 1, "confession", []string{"aftercare"}},
		{"Tell me the thing you almost said.", "q", 2, "confession", []string{"talking"}},
		{"And what do you want to do about it right now?", "q", 1, "confession", []string{"talking"}},
	},
	"massage": {
		{"Face down, and do not talk.", "a", 1, "massage", []string{"face-down", "silent"}},
		{"Warm the oil in your hands before you touch me.", "a", 1, "massage", []string{"slow"}},
		{"Start at my shoulders and do not stop until I say.", "a", 1, "massage", []string{"timed"}},
		{"Where do you want me to start?", "q", 1, "massage", []string{"talking"}},
		{"How hard tonight?", "q", 1, "massage", []string{"talking"}},
		{"Everywhere, not only where you think I want it.", "a", 2, "massage", []string{"slow"}},
		{"Stand behind me and do my neck while I sit.", "a", 1, "massage", []string{"standing"}},
		{"Use your whole hand, not your fingertips.", "a", 1, "massage", []string{"slow"}},
		{"Do my feet and take your time.", "a", 1, "massage", []string{"slow"}},
		{"Turn over and do the front now.", "a", 1, "massage", []string{"slow"}},
		{"What do you want after this?", "q", 2, "massage", []string{"talking"}},
		{"Keep going even when I say it is enough.", "a", 2, "massage", []string{"timed"}},
		{"In the dark, and do not say a word.", "a", 1, "massage", []string{"silent"}},
		{"Use something warm instead of your hands.", "a", 2, "massage", []string{"slow"}},
		{"Where is the one place you never let me touch?", "q", 2, "massage", []string{"talking"}},
		{"Until I fall asleep, then stop.", "a", 1, "massage", []string{"timed"}},
		{"You do me for as long as I did you.", "a", 2, "massage", []string{"timed"}},
		{"Slow enough that I lose track of the time.", "a", 1, "massage", []string{"slow"}},
		{"Stay after and do not get up.", "a", 1, "massage", []string{"aftercare"}},
		{"What were you thinking while you did it?", "q", 1, "massage", []string{"aftercare", "talking"}},
	},
	"feet": {
		{"Kneel and take my shoes off slowly.", "a", 1, "feet", []string{"kneeling", "slow"}},
		{"Kiss them and do not hurry.", "a", 1, "feet", []string{"slow"}},
		{"Rub them until I tell you to stop.", "a", 1, "feet", []string{"timed"}},
		{"Sit on the floor with them in your lap.", "a", 1, "feet", []string{"kneeling"}},
		{"What do you want to do with them?", "q", 1, "feet", []string{"talking"}},
		{"Does it do anything for you, honestly?", "q", 1, "feet", []string{"talking"}},
		{"Kiss each toe and count them.", "a", 1, "feet", []string{"counting"}},
		{"Put them where you want them and say why.", "a", 2, "feet", []string{"talking"}},
		{"Keep them still and use your mouth.", "a", 2, "feet", []string{"slow"}},
		{"Stand on the bed and let me look up at you.", "a", 2, "feet", []string{"standing", "visible"}},
		{"What would you want me to do with them while you watch?", "q", 2, "feet", []string{"talking"}},
		{"Shoes on and nothing else.", "a", 1, "feet", []string{"visible"}},
		{"Put your foot on my chest and keep it there.", "a", 2, "feet", []string{"held"}},
		{"Wash them first, slowly, then we carry on.", "a", 1, "feet", []string{"slow"}},
		{"When did you last look at mine?", "q", 1, "feet", []string{"talking"}},
		{"Rub them while we watch something and do not stop.", "a", 1, "feet", []string{"timed"}},
		{"Kiss my ankle and work up.", "a", 1, "feet", []string{"slow"}},
		{"Do you want them bare or not?", "q", 1, "feet", []string{"talking"}},
		{"Again, and this time do not look at me.", "a", 1, "feet", []string{"cannot-see"}},
		{"Did you like it more than you expected?", "q", 1, "feet", []string{"aftercare"}},
	},
}

func init() { loadKinkCards12() }

func loadKinkCards12() {
	for kink, list := range kinkCards12 {
		for i, k := range list {
			id := "kk12-" + kink + "-" + itoaSmall(i)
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
