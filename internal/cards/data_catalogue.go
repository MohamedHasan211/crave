package cards

// The Catalogue: a list you tick, and the night only deals from what is ticked.

type CatItem struct {
	ID      string   `json:"id"`
	Group   string   `json:"group"`
	Text    string   `json:"text"`
	Type    string   `json:"type"`
	Chapter int      `json:"chapter"`
	Tone    string   `json:"tone"`
	Level   int      `json:"level"`
	Reverse bool     `json:"reverse"`
	Kink    string   `json:"kink"`
	Tags    []string `json:"tags,omitempty"`
}

type CatGroup struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Line  string `json:"line"`
}

var CatGroups = []CatGroup{
	{"talk", "Talking", "Questions and confessions, no touching."},
	{"near", "Closeness", "Close, breathing, holding, no sex."},
	{"challenge", "Challenge", "Patience games, waiting, being pushed."},
	{"power", "Power", "Orders and obeying, he leads."},
	{"reverse", "Power reversed", "She leads, he does what he is told."},
	{"touch", "Touch", "Real touching, no sex."},
	{"pace", "Pace", "Time control: wait, stop, go on."},
	{"sex", "Sex", "Straight, no dressing it up."},
}

var Catalogue = []CatItem{
	{"t01", "talk", "What is one thing you want from me and are too shy to ask for?", "q", 0, "near", 0, false, "", nil},
	{"t02", "talk", "When did you last want me and say nothing? Say where and when.", "q", 0, "near", 0, false, "", nil},
	{"t03", "talk", "Say one thing about my body you like, and look at me while you say it.", "a", 0, "near", 0, false, "", nil},
	{"t04", "talk", "What do you want me to do that you cannot ask for in words?", "q", 1, "confess", 1, false, "", nil},
	{"t05", "talk", "Say the biggest thing you are afraid to tell me. If you cannot, say the first word.", "q", 1, "confess", 1, false, "", nil},
	{"t06", "talk", "Tell me about the first time you wanted me. In detail.", "q", 2, "deep", 1, false, "", nil},
	{"t07", "talk", "Say what you want me to say to you while I am inside you. The exact words.", "q", 2, "fire", 2, false, "", nil},
	{"t08", "talk", "Say one thing you will remember from tonight, now, before it ends.", "q", 4, "talk", 1, false, "", nil},
	{"n01", "near", "Put your forehead on mine and say nothing for a minute.", "a", 0, "near", 0, false, "", nil},
	{"n02", "near", "Hold me without talking, and let your breathing slow down first.", "a", 0, "near", 0, false, "", nil},
	{"n03", "near", "Sit next to me, shoulder to shoulder, your hand in mine, ten minutes.", "a", 0, "near", 0, false, "", nil},
	{"n04", "near", "Look at me without talking. If you laugh, we start again.", "a", 0, "near", 0, false, "", nil},
	{"n05", "near", "Tell me what makes you feel safe with me, and what scares you.", "q", 1, "confess", 1, false, "", nil},
	{"n06", "near", "Put your head on my chest, listen to my heart, then tell me what you felt.", "a", 1, "near", 1, false, "", nil},
	{"n07", "near", "Lie next to me a while and hold me, nothing else.", "a", 3, "calm", 0, false, "", nil},
	{"n08", "near", "Let us talk about the first thing you liked in me, while we are close.", "q", 4, "talk", 0, false, "", nil},
	{"c01", "challenge", "Sit still for two minutes and do not move while I watch you.", "a", 0, "chal", 0, false, "", nil},
	{"c02", "challenge", "Count to twenty out loud while you look at me, and I say nothing.", "a", 0, "chal", 0, false, "", nil},
	{"c03", "challenge", "You get one sentence for the next minute. One.", "a", 1, "order", 1, false, "", nil},
	{"c04", "challenge", "Walk across the room slowly in front of me, and do not laugh.", "a", 1, "chal", 1, false, "", nil},
	{"c05", "challenge", "Wait by the door until I call you, and do not knock.", "a", 1, "order", 1, false, "", nil},
	{"c06", "challenge", "Put your hands behind your back and let me decide when I touch you.", "a", 2, "fire", 2, false, "", nil},
	{"c07", "challenge", "If you speak without permission, we start again.", "a", 2, "fire", 2, false, "", nil},
	{"c08", "challenge", "Two of the challenges above, one after the other, no break.", "c", 2, "fire", 2, false, "", nil},
	{"p01", "power", "Stand there, hands at your sides, until I say otherwise.", "a", 0, "chal", 0, false, "", nil},
	{"p02", "power", "Get on your knees, look at me, and say nothing.", "a", 1, "order", 1, false, "", nil},
	{"p03", "power", "Say: I am yours tonight. Then wait for the next order.", "a", 1, "order", 1, false, "", nil},
	{"p04", "power", "Choose: do as you are told now, or wait while I make it harder.", "c", 1, "order", 1, false, "", nil},
	{"p05", "power", "Hands behind your back. Walk in front of me the way I want.", "a", 2, "fire", 2, false, "", nil},
	{"p06", "power", "Ask my permission before anything you do tonight.", "a", 2, "fire", 2, false, "", nil},
	{"p07", "power", "Tell me what you want me to keep from you, and I decide.", "q", 2, "fire", 2, false, "", nil},
	{"p08", "power", "Thank me for every order you carried out, while we close the night.", "a", 4, "talk", 1, false, "", nil},
	{"r01", "reverse", "Sit down and put your hands away. I decide when I touch you.", "a", 0, "near", 0, true, "", nil},
	{"r02", "reverse", "Tell me what you want me to do to you, then wait for my permission.", "q", 0, "near", 0, true, "", nil},
	{"r03", "reverse", "You do not touch me until I say so. If you forget, we start again.", "a", 1, "order", 1, true, "", nil},
	{"r04", "reverse", "Go and get what I am about to ask for, then come back on your knees.", "a", 1, "order", 1, true, "", nil},
	{"r05", "reverse", "Ask permission for everything tonight, even to speak.", "a", 2, "fire", 2, true, "", nil},
	{"r06", "reverse", "Choose: I make you wait, or I make you do what I want right now.", "c", 2, "fire", 2, true, "", nil},
	{"r07", "reverse", "Put your hands above your head and let me decide the rest.", "a", 2, "fire", 2, true, "", nil},
	{"r08", "reverse", "Tell me one thing you gave up control of tonight. Straight.", "q", 4, "talk", 1, true, "", nil},
	{"t01", "touch", "Keep your hand on my throat for one second, then take it away.", "a", 0, "chal", 0, false, "", nil},
	{"t02", "touch", "Touch my shoulder with the back of your hand, slowly, without talking.", "a", 0, "near", 0, false, "", nil},
	{"t03", "touch", "Let your hair touch my face and let me feel it.", "a", 1, "near", 1, false, "", nil},
	{"t04", "touch", "Touch me in one place only, and I say go on or stop.", "a", 1, "order", 1, false, "", nil},
	{"t05", "touch", "Choose: a slow touch or a hard one. One only.", "c", 1, "chal", 1, false, "", nil},
	{"t06", "touch", "Keep your hand exactly where it is for a minute, and do not move it.", "a", 2, "fire", 2, false, "", nil},
	{"t07", "touch", "Close your eyes and let me touch you without knowing where from.", "a", 2, "fire", 2, false, "", nil},
	{"t08", "touch", "Tell me where you want my hand right now. Straight.", "q", 2, "fire", 2, false, "", nil},
	{"p01", "pace", "Wait ten seconds before you come near me, and I count.", "a", 0, "chal", 0, false, "", nil},
	{"p02", "pace", "Keep it slow tonight, and I say when to speed up.", "a", 1, "order", 1, false, "", nil},
	{"p03", "pace", "If you feel you are close, say not yet, and we carry on after a while.", "a", 1, "order", 1, false, "", nil},
	{"p04", "pace", "Choose: I slow it down, or I stop it for a full minute.", "c", 2, "fire", 2, false, "", nil},
	{"p05", "pace", "You do not go on until I say go, no matter what.", "a", 2, "fire", 2, false, "", nil},
	{"p06", "pace", "I decide when you stop and when you go on. You just do it.", "a", 2, "fire", 2, false, "", nil},
	{"p07", "pace", "After everything, let us sit a minute in silence and look at each other.", "a", 3, "calm", 0, false, "", nil},
	{"p08", "pace", "Before we sleep, tell me the best moment of the night.", "q", 4, "talk", 0, false, "", nil},
	{"s01", "sex", "Choose: we start slow, or we start right now. One.", "c", 1, "order", 1, false, "", nil},
	{"s02", "sex", "Tell me what you want me to do to you right now. The words.", "q", 2, "fire", 2, false, "", nil},
	{"s03", "sex", "Clothes off, hands behind your back, until I touch you.", "a", 2, "fire", 2, false, "", nil},
	{"s04", "sex", "Get on your knees and use your mouth until I say stop.", "a", 2, "fire", 2, false, "", nil},
	{"s05", "sex", "Choose: I set the pace, or you do.", "c", 2, "fire", 2, false, "", nil},
	{"s06", "sex", "Get on top of me and I decide everything tonight.", "a", 2, "fire", 2, false, "", nil},
	{"s07", "sex", "Tell me exactly what you want, then wait for my permission.", "q", 2, "fire", 2, false, "", nil},
	{"s08", "sex", "After we finish, stay holding me without talking.", "a", 3, "calm", 1, false, "", nil},
}

func catItem(id string) (CatItem, bool) {
	for _, it := range Catalogue {
		if it.ID == id {
			return it, true
		}
	}
	return CatItem{}, false
}

// ItemByID finds one catalogue entry by its id.
func ItemByID(id string) (CatItem, bool) {
	for _, it := range Catalogue {
		if it.ID == id {
			return it, true
		}
	}
	return CatItem{}, false
}
