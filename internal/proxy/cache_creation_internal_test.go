package proxy

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"workweave/router/internal/router/catalog"
)

func TestCacheCreationSplit(t *testing.T) {
	tests := []struct {
		name    string
		total   int
		oneHour int
		want    catalog.CacheCreation
	}{
		{"no breakdown reported", 248, 0, catalog.CacheCreation{Ephemeral5m: 248}},
		{"mixed TTL", 248, 100, catalog.CacheCreation{Ephemeral5m: 148, Ephemeral1h: 100}},
		{"entirely 1h", 1000, 1000, catalog.CacheCreation{Ephemeral1h: 1000}},
		{"no cache writes", 0, 0, catalog.CacheCreation{}},
		{"1h exceeding the total is rejected", 100, 500, catalog.CacheCreation{Ephemeral5m: 100}},
		{"negative 1h is rejected", 100, -5, catalog.CacheCreation{Ephemeral5m: 100}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cacheCreationSplit(tt.total, tt.oneHour)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.total, got.Total(), "the split must conserve the reported total")
		})
	}
}
