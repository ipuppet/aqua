package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ipuppet/aqua/server/pkg/transport/token"
	authdomain "github.com/ipuppet/aqua/server/services/passport/domain"
)

const (
	refreshTokenSecretBytes = 32
	refreshTokenMaxAttempts = 3
)

func (s *AuthService) generateAccessToken(um *authdomain.Account, roles []string, sessionID string) (string, time.Time, error) {
	now := time.Now()
	expireTime := now.Add(accessTokenLife)
	if roles == nil {
		roles = []string{}
	}
	jwtClaims := token.AccessTokenClaims{
		UID:       um.UID,
		SessionID: sessionID,
		Roles:     roles,
		Username:  um.Username,
		Nickname:  um.Nickname,
		Avatar:    um.Avatar,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    JwtIssuer,
			Subject:   token.SubjectAccessToken,
		},
	}
	signedToken, err := token.SignToken(s.privateKey, jwtClaims)
	if err != nil {
		return "", time.Time{}, err
	}
	return signedToken, expireTime, nil
}

// newOpaqueRefreshToken returns an opaque refresh token and its SHA-256 hash.
// The token is "<uid>.<sessionID>.<base64url(32 random bytes)>".
func newOpaqueRefreshToken(uid int, sessionID string) (string, string, error) {
	secret := make([]byte, refreshTokenSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return "", "", err
	}
	value := strconv.Itoa(uid) + "." + sessionID + "." + base64.RawURLEncoding.EncodeToString(secret)
	return value, hashRefreshToken(value), nil
}

func hashRefreshToken(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// parseOpaqueRefreshToken extracts uid and sessionID from an opaque token.
func parseOpaqueRefreshToken(value string) (int, string, bool) {
	if value == "" {
		return 0, "", false
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return 0, "", false
	}
	uid, err := strconv.Atoi(parts[0])
	if err != nil || uid <= 0 {
		return 0, "", false
	}
	secret, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(secret) != refreshTokenSecretBytes {
		return 0, "", false
	}
	return uid, parts[1], true
}

// sessionTTL returns how long the session remains valid from now: the earlier of
// the sliding idle deadline and the absolute session deadline.
func sessionTTL(session *authdomain.Session, now time.Time) time.Duration {
	deadline := now.Add(refreshTokenLife)
	if session.ExpiresAt != nil && session.ExpiresAt.Before(deadline) {
		deadline = *session.ExpiresAt
	}
	ttl := deadline.Sub(now)
	if ttl <= 0 {
		return 0
	}
	return ttl
}

func sessionExpired(session *authdomain.Session, now time.Time) bool {
	return session.ExpiresAt != nil && !now.Before(*session.ExpiresAt)
}

func (s *AuthService) activeUserAndRoles(ctx context.Context, uid int) (*authdomain.Account, []string, error) {
	logger := s.log(ctx)
	um, err := s.repo.GetUserByUid(ctx, uid)
	if err != nil {
		logger.Warn("failed to load user by access token",
			slog.Int("user.uid", uid), slog.Any("error", err))
		return nil, nil, NewAuthError()
	}
	if um.Lock != 0 {
		logger.Warn("access denied: account is locked", slog.Int("user.uid", uid))
		return nil, nil, NewAccountLockedError()
	}
	roles, err := s.loadRoleNames(ctx, um.UID)
	if err != nil {
		logger.Warn("failed to load user roles for token",
			slog.Int("user.uid", um.UID), slog.Any("error", err))
		roles = []string{}
	}
	return um, roles, nil
}

// VerifyAndRefreshToken validates tokens and refreshes them if necessary.
// Access tokens are verified by signature and must reference a live session.
// Refresh tokens are opaque random values looked up by SHA-256 hash with atomic
// rotation and reuse detection.
func (s *AuthService) VerifyAndRefreshToken(ctx context.Context, accessTokenString string, refreshTokenString string) (*TokenResult, error) {
	logger := s.log(ctx)
	now := time.Now().UTC()

	if accessTokenString != "" {
		publicKey := &s.privateKey.PublicKey
		accessTokenClaims, err := token.VerifyToken(publicKey, &token.AccessTokenClaims{}, accessTokenString)
		if err == nil && accessTokenClaims.Subject == token.SubjectAccessToken {
			sessionAlive := false
			if accessTokenClaims.SessionID != "" {
				session, sessionErr := s.repo.GetUserSession(ctx, accessTokenClaims.UID, accessTokenClaims.SessionID)
				if sessionErr == nil && session != nil && session.UID == accessTokenClaims.UID && !sessionExpired(session, now) {
					sessionAlive = true
				}
			}
			if sessionAlive {
				um, _, userErr := s.activeUserAndRoles(ctx, accessTokenClaims.UID)
				if userErr != nil {
					return nil, userErr
				}
				_ = um
				result := &TokenResult{}
				if accessTokenClaims.ExpiresAt != nil {
					result.Exp = accessTokenClaims.ExpiresAt.Unix()
				}
				return result, nil
			}
			logger.Warn("access token rejected: session missing or expired",
				slog.Int("user.uid", accessTokenClaims.UID))
		}
	}

	uid, sessionID, ok := parseOpaqueRefreshToken(refreshTokenString)
	if !ok {
		return nil, NewTokenError("invalid refresh token")
	}

	for attempt := 0; attempt < refreshTokenMaxAttempts; attempt++ {
		now = time.Now().UTC()
		session, err := s.repo.GetUserSession(ctx, uid, sessionID)
		if err != nil || session == nil || session.UID != uid {
			logger.Warn("refresh token session not found",
				slog.Int("user.uid", uid), slog.String("session_id", sessionID), slog.Any("error", err))
			return nil, NewTokenError("refresh token invalid or expired")
		}
		if sessionExpired(session, now) {
			_ = s.repo.DeleteUserSession(ctx, uid, sessionID)
			_ = s.repo.Cache().Del(ctx, token.RefreshTokenGraceKey(uid, sessionID))
			return nil, NewTokenError("refresh token invalid or expired")
		}
		ttl := sessionTTL(session, now)
		if ttl <= 0 {
			return nil, NewTokenError("refresh token invalid or expired")
		}
		presentedHash := hashRefreshToken(refreshTokenString)

		switch presentedHash {
		case session.RefreshTokenHash:
			um, roles, userErr := s.activeUserAndRoles(ctx, uid)
			if userErr != nil {
				if _, locked := userErr.(*AccountLockedError); locked {
					_ = s.repo.DeleteUserSession(ctx, uid, sessionID)
					_ = s.repo.Cache().Del(ctx, token.RefreshTokenGraceKey(uid, sessionID))
				}
				return nil, userErr
			}
			newAccessToken, accessExpireAt, err := s.generateAccessToken(um, roles, sessionID)
			if err != nil {
				logger.Error("failed to generate new access token",
					slog.Int("user.uid", um.UID), slog.Any("error", err))
				return nil, NewTokenError("access token generation failed")
			}
			newRefreshToken, newRefreshHash, err := newOpaqueRefreshToken(uid, sessionID)
			if err != nil {
				logger.Error("failed to generate new refresh token",
					slog.Int("user.uid", um.UID), slog.Any("error", err))
				return nil, NewTokenError("refresh token generation failed")
			}
			next := *session
			next.RefreshTokenHash = newRefreshHash
			next.PreviousRefreshTokenHash = session.RefreshTokenHash
			graceUntil := now.Add(refreshTokenGracePeriod)
			next.PreviousRefreshTokenValidUntil = &graceUntil
			next.LastActiveAt = &now
			swapped, swapErr := s.repo.CompareAndSwapUserSession(ctx, uid, sessionID, session, &next, ttl)
			if swapErr != nil {
				logger.Error("failed to rotate refresh token",
					slog.Int("user.uid", uid), slog.String("session_id", sessionID), slog.Any("error", swapErr))
				return nil, NewTokenError("refresh token save failed")
			}
			if !swapped {
				continue
			}
			if err := s.repo.Cache().Set(ctx, token.RefreshTokenGraceKey(uid, sessionID), []byte(newRefreshToken), refreshTokenGracePeriod); err != nil {
				logger.Warn("failed to cache rotated refresh token grace value",
					slog.Int("user.uid", uid), slog.String("session_id", sessionID), slog.Any("error", err))
			}
			return &TokenResult{
				AccessToken:  newAccessToken,
				RefreshToken: newRefreshToken,
				Exp:          accessExpireAt.Unix(),
			}, nil

		case session.PreviousRefreshTokenHash:
			if session.PreviousRefreshTokenValidUntil == nil || now.After(*session.PreviousRefreshTokenValidUntil) {
				_ = s.repo.DeleteUserSession(ctx, uid, sessionID)
				_ = s.repo.Cache().Del(ctx, token.RefreshTokenGraceKey(uid, sessionID))
				logger.Warn("refresh token reuse detected; session revoked",
					slog.Int("user.uid", uid), slog.String("session_id", sessionID))
				return nil, NewTokenError("refresh token reuse detected")
			}
			graceToken, graceErr := s.repo.Cache().Get(ctx, token.RefreshTokenGraceKey(uid, sessionID))
			if graceErr != nil || len(graceToken) == 0 {
				// The rotating request may not have stored the grace value yet.
				if attempt < refreshTokenMaxAttempts-1 {
					time.Sleep(10 * time.Millisecond)
					continue
				}
				return nil, NewTokenError("refresh token rotation conflict")
			}
			um, roles, userErr := s.activeUserAndRoles(ctx, uid)
			if userErr != nil {
				return nil, userErr
			}
			newAccessToken, accessExpireAt, err := s.generateAccessToken(um, roles, sessionID)
			if err != nil {
				logger.Error("failed to generate new access token",
					slog.Int("user.uid", um.UID), slog.Any("error", err))
				return nil, NewTokenError("access token generation failed")
			}
			return &TokenResult{
				AccessToken:  newAccessToken,
				RefreshToken: string(graceToken),
				Exp:          accessExpireAt.Unix(),
			}, nil

		default:
			logger.Warn("refresh token hash mismatch; rejecting",
				slog.Int("user.uid", uid), slog.String("session_id", sessionID))
			return nil, NewTokenError("invalid refresh token")
		}
	}
	return nil, NewTokenError("refresh token rotation conflict")
}

func (s *AuthService) loadRoleNames(ctx context.Context, uid int) ([]string, error) {
	roles, err := s.rbacReader.LoadUserRoles(ctx, uid)
	if err != nil {
		return nil, err
	}
	roleNames := make([]string, 0, len(roles))
	for _, role := range roles {
		roleNames = append(roleNames, role.Code)
	}
	return roleNames, nil
}
