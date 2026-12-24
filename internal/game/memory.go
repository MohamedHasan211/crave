package game

import "time"

func nowUnix() int64 { return time.Now().Unix() }

// الذاكرة: اللي اتعمل واللي عجب واللي اتخطى، وبتغيّر اللي بيتوزّع بعد كده.
type MemItem struct {
	Played  int   `json:"played"`
	Liked   int   `json:"liked"`
	Skipped int   `json:"skipped"`
	Ban     bool  `json:"ban"`
	Last    int64 `json:"last"`
}

type Memory struct {
	Items  map[string]MemItem `json:"items"`
	Nights int                `json:"nights"`
}

func NewMemory() *Memory {
	return &Memory{Items: map[string]MemItem{}}
}

// allowed: البند مسموح لو ما اتحطّش في البلاش.
func (m *Memory) allowed(id string) bool {
	if m == nil {
		return true
	}
	it, ok := m.Items[id]
	if !ok {
		return true
	}
	return !it.Ban
}

// weight: الأعلى بيتفضّل — اللي عجب قبل كده، واللي ما اتلعبش.
func (m *Memory) weight(id string) int {
	if m == nil {
		return 0
	}
	it := m.Items[id]
	w := 0
	w += it.Liked * 3
	if it.Played == 0 {
		w += 2
	}
	w -= it.Skipped * 2
	return w
}

func (m *Memory) note(id string, played bool, liked bool, banned bool) {
	if m.Items == nil {
		m.Items = map[string]MemItem{}
	}
	it := m.Items[id]
	if played {
		it.Played++
	}
	if liked {
		it.Liked++
	}
	if banned {
		it.Ban = true
	}
	it.Last = nowUnix()
	m.Items[id] = it
}

func (m *Memory) skip(id string) {
	if m.Items == nil {
		m.Items = map[string]MemItem{}
	}
	it := m.Items[id]
	it.Skipped++
	it.Last = nowUnix()
	m.Items[id] = it
}
