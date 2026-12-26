package grpcserver

import (
	"context"

	iamv1 "github.com/ipuppet/aqua/server/gen/go/aqua/iam/v1"
	"github.com/ipuppet/aqua/server/services/iam/auth/logic"
)

// AdminServer provides gRPC APIs for admin-side auth operations.
type AdminServer struct {
	sessionService *logic.SessionService
	iamv1.UnimplementedAdminAuthServiceServer
}

// NewAdminServer constructs AdminServer with the required dependencies.
func NewAdminServer(sessionService *logic.SessionService) *AdminServer {
	return &AdminServer{sessionService: sessionService}
}

// ListUserSessions returns all active sessions for a given user.
func (s *AdminServer) ListUserSessions(ctx context.Context, req *iamv1.ListUserSessionsRequest) (*iamv1.ListUserSessionsResponse, error) {
	sessions, err := s.sessionService.ListUserSessions(ctx, int(req.GetUid()))
	if err != nil {
		return nil, err
	}
	return &iamv1.ListUserSessionsResponse{Sessions: ToUserSessions(sessions)}, nil
}

// RevokeUserSession revokes a session by session_id.
func (s *AdminServer) RevokeUserSession(ctx context.Context, req *iamv1.RevokeUserSessionRequest) (*iamv1.RevokeUserSessionResponse, error) {
	sessionID := req.GetSessionId()
	if err := s.sessionService.RevokeUserSession(ctx, int(req.GetUid()), sessionID); err != nil {
		return nil, err
	}
	return &iamv1.RevokeUserSessionResponse{}, nil
}
