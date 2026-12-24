package cards

// Questions: plain English, one file, so it can be swapped for another language without touching code.

type Question struct {
	ID      string   `json:"id"`
	Group   string   `json:"group"`
	Text    string   `json:"text"`
	Chapter int      `json:"chapter"`
	Tone    string   `json:"tone"`
	Level   int      `json:"level"`
	Themes  []string `json:"themes"`
	Kink    string   `json:"kink"`
}

var Questions = []Question{
	{"q-t01", "talk", "What do you want from me that you are too shy to ask for out loud?", 0, "near", 0, nil, ""},
	{"q-t02", "talk", "When was the last time you wanted me and said nothing? Where were you?", 0, "near", 0, nil, ""},
	{"q-t03", "talk", "What is the one thing you never say because you think it will upset me?", 0, "confess", 0, nil, ""},
	{"q-t04", "talk", "If I asked you for one thing about you I do not know, what would you say?", 0, "near", 0, nil, ""},
	{"q-t05", "talk", "When did you last want me and I had no idea?", 1, "confess", 1, nil, ""},
	{"q-t06", "talk", "What first pulled you to me? Say it straight, not a compliment.", 1, "near", 1, nil, ""},
	{"q-t07", "talk", "What do you want me to say to you while I am inside you?", 2, "fire", 2, nil, ""},
	{"q-t08", "talk", "What were you thinking when you looked at me just now?", 2, "fire", 2, nil, ""},
	{"q-t09", "talk", "What did we do once that you wish we had done again?", 2, "deep", 1, nil, ""},
	{"q-t10", "talk", "If tonight was the last night, how would you spend it with me?", 2, "deep", 2, nil, ""},
	{"q-t11", "talk", "What is the best thing that ever happened between us that you never tell anyone?", 3, "calm", 1, nil, ""},
	{"q-t12", "talk", "What is one thing you will still remember about tonight tomorrow?", 4, "talk", 1, nil, ""},
	{"q-n01", "near", "When did you last feel safe with me? Where were you?", 0, "near", 0, nil, ""},
	{"q-n02", "near", "What makes you feel safe with me without a word?", 0, "near", 0, nil, ""},
	{"q-n03", "near", "Which touch calms you down? Not the one that turns you on, the one that settles you.", 0, "near", 0, nil, ""},
	{"q-n04", "near", "Do you remember the first time you fell asleep holding my hand? What did it feel like?", 0, "near", 0, nil, ""},
	{"q-n05", "near", "What are you scared of losing in me?", 1, "confess", 1, nil, ""},
	{"q-n06", "near", "When did you feel closer to me than to anyone?", 1, "confess", 1, nil, ""},
	{"q-n07", "near", "What do you want us to do while we are holding each other?", 1, "near", 1, nil, ""},
	{"q-n08", "near", "What do you like most about my voice?", 2, "deep", 1, nil, ""},
	{"q-n09", "near", "If I said drop everything and sit with me, what would you drop?", 2, "deep", 1, nil, ""},
	{"q-n10", "near", "What makes you feel you want to stay with me for good?", 2, "deep", 2, nil, ""},
	{"q-n11", "near", "What is the thing I did that made you love me more?", 3, "calm", 1, nil, ""},
	{"q-n12", "near", "What do you want me to tell you every day that I never say?", 4, "talk", 1, nil, ""},
	{"q-c01", "challenge", "What is the hardest thing about you to ask for?", 0, "chal", 0, nil, ""},
	{"q-c02", "challenge", "When someone tells you to do something you do not want, what is your first move?", 0, "chal", 0, nil, ""},
	{"q-c03", "challenge", "What makes you push back and not do what you were told?", 1, "chal", 1, nil, ""},
	{"q-c04", "challenge", "When did someone last beat you at something? Were you happy or angry?", 1, "chal", 1, nil, ""},
	{"q-c05", "challenge", "If I said do not move until I say so, how long would you last?", 1, "order", 1, nil, ""},
	{"q-c06", "challenge", "What makes you lose your temper in a challenge?", 2, "fire", 2, nil, ""},
	{"q-c07", "challenge", "What is something you wish someone would make you do?", 2, "fire", 2, nil, ""},
	{"q-c08", "challenge", "If you break a rule, what should happen to you?", 2, "fire", 2, nil, ""},
	{"q-c09", "challenge", "What are you most afraid of doing in front of me? Why?", 2, "confess", 2, nil, ""},
	{"q-c10", "challenge", "If I told you to wait, would you really wait or try it anyway?", 2, "order", 2, nil, ""},
	{"q-c11", "challenge", "What did you get out of holding on longer than you wanted?", 3, "calm", 1, nil, ""},
	{"q-c12", "challenge", "What challenge do you want next time?", 4, "talk", 1, nil, ""},
	{"q-p01", "power", "What lets you hand yourself over to someone else leading?", 0, "chal", 0, nil, ""},
	{"q-p02", "power", "What is the first thing that scares you when someone else is giving the orders?", 0, "chal", 0, nil, ""},
	{"q-p03", "power", "When did you last want to hand everything to someone else?", 1, "order", 1, nil, ""},
	{"q-p04", "power", "What order do you want to hear from me and cannot ask for?", 1, "order", 1, nil, ""},
	{"q-p05", "power", "For you, what is the difference between someone who loves you and someone who orders you?", 1, "confess", 1, nil, ""},
	{"q-p06", "power", "What makes you feel you have really let go?", 2, "fire", 2, nil, ""},
	{"q-p07", "power", "If I told you to do something you hate, would you do it or say no?", 2, "fire", 2, nil, ""},
	{"q-p08", "power", "What is the one thing that breaks you when you hear it at the wrong moment?", 2, "fire", 2, nil, ""},
	{"q-p09", "power", "What do you want me to keep from you so you know you are mine?", 2, "fire", 2, nil, ""},
	{"q-p10", "power", "When did you want to thank me for an order you carried out?", 2, "order", 2, nil, ""},
	{"q-p11", "power", "What is the best part of someone being responsible for you?", 3, "calm", 1, nil, ""},
	{"q-p12", "power", "What do you want me to say while you are letting go?", 4, "talk", 1, nil, ""},
	{"q-r01", "reverse", "If I led tonight, what is the first thing you would want?", 0, "near", 0, nil, ""},
	{"q-r02", "reverse", "What lets you let me decide?", 0, "near", 0, nil, ""},
	{"q-r03", "reverse", "What order do you want from me that you are shy to ask for?", 1, "order", 1, nil, ""},
	{"q-r04", "reverse", "If I said you cannot touch me until I say, how would that feel?", 1, "order", 1, nil, ""},
	{"q-r05", "reverse", "What do you want me to do to you, with me giving the orders?", 1, "order", 1, nil, ""},
	{"q-r06", "reverse", "When did you first want me to take the night?", 2, "fire", 2, nil, ""},
	{"q-r07", "reverse", "What is the hardest part of being the one underneath?", 2, "fire", 2, nil, ""},
	{"q-r08", "reverse", "If I said ask permission for everything, would you get tired of me?", 2, "fire", 2, nil, ""},
	{"q-r09", "reverse", "What do you want me to say to you while I am the one deciding?", 2, "fire", 2, nil, ""},
	{"q-r10", "reverse", "What makes you feel you have really handed yourself over to me?", 2, "deep", 2, nil, ""},
	{"q-r11", "reverse", "What is the best part of letting me decide?", 3, "calm", 1, nil, ""},
	{"q-r12", "reverse", "What do you want me to ask you for next time?", 4, "talk", 1, nil, ""},
	{"q-t01", "touch", "Which part of you reacts most to touch without a word?", 0, "near", 0, nil, ""},
	{"q-t02", "touch", "What do you feel when my hand is on your face?", 0, "near", 0, nil, ""},
	{"q-t03", "touch", "Which touch turns you on before I even touch you?", 1, "chal", 1, nil, ""},
	{"q-t04", "touch", "If I only touched you in one place, where?", 1, "chal", 1, nil, ""},
	{"q-t05", "touch", "What do you feel when you know the touch is about to stop?", 1, "order", 1, nil, ""},
	{"q-t06", "touch", "What do you most want me to do to you while not touching you?", 2, "fire", 2, nil, ""},
	{"q-t07", "touch", "If I said I will not touch you until I say, what happens in you?", 2, "fire", 2, nil, ""},
	{"q-t08", "touch", "What do you feel when your eyes are closed and I move my hand slowly?", 2, "fire", 2, nil, ""},
	{"q-t09", "touch", "What makes you want to hold on to me?", 2, "deep", 2, nil, ""},
	{"q-t10", "touch", "What is the difference, for you, between a touch you like and one that wears you out?", 2, "deep", 2, nil, ""},
	{"q-t11", "touch", "What is the best touch that has nothing to do with sex?", 3, "calm", 1, nil, ""},
	{"q-t12", "touch", "What do you want me to touch while we talk?", 4, "talk", 1, nil, ""},
	{"q-p01", "pace", "What happens in you when you have to wait longer than you want?", 0, "chal", 0, nil, ""},
	{"q-p02", "pace", "What is the hardest part of waiting and not knowing how long?", 0, "chal", 0, nil, ""},
	{"q-p03", "pace", "When did someone last stop you right at the edge? What did it feel like?", 1, "order", 1, nil, ""},
	{"q-p04", "pace", "What makes you lose control fastest?", 1, "order", 1, nil, ""},
	{"q-p05", "pace", "If I told you to wait a full minute, what would you think about?", 1, "order", 1, nil, ""},
	{"q-p06", "pace", "What makes you want to say stop when you cannot?", 2, "fire", 2, nil, ""},
	{"q-p07", "pace", "What are you afraid you will say when you are almost there?", 2, "fire", 2, nil, ""},
	{"q-p08", "pace", "If I decide when you continue, what is the first thing you would ask for?", 2, "fire", 2, nil, ""},
	{"q-p09", "pace", "What is the best moment of the waiting?", 2, "deep", 2, nil, ""},
	{"q-p10", "pace", "What do you feel after it is over and everything stops?", 3, "calm", 1, nil, ""},
	{"q-p11", "pace", "What do you want to take from tonight?", 4, "talk", 1, nil, ""},
	{"q-s01", "sex", "What do you most want me to do to you and never ask for?", 1, "order", 1, nil, ""},
	{"q-s02", "sex", "What do you think about while you look at me in bed?", 1, "fire", 1, nil, ""},
	{"q-s03", "sex", "Which position do you want and are shy to ask for?", 2, "fire", 2, nil, ""},
	{"q-s04", "sex", "What do you want me to say to you while we are doing it?", 2, "fire", 2, nil, ""},
	{"q-s05", "sex", "What do you want me to keep from you so you want me more?", 2, "fire", 2, nil, ""},
	{"q-s06", "sex", "What is the best thing you felt when you could not speak?", 2, "fire", 2, nil, ""},
	{"q-s07", "sex", "If I led in bed, what is the first order you would want to hear?", 2, "fire", 2, nil, ""},
	{"q-s08", "sex", "What makes you really let go in bed?", 2, "deep", 2, nil, ""},
	{"q-s09", "sex", "What did we do once and never again that you still think about?", 2, "deep", 2, nil, ""},
	{"q-s10", "sex", "What do you want to try and cannot say out loud?", 2, "confess", 2, nil, ""},
	{"q-s11", "sex", "What is the best part of after?", 3, "calm", 1, nil, ""},
	{"q-s12", "sex", "What do you want next time without us talking about it?", 4, "talk", 1, nil, ""},
}

func QuestionByID(id string) (Question, bool) {
	for _, q := range Questions {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}
