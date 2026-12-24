// Package cards is the card library: the card type itself, the vocabulary of
// play types, and every card the game can deal. It knows nothing about the
// night, the screens or the network.
package cards

// Vars is the five numbers a card is scored on. The dealer uses them to keep
// a night from running flat: tension up, then release.
type Vars struct {
	Tension    float64 `json:"tension"`
	Arousal    float64 `json:"arousal"`
	Closeness  float64 `json:"closeness"`
	Submission float64 `json:"submission"`
	Novelty    float64 `json:"novelty"`
}

// Card is one thing to do, ask or choose. A card written by either of them has
// By = "host" or "guest"; a card from the library has By = "cat".
type Card struct {
	ID      string   `json:"id"`
	Text    string   `json:"text"`
	Type    string   `json:"type"`  // q question, c choice, a act
	Level   int      `json:"level"` // how far it goes, 0..2
	By      string   `json:"by"`
	Title   string   `json:"title"` // the short version the other one sees
	Cmd     string   `json:"cmd"`   // the imperative version
	Chapter int      `json:"chapter"`
	Tone    string   `json:"tone,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Shared  bool     `json:"shared,omitempty"` // visible to both people
	Voice   string   `json:"voice,omitempty"`
	Shot    string   `json:"shot"`
	Kink    string   `json:"kink,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Vec     Vars     `json:"vec"`
	Dur     int      `json:"dur"`
}
