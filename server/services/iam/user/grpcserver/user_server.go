package grpcserver

import (
	"context"

	"google.golang.org/protobuf/types/known/structpb"

	iamv1 "github.com/ipuppet/aqua/server/gen/go/aqua/iam/v1"
	"github.com/ipuppet/aqua/server/pkg/apperr"
	"github.com/ipuppet/aqua/server/pkg/transport/authctx"
	user "github.com/ipuppet/aqua/server/services/iam/user/domain"
	"github.com/ipuppet/aqua/server/services/iam/user/logic"
)

type UserServer struct {
	userService *logic.UserService
	iamv1.UnimplementedUserServiceServer
}

func NewUserServer(userService *logic.UserService) *UserServer {
	return &UserServer{userService: userService}
}

func (s *UserServer) GetUserInfo(ctx context.Context, req *iamv1.GetUserInfoRequest) (*iamv1.PublicUser, error) {
	info, err := s.userService.GetUserInfo(ctx, int(req.Uid))
	if err != nil {
		return nil, apperr.FromDAO(err)
	}
	return ToPBPublicUser(*info), nil
}

func (s *UserServer) GetSelf(ctx context.Context, req *iamv1.GetSelfRequest) (*iamv1.User, error) {
	tokenUser := authctx.TokenUserFromContext(ctx)
	if tokenUser == nil {
		return nil, apperr.Unauthorized("")
	}
	info, err := s.userService.GetUserInfo(ctx, tokenUser.UID)
	if err != nil {
		return nil, apperr.FromDAO(err)
	}
	return ToPBUser(*info), nil
}

func (s *UserServer) UpdateSelf(ctx context.Context, req *iamv1.UpdateSelfRequest) (*iamv1.UpdateSelfResponse, error) {
	tokenUser := authctx.TokenUserFromContext(ctx)
	if tokenUser == nil {
		return nil, apperr.Unauthorized("")
	}
	gender := int(req.Gender)
	updates := &user.UserUpdate{
		Nickname: &req.Nickname,
		Email:    &req.Email,
		Phone:    &req.Phone,
		Avatar:   &req.Avatar,
		Gender:   &gender,
	}
	err := s.userService.UpdateSelf(ctx, tokenUser.UID, updates)
	return &iamv1.UpdateSelfResponse{}, err
}

func (s *UserServer) GetMenu(ctx context.Context, req *iamv1.GetMenuRequest) (*iamv1.GetMenuResponse, error) {
	tokenUser := authctx.TokenUserFromContext(ctx)
	if tokenUser == nil {
		return nil, apperr.Unauthorized("")
	}
	menus, err := s.userService.GetUserMenu(ctx, tokenUser.UID)
	if err != nil {
		return nil, err
	}

	var pbMenus []*structpb.Struct
	for _, m := range menus {
		str, err := structpb.NewStruct(m)
		if err == nil {
			pbMenus = append(pbMenus, str)
		}
	}
	return &iamv1.GetMenuResponse{Menus: pbMenus}, nil
}

func (s *UserServer) GetStructure(ctx context.Context, req *iamv1.GetStructureRequest) (*iamv1.GetStructureResponse, error) {
	tokenUser := authctx.TokenUserFromContext(ctx)
	if tokenUser == nil {
		return nil, apperr.Unauthorized("")
	}
	strMap, err := s.userService.GetUserStructure(ctx)
	if err != nil {
		return nil, err
	}
	str, _ := structpb.NewStruct(strMap)
	return &iamv1.GetStructureResponse{Structure: str}, nil
}
