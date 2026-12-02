package render

import "log"

var mapFallbackSeen = map[string]bool{}

// noteMapFallback records, once per reason, why the packed map renderer gave
// up and let the slower one-draw-per-object path run (always logged).
func noteMapFallback(reason string, args ...any) {
	if mapFallbackSeen[reason] {
		return
	}
	mapFallbackSeen[reason] = true
	log.Printf("map batching fallback: "+reason, args...)
}
