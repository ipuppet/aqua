package iam

import (
	"context"
	"crypto/rsa"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	iamv1 "github.com/ipuppet/aqua/server/gen/go/aqua/iam/v1"
	"github.com/ipuppet/aqua/server/pkg/infra/bootstrap"
	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/infra/config"
	"github.com/ipuppet/aqua/server/pkg/rbac"
	"github.com/ipuppet/aqua/server/pkg/transport/gateway"
	authgrpc "github.com/ipuppet/aqua/server/services/iam/auth/grpcserver"
	authlogic "github.com/ipuppet/aqua/server/services/iam/auth/logic"
	usergrpc "github.com/ipuppet/aqua/server/services/iam/user/grpcserver"
	userlogic "github.com/ipuppet/aqua/server/services/iam/user/logic"
)

const ServiceName = "iam"

func Assemble(rt *bootstrap.Runtime) (*bootstrap.Module, error) {
	return buildModule(rt)
}

func provideModule(
	authService *authlogic.AuthService,
	registration *authlogic.RegistrationService,
	passwordReset *authlogic.PasswordResetService,
	sessionService *authlogic.SessionService,
	userManagementService *userlogic.UserManagementService,
	accessControlService *userlogic.AccessControlService,
	userService *userlogic.UserService,
	publicKey *rsa.PublicKey,
	rbacReader rbac.Reader,
	store cache.Store,
	authConfigProvider config.AuthConfigProvider,
) (*bootstrap.Module, error) {
	adminAuthServer := authgrpc.NewAdminServer(sessionService)
	authServer := authgrpc.NewAuthServer(
		authService,
		registration,
		passwordReset,
		sessionService,
	)
	adminUserServer := usergrpc.NewAdminServer(userManagementService, accessControlService)
	userServer := usergrpc.NewUserServer(userService)

	gatewayMux := gateway.NewServeMux()
	if err := iamv1.RegisterAuthServiceHandlerServer(context.Background(), gatewayMux, authServer); err != nil {
		return nil, err
	}
	if err := iamv1.RegisterAdminAuthServiceHandlerServer(context.Background(), gatewayMux, adminAuthServer); err != nil {
		return nil, err
	}
	if err := iamv1.RegisterUserServiceHandlerServer(context.Background(), gatewayMux, userServer); err != nil {
		return nil, err
	}
	if err := iamv1.RegisterAdminUserServiceHandlerServer(context.Background(), gatewayMux, adminUserServer); err != nil {
		return nil, err
	}

	gatewayHandler := gateway.GinHandler(gatewayMux)

	return &bootstrap.Module{
		MountHTTP: func(engine *gin.Engine) {
			registerGatewayRoutes(engine, publicKey, rbacReader, store, authConfigProvider, gatewayHandler)
		},
		MountGRPC: func(server *grpc.Server) {
			iamv1.RegisterAuthServiceServer(server, authServer)
			iamv1.RegisterAdminAuthServiceServer(server, adminAuthServer)
			iamv1.RegisterUserServiceServer(server, userServer)
			iamv1.RegisterAdminUserServiceServer(server, adminUserServer)
		},
	}, nil
}
