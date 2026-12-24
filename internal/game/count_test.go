package game

import "crave/internal/cards"

import (
	"fmt"
	"sort"
	"testing"
)

func TestCounts(t *testing.T) {
	per := map[string]int{}
	for _, it := range cards.Catalogue {
		per[it.Kink]++
	}
	for _, q := range cards.Questions {
		per[q.Kink]++
	}
	keys := make([]string, 0, len(per))
	for k := range per {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return per[keys[i]] > per[keys[j]] })
	total := 0
	for _, k := range keys {
		fmt.Printf("%-12s %d\n", k, per[k])
		total += per[k]
	}
	fmt.Println("TOTAL", total, "types", len(cards.Types))
}
