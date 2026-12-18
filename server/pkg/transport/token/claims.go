package token

import "github.com/golang-jwt/jwt/v5"

const SubjectAccessToken = "UserAccessToken"

// AccessTokenClaims represents the payload embedded in an access token.
type AccessTokenClaims struct {
	UID       int      `json:"uid"`
	SessionID string   `json:"session_id,omitempty"`
	Roles     []string `json:"roles"`
	Username  string   `json:"un"`
	Nickname  string   `json:"nk"`
	Avatar    string   `json:"av"`
	jwt.RegisteredClaims
}

// ClaimsWithUID represents a token claim that provides user identification.
type ClaimsWithUID interface {
	jwt.Claims
	GetUID() int
}

// GetUID returns the user identifier bound to the access token.
func (c *AccessTokenClaims) GetUID() int {
	return c.UID
}
