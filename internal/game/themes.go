package game

// Themes: where the night happens. Each one pulls different doors and cards.

type Theme struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Line  string   `json:"line"`
	Tones []string `json:"tones"`
	Pal   []string `json:"pal"`
}

func init() {
	for i := range Themes {
		p := PalFor(Themes[i].ID)
		Themes[i].Pal = p[:]
	}
}

var Themes = []Theme{
	{"home", "The house", "Your bedroom, door shut, the world outside.", []string{"near", "calm"}, nil},
	{"kitchen", "The kitchen", "Middle of the night, fridge light, tea on.", []string{"near", "chal"}, nil},
	{"bath", "The bathroom", "Steam, hot water, the mirror fogged.", []string{"fire", "order"}, nil},
	{"balcony", "The balcony", "Cold air and the city under you.", []string{"near", "confess"}, nil},
	{"hall", "The living room", "Couch, rug, one low lamp.", []string{"near", "calm"}, nil},
	{"bedroom-dark", "The dark bedroom", "No light but what comes in from the street.", []string{"fire", "deep"}, nil},
	{"street", "The street", "Empty street, and someone can hear your steps.", []string{"chal", "order"}, nil},
	{"car", "The car", "Parked on the side, windows fogged.", []string{"fire", "chal"}, nil},
	{"roof", "The rooftop", "Open sky, stars, nobody can see.", []string{"near", "confess"}, nil},
	{"garden", "The garden", "Trees, grass, water.", []string{"near", "calm"}, nil},
	{"beach-night", "The sea at night", "Waves and wind and nobody around.", []string{"near", "deep"}, nil},
	{"desert", "The desert", "Silence, cold, a sky full of stars.", []string{"deep", "calm"}, nil},
	{"abroad", "A foreign country", "Just the two of you, nobody knows you.", []string{"near", "confess"}, nil},
	{"seaside-abroad", "A sea in a far country", "A balcony over the water, a language that is not yours.", []string{"deep", "near"}, nil},
	{"hotel", "A hotel room", "A bed that is not yours, a door that locks from inside.", []string{"fire", "deep"}, nil},
	{"airport", "The airport", "Waiting, the plane is late.", []string{"chal", "order"}, nil},
	{"train", "The train", "A small cabin, and the door shuts.", []string{"fire", "order"}, nil},
	{"tent", "A tent", "Cold outside, warm in.", []string{"near", "calm"}, nil},
	{"palace", "A palace", "Marble, candles, a heavy door.", []string{"order", "deep"}, nil},
	{"dungeon", "A cell", "Cold stone, and chains on the wall.", []string{"fire", "order"}, nil},
	{"clinic", "A clinic", "A bed, white light, papers on the desk.", []string{"order", "chal"}, nil},
	{"hospital", "A hospital", "The quiet of a hospital, the smell of disinfectant.", []string{"order", "chal"}, nil},
	{"school", "A school", "An empty classroom, a board, a desk.", []string{"chal", "order"}, nil},
	{"office", "The office", "After hours, the chair and the desk.", []string{"order", "chal"}, nil},
	{"ship", "A ship", "The floor moves under you.", []string{"fire", "deep"}, nil},
	{"island", "An island", "Sand and waves and nobody else.", []string{"near", "deep"}, nil},
	{"train-old", "An old train", "Wood and leather seats, a sliding door.", []string{"order", "deep"}, nil},
	{"castle", "A castle", "Heavy stone, light through narrow slits.", []string{"order", "fire"}, nil},
	{"library", "An old library", "Shelves to the ceiling, and quiet.", []string{"near", "confess"}, nil},
	{"studio", "A photo studio", "A camera, white light, an empty backdrop.", []string{"chal", "fire"}, nil},
	{"rain", "Rain", "Rain on the window, and the world shut out.", []string{"near", "calm"}, nil},
	{"summer", "A summer night", "Heat, a fan, light clothes.", []string{"near", "fire"}, nil},
	{"winter", "A winter night", "Cold, and one blanket.", []string{"near", "calm"}, nil},
	{"power-cut", "The power went out", "Candles, dark, a sound outside.", []string{"fire", "chal"}, nil},
	{"late-night", "Three in the morning", "The world is quiet, and you are both awake.", []string{"deep", "confess"}, nil},
	{"early-morning", "Before dawn", "Still time before anyone wakes up.", []string{"near", "deep"}, nil},
	{"after-party", "After a party", "Still in good clothes, ears still ringing.", []string{"fire", "chal"}, nil},
	{"empty-house", "An empty house", "The whole house is yours, nobody is coming.", []string{"fire", "order"}, nil},
	{"throne", "The throne", "One sits, the other stands and waits.", []string{"order", "deep"}, nil},
	{"court", "A courtroom", "You ask, they answer, and it gets written down.", []string{"order", "chal"}, nil},
	{"interrogation", "An interrogation room", "A light in your face, one question after another.", []string{"order", "fire"}, nil},
	{"auction", "An auction", "Buying and selling, and you are the lot.", []string{"chal", "fire"}, nil},
	{"gym", "The gym", "Sweat, mirrors, hard work.", []string{"chal", "fire"}, nil},
	{"spa", "A spa", "Steam, oil, quiet.", []string{"calm", "near"}, nil},
	{"road-trip", "A long road", "Open road, and stops along the way.", []string{"near", "confess"}, nil},
	{"camp", "A camp", "A small fire, an open sky.", []string{"near", "calm"}, nil},
	{"boat", "A boat", "Water under you, stars over you.", []string{"deep", "calm"}, nil},
	{"cave", "A cave", "An echo, and cold from inside.", []string{"fire", "deep"}, nil},
	{"forest", "A forest", "Trees, dark, the sound of steps.", []string{"chal", "deep"}, nil},
	{"pool", "A pool", "Water, echo, blue light.", []string{"chal", "fire"}, nil},
	{"gallery", "An art gallery", "Paintings, and light pointed at you.", []string{"order", "confess"}, nil},
	{"theatre", "A theatre", "A curtain, empty seats, and you are the show.", []string{"order", "chal"}, nil},
	{"photoshoot", "A photoshoot", "You are the model, he is the one shooting.", []string{"order", "fire"}, nil},
	{"masquerade", "A masquerade", "You do not know who is behind the mask.", []string{"chal", "fire"}, nil},
}

func ThemeByID(id string) (Theme, bool) {
	for _, t := range Themes {
		if t.ID == id {
			return t, true
		}
	}
	return Theme{}, false
}
