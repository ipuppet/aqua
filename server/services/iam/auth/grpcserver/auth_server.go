package grpcserver

import (
	"context"
	"database/sql"
	"net/mail"
	"regexp"
	"strings"

	"google.golang.org/grpc/metadata"

	iamv1 "github.com/ipuppet/aqua/server/gen/go/aqua/iam/v1"
	"github.com/ipuppet/aqua/server/pkg/apperr"
	"github.com/ipuppet/aqua/server/pkg/transport/authctx"
	"github.com/ipuppet/aqua/server/pkg/types"
	authdomain "github.com/ipuppet/aqua/server/services/iam/auth/domain"
	"github.com/ipuppet/aqua/server/services/iam/auth/logic"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

type AuthServer struct {
	authService         *logic.AuthService
	registrationService *logic.RegistrationService
	passwordReset       *logic.PasswordResetService
	sessionService      *logic.SessionService
	iamv1.UnimplementedAuthServiceServer
}

func NewAuthServer(
	authService *logic.AuthService,
	registrationService *logic.RegistrationService,
	passwordReset *logic.PasswordResetService,
	sessionService *logic.SessionService,
) *AuthServer {
	return &AuthServer{
		authService:         authService,
		registrationService: registrationService,
		passwordReset:       passwordReset,
		sessionService:      sessionService,
	}
}

func (s *AuthServer) LoginByPassword(ctx context.Context, req *iamv1.LoginByPasswordRequest) (*iamv1.LoginByPasswordResponse, error) {
	account := strings.TrimSpace(req.GetAccount())
	password := req.GetPassword()
	if account == "" {
		return nil, apperr.BadRequest("account is required")
	}
	if len(password) < 6 || len(password) > 50 {
		return nil, apperr.BadRequest("password must be between 6 and 50 characters")
	}

	loginCtx := extractLoginContext(ctx)
	loginInfo, err := s.authService.LoginByPassword(ctx, account, password, loginCtx)
	if err != nil {
		return nil, err
	}
	return &iamv1.LoginByPasswordResponse{
		AccessToken:  loginInfo.AccessToken,
		RefreshToken: loginInfo.RefreshToken,
		Exp:          loginInfo.Exp,
	}, nil
}

func (s *AuthServer) RefreshToken(ctx context.Context, req *iamv1.RefreshTokenRequest) (*iamv1.RefreshTokenResponse, error) {
	result, err := s.authService.VerifyAndRefreshToken(ctx, req.GetAccessToken(), req.GetRefreshToken())
	if err != nil {
		return nil, err
	}
	return &iamv1.RefreshTokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		Exp:          result.Exp,
	}, nil
}

func (s *AuthServer) Logout(ctx context.Context, req *iamv1.LogoutRequest) (*iamv1.LogoutResponse, error) {
	if err := s.authService.Logout(ctx, req.GetRefreshToken(), req.GetAccessToken()); err != nil {
		return nil, err
	}
	return &iamv1.LogoutResponse{}, nil
}

func (s *AuthServer) RegisterUser(ctx context.Context, req *iamv1.RegisterUserRequest) (*iamv1.RegisterUserResponse, error) {
	if err := validateRegisterRequest(req); err != nil {
		return nil, err
	}

	phone := strings.TrimSpace(req.GetPhone())
	um := &authdomain.Account{
		Username: req.GetUsername(),
		Nickname: req.GetNickname(),
		Email:    req.GetEmail(),
		Phone: types.NullString{
			NullString: sql.NullString{
				String: phone,
				Valid:  phone != "",
			},
		},
		Avatar:   req.GetAvatar(),
		Gender:   int(req.GetGender()),
		Password: req.GetPassword(),
	}
	if err := s.registrationService.RegisterUser(ctx, um, req.GetVerificationCode()); err != nil {
		return nil, err
	}
	return &iamv1.RegisterUserResponse{}, nil
}

func (s *AuthServer) SendVerificationCode(ctx context.Context, req *iamv1.SendVerificationCodeRequest) (*iamv1.SendVerificationCodeResponse, error) {
	if _, err := mail.ParseAddress(req.GetEmail()); err != nil {
		return nil, apperr.BadRequest("invalid email")
	}
	if strings.TrimSpace(req.GetTurnstileToken()) == "" {
		return nil, apperr.BadRequest("turnstile_token is required")
	}
	if err := s.registrationService.SendVerificationCode(ctx, req.GetEmail(), req.GetTurnstileToken()); err != nil {
		return nil, err
	}
	return &iamv1.SendVerificationCodeResponse{}, nil
}

func (s *AuthServer) ForgotPassword(ctx context.Context, req *iamv1.ForgotPasswordRequest) (*iamv1.ForgotPasswordResponse, error) {
	if _, err := mail.ParseAddress(req.GetEmail()); err != nil {
		return nil, apperr.BadRequest("invalid email")
	}
	if strings.TrimSpace(req.GetTurnstileToken()) == "" {
		return nil, apperr.BadRequest("turnstile_token is required")
	}
	if err := s.passwordReset.SendPasswordResetEmail(ctx, req.GetEmail(), req.GetTurnstileToken()); err != nil {
		return nil, err
	}
	return &iamv1.ForgotPasswordResponse{}, nil
}

func (s *AuthServer) ResetPassword(ctx context.Context, req *iamv1.ResetPasswordRequest) (*iamv1.ResetPasswordResponse, error) {
	if strings.TrimSpace(req.GetToken()) == "" {
		return nil, apperr.BadRequest("token is required")
	}
	if len(req.GetPassword()) < 6 || len(req.GetPassword()) > 50 {
		return nil, apperr.BadRequest("password must be between 6 and 50 characters")
	}
	if err := s.passwordReset.ResetPassword(ctx, req.GetToken(), req.GetPassword()); err != nil {
		return nil, err
	}
	return &iamv1.ResetPasswordResponse{}, nil
}

func (s *AuthServer) ListMySessions(ctx context.Context, _ *iamv1.ListMySessionsRequest) (*iamv1.ListMySessionsResponse, error) {
	tokenUser := authctx.TokenUserFromContext(ctx)
	if tokenUser == nil {
		return nil, apperr.Unauthorized("")
	}

	sessions, err := s.sessionService.ListUserSessions(ctx, tokenUser.UID)
	if err != nil {
		return nil, err
	}
	return &iamv1.ListMySessionsResponse{Sessions: ToUserSessions(sessions)}, nil
}

func (s *AuthServer) RevokeMySession(ctx context.Context, req *iamv1.RevokeMySessionRequest) (*iamv1.RevokeMySessionResponse, error) {
	tokenUser := authctx.TokenUserFromContext(ctx)
	if tokenUser == nil {
		return nil, apperr.Unauthorized("")
	}

	sessionID := strings.TrimSpace(req.GetSessionId())
	if sessionID == "" {
		return nil, apperr.BadRequest("session_id is required")
	}
	if err := s.sessionService.RevokeUserSession(ctx, tokenUser.UID, sessionID); err != nil {
		return nil, err
	}
	return &iamv1.RevokeMySessionResponse{}, nil
}

func validateRegisterRequest(req *iamv1.RegisterUserRequest) error {
	if !usernamePattern.MatchString(req.GetUsername()) || len(req.GetUsername()) < 3 || len(req.GetUsername()) > 20 {
		return apperr.BadRequest("username must be alphanumeric and between 3 and 20 characters")
	}
	if strings.TrimSpace(req.GetNickname()) == "" {
		return apperr.BadRequest("nickname is required")
	}
	if _, err := mail.ParseAddress(req.GetEmail()); err != nil {
		return apperr.BadRequest("invalid email")
	}
	if len(req.GetPassword()) < 6 || len(req.GetPassword()) > 50 {
		return apperr.BadRequest("password must be between 6 and 50 characters")
	}
	if strings.TrimSpace(req.GetVerificationCode()) == "" {
		return apperr.BadRequest("verification_code is required")
	}
	return nil
}

func extractLoginContext(ctx context.Context) logic.LoginContext {
	loginCtx := logic.LoginContext{}
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return loginCtx
	}
	if values := md.Get("x-forwarded-for"); len(values) > 0 {
		loginCtx.LoginIP = strings.TrimSpace(values[0])
	}
	if values := md.Get("x-device-info"); len(values) > 0 {
		loginCtx.DeviceInfo = strings.TrimSpace(values[0])
	}
	if loginCtx.DeviceInfo == "" {
		if values := md.Get("grpcgateway-user-agent"); len(values) > 0 {
			loginCtx.DeviceInfo = strings.TrimSpace(values[0])
		}
	}
	return loginCtx
}
