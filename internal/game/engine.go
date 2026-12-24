package game

import (
	"crave/internal/cards"
	"math"
	"time"
)

// Vars: خمس متغيرات للسهرة، كلها 0..100.
// Cfg: الأرقام كلها قابلة للتغيير من الإعدادات، مش ثابتة في الكود.
type Cfg struct {
	StartTension    float64 `json:"startTension"`
	StartArousal    float64 `json:"startArousal"`
	StartCloseness  float64 `json:"startCloseness"`
	StartSubmission float64 `json:"startSubmission"`
	StartNovelty    float64 `json:"startNovelty"`

	PeakTension       float64    `json:"peakTension"`
	ReleaseTension    float64    `json:"releaseTension"`
	HighTension       float64    `json:"highTension"`
	HighMinutes       float64    `json:"highMinutes"`
	DropOnHigh        float64    `json:"dropOnHigh"`
	DropOnRefusal     float64    `json:"dropOnRefusal"`
	NoveltyCapPct     float64    `json:"noveltyCapPct"`
	CloseAtProgress   float64    `json:"closeAtProgress"`
	SessionMinutes    float64    `json:"sessionMinutes"`
	SecondPeakGap     float64    `json:"secondPeakGap"`
	HesitationSecs    float64    `json:"hesitationSecs"`
	CardMinutes       [3]float64 `json:"cardMinutes"`
	MinSessionMinutes float64    `json:"minSessionMinutes"`
	CooldownMinutes   float64    `json:"cooldownMinutes"`
	FlatRatio         float64    `json:"flatRatio"`
	NoveltyTarget     float64    `json:"noveltyTarget"`
	ReleaseSteps      [3]float64 `json:"releaseSteps"`
}

func DefaultCfg() Cfg {
	return Cfg{
		StartTension: 15, StartArousal: 10, StartCloseness: 20, StartSubmission: 5, StartNovelty: 0,
		PeakTension: 85, ReleaseTension: 35, HighTension: 80, HighMinutes: 12, DropOnHigh: 55,
		DropOnRefusal: 20, NoveltyCapPct: 35, CloseAtProgress: 0.90, SessionMinutes: 90, MinSessionMinutes: 75,
		SecondPeakGap: 10, HesitationSecs: 8, CardMinutes: [3]float64{4, 6, 8}, ReleaseSteps: [3]float64{25, 25, 20},
	}
}

// deriveVec: بنشتق متجه الكارت من نوعه ومستواه — المستخدم ما بيملاش أرقام.
func deriveVec(c cards.Card) cards.Vars {
	var v cards.Vars
	switch c.Type {
	case "q": // سؤال: قرب وكشف
		v = cards.Vars{Tension: 3, Arousal: 2, Closeness: 8, Submission: 1, Novelty: 4}
	case "c": // اختيار: توتر وجديد
		v = cards.Vars{Tension: 6, Arousal: 5, Closeness: 3, Submission: 3, Novelty: 7}
	case "a": // فعل: توتر وإثارة وخضوع
		v = cards.Vars{Tension: 9, Arousal: 8, Closeness: 2, Submission: 6, Novelty: 5}
	}
	mult := 0.7
	switch c.Level {
	case 1:
		mult = 1.0
	case 2:
		mult = 1.35
	}
	return cards.Vars{
		Tension:    v.Tension * mult,
		Arousal:    v.Arousal * mult,
		Closeness:  v.Closeness * mult,
		Submission: v.Submission * mult,
		Novelty:    v.Novelty * mult,
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func applyVec(v cards.Vars, d cards.Vars) cards.Vars {
	return cards.Vars{
		Tension:    clamp01(v.Tension + d.Tension),
		Arousal:    clamp01(v.Arousal + d.Arousal),
		Closeness:  clamp01(v.Closeness + d.Closeness),
		Submission: clamp01(v.Submission + d.Submission),
		Novelty:    clamp01(v.Novelty + d.Novelty),
	}
}

// effectivePeak: لو السهرة أقصر من الحد الأدنى، القمة بتتحدد من الوقت المتاح.
func effectivePeak(cfg Cfg) float64 {
	peak := cfg.PeakTension
	if cfg.SessionMinutes > 0 && cfg.SessionMinutes < cfg.MinSessionMinutes {
		ratio := cfg.SessionMinutes / cfg.MinSessionMinutes
		peak = cfg.StartTension + (cfg.PeakTension-cfg.StartTension)*ratio
	}
	return peak
}

// tensionTarget: مسار التوتر على مدى السهرة (تمهيد ← صعود ← ذروة ← إفراج).
// القمة التانية قيد على المنحنى نفسه: بعد القمة الأولى السقف بينزل بالفرق المطلوب.
func TensionTarget(progress float64, cfg Cfg) float64 {
	switch {
	case progress < 0.25:
		return cfg.StartTension + (35-cfg.StartTension)*(progress/0.25)
	case progress < 0.60:
		return 35 + (68-35)*((progress-0.25)/0.35)
	case progress < 0.80:
		return 68 + (effectivePeak(cfg)-68)*((progress-0.60)/0.20)
	case progress < cfg.CloseAtProgress:
		return effectivePeak(cfg)
	default:
		// تسلسل إفراج معرّف: بينزل التوتر لآخره على خطوات
		span := 1 - cfg.CloseAtProgress
		if span <= 0 {
			span = 0.1
		}
		step := (progress - cfg.CloseAtProgress) / span
		drop := cfg.ReleaseSteps[0] + cfg.ReleaseSteps[1] + cfg.ReleaseSteps[2]
		return effectivePeak(cfg) - drop*step
	}
}

// Pick: المحرك. بيرجع الكارت اللي يوصّل التوتر للمسار بأقل خسارة في الإثارة والقرب،
// ومعه سبب الاختيار (بيبان في الواجهة للمراجعة).
func (s *State) EnginePick(cands []cards.Card, progress float64) (cards.Card, string) {
	if len(cands) == 0 {
		return cards.Card{}, "No cards"
	}
	cfg := s.Cfg
	target := TensionTarget(progress, cfg)
	reason := "Tension path"

	// تبريد بعد كلمة الإيقاف: كروت قرب بس، من غير أي شدة.
	if s.Cooling {
		if f := filterBy(cands, func(c cards.Card) bool { return deriveVec(c).Tension <= 3 }); len(f) > 0 {
			cands, reason = f, "Cooling"
		}
	}

	// القواعد بالترتيب: أول قاعدة تتحقق هي اللي بتحكم.
	if cfg.NoveltyCapPct > 0 && s.Vars.Novelty > cfg.NoveltyCapPct {
		if f := filterBy(cands, func(c cards.Card) bool { return deriveVec(c).Novelty <= 5 }); len(f) > 0 {
			cands, reason = f, "Novelty cap: familiar card"
		}
	} else if s.Vars.Tension > cfg.HighTension && s.HighTensionFor >= cfg.HighMinutes*60 {
		low := cands[0]
		for _, c := range cands {
			if deriveVec(c).Tension < deriveVec(low).Tension {
				low = c
			}
		}
		cands, reason = []cards.Card{low}, "Release after long tension"
		s.ReleaseNext = true
	} else if s.Refusals >= 2 {
		if f := filterBy(cands, func(c cards.Card) bool {
			v := deriveVec(c)
			return v.Tension <= 4 && v.Novelty <= 5
		}); len(f) > 0 {
			cands, reason = f, "Back off after a refusal"
		}
	} else if s.flatRatio() >= cfg.FlatRatio && time.Now().Unix() >= s.AxisCooldownUntil {
		if f := filterBy(cands, func(c cards.Card) bool { return c.Type == "q" }); len(f) > 0 {
			cands, reason = f, "Axis switch: closeness over intensity"
			s.AxisCooldownUntil = time.Now().Unix() + int64(cfg.CooldownMinutes*60)
		}
	} else if progress >= 0.5 && s.Vars.Closeness < cfg.StartCloseness+10 {
		if f := filterBy(cands, func(c cards.Card) bool { return deriveVec(c).Closeness >= 4 }); len(f) > 0 {
			cands, reason = f, "Disclosure: closeness stalled"
		}
	}
	if len(cands) == 0 {
		cands = filterBy(s.OfferPool(), func(c cards.Card) bool { return true })
		if len(cands) == 0 {
			return cards.Card{}, "No cards at this level"
		}
		reason = "Closest available"
	}

	best := cands[0]
	bestScore := math.Inf(-1)
	for _, c := range cands {
		proj := applyVec(s.Vars, deriveVec(c))
		score := -math.Abs(target-proj.Tension) * 2
		score -= math.Abs(proj.Arousal-s.Vars.Arousal) * 0.4
		score += proj.Closeness * 0.25
		wantNovelty := cfg.NoveltyTarget * progress
		score -= math.Abs(proj.Novelty-wantNovelty) * 0.5
		if s.Vars.Closeness < 40 && proj.Closeness > s.Vars.Closeness {
			score += 3
		}
		if score > bestScore {
			bestScore, best = score, c
		}
	}
	return best, reason
}

// flatRatio: نسبة الكروت اللي الإثارة فيها واقفة من المتاح، مش رقم مطلق.
func (s *State) flatRatio() float64 {
	rounds := s.Round
	if rounds < 1 {
		rounds = 1
	}
	return float64(s.FlatArousal) / float64(rounds)
}

func filterBy(in []cards.Card, ok func(cards.Card) bool) []cards.Card {
	out := make([]cards.Card, 0, len(in))
	for _, c := range in {
		if ok(c) {
			out = append(out, c)
		}
	}
	return out
}

// OfferPool: كروت المستوى الحالي.
func (s *State) OfferPool() []cards.Card {
	out := make([]cards.Card, 0, len(s.Cards))
	for _, c := range s.Cards {
		if c.Level == s.Level {
			out = append(out, c)
		}
	}
	return out
}

// AfterCard: تحديث المتغيرات بعد القرار.
func (s *State) AfterCard(c cards.Card, done bool) {
	if s.Cooling {
		s.CooldownStep++
		if s.CooldownStep >= 3 {
			s.Cooling = false
			s.Phase = PhaseEnd
			s.Note = "Cooling"
		}
		if done {
			s.Vars = applyVec(s.Vars, deriveVec(c))
		}
		return
	}
	if done && s.ReleaseNext {
		s.Vars.Tension = clamp01(s.Vars.Tension - s.Cfg.DropOnHigh)
		s.ReleaseNext = false
		s.HighSince = 0
		s.HighTensionFor = 0
		s.Refusals = 0
		s.FlatArousal = 0
		return
	}
	if done {
		s.Vars = applyVec(s.Vars, deriveVec(c))
		s.HighTensionFor = 0
		s.Refusals = 0
		s.FlatArousal = 0
		if s.Vars.Tension >= s.Cfg.PeakTension-5 {
			if s.Peak1 == 0 {
				s.Peak1 = s.Vars.Tension
			} else if s.Vars.Tension > s.Peak2 {
				s.Peak2 = s.Vars.Tension
			}
		}
		if s.Vars.Tension > s.Cfg.HighTension {
			s.HighSince = time.Now().Unix()
		}
		return
	}
	s.Refusals++
	s.Vars.Tension = clamp01(s.Vars.Tension - s.Cfg.DropOnRefusal)
	s.Vars.Arousal = clamp01(s.Vars.Arousal - 5)
	s.FlatArousal++
}

// Tick: بيتنادى كل ثانية عشان يحسب التوتر العالي وفترة التردد.
func (s *State) Tick(now int64) {
	if s.Vars.Tension > s.Cfg.HighTension {
		if s.HighSince == 0 {
			s.HighSince = now
		}
		s.HighTensionFor = float64(now - s.HighSince)
	} else {
		s.HighSince = 0
		s.HighTensionFor = 0
	}
}

func (s *State) Progress(now int64) float64 {
	if s.StartedAt == 0 || s.Cfg.SessionMinutes <= 0 {
		return 0
	}
	el := float64(now-s.StartedAt) / 60.0
	p := el / s.Cfg.SessionMinutes
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}
