package authenticator

import (
	"context"
	"crypto/tls"
	"io"

	"gateway/src/types"

	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/grpc"
)

func New(ctx context.Context, host string, tlsCfg *tls.Config) (*Client, error) {
	opts := append(make([]grpc.ClientOption, 0, 2), grpc.WithErrorConvert())

	if tlsCfg != nil {
		opts = append(opts, grpc.WithTLS(tlsCfg))
	} else {
		opts = append(opts, grpc.WithInsecure())
	}

	grpcClient, err := grpc.GetClient(host, opts...)
	if err != nil {
		return nil, err
	}

	if err := grpc.WaitForClientReady(ctx, grpcClient); err != nil {
		grpcClient.Close()
		return nil, err
	}

	return &Client{
		client: authenticator.NewAuthenticatorClient(grpcClient),
		closer: grpcClient,
	}, nil
}

func (impl Client) Login(
	ctx context.Context,
	login, password string,
) (types.Token, error) {
	resp, err := impl.client.Login(ctx, &authenticator.LoginRequest{Login: login, Password: password})
	return types.Token(resp.GetToken()), err
}

func (impl Client) Logout(
	ctx context.Context,
	token types.Token,
) error {
	_, err := impl.client.Logout(ctx, &authenticator.LogoutRequest{Token: string(token)})
	return err
}

func (impl Client) UserDelete(
	ctx context.Context,
	token types.Token,
	login string,
) error {
	req := authenticator.UserDeleteRequest{AuthToken: string(token), Login: login}
	_, err := impl.client.UserDelete(ctx, &req)
	return err
}

func (impl Client) UserCreate(
	ctx context.Context,
	token types.Token,
	login, password string,
) error {
	req := authenticator.UserCreateRequest{
		AuthToken: string(token),
		Login:     login,
		Password:  password,
	}

	_, err := impl.client.UserCreate(ctx, &req)
	return err
}

func (impl Client) UsersLoginList(
	ctx context.Context,
	token types.Token,
) ([]string, error) {
	resp, err := impl.client.GetUsersLoginList(ctx, &authenticator.UsersLoginListRequest{AuthToken: string(token)})
	return resp.GetLogins(), err
}

func (impl Client) GetLoginByToken(
	ctx context.Context,
	token types.Token,
) (string, error) {
	resp, err := impl.client.GetLoginByToken(ctx, &authenticator.GetLoginByTokenRequest{UserToken: string(token)})
	return resp.GetLogin(), err
}

func (impl Client) Close() error {
	return impl.closer.Close()
}

func parseStringToUserID(b []byte) (userID types.UserID, err error) {
	if errParse := userID.UnmarshalBinary(b); errParse != nil {
		err = errors.Wrapf(errors.ErrInternalError, "unable to parse user ID (%s): %s", string(b), errParse.Error())
	}

	return
}

type (
	Client struct {
		client authenticator.AuthenticatorClient
		closer io.Closer
	}
)
