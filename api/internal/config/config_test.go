package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Run("requires DATABASE_URL", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		_, err := Load()
		require.Error(t, err)
	})

	t.Run("defaults and lists", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://x")
		t.Setenv("SUPABASE_URL", "https://abc.supabase.co/")
		t.Setenv("ALLOWED_ORIGINS", " http://a.com , ,https://b.com")
		c, err := Load()
		require.NoError(t, err)
		assert.Equal(t, "8080", c.Port)
		assert.Equal(t, "https://abc.supabase.co", c.SupabaseURL)
		assert.Equal(t, []string{"http://a.com", "https://b.com"}, c.AllowedOrigins)
		assert.NoError(t, c.RequireServer())
	})

	t.Run("server needs SUPABASE_URL", func(t *testing.T) {
		assert.Error(t, Config{}.RequireServer())
	})
}
