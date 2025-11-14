package mongodb

import (
	"crypto/tls"

	"tools/errors"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func WithAuthenticationScramSha1(username, password, dbName string) ConnectorOption {
	return WithAuthenticationExt(username, password, dbName, AuthMechanismScramSha1)
}

func WithAuthenticationScramSha256(username, password, dbName string) ConnectorOption {
	return WithAuthenticationExt(username, password, dbName, AuthMechanismScramSha256)
}

func WithAuthentication(username, password, dbName string) ConnectorOption {
	return WithAuthenticationExt(username, password, dbName, defaultAuthMechanism)
}

func WithAuthenticationExt(username, password, dbName string, authMech authMechanismType) ConnectorOption {
	if authMech == AuthMechanismDefault {
		authMech = defaultAuthMechanism
	}

	return func(opts *options.ClientOptions) {
		opts.SetAuth(
			options.Credential{
				AuthMechanism: string(authMech),
				AuthSource:    dbName,
				Username:      username,
				Password:      password,
			},
		)
	}
}

func WithTLS(tlsCfg *tls.Config) ConnectorOption {
	return func(opts *options.ClientOptions) { opts.SetTLSConfig(tlsCfg) }
}

func WithReplicaSet(rsName string) ConnectorOption {
	return func(opts *options.ClientOptions) { opts.SetReplicaSet(rsName) }
}

func WithDirect(isDirect bool) ConnectorOption {
	return func(opts *options.ClientOptions) { opts.SetDirect(isDirect) }
}

func ParseAuthMechanismStr(m string) (res authMechanismType, err error) {
	switch m {
	case AuthMechanismDefault.String():
		res = defaultAuthMechanism
	case AuthMechanismScramSha1.String():
		res = AuthMechanismScramSha1
	case AuthMechanismScramSha256.String():
		res = AuthMechanismScramSha256
	default:
		err = errors.Wrap(errors.ErrInvalidArgument, "unknown authentication mechanism")
	}
	return
}

func (t authMechanismType) String() string {
	return string(t)
}

type (
	ConnectorOption func(opts *options.ClientOptions)

	authMechanismType string
)

const (
	AuthMechanismDefault     authMechanismType = ""
	AuthMechanismScramSha1   authMechanismType = "SCRAM-SHA-1"
	AuthMechanismScramSha256 authMechanismType = "SCRAM-SHA-256"

	defaultAuthMechanism = AuthMechanismScramSha256
)
