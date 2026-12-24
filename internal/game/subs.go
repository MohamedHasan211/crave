package game

import "crave/internal/cards"

// subs.go: كل نوع بيفتح فروعه. اختيار فرع مختلف لازم يغيّر اللي بيتسحب فعلاً.

type Sub struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Line  string   `json:"line"`
	Words []string `json:"-"`
}

var subsByType = map[string][]Sub{
	"domsub":      {{"orders", "Orders", "Told what to do, step by step.", []string{"order", "command", "told", "do as"}}, {"kneel", "Kneeling", "Down, and staying down.", []string{"kneel", "on your knees", "floor"}}, {"permission", "Asking permission", "Nothing without asking first.", []string{"permission", "ask", "may i"}}, {"service", "Serving", "Doing for them, not for you.", []string{"serve", "for you", "at your feet"}}, {"handover", "Handing it over", "Giving up the choice for the night.", []string{"give it up", "yours", "in charge", "control"}}},
	"bondage":     {{"rope", "Rope", "Tied with rope, slow and careful.", []string{"rope", "tied", "bind"}}, {"cuffs", "Cuffs", "Metal, and the sound of it.", []string{"cuff", "metal", "wrist"}}, {"blindfold", "Blindfold", "Tied and not able to see.", []string{"blindfold", "cannot see", "eyes"}}, {"ties", "Ties and scarves", "Soft things, pulled tight.", []string{"tie", "scarf", "silk"}}, {"suspension", "Suspension", "Off the ground, held by the rope.", []string{"suspend", "off the ground", "hung", "air"}}},
	"spanking":    {{"hand", "Hand", "Bare hand, and the sound.", []string{"hand", "spank", "slap"}}, {"belt", "Belt", "Folded, and counted.", []string{"belt", "strap", "count"}}, {"paddle", "Paddle", "Something made for it.", []string{"paddle", "wood", "hit"}}, {"counting", "Counting", "Out loud, every one of them.", []string{"count", "number", "out loud"}}, {"marks", "Marks", "Leaving something behind.", []string{"mark", "red", "bruise", "after"}}},
	"hardcore":    {{"fast", "Fast", "No patience, no warm-up.", []string{"fast", "hard", "rough"}}, {"rough", "Rough", "Hair, hips, holding down.", []string{"hair", "hold", "down", "rough"}}, {"behind", "From behind", "Face down, taken.", []string{"behind", "face down", "take me"}}, {"silent", "No talking", "Not a word from either of you.", []string{"no talking", "silent", "quiet"}}, {"long", "Until you cannot", "Past the point of asking.", []string{"until", "cannot", "more"}}},
	"cuckold":     {{"watching", "Watching", "One watches the other.", []string{"watch", "look", "in front of"}}, {"telling", "Telling", "Told about it after, in detail.", []string{"tell me", "describe", "after"}}, {"someone", "Someone else", "A third person in the room or in the story.", []string{"someone else", "another", "him", "her"}}, {"humiliation", "Humiliation", "Told what you are while it happens.", []string{"humiliat", "watch me", "less"}}, {"reclaim", "Reclaiming", "After, taken back.", []string{"reclaim", "mine again", "after", "take me back"}}},
	"threesome":   {{"watching", "Being watched", "A third person only watches.", []string{"watch", "look"}}, {"sharing", "Sharing", "Both of you on one.", []string{"both", "share", "two"}}, {"choice", "Choosing", "One of you picks who.", []string{"choose", "pick", "who"}}, {"story", "Only talked about", "Nothing happens, it is said out loud.", []string{"talk", "say", "imagine"}}, {"after", "After", "What is said once it is over.", []string{"after", "then", "later"}}},
	"oral":        {{"giving", "Giving", "Mouth, on your knees.", []string{"mouth", "kneel", "suck", "lick"}}, {"receiving", "Receiving", "Held, and not allowed to move.", []string{"hold", "still", "take"}}, {"slow", "Slow", "Long, and no hurry at all.", []string{"slow", "long", "taste"}}, {"under", "Under the table", "Where nobody can see.", []string{"under", "table", "hidden"}}, {"finish", "Finishing there", "Not moving away.", []string{"finish", "swallow", "stay"}}},
	"anal":        {{"slow", "Slow", "Prepared, and talked through.", []string{"slow", "lube", "careful"}}, {"toys", "Toys first", "Something smaller before.", []string{"toy", "plug", "small"}}, {"behind", "From behind", "Face down, held.", []string{"behind", "face down"}}, {"standing", "Standing", "Bent over something.", []string{"standing", "bent", "over"}}, {"talk", "Talked through", "Every step said before it happens.", []string{"say", "tell", "before"}}},
	"toys":        {{"vibrator", "Vibrator", "Held there and not moved.", []string{"vibrat", "wand", "hold"}}, {"plug", "Plug", "In, and left.", []string{"plug", "in", "leave"}}, {"remote", "Remote", "They hold the control.", []string{"remote", "control", "hand"}}, {"together", "Both at once", "Two things at the same time.", []string{"both", "two", "same time"}}, {"chosen", "Chosen by them", "You do not get to pick.", []string{"choose", "pick", "you decide"}}},
	"tease":       {{"almost", "Almost", "Right there, then stopped.", []string{"almost", "stop", "not yet"}}, {"begging", "Begging", "Ask for it properly.", []string{"beg", "ask", "please"}}, {"hours", "Drawn out", "Long enough to lose track.", []string{"long", "hour", "wait"}}, {"clothes", "Still dressed", "Nothing off yet.", []string{"clothes", "dressed", "still"}}, {"denied", "Denied at the end", "All of it, and then no.", []string{"no", "denied", "not tonight"}}},
	"denial":      {{"tonight", "Not tonight", "Everything but the end.", []string{"not tonight", "no", "wait"}}, {"locked", "Locked", "Not yours to decide.", []string{"lock", "key", "cannot"}}, {"counted", "Counted days", "Told how long it has been.", []string{"days", "count", "how long"}}, {"earned", "Earned", "Only if you do the rest first.", []string{"earn", "first", "then"}}, {"after", "After", "What happens when it is allowed.", []string{"after", "allowed", "then"}}},
	"exhibition":  {{"window", "Window", "Open, and the light on.", []string{"window", "light", "open"}}, {"balcony", "Balcony", "Outside, where sound carries.", []string{"balcony", "outside", "sound"}}, {"car", "Car", "Parked, and people walking past.", []string{"car", "parked", "pass"}}, {"photos", "Photos", "Taken, and looked at after.", []string{"photo", "picture", "camera"}}, {"told", "Told about it", "Described to someone who is not there.", []string{"tell", "describe", "someone"}}},
	"roleplay":    {{"stranger", "Strangers", "Meeting for the first time.", []string{"stranger", "first time", "meet"}}, {"boss", "Boss and new one", "Orders from someone paid to give them.", []string{"boss", "work", "office", "hired"}}, {"teacher", "Teacher", "Kept after, and told off.", []string{"teacher", "lesson", "after class"}}, {"doctor", "Doctor", "Examined, and told to relax.", []string{"doctor", "exam", "relax"}}, {"scene", "A scene with names", "Both playing a part all night.", []string{"scene", "part", "pretend", "play"}}},
	"dirtytalk":   {{"describe", "Describing", "Saying exactly what is happening.", []string{"describe", "say what", "out loud"}}, {"telling", "Telling them what to say", "Word for word.", []string{"say it", "repeat", "word"}}, {"whisper", "Whispering", "In the ear, nobody else.", []string{"whisper", "ear", "quiet"}}, {"filthy", "Filthy", "No polite words at all.", []string{"filthy", "dirty", "say"}}, {"during", "While it happens", "Not before, during.", []string{"during", "while", "now"}}},
	"praise":      {{"good", "Being good", "Told you did well.", []string{"good", "well done", "proud"}}, {"body", "Your body", "Told what is liked about it.", []string{"body", "beautiful", "skin"}}, {"earning", "Earning it", "Praise after, not before.", []string{"after", "earn", "then"}}, {"detail", "In detail", "Not just good, exactly what.", []string{"exactly", "detail", "say"}}, {"quiet", "Quietly", "Said once, close.", []string{"quiet", "close", "once"}}},
	"humiliation": {{"words", "Words", "Said plainly, no softening.", []string{"say", "words", "call"}}, {"position", "cards.Position", "Kept lower, and told why.", []string{"kneel", "lower", "floor"}}, {"watching", "Being watched", "Seen like that.", []string{"watch", "look", "seen"}}, {"asking", "Asking", "Having to ask for it.", []string{"ask", "beg", "please"}}, {"after", "After", "Put back together properly.", []string{"after", "hold", "back"}}},
	"sensual":     {{"skin", "Skin", "Everywhere, slowly.", []string{"skin", "slow", "touch"}}, {"kissing", "Kissing", "Long enough to forget the rest.", []string{"kiss", "mouth", "long"}}, {"warm", "Warm", "Under covers, no light.", []string{"warm", "dark", "cover"}}, {"held", "Held", "Not moving, just held.", []string{"hold", "still", "close"}}, {"breathe", "Breathing", "Matching each other.", []string{"breathe", "slow", "close"}}},
	"massage":     {{"back", "Back", "Face down, oil, no talking.", []string{"back", "oil", "face down"}}, {"shoulders", "Shoulders", "Standing behind.", []string{"shoulder", "behind", "stand"}}, {"everywhere", "Everywhere", "Not only where it is polite.", []string{"everywhere", "all over", "body"}}, {"oiled", "Oiled", "Slippery, and hands everywhere.", []string{"oil", "slippery", "hand"}}, {"after", "After", "Warm and half asleep.", []string{"after", "warm", "sleep"}}},
	"blindfold":   {{"sight", "No sight", "Blindfolded the whole time.", []string{"blindfold", "cannot see", "dark"}}, {"guessing", "Guessing", "Who, or what, touched you.", []string{"guess", "which", "what"}}, {"surprise", "Surprise", "Not knowing what comes next.", []string{"surprise", "next", "unknown"}}, {"sound", "Sound only", "Listening for it.", []string{"hear", "sound", "listen"}}, {"trust", "Trust", "Letting go of knowing.", []string{"trust", "let go", "give"}}},
	"wax":         {{"wax", "Hot wax", "Poured, and the wait.", []string{"wax", "candle", "hot"}}, {"ice", "Ice", "Cold, and where it goes.", []string{"ice", "cold", "melt"}}, {"both", "Both", "Hot, then cold.", []string{"hot", "cold", "then"}}, {"held", "Held still", "Not allowed to move away.", []string{"still", "hold", "cannot move"}}, {"count", "Counting", "Each one, out loud.", []string{"count", "number", "out loud"}}},
	"feet":        {{"kiss", "Kissing them", "Down there, slowly.", []string{"kiss", "feet", "foot"}}, {"rub", "Rubbing", "After a long day.", []string{"rub", "massage", "tired"}}, {"stand", "Standing on", "Underfoot, and told.", []string{"stand", "under", "step"}}, {"toes", "Toes", "Mouth, one by one.", []string{"toes", "mouth", "one"}}, {"shoes", "Still in shoes", "Nothing taken off.", []string{"shoe", "heel", "still"}}},
	"lingerie":    {{"chosen", "Chosen for you", "Laid out, and put on.", []string{"laid out", "wear this", "chosen"}}, {"black", "Black", "Dark, and simple.", []string{"black", "dark", "simple"}}, {"under", "Under clothes", "Worn all evening, nobody knows.", []string{"under", "all evening", "hidden"}}, {"taking", "Taking it off", "Slowly, while watched.", []string{"take it off", "slow", "watch"}}, {"stockings", "Stockings", "And nothing else.", []string{"stocking", "nothing else", "legs"}}},
	"photography": {{"photos", "Photos", "Taken now, looked at later.", []string{"photo", "picture", "camera"}}, {"video", "Video", "Recorded, and watched back.", []string{"record", "video", "film"}}, {"posed", "Posed", "Told how to stand.", []string{"pose", "stand", "told"}}, {"self", "Taken by you", "Both hands busy.", []string{"yourself", "self", "hold the"}}, {"deleted", "Deleted after", "Nothing kept.", []string{"delete", "nothing", "after"}}},
	"outdoors":    {{"car", "In the car", "Parked somewhere quiet.", []string{"car", "parked"}}, {"open", "Open air", "No walls at all.", []string{"outside", "open", "air"}}, {"water", "Water", "Sea, pool, or a shower outside.", []string{"water", "sea", "pool"}}, {"dark", "Somewhere dark", "Only by touch.", []string{"dark", "cannot see", "touch"}}, {"risk", "Where someone could come", "And not stopping.", []string{"someone", "come", "hear"}}},
	"mirror":      {{"front", "In front of it", "Both of you, watching.", []string{"mirror", "watch", "look"}}, {"behind", "From behind", "Watching each other's faces.", []string{"behind", "face", "watch"}}, {"told", "Told to look", "Not allowed to close your eyes.", []string{"look", "eyes", "open"}}, {"alone", "Alone in it", "Just you, and them watching.", []string{"alone", "watch", "you"}}, {"after", "After", "Still in front of it.", []string{"after", "still", "then"}}},
	"sleep":       {{"woken", "Woken up", "In the middle of the night.", []string{"wake", "woken", "night"}}, {"half", "Half awake", "Not fully there.", []string{"half", "asleep", "awake"}}, {"quiet", "Quietly", "Without a word.", []string{"quiet", "word", "silent"}}, {"dark", "In the dark", "Nothing on.", []string{"dark", "no light", "black"}}, {"morning", "By morning", "Before the alarm.", []string{"morning", "alarm", "early"}}},
	"morning":     {{"before", "Before work", "Quick, and both late.", []string{"before", "late", "work"}}, {"slow", "Slow start", "Nowhere to be.", []string{"slow", "nowhere", "start"}}, {"shower", "In the shower", "Standing, water on.", []string{"shower", "water", "stand"}}, {"kitchen", "In the kitchen", "Coffee going cold.", []string{"kitchen", "coffee", "cold"}}, {"light", "With the light on", "Morning light, no covers.", []string{"light", "sun", "morning"}}},
	"countdown":   {{"ten", "Counting down", "From ten, out loud.", []string{"ten", "count", "out loud"}}, {"slow", "Slow count", "One number at a time.", []string{"one", "slow", "count"}}, {"stopping", "Stopping at one", "And then waiting.", []string{"stop", "one", "wait"}}, {"both", "Both counting", "Taking turns.", []string{"both", "turn", "count"}}, {"after", "After the last one", "Whatever happens then.", []string{"after", "last", "then"}}},
	"sensation":   {{"feather", "Feather", "Barely there.", []string{"feather", "light", "barely"}}, {"nails", "Nails", "Down the back.", []string{"nail", "scratch", "back"}}, {"teeth", "Teeth", "Biting, gently and not.", []string{"bite", "teeth", "neck"}}, {"silk", "Cloth", "Something soft, pulled across.", []string{"silk", "cloth", "soft"}}, {"mixed", "Mixed", "Not knowing which comes next.", []string{"next", "mixed", "which"}}},
	"obedience":   {{"exact", "Exactly as told", "Word for word, no changes.", []string{"exactly", "word", "as told"}}, {"waiting", "Waiting", "Told to wait, and waiting.", []string{"wait", "until", "hold"}}, {"repeat", "Repeating", "Saying it back first.", []string{"repeat", "say it back", "again"}}, {"without", "Without asking", "Doing it before being told twice.", []string{"without asking", "before", "already"}}, {"failing", "Getting it wrong", "And what happens then.", []string{"wrong", "mistake", "then"}}},
	"confession":  {{"want", "What you want", "Said plainly, no softening.", []string{"want", "wish", "say"}}, {"done", "What you did", "Something never told.", []string{"did", "never told", "once"}}, {"thought", "What you thought about", "While it was happening.", []string{"thought", "imagined", "while"}}, {"trade", "Trading one", "You say one, they say one.", []string{"trade", "one each", "both"}}, {"after", "After the confession", "What is done about it.", []string{"after", "then", "now"}}},
	"power":       {{"given", "Given", "Handed over for the night.", []string{"give", "hand over", "tonight"}}, {"taken", "Taken", "Not asked for.", []string{"take", "not ask", "mine"}}, {"tested", "Tested", "Pushed to see if it holds.", []string{"test", "push", "hold"}}, {"returned", "Returned", "Given back at the end.", []string{"back", "end", "return"}}, {"both", "Both ways", "Swapped halfway.", []string{"swap", "both", "halfway"}}},
	"aftercare":   {{"held", "Held", "No words, just held.", []string{"hold", "close", "quiet"}}, {"water", "Water and warmth", "Drink, blanket, quiet.", []string{"water", "blanket", "warm"}}, {"said", "Said out loud", "What was good and what was not.", []string{"say", "good", "not"}}, {"checked", "Checked on", "Asked properly how it was.", []string{"ask", "how", "check"}}, {"slow", "Slow return", "Nothing rushed.", []string{"slow", "nothing", "rush"}}},
}

func subsFor(id string) []Sub { return subsByType[id] }

func subByID(typeID, subID string) (Sub, bool) {
	for _, s := range subsFor(typeID) {
		if s.ID == subID {
			return s, true
		}
	}
	return Sub{}, false
}

// subAllows: الفروع المختارة بتضيّق الكروت أكتر.
func (s *State) subAllows(c cards.Card) bool {
	if len(s.Subs) == 0 {
		return true
	}
	low := c.Text
	for _, key := range s.Subs {
		parts := splitKey(key)
		if len(parts) != 2 {
			continue
		}
		if sub, ok := subByID(parts[0], parts[1]); ok && cards.TypeMatch(cards.PlayType{Words: sub.Words}, low) {
			return true
		}
	}
	return false
}

func splitKey(k string) []string {
	for i := 0; i < len(k); i++ {
		if k[i] == '/' {
			return []string{k[:i], k[i+1:]}
		}
	}
	return []string{k}
}
