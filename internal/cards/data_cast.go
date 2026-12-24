package cards

// الجسم والجنسية: محورين بيتختاروا، وفيهم "سيبها للبرنامج".
type Cast struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

var Bodies = []Cast{
	{"slim", "Slim"}, {"fit", "Athletic"}, {"curvy", "Curvy"}, {"tall", "Tall"}, {"short", "Short"},
	{"soft", "Soft"}, {"strong", "Strong build"}, {"round", "Round"}, {"lean", "Lean"}, {"heavy", "Heavy"},
}

var Nationalities = []Cast{
	{"eg", "Egyptian"}, {"sa", "Saudi"}, {"lb", "Lebanese"}, {"ma", "Moroccan"}, {"sy", "Syrian"},
	{"tn", "Tunisian"}, {"jo", "Jordanian"}, {"iq", "Iraqi"}, {"sd", "Sudanese"}, {"ye", "Yemeni"},
	{"tr", "Turkish"}, {"gr", "Greek"}, {"it", "Italian"}, {"fr", "French"}, {"es", "Spanish"},
	{"br", "Brazilian"}, {"in", "Indian"}, {"jp", "Japanese"}, {"ng", "Nigerian"}, {"ke", "Kenyan"},
}

func PickCast(list []Cast, seed int64) Cast {
	if len(list) == 0 {
		return Cast{}
	}
	i := seed % int64(len(list))
	if i < 0 {
		i = -i
	}
	return list[i]
}
