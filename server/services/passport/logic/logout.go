package logic

import (
	"context"

	"github.com/ipuppet/aqua/server/pkg/transport/token"
)

// Logout revokes the session identified by the refresh token (preferred) or,
// when the refresh cookie is absent, by a still-valid access token.
func (s *AuthService) Logout(ctx context.Context, refreshTokenString string, accessTokenString string) error {
	uid, sessionID, ok := parseOpaqueRefreshToken(refreshTokenString)
	if !ok || uid <= 0 || sessionID == "" {
		uid, sessionID, ok = 0, "", false
		if accessTokenString != "" {
			claims, err := token.VerifyToken(&s.privateKey.PublicKey, &token.AccessTokenClaims{}, accessTokenString)
			if err == nil && claims.Subject == token.SubjectAccessToken && claims.UID > 0 && claims.SessionID != "" {
				uid, sessionID, ok = claims.UID, claims.SessionID, true
			}
		}
	}
	if !ok {
		// Logout is idempotent: an invalid/missing credential is already logged out.
		return nil
	}
	if refreshTokenString != "" {
		// Only a refresh token that actually belongs to this session (current or
		// immediately previous rotation) may revoke it; a stale leaked token must
		// not be able to tear down a newer session.
		session, err := s.repo.GetUserSession(ctx, uid, sessionID)
		if err != nil || session == nil {
			return nil
		}
		presentedHash := hashRefreshToken(refreshTokenString)
		if presentedHash != session.RefreshTokenHash && presentedHash != session.PreviousRefreshTokenHash {
			return nil
		}
	}
	if err := s.repo.DeleteUserSession(ctx, uid, sessionID); err != nil {
		return err
	}
	if err := s.repo.Cache().Del(ctx, token.RefreshTokenGraceKey(uid, sessionID)); err != nil {
		s.log(ctx).Warn("failed to delete refresh token grace key during logout",
			"user_uid", uid, "session_id", sessionID, "error", err)
	}
	return nil
}
