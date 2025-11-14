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

func NewTx(ctx context.Context, db *DB, txOpts ...TxOption) (*Tx, error) {
	opts := txOption{sess: options.Session(), tx: options.Transaction()}
	for _, opt := range txOpts {
		opt(&opts)
	}

	sess, err := db.Database.Client().StartSession(opts.sess)
	if err != nil {
		log.Errorf("session start error: %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "session start"), nil)
		return nil, errors.Wrap(ConvertError(err), "mongodb session start")
	}

	if err = sess.StartTransaction(opts.tx); err != nil {
		log.Errorf("transaction start error: %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "transaction start"), nil)

		sess.EndSession(ctx)
		return nil, errors.Wrap(ConvertError(err), "mongodb transaction start")
	}

	return &Tx{session: sess}, nil
}

func (tx *Tx) Commit(ctx context.Context) (err error) {
	defer tx.session.EndSession(ctx)

	if err := tx.session.CommitTransaction(ctx); err != nil {
		log.Errorf("transaction commit failed due to %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "transaction commit"), nil)
		return ConvertError(err)
	}

	return nil
}

func (tx *Tx) Rollback(ctx context.Context) error {
	defer tx.session.EndSession(ctx)

	if err := tx.session.AbortTransaction(ctx); err != nil {
		log.Errorf("transaction abort error: %s", err.Error())
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "transaction abort"), nil)
	}

	return nil
}

func (tx *Tx) Ctx(ctx context.Context) context.Context {
	if tx.session != nil {
		ctx = mongo.NewSessionContext(ctx, tx.session)
	}
	return ctx
}

func WithTx(ctx context.Context, db *DB, handler func(context.Context, *DB) error, txOpts ...TxOption) error {
	return tracing.SpanWrap(ctx, "tools.mongodb.WithTx", func(ctx context.Context) error {
		tx, err := NewTx(ctx, db, txOpts...)
		if err != nil {
			return errDbInternal
		}

		var commited bool
		defer func() {
			if !commited {
				tx.Rollback(ctx)
			}
		}()

		if err := handler(tx.Ctx(ctx), db); err != nil {
			return err
		}

		if err := tx.Commit(ctx); err != nil {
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
)

var (
	errDbInternal = errors.Wrap(errors.ErrInternalError, "db error")
)
