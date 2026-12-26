//go:build wireinject
// +build wireinject

package iam

import (
	"github.com/google/wire"

	"github.com/ipuppet/aqua/server/pkg/infra/bootstrap"
	"github.com/ipuppet/aqua/server/pkg/infra/config"
	"github.com/ipuppet/aqua/server/pkg/infra/persist"
	"github.com/ipuppet/aqua/server/pkg/rbac"
	"github.com/ipuppet/aqua/server/pkg/transport/token"
	authdao "github.com/ipuppet/aqua/server/services/iam/auth/dao"
	authlogic "github.com/ipuppet/aqua/server/services/iam/auth/logic"
	userdao "github.com/ipuppet/aqua/server/services/iam/user/dao"
	userlogic "github.com/ipuppet/aqua/server/services/iam/user/logic"
)

// buildModule assembles service module.
func buildModule(rt *bootstrap.Runtime) (*bootstrap.Module, error) {
	panic(wire.Build(
		bootstrap.RuntimeBaseSet,
		bootstrap.FileStoreSet,
		config.AuthConfigSet,
		config.EmailConfigSet,
		config.TurnstileConfigSet,
		token.VerifierSet,
		token.PrivateKeySet,
		persist.Set,
		rbac.Set,
		rbac.EventBusSet,
		authdao.Set,
		userdao.Set,
		authlogic.Set,
		userlogic.Set,
		provideModule,
	))
}
