package cards

import "strings"

// zz_dedupe: مفيش كارت مكرر في المكتبة، ولا كارت بيتكرر بنفس الكلام.
func init() { dedupeCatalogue() }

func dedupeCatalogue() {
	seen := make(map[string]bool, len(Catalogue))
	out := Catalogue[:0]
	for _, it := range Catalogue {
		k := strings.ToLower(strings.TrimSpace(it.Text))
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, it)
	}
	Catalogue = out
}
