package authctx

import "context"

type contextKeyTokenUser struct{}

// ContextKeyTokenUser is the key for storing *TokenUser in context.Context.
var ContextKeyTokenUser = contextKeyTokenUser{}

// WithTokenUser stores token user in context and returns a derived context.
func WithTokenUser(ctx context.Context, user *TokenUser) context.Context {
	return context.WithValue(ctx, ContextKeyTokenUser, user)
}

// TokenUserFromContext returns the TokenUser from context, or nil.
func TokenUserFromContext(ctx context.Context) *TokenUser {
	u, _ := ctx.Value(ContextKeyTokenUser).(*TokenUser)
	return u
}

// TokenUser is the cross-service identity projection extracted from JWT claims.
// Request auth relies on this projection, not on another service's UserModel or Account.
type TokenUser struct {
	UID   int
	Roles []string
}
