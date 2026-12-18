package logic

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/ipuppet/aqua/server/pkg/infra/logutil"
	"github.com/ipuppet/aqua/server/pkg/transport/token"
	authdomain "github.com/ipuppet/aqua/server/services/passport/domain"
)

func newRefreshTestService(t *testing.T, uid int, username string) (*AuthService, *memoryAuthRepo, context.Context) {
	t.Helper()
	hashed, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	require.NoError(t, err)
	repo := newMemoryAuthRepo()
	repo.AddUser(&authdomain.Account{
		UID:      uid,
		Username: username,
		Email:    username + "@example.com",
		Password: string(hashed),
	})
	svc := NewAuthService(repo, &memoryRBACReader{}, mustTestPrivateKey(t))
	ctx := logutil.WithLogger(context.Background(), slog.Default())
	return svc, repo, ctx
}

func TestLoginIssuesOpaqueRefreshTokenAndStoresSessionMetadata(t *testing.T) {
	svc, repo, ctx := newRefreshTestService(t, 18, "refresh_user")
	before := time.Now().UTC()
	loginRes, err := svc.LoginByPassword(ctx, "refresh_user", "secret123", LoginContext{DeviceInfo: "android/chrome"})
	require.NoError(t, err)
	require.NotEmpty(t, loginRes.RefreshToken)

	uid, sessionID, ok := parseOpaqueRefreshToken(loginRes.RefreshToken)
	require.True(t, ok, "refresh token must be an opaque uid.session.secret value")
	assert.Equal(t, 18, uid)
	assert.NotEmpty(t, sessionID)

	session, err := repo.GetUserSession(ctx, uid, sessionID)
	require.NoError(t, err)
	require.NotNil(t, session)
	assert.Equal(t, hashRefreshToken(loginRes.RefreshToken), session.RefreshTokenHash)
	require.NotNil(t, session.CreatedAt)
	require.NotNil(t, session.LastActiveAt)
	require.NotNil(t, session.ExpiresAt)
	assert.False(t, session.CreatedAt.Before(before))
	assert.WithinDuration(t, session.CreatedAt.Add(refreshTokenAbsoluteLife), *session.ExpiresAt, time.Second)

	claims, err := token.VerifyToken(&svc.privateKey.PublicKey, &token.AccessTokenClaims{}, loginRes.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, sessionID, claims.SessionID)
	require.NotNil(t, claims.ExpiresAt)
}

func TestVerifyAndRefreshToken_RotatesOpaqueTokenAndKeepsSessionTimes(t *testing.T) {
	svc, repo, ctx := newRefreshTestService(t, 18, "refresh_rotate")
	loginRes, err := svc.LoginByPassword(ctx, "refresh_rotate", "secret123", LoginContext{DeviceInfo: "android/chrome"})
	require.NoError(t, err)
	oldRefreshToken := loginRes.RefreshToken
	uid, sessionID, ok := parseOpaqueRefreshToken(oldRefreshToken)
	require.True(t, ok)

	oldSession, err := repo.GetUserSession(ctx, uid, sessionID)
	require.NoError(t, err)
	oldCreatedAt := *oldSession.CreatedAt
	oldExpiresAt := *oldSession.ExpiresAt
	oldLastActive := *oldSession.LastActiveAt

	// Wait for the login audit goroutine and ensure refresh does not add audits.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		repo.RLock()
		count := len(repo.loginAudits)
		repo.RUnlock()
		if count > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	repo.RLock()
	preRefreshAuditCount := len(repo.loginAudits)
	repo.RUnlock()

	refreshed, err := svc.VerifyAndRefreshToken(ctx, "", oldRefreshToken)
	require.NoError(t, err)
	newRefreshToken := refreshed.RefreshToken
	require.NotEmpty(t, newRefreshToken)
	assert.NotEqual(t, oldRefreshToken, newRefreshToken)
	newUID, newSessionID, newOK := parseOpaqueRefreshToken(newRefreshToken)
	require.True(t, newOK)
	assert.Equal(t, uid, newUID)
	assert.Equal(t, sessionID, newSessionID)

	accessClaims, err := token.VerifyToken(&svc.privateKey.PublicKey, &token.AccessTokenClaims{}, refreshed.AccessToken)
	require.NoError(t, err)
	require.NotNil(t, accessClaims.ExpiresAt)
	assert.Equal(t, accessClaims.ExpiresAt.Unix(), refreshed.Exp)
	assert.Equal(t, sessionID, accessClaims.SessionID)

	newSession, err := repo.GetUserSession(ctx, uid, sessionID)
	require.NoError(t, err)
	assert.Equal(t, hashRefreshToken(newRefreshToken), newSession.RefreshTokenHash)
	assert.Equal(t, hashRefreshToken(oldRefreshToken), newSession.PreviousRefreshTokenHash)
	require.NotNil(t, newSession.PreviousRefreshTokenValidUntil)
	assert.True(t, newSession.PreviousRefreshTokenValidUntil.After(time.Now()))
	assert.True(t, newSession.CreatedAt.Equal(oldCreatedAt), "CreatedAt must stay at original login time")
	assert.True(t, newSession.ExpiresAt.Equal(oldExpiresAt), "absolute expiry must not be extended by rotation")
	assert.True(t, newSession.LastActiveAt.After(oldLastActive) || newSession.LastActiveAt.Equal(oldLastActive))
	assert.Equal(t, "android/chrome", newSession.DeviceInfo)

	repo.RLock()
	postRefreshAuditCount := len(repo.loginAudits)
	repo.RUnlock()
	assert.Equal(t, preRefreshAuditCount, postRefreshAuditCount)

	// A concurrent/in-flight request replaying the old token inside the grace
	// window receives the same rotated refresh token rather than rotating again.
	graceResult, err := svc.VerifyAndRefreshToken(ctx, "", oldRefreshToken)
	require.NoError(t, err)
	assert.Equal(t, newRefreshToken, graceResult.RefreshToken)
	afterGraceSession, err := repo.GetUserSession(ctx, uid, sessionID)
	require.NoError(t, err)
	assert.Equal(t, hashRefreshToken(newRefreshToken), afterGraceSession.RefreshTokenHash)
}

func TestVerifyAndRefreshToken_ConcurrentRequestsShareOneRotation(t *testing.T) {
	svc, _, ctx := newRefreshTestService(t, 22, "refresh_concurrent")
	loginRes, err := svc.LoginByPassword(ctx, "refresh_concurrent", "secret123", LoginContext{})
	require.NoError(t, err)
	oldRefreshToken := loginRes.RefreshToken

	type result struct {
		res *TokenResult
		err error
	}
	results := make([]result, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i].res, results[i].err = svc.VerifyAndRefreshToken(ctx, "", oldRefreshToken)
		}(i)
	}
	wg.Wait()
	for i := range results {
		require.NoError(t, results[i].err, "request %d", i)
		require.NotNil(t, results[i].res)
	}
	assert.Equal(t, results[0].res.RefreshToken, results[1].res.RefreshToken)
	assert.NotEqual(t, oldRefreshToken, results[0].res.RefreshToken)
}

func TestVerifyAndRefreshToken_ReuseAfterGraceRevokesSession(t *testing.T) {
	svc, repo, ctx := newRefreshTestService(t, 23, "refresh_reuse")
	loginRes, err := svc.LoginByPassword(ctx, "refresh_reuse", "secret123", LoginContext{})
	require.NoError(t, err)
	oldRefreshToken := loginRes.RefreshToken
	uid, sessionID, ok := parseOpaqueRefreshToken(oldRefreshToken)
	require.True(t, ok)

	refreshed, err := svc.VerifyAndRefreshToken(ctx, "", oldRefreshToken)
	require.NoError(t, err)
	session, err := repo.GetUserSession(ctx, uid, sessionID)
	require.NoError(t, err)
	past := time.Now().Add(-time.Second)
	session.PreviousRefreshTokenValidUntil = &past
	require.NoError(t, repo.StoreUserSession(ctx, session, time.Minute))

	_, err = svc.VerifyAndRefreshToken(ctx, "", oldRefreshToken)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reuse")

	// Reuse detection invalidates the whole session, including the newest token.
	_, err = svc.VerifyAndRefreshToken(ctx, "", refreshed.RefreshToken)
	require.Error(t, err)
	_, err = repo.GetUserSession(ctx, uid, sessionID)
	assert.Error(t, err)
}

func TestVerifyAndRefreshToken_WithValidAccessToken_DoesNotReturnPublic(t *testing.T) {
	svc, _, ctx := newRefreshTestService(t, 21, "access_user")
	loginRes, err := svc.LoginByPassword(ctx, "access_user", "secret123", LoginContext{DeviceInfo: "ios/safari"})
	require.NoError(t, err)

	res, err := svc.VerifyAndRefreshToken(ctx, loginRes.AccessToken, "")
	require.NoError(t, err)
	assert.Empty(t, res.AccessToken)
	assert.Empty(t, res.RefreshToken)
	assert.Equal(t, loginRes.Exp, res.Exp)
}

func TestLogoutRevokesSessionForAccessAndRefreshTokens(t *testing.T) {
	svc, repo, ctx := newRefreshTestService(t, 24, "logout_user")
	loginRes, err := svc.LoginByPassword(ctx, "logout_user", "secret123", LoginContext{})
	require.NoError(t, err)
	uid, sessionID, ok := parseOpaqueRefreshToken(loginRes.RefreshToken)
	require.True(t, ok)

	require.NoError(t, svc.Logout(ctx, loginRes.RefreshToken, ""))
	_, err = repo.GetUserSession(ctx, uid, sessionID)
	require.Error(t, err)
	_, err = svc.VerifyAndRefreshToken(ctx, "", loginRes.RefreshToken)
	require.Error(t, err)
	_, err = svc.VerifyAndRefreshToken(ctx, loginRes.AccessToken, "")
	require.Error(t, err)

	// Logout is idempotent and can also identify the session from an access token.
	login2, err := svc.LoginByPassword(ctx, "logout_user", "secret123", LoginContext{})
	require.NoError(t, err)
	require.NoError(t, svc.Logout(ctx, "", login2.AccessToken))
	_, err = svc.VerifyAndRefreshToken(ctx, login2.AccessToken, "")
	require.Error(t, err)
}
