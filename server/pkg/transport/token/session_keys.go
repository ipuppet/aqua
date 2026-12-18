package token

import (
	"context"
	"strconv"

	"github.com/ipuppet/aqua/server/pkg/infra/cache"
)

const (
	userSessionKeyPrefix       = "session:"
	refreshTokenGraceKeyPrefix = "session_grace:"
)

// UserSessionKey returns the cache key that stores a user's session metadata.
func UserSessionKey(uid int, sessionID string) string {
	return userSessionKeyPrefix + strconv.Itoa(uid) + ":" + sessionID
}

// UserSessionKeyPattern returns the glob matching all sessions of a user.
func UserSessionKeyPattern(uid int) string {
	return userSessionKeyPrefix + strconv.Itoa(uid) + ":*"
}

// RefreshTokenGraceKey stores the plaintext refresh token issued in the latest
// rotation so concurrent refresh requests within the grace window receive the
// same token instead of racing to rotate it multiple times.
func RefreshTokenGraceKey(uid int, sessionID string) string {
	return refreshTokenGraceKeyPrefix + strconv.Itoa(uid) + ":" + sessionID
}

func userSessionGraceKeyPattern(uid int) string {
	return refreshTokenGraceKeyPrefix + strconv.Itoa(uid) + ":*"
}

// RevokeUserSessions invalidates every session and refresh token of a user.
// Because access-token authentication also verifies the session exists, this
// takes effect immediately for both access and refresh tokens.
func RevokeUserSessions(ctx context.Context, c cache.Store, uid int) error {
	if c == nil || uid <= 0 {
		return nil
	}
	if err := c.DelMatch(ctx, UserSessionKeyPattern(uid)); err != nil {
		return err
	}
	return c.DelMatch(ctx, userSessionGraceKeyPattern(uid))
}
