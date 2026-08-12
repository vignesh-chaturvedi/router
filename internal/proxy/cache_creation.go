package proxy

import "workweave/router/internal/router/catalog"

// cacheCreationSplit derives the TTL split from an upstream's cache-creation
// aggregate and its 1-hour slice. An absent, zero, or impossible slice collapses
// to all-5m, which holds today's rate rather than swinging into over-billing.
func cacheCreationSplit(total, oneHour int) catalog.CacheCreation {
	if oneHour <= 0 || oneHour > total {
		return catalog.CacheCreation5m(total)
	}
	return catalog.CacheCreation{Ephemeral5m: total - oneHour, Ephemeral1h: oneHour}
}
