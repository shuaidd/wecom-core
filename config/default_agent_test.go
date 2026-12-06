package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultAgentKey(t *testing.T) {
	t.Run("single agent defaults to first registered", func(t *testing.T) {
		cfg := New(WithCorpID("corp1"), WithAgent("app1", 1000001, "secret1", ""))

		assert.Equal(t, "app1", cfg.DefaultAgentKey())

		a := cfg.GetDefaultAgent()
		require.NotNil(t, a)
		assert.Equal(t, int64(1000001), a.AgentID)
		assert.Equal(t, "secret1", a.Secret)
	})

	t.Run("multiple agents keep first as default", func(t *testing.T) {
		cfg := New(
			WithCorpID("corp1"),
			WithAgent("first", 1, "s1", ""),
			WithAgent("second", 2, "s2", ""),
		)

		assert.Equal(t, "first", cfg.DefaultAgentKey())

		a := cfg.GetDefaultAgent()
		require.NotNil(t, a)
		assert.Equal(t, "s1", a.Secret)
	})

	t.Run("agent without name uses id key", func(t *testing.T) {
		cfg := New(WithCorpID("corp1"), WithAgents(
			&AgentConfig{AgentID: 1000002, Secret: "s2"},
		))

		assert.Equal(t, "1000002", cfg.DefaultAgentKey())
	})

	t.Run("no agents means empty default", func(t *testing.T) {
		cfg := New(WithCorpID("corp1"))

		assert.Empty(t, cfg.DefaultAgentKey())
		assert.Nil(t, cfg.GetDefaultAgent())
	})
}
