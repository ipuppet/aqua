package auth

import "time"

type Session struct {
	SessionID  string `json:"session_id,omitempty"`
	UID        int    `json:"uid"`
	DeviceInfo string `json:"device_info"`
	// CreatedAt is the original login time and never changes during rotation.
	CreatedAt *time.Time `json:"created_at"`
	// LastActiveAt is updated on each successful refresh.
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
	// ExpiresAt is the absolute session deadline; sliding refreshes cannot extend past it.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// RefreshTokenHash is the SHA-256 hex digest of the current opaque refresh token.
	RefreshTokenHash string `json:"refresh_token_hash,omitempty"`
	// PreviousRefreshTokenHash and PreviousRefreshTokenValidUntil implement a
	// short grace window for concurrent in-flight refresh requests.
	PreviousRefreshTokenHash       string     `json:"previous_refresh_token_hash,omitempty"`
	PreviousRefreshTokenValidUntil *time.Time `json:"previous_refresh_token_valid_until,omitempty"`
}
