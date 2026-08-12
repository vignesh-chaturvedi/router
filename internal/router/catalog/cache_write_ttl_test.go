package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"workweave/router/internal/providers"
	"workweave/router/internal/router/catalog"
)

// anthropicOpusPer1M is the base input rate the issue report worked its
// arithmetic against; the assertions below reproduce those dollar figures.
const anthropicOpusPer1M = 5.0

func TestEffectiveInputCost_1hCacheWriteCostsDoubleTheBaseRate(t *testing.T) {
	oneHour := catalog.EffectiveInputCost(10, catalog.CacheCreation{Ephemeral1h: 1_000_000}, 0,
		anthropicOpusPer1M, catalog.Pricing{}, providers.ProviderAnthropic)
	fiveMin := catalog.EffectiveInputCost(10, catalog.CacheCreation{Ephemeral5m: 1_000_000}, 0,
		anthropicOpusPer1M, catalog.Pricing{}, providers.ProviderAnthropic)

	assert.InDelta(t, 10.00005, oneHour, 1e-9)
	assert.InDelta(t, 6.25005, fiveMin, 1e-9)
}

func TestEffectiveInputCost_AggregateWithoutSplitHoldsThe5mRate(t *testing.T) {
	got := catalog.EffectiveInputCost(10, catalog.CacheCreation5m(1_000_000), 0,
		anthropicOpusPer1M, catalog.Pricing{}, providers.ProviderAnthropic)

	assert.InDelta(t, 6.25005, got, 1e-9)
}

func TestEffectiveInputCost_MixedTTLChargesEachTierAtItsOwnRate(t *testing.T) {
	// 148 x 1.25 + 100 x 2.0 + 10 fresh = 395 tokens' worth at $5/MTok.
	got := catalog.EffectiveInputCost(10, catalog.CacheCreation{Ephemeral5m: 148, Ephemeral1h: 100}, 0,
		anthropicOpusPer1M, catalog.Pricing{}, providers.ProviderAnthropic)

	assert.InDelta(t, 0.001975, got, 1e-12)
}

func TestEffectiveInputCost_NonAnthropicSubtractsBothTiersFromFresh(t *testing.T) {
	got := catalog.EffectiveInputCost(1000, catalog.CacheCreation{Ephemeral5m: 100, Ephemeral1h: 100}, 300,
		1.0, catalog.Pricing{}, providers.ProviderOpenAI)

	// fresh = 1000 - 200 - 300 = 500; + 100x1.25 + 100x2.0 + 300x0.5 = 975.
	assert.InDelta(t, 0.000975, got, 1e-12)
}

func TestEffectiveInputCost_HonorsPerBindingWriteMultipliers(t *testing.T) {
	p := catalog.Pricing{CacheWrite5mMultiplier: 1.0, CacheWrite1hMultiplier: 1.0}
	got := catalog.EffectiveInputCost(0, catalog.CacheCreation{Ephemeral5m: 1000, Ephemeral1h: 1000}, 0,
		1.0, p, providers.ProviderAnthropic)

	assert.InDelta(t, 0.002, got, 1e-12)
}

func TestPricingCacheWriteMultiplierDefaults(t *testing.T) {
	var unset catalog.Pricing
	assert.Equal(t, catalog.DefaultCacheWrite5mMultiplier, unset.EffectiveCacheWrite5mMultiplier())
	assert.Equal(t, catalog.DefaultCacheWrite1hMultiplier, unset.EffectiveCacheWrite1hMultiplier())

	set := catalog.Pricing{CacheWrite5mMultiplier: 1.1, CacheWrite1hMultiplier: 1.9}
	assert.Equal(t, 1.1, set.EffectiveCacheWrite5mMultiplier())
	assert.Equal(t, 1.9, set.EffectiveCacheWrite1hMultiplier())
}

func TestCacheCreationTotalSumsBothTiers(t *testing.T) {
	assert.Equal(t, 248, catalog.CacheCreation{Ephemeral5m: 148, Ephemeral1h: 100}.Total())
	assert.Equal(t, 500, catalog.CacheCreation5m(500).Total())
	assert.Equal(t, 0, catalog.CacheCreation{}.Total())
}
