package grpc

import (
	"context"
	"crypto/tls"

	"authenticator/src/types"

	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/log"

	"golang.org/x/sync/errgroup"
)

func RunService(
	ctx context.Context,
	servicePort uint16,
	authHandler AuthHandler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	if authHandler == nil {
		log.Fatal("authentication handler cannot be nil")
	}

	opts := append(make([]grpc.ServerOption, 0, 2), grpc.WithErrorConvert())

	if tlsCfg != nil {
		opts = append(opts, grpc.WithTLS(tlsCfg))
	} else {
		opts = append(opts, grpc.WithInsecure())
	}

	handler := grpc.Handler{
		Desc: &authenticator.Authenticator_ServiceDesc,
		Impl: &handlerImpl{handler: authHandler},
	}

	grpc.RunService(ctx, servicePort, handler, errgrp, opts...)
}

func (srv handlerImpl) Login(
	ctx context.Context,
	req *authenticator.LoginRequest,
) (*authenticator.LoginResponse, error) {
	token, err := srv.handler.Login(ctx, req.GetLogin(), req.GetPassword())
	if err != nil {
		return nil, err
	}

	return &authenticator.LoginResponse{Token: token}, nil
}

func (srv handlerImpl) Logout(
	ctx context.Context,
	req *authenticator.LogoutRequest,
) (*authenticator.LogoutResponse, error) {
	if err := srv.handler.Logout(ctx, req.GetToken()); err != nil {
		return nil, err
	}

	return new(authenticator.LogoutResponse), nil
}

func (srv handlerImpl) UserCreate(
	ctx context.Context,
	req *authenticator.UserCreateRequest,
) (*authenticator.UserCreateResponse, error) {
	userID, err := srv.handler.UserCreate(ctx, req.GetAuthToken(), req.GetLogin(), req.GetPassword())
	if err != nil {
		return nil, err
	}

	return &authenticator.UserCreateResponse{UserId: userID.Bytes()}, nil
}

func (srv handlerImpl) GetUsersLoginList(
	ctx context.Context,
	req *authenticator.UsersLoginListRequest,
) (*authenticator.UsersLoginListResponse, error) {
	loginList, err := srv.handler.UsersLoginList(ctx, req.GetAuthToken())
	if err != nil {
		return nil, err
	}

	return &authenticator.UsersLoginListResponse{Logins: loginList}, nil
}

func (srv handlerImpl) UserDelete(
	ctx context.Context,
	req *authenticator.UserDeleteRequest,
) (*authenticator.UserDeleteResponse, error) {
	var userID types.UserID
	if err := userID.FromBytes(req.GetUserId()); err != nil {
		return nil, errors.Wrapf(errors.ErrInvalidArgument, "user ID parse failed (%s)", err.Error())
	}

	if err := srv.handler.UserDelete(ctx, req.GetAuthToken(), userID); err != nil {
		return nil, err
	}

	return &authenticator.UserDeleteResponse{}, nil
}

func (srv handlerImpl) GetUserIdByToken(
	ctx context.Context,
	req *authenticator.GetUserIdByTokenRequest,
) (*authenticator.GetUserIdByTokenResponse, error) {
	userID, err := srv.handler.UserIDByToken(ctx, req.GetUserToken())
	if err != nil {
		return nil, err
	}

	return &authenticator.GetUserIdByTokenResponse{UserId: userID.Bytes()}, nil
}

type (
	AuthHandler interface {
		Login(ctx context.Context, login, password string) (token string, err error)
		Logout(ctx context.Context, token string) error
		UserCreate(ctx context.Context, authToken, login, password string) (types.UserID, error)
		UsersLoginList(ctx context.Context, authToken string) ([]string, error)
		UserDelete(ctx context.Context, authToken string, userID types.UserID) error
		UserIDByToken(ctx context.Context, token string) (types.UserID, error)
	}

	handlerImpl struct {
		authenticator.UnimplementedAuthenticatorServer
		handler AuthHandler
	}
)
