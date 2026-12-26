package logic

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/ipuppet/aqua/server/pkg/rbac"
	auth "github.com/ipuppet/aqua/server/services/iam/auth/domain"
)

// LoginByPassword authenticates the user with username/email/phone and password.
func (s *AuthService) LoginByPassword(ctx context.Context, account string, password string, loginCtx LoginContext) (*TokenResult, error) {
	logger := s.log(ctx).With(slog.String("user.account", account))
	um, err := s.repo.GetUserByAccount(ctx, account)
	if err != nil {
		logger.Warn("failed to load user by account",
			slog.Any("error", err))
		return nil, NewAuthError()
	}

	if err := bcrypt.CompareHashAndPassword([]byte(um.Password), []byte(password)); err != nil {
		logger.Warn("password verification failed",
			slog.Int("user.uid", um.UID))
		return nil, NewAuthError()
	}
	if um.Lock != 0 {
		logger.Warn("account is locked",
			slog.Int("user.uid", um.UID))
		return nil, NewAccountLockedError()
	}

	roles, loadErr := s.loadRoleNames(ctx, um.UID)
	if loadErr != nil {
		logger.Warn("failed to load user roles for token",
			slog.Int("user.uid", um.UID),
			slog.Any("error", loadErr))
		roles = []string{}
	}
	sessionID := uuid.New().String()
	accessToken, accessExpireAt, err := s.generateAccessToken(um, roles, sessionID)
	if err != nil {
		logger.Error("failed to generate access token",
			slog.Int("user.uid", um.UID),
			slog.Any("error", err))
		return nil, NewTokenError("token generation failed")
	}
	refreshToken, refreshTokenHash, err := newOpaqueRefreshToken(um.UID, sessionID)
	if err != nil {
		logger.Error("failed to generate refresh token",
			slog.Int("user.uid", um.UID),
			slog.Any("error", err))
		return nil, NewTokenError("token generation failed")
	}
	now := time.Now().UTC()
	expiresAt := now.Add(refreshTokenAbsoluteLife)
	session := &auth.Session{
		SessionID:        sessionID,
		UID:              um.UID,
		DeviceInfo:       loginCtx.DeviceInfo,
		CreatedAt:        &now,
		LastActiveAt:     &now,
		ExpiresAt:        &expiresAt,
		RefreshTokenHash: refreshTokenHash,
	}
	if err := s.repo.StoreUserSession(ctx, session, sessionTTL(session, now)); err != nil {
		logger.Error("failed to store refresh token",
			slog.Int("user.uid", um.UID),
			slog.Any("error", err))
		return nil, NewTokenError("token generation failed")
	}

	go func(uid int, ip string, device string, refreshJTI string) {
		bgCtx := context.WithoutCancel(ctx)
		record := auth.LoginAuditRecord{
			UID:         uid,
			LoginIP:     ip,
			DeviceInfo:  device,
			LoginMethod: "password",
			RefreshJTI:  refreshJTI,
			CreatedAt:   time.Now().UTC(),
		}
		if err := s.repo.RecordLoginLog(bgCtx, record); err != nil {
			logger.Error("failed to log user login information",
				slog.Int("user.uid", uid),
				slog.Any("error", err))
			return
		}
		// last_login_at is part of both the auth account snapshot and the user
		// profile snapshot. Invalidate both so neither serves a stale timestamp
		// for up to the cache TTL.
		for _, key := range []string{rbac.CacheKeyAuthAccount(uid), rbac.CacheKeyUserProfile(uid)} {
			if err := s.repo.Cache().Del(bgCtx, key); err != nil {
				logger.Warn("failed to invalidate user snapshot after login",
					slog.Int("user.uid", uid),
					slog.String("cache_key", key),
					slog.Any("error", err))
			}
		}
	}(um.UID, loginCtx.LoginIP, loginCtx.DeviceInfo, sessionID)

	return &TokenResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Exp:          accessExpireAt.Unix(),
	}, nil
}
