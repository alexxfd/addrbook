package mongodb

import (
	"context"
	// "fmt"
	// "os"
	// "strconv"
	// "time"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
	// "tools/types"

	// "go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	// "go.mongodb.org/mongo-driver/v2/mongo/readconcern"
	// "go.mongodb.org/mongo-driver/v2/mongo/readpref"
	// "go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

func NewTxCtx(ctx context.Context, db *DB, txOpts ...TxOption) (context.Context, error) {
	opts := txOption{sess: options.Session(), tx: options.Transaction()}
	for _, opt := range txOpts {
		opt(&opts)
	}

	sess, err := db.Database.Client().StartSession(opts.sess)
	if err != nil {
		log.Errorf("session start error: %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "session start"), nil)
		return ctx, errors.Wrap(ConvertError(err), "mongodb session start")
	}

	if err = sess.StartTransaction(opts.tx); err != nil {
		log.Errorf("transaction start error: %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "transaction start"), nil)

		sess.EndSession(ctx)
		return ctx, errors.Wrap(ConvertError(err), "mongodb transaction start")
	}

	return mongo.NewSessionContext(ctx, sess), nil
}

func CommitTx(ctx context.Context) error {
	sess := mongo.SessionFromContext(ctx)
	if sess == nil {
		return ErrNotInTx
	}

	defer sess.EndSession(ctx)

	if err := sess.CommitTransaction(ctx); err != nil {
		log.Errorf("transaction commit failed due to %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "transaction commit"), nil)
		return ConvertError(err)
	}

	return nil
}

func AbortTx(ctx context.Context) error {
	sess := mongo.SessionFromContext(ctx)
	if sess == nil {
		return ErrNotInTx
	}

	defer sess.EndSession(ctx)

	if err := sess.AbortTransaction(ctx); err != nil {
		log.Errorf("transaction abort error: %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "transaction abort"), nil)
	}

	return nil
}

func WithTx(ctx context.Context, db *DB, handler func(context.Context, *DB) error, txOpts ...TxOption) error {
	return tracing.SpanWrap(ctx, "tools.mongodb.WithTx", func(ctx context.Context) error {
		ctx, err := NewTxCtx(ctx, db, txOpts...)
		if err != nil {
			return errDbInternal
		}

		var commited bool
		defer func() {
			if !commited {
				AbortTx(ctx)
			}
		}()

		if err := handler(ctx, db); err != nil {
			return err
		}

		if err := CommitTx(ctx); err != nil {
			return errDbInternal
		}

		commited = true
		return nil
	})
}

// TODO addrbook: разобраться с опциями транзакций и сессий
// txnOpts := options.Transaction().SetReadConcern(readconcern.Majority()).SetWriteConcern(writeconcern.Majority())

type (
	Tx struct {
		session *mongo.Session
	}

	TxOption func(*txOption)

	txOption struct {
		sess *options.SessionOptionsBuilder
		tx   *options.TransactionOptionsBuilder
	}

	sourceCtxKey struct{}
)

var (
	ErrNotInTx = errors.Wrap(errors.ErrInvalidArgument, "transaction is not running")

	errDbInternal = errors.Wrap(errors.ErrInternalError, "db error")
)
