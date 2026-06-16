package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenGenerateAndParse(t *testing.T) {
	tm := NewTokenManager("a-very-long-test-secret-value", time.Hour)

	token, expiresAt, err := tm.Generate(42, "admin")
	require.NoError(t, err)
	assert.True(t, expiresAt.After(time.Now()))

	claims, err := tm.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, int64(42), claims.UserID)
	assert.Equal(t, "admin", claims.Username)
}

func TestTokenParseInvalid(t *testing.T) {
	tm := NewTokenManager("a-very-long-test-secret-value", time.Hour)
	_, err := tm.Parse("not-a-valid-token")
	assert.Error(t, err)
}

func TestTokenParseWrongSecret(t *testing.T) {
	signer := NewTokenManager("a-very-long-test-secret-value", time.Hour)
	verifier := NewTokenManager("a-different-long-secret-value", time.Hour)

	token, _, err := signer.Generate(1, "admin")
	require.NoError(t, err)

	_, err = verifier.Parse(token)
	assert.Error(t, err)
}

func TestTokenExpired(t *testing.T) {
	tm := NewTokenManager("a-very-long-test-secret-value", -time.Hour)
	token, _, err := tm.Generate(1, "admin")
	require.NoError(t, err)

	_, err = tm.Parse(token)
	assert.Error(t, err)
}
