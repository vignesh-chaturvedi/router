package otel_test

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"workweave/router/internal/observability/otel"
	"workweave/router/internal/providers"
)

func TestUsageExtractor_AnthropicSSECarriesCacheCreationTTLSplit(t *testing.T) {
	rec := httptest.NewRecorder()
	u := otel.NewUsageExtractor(rec, providers.ProviderAnthropic)

	_, err := u.Write([]byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":248,\"cache_creation\":{\"ephemeral_5m_input_tokens\":148,\"ephemeral_1h_input_tokens\":100},\"cache_read_input_tokens\":0}}}\n\n"))
	require.NoError(t, err)

	creation, _ := u.CacheTokens()
	assert.Equal(t, 248, creation, "aggregate stays authoritative")
	assert.Equal(t, 100, u.CacheCreation1h())
}

func TestUsageExtractor_AnthropicJSONCarriesCacheCreationTTLSplit(t *testing.T) {
	rec := httptest.NewRecorder()
	u := otel.NewUsageExtractor(rec, providers.ProviderAnthropic)

	_, err := u.Write([]byte(`{"id":"msg_1","usage":{"input_tokens":10,"output_tokens":2,"cache_creation_input_tokens":248,"cache_creation":{"ephemeral_5m_input_tokens":148,"ephemeral_1h_input_tokens":100}}}`))
	require.NoError(t, err)

	creation, _ := u.CacheTokens()
	assert.Equal(t, 248, creation)
	assert.Equal(t, 100, u.CacheCreation1h())
}

func TestUsageExtractor_MissingBreakdownLeavesNo1hTokens(t *testing.T) {
	rec := httptest.NewRecorder()
	u := otel.NewUsageExtractor(rec, providers.ProviderAnthropic)

	_, err := u.Write([]byte(`{"id":"msg_1","usage":{"input_tokens":10,"cache_creation_input_tokens":248}}`))
	require.NoError(t, err)

	creation, _ := u.CacheTokens()
	assert.Equal(t, 248, creation)
	assert.Zero(t, u.CacheCreation1h(), "no breakdown must leave the whole total on the 5m tier")
}

func TestUsageExtractor_RecordCacheCreation1h(t *testing.T) {
	u := otel.NewUsageExtractor(nil, providers.ProviderAnthropic)
	u.RecordCacheCreation1h(100)
	assert.Equal(t, 100, u.CacheCreation1h())

	u.RecordCacheCreation1h(0)
	assert.Equal(t, 100, u.CacheCreation1h(), "a zero report must not clear an earlier count")

	var nilExtractor *otel.UsageExtractor
	assert.Zero(t, nilExtractor.CacheCreation1h())
}
