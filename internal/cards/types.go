package cards

import "strings"

// types.go: أنواع اللعب. كل نوع بيفتح جزء من المكتبة، واختيار نوعين مختلفين
// لازم يطلّع ليلة مختلفة فعلاً، مش نفس الكروت باسم تاني.

type PlayType struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Line  string   `json:"line"`
	Words []string `json:"-"`
}

var Types = []PlayType{
	{"domsub", "Dom and sub", "One gives the orders, the other takes them.", []string{"order", "kneel", "obey", "command", "say it", "ask permission", "yours"}},
	{"bondage", "Bondage", "Tied, held, or not allowed to move.", []string{"tie", "tied", "bind", "rope", "wrist", "hands behind", "cannot move", "held down"}},
	{"spanking", "Spanking", "Hand or belt, and the counting after.", []string{"spank", "slap", "belt", "count", "over my knee", "red"}},
	{"hardcore", "Hardcore", "Fast, hard, no talking.", []string{"hard", "fast", "rough", "take me", "from behind", "pull my hair"}},
	{"cuckold", "Cuckold", "One watches, or is told about it after.", []string{"watch", "watched", "someone else", "tell me about", "in front of", "heard"}},
	{"threesome", "A third person", "Talk and play about someone joining.", []string{"third", "another", "both of you", "join", "share"}},
	{"oral", "Oral", "Mouth, and being told what to do with it.", []string{"mouth", "kneel", "taste", "tongue", "lick", "suck"}},
	{"anal", "Anal", "Slow, prepared, and talked through.", []string{"anal", "behind", "slow", "lube", "from behind"}},
	{"toys", "Toys", "Something that is not a hand.", []string{"toy", "vibrat", "plug", "wand", "remote"}},
	{"tease", "Tease", "Almost, and then not yet.", []string{"tease", "almost", "not yet", "wait", "beg", "edge"}},
	{"denial", "Denial", "Not tonight, and you have to take it.", []string{"not tonight", "denied", "wait", "no", "hold it"}},
	{"exhibition", "Being seen", "Windows, balconies, the risk of it.", []string{"window", "balcony", "outside", "seen", "watch us", "open"}},
	{"roleplay", "Roleplay", "A scene with names and parts.", []string{"pretend", "play", "stranger", "boss", "teacher", "doctor", "scene"}},
	{"dirtytalk", "Dirty talk", "Saying it out loud, in detail.", []string{"say", "tell me", "out loud", "words", "whisper", "describe"}},
	{"praise", "Praise", "Being told you are good at it.", []string{"good", "proud", "perfect", "beautiful", "well done"}},
	{"humiliation", "Humiliation", "Words that put one of you lower.", []string{"beg", "shame", "on your knees", "say please", "worthless"}},
	{"sensual", "Slow and sensual", "Long, warm, no rush.", []string{"slow", "kiss", "skin", "warm", "hold", "breathe"}},
	{"massage", "Massage", "Hands first, and where they go.", []string{"massage", "oil", "back", "shoulders", "rub"}},
	{"blindfold", "Blindfold", "Not seeing, only feeling.", []string{"blindfold", "eyes closed", "dark", "cannot see", "guess"}},
	{"wax", "Wax and ice", "Heat and cold on skin.", []string{"wax", "ice", "candle", "hot wax", "cold"}},
	{"feet", "Feet", "Feet and what is done with them.", []string{"feet", "foot", "toes", "soles"}},
	{"lingerie", "What you wear", "Dressing for it, and taking it off.", []string{"wear", "dress", "lingerie", "stockings", "underwear", "take it off"}},
	{"photography", "Photos and video", "Being looked at through a lens.", []string{"photo", "camera", "picture", "record", "film"}},
	{"outdoors", "Outdoors", "Somewhere that is not a bed.", []string{"outside", "car", "beach", "garden", "roof", "street"}},
	{"mirror", "Mirror", "Watching yourselves do it.", []string{"mirror", "watch yourself", "look at me", "see"}},
	{"sleep", "Almost asleep", "Half awake, in the dark.", []string{"sleep", "half awake", "middle of the night", "woken", "dark"}},
	{"sensation", "Sensation", "Feathers, nails, teeth, cloth.", []string{"feather", "nails", "teeth", "bite", "scratch", "silk"}},
	{"obedience", "Obedience", "Doing it without asking why.", []string{"obey", "without asking", "do as", "exactly", "no questions"}},
	{"confession", "Confession", "Saying the thing you never say.", []string{"confess", "never told", "truth", "admit", "secret"}},
}

func init() { tagKinks() }

func TypeByID(id string) (PlayType, bool) {
	for _, t := range Types {
		if t.ID == id {
			return t, true
		}
	}
	return PlayType{}, false
}

// TypeMatch: الكارت ده تابع للنوع ده؟
func TypeMatch(t PlayType, text string) bool {
	low := strings.ToLower(text)
	for _, w := range t.Words {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

// tagKinks: كل كارت في المكتبة بياخد نوعه كبيانات، مرة واحدة عند التشغيل.
func tagKinks() {
	best := func(text string) string {
		low := strings.ToLower(text)
		bestID, bestScore := "", 0
		for _, t := range Types {
			score := 0
			for _, w := range t.Words {
				if strings.Contains(low, w) {
					score++
				}
			}
			if score > bestScore {
				bestID, bestScore = t.ID, score
			}
		}
		if bestID == "" {
			return "sensual"
		}
		return bestID
	}
	for i := range Catalogue {
		if Catalogue[i].Kink == "" {
			Catalogue[i].Kink = best(Catalogue[i].Text)
		}
	}
	for i := range Questions {
		if Questions[i].Kink == "" {
			Questions[i].Kink = best(Questions[i].Text)
		}
	}
}
