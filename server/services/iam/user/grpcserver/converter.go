package grpcserver

//go:generate go tool goverter gen .

import (
	iamv1 "github.com/ipuppet/aqua/server/gen/go/aqua/iam/v1"
	user "github.com/ipuppet/aqua/server/services/iam/user/domain"
)

// goverter:variables
// goverter:output:file ./generated.go
// goverter:extend github.com/ipuppet/aqua/server/pkg/utils/convert:ToPBTime
// goverter:extend github.com/ipuppet/aqua/server/pkg/utils/convert:IntToInt32
// goverter:useZeroValueOnPointerInconsistency
// goverter:ignoreUnexported
var (
	// goverter:map UID Uid
	ToPBUser  func(item user.UserModelResponse) *iamv1.User
	ToPBUsers func(items []user.UserModelResponse) []*iamv1.User

	// goverter:map UID Uid
	ToPBPublicUser func(item user.UserModelResponse) *iamv1.PublicUser

	// goverter:map ID Id
	ToPBRole  func(item user.RoleResponse) *iamv1.Role
	ToPBRoles func(items []user.RoleResponse) []*iamv1.Role
	// goverter:map ID Id
	ToPBPermission  func(item user.PermissionResponse) *iamv1.Permission
	ToPBPermissions func(items []user.PermissionResponse) []*iamv1.Permission
)
