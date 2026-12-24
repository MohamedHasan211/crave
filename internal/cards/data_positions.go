package cards

// Positions: pulled from public lists, then cut down. Each one is a different shape.

type Position struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Line  string `json:"line"`
	Level int    `json:"level"`
	Fam   string `json:"fam"`
}

var Positions = []Position{
	{"p01", "He on top, her on her back", "The basic one. Face to face.", 1, "missionary"},
	{"p02", "He on top, her legs on his shoulders", "Same, with both legs up.", 2, "missionary"},
	{"p03", "He on top, one leg up", "One leg on his shoulder, one on the bed.", 2, "missionary"},
	{"p04", "He on top, legs wide open", "Both legs spread out to the sides.", 2, "missionary"},
	{"p05", "He on top, her legs closed", "Her legs together, him above.", 1, "missionary"},
	{"p06", "He on top, her face down", "She is face down, he is above her.", 2, "missionary"},
	{"p07", "He on top, standing on his feet", "He is not resting on her.", 2, "missionary"},
	{"p08", "Her head at the edge of the bed", "Head over the edge, him standing.", 2, "missionary"},
	{"p09", "She on top, he on his back", "She is above and sets the pace.", 1, "cowgirl"},
	{"p10", "She on top, her back to him", "Her back to him, he sees her back.", 2, "cowgirl"},
	{"p11", "She on top, leaning on her hands", "Up on her hands, face to face.", 1, "cowgirl"},
	{"p12", "She on top, lying down on him", "She lies down on his chest, very close.", 1, "cowgirl"},
	{"p13", "She on top, on her feet", "She is up on her feet, he is on his back.", 2, "cowgirl"},
	{"p14", "She on top, back to him, leaning back", "Her back to him, leaning on her hands.", 2, "cowgirl"},
	{"p15", "He sits, she sits in his lap", "Sitting, face to face.", 1, "seated"},
	{"p16", "He sits, her back to him", "Sitting, her back against his chest.", 1, "seated"},
	{"p17", "Both on the floor, her in his lap", "On the floor, his back to the wall.", 1, "seated"},
	{"p18", "He in a chair, she in his lap", "The chair, her in his lap.", 1, "seated"},
	{"p19", "She sits, he stands", "She sits on the edge of the bed, he stands.", 2, "seated"},
	{"p20", "She on her knees, he stands", "She kneels, he stands in front of her.", 2, "seated"},
	{"p21", "He on his back, she between his legs", "He is on his back, she sits between his legs.", 1, "seated"},
	{"p22", "Side by side, facing each other", "Both on their side, face to face.", 1, "side"},
	{"p23", "Side by side, her back to him", "Both on their side, her back to him.", 1, "side"},
	{"p24", "Side by side, one leg up", "On their side, her leg over his.", 2, "side"},
	{"p25", "He behind her on the bed", "Both on their side, he is behind.", 2, "side"},
	{"p26", "Scissors", "On their sides, legs crossing.", 2, "side"},
	{"p27", "From behind, on her hands and knees", "On all fours, he is behind.", 2, "doggy"},
	{"p28", "From behind, flat on her stomach", "She is flat, he is above and behind.", 2, "doggy"},
	{"p29", "From behind, up on the bed", "She is on her hands on the bed, he stands behind.", 2, "doggy"},
	{"p30", "From behind, head down", "Her head on the bed, knees on the floor.", 2, "doggy"},
	{"p31", "From behind, on her side", "She is on her side, he is behind.", 2, "doggy"},
	{"p32", "From behind, he kneels", "He is on his knees behind her.", 2, "doggy"},
	{"p33", "Standing, close together", "Both standing, her back to the wall.", 2, "standing"},
	{"p34", "Standing, one leg up", "Standing, one of her legs lifted.", 2, "standing"},
	{"p35", "Standing, her back to the wall", "Against the wall, facing him.", 2, "standing"},
	{"p36", "Standing, her back to him", "Standing, her back against his chest.", 2, "standing"},
	{"p37", "He carries her", "He holds her up, she wraps around him.", 2, "standing"},
	{"p38", "He carries her, her back to him", "He holds her from behind.", 2, "standing"},
	{"p39", "On the edge of the bed, he stands", "She is on the edge, he is standing.", 2, "standing"},
	{"p40", "On the table", "She sits on the table, he stands.", 2, "standing"},
	{"p41", "Against the door", "Standing, the door holding her up.", 2, "standing"},
	{"p42", "In a chair, he behind", "She sits in the chair, he stands behind.", 2, "standing"},
	{"p43", "In the shower", "Both standing under the water.", 2, "standing"},
	{"p44", "In front of the mirror", "One in front of the mirror, the other behind.", 2, "standing"},
	{"p45", "With his mouth, he stands", "She is on her knees, he stands.", 2, "oral"},
	{"p46", "With her mouth, she sits", "He kneels, she sits.", 2, "oral"},
	{"p47", "Mouths, both on the bed", "Both on the bed, side by side.", 1, "oral"},
	{"p48", "Mouth from behind", "She is on all fours, he is behind.", 2, "oral"},
	{"p49", "Hands only", "Hands, and nothing else.", 1, "hands"},
	{"p50", "Hands, eyes open", "Hands, and eyes on each other.", 1, "hands"},
	{"p51", "Hands, eyes closed", "Her eyes closed, he touches.", 1, "hands"},
	{"p52", "One touches, one tied", "His hands tied, the other touches.", 2, "hands"},
	{"p53", "She touches, he is tied", "His hands tied, she does the touching.", 2, "hands"},
	{"p54", "Hands and mouth together", "Both at once.", 2, "hands"},
	{"p55", "No touching at all", "Words and orders, nothing else.", 1, "none"},
	{"p56", "Watching only", "One watches, the other does.", 1, "none"},
	{"p57", "Words only", "Orders and talk, nothing else.", 1, "none"},
	{"p58", "Slow", "Very slow, every move counted.", 1, "tempo"},
	{"p59", "Fast", "Fast, no stopping.", 2, "tempo"},
	{"p60", "Taking turns", "Stop and start on command.", 2, "tempo"},
	{"p61", "Her hands tied", "Her hands behind her back.", 2, "restraint"},
	{"p62", "His hands tied", "His hands behind his back.", 2, "restraint"},
	{"p63", "Her eyes covered", "Her eyes covered.", 1, "restraint"},
	{"p64", "His eyes covered", "His eyes covered.", 1, "restraint"},
	{"p65", "She must not move", "Not allowed to move at all.", 2, "restraint"},
	{"p66", "He must not move", "Not allowed to move at all.", 2, "restraint"},
	{"p67", "She on top, his hands tied", "She is above, his hands are tied.", 2, "restraint"},
	{"p68", "He on top, her hands tied", "He is above, her hands are tied.", 2, "restraint"},
	{"p69", "On the floor", "A rug or a blanket, not the bed.", 2, "place"},
	{"p70", "In the dark", "No light at all.", 1, "place"},
	{"p71", "Under the blanket", "Quiet, and no talking.", 1, "place"},
	{"p72", "On the balcony", "Outside, nobody can see.", 2, "place"},
	{"p73", "On the stairs", "Standing on the stairs.", 2, "place"},
	{"p74", "On the couch", "On the couch in the living room.", 2, "place"},
	{"p75", "On the bed, no clothes", "Everything out in the open.", 2, "place"},
	{"p76", "He dressed, she not", "The difference in clothes.", 1, "place"},
	{"p77", "She dressed, he not", "The other way round.", 1, "place"},
	{"p78", "She on her knees, he sits", "She kneels in front of him, he sits.", 2, "seated"},
	{"p79", "She on top and setting the pace", "She decides the speed.", 2, "cowgirl"},
}

func PositionByID(id string) (Position, bool) {
	for _, p := range Positions {
		if p.ID == id {
			return p, true
		}
	}
	return Position{}, false
}
