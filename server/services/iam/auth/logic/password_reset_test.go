package logic

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ipuppet/aqua/server/pkg/infra/logutil"
	"github.com/ipuppet/aqua/server/pkg/rbac"
	"github.com/ipuppet/aqua/server/pkg/transport/token"
	auth "github.com/ipuppet/aqua/server/services/iam/auth/domain"
)

func TestResetPasswordInvalidatesCachedAccount(t *testing.T) {
	repo := newMemoryAuthRepo()
	repo.AddUser(&auth.Account{
		UID:      1,
		Username: "testuser",
		Email:    "test@example.com",
		Password: "old-hash",
	})
	ctx := logutil.WithLogger(context.Background(), slog.Default())
	const resetToken = "reset-token"
	require.NoError(t, repo.StorePasswordResetToken(ctx, resetToken, "test@example.com"))

	accountKey := rbac.CacheKeyAuthAccount(1)
	require.NoError(t, repo.mockCache.Set(ctx, accountKey, []byte("stale-account"), time.Hour))

	require.NoError(t, repo.StoreUserSession(ctx, &auth.Session{
		SessionID: "session-to-revoke",
		UID:       1,
	}, time.Hour))

	svc := NewPasswordResetService(repo, nil, nil, nil, nil)
	require.NoError(t, svc.ResetPassword(ctx, resetToken, "new-password"))

	value, err := repo.mockCache.Get(ctx, accountKey)
	require.NoError(t, err)
	assert.Nil(t, value, "password reset should invalidate the cached account")

	sessionValue, err := repo.mockCache.Get(ctx, token.UserSessionKey(1, "session-to-revoke"))
	require.NoError(t, err)
	assert.Nil(t, sessionValue, "password reset should revoke every session of the user")

	stored, err := repo.GetUserByAccount(ctx, "test@example.com")
	require.NoError(t, err)
	assert.NotEqual(t, "old-hash", stored.Password)

	_, err = repo.GetPasswordResetEmail(ctx, resetToken)
	assert.Error(t, err, "reset token is single-use")
}
