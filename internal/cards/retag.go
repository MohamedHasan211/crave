package cards

// zz_retag: تصحيح تصنيف الكروت اللي وقعت في السلة العامة بالغلط.
var retag = map[string]string{
	"What is one thing you want from me and are too shy to ask for?": "confession",
	"You get one sentence for the next minute. One.":                 "obedience",
	"If you speak without permission, we start again.":               "obedience",
	"Ask my permission before anything you do tonight.":              "obedience",
	"Sit down and put your hands away. I decide when I touch you.":   "domsub",
	"Put your hands above your head and let me decide the rest.":     "bondage",
	"Keep your hand on my throat for one second, then take it away.": "hardcore",
	"Let your hair touch my face and let me feel it.":                "sensation",
	"I decide when you stop and when you go on. You just do it.":     "domsub",
	"Choose: I set the pace, or you do.":                             "domsub",
	"Get on top of me and I decide everything tonight.":              "domsub",
}

func init() {
	for i := range Catalogue {
		if k, ok := retag[Catalogue[i].Text]; ok {
			Catalogue[i].Kink = k
		}
	}
	for i := range Questions {
		if k, ok := retag[Questions[i].Text]; ok {
			Questions[i].Kink = k
		}
	}
}
