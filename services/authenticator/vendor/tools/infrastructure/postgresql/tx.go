package postgresql

import (
	"context"
	"database/sql"

	"tools/errors"
	"tools/log"
)

func WithTx(ctx context.Context, db *DB, handler func(context.Context, *Tx) error, opts ...txOption) (err error) {
	var (
		txOpts   sql.TxOptions
		commited bool
	)

	for _, opt := range opts {
		opt(&txOpts)
	}

	tx, err := db.BeginTx(ctx, &txOpts)
	if err != nil {
		log.Errorf("transaction begin failed due to %s", err.Error())
		return errDbInternal
	}

	defer func() {
		if !commited {
			if errRollback := tx.Rollback(); errRollback != nil {
				log.Errorf("transaction rollback error: %s", errRollback.Error())
			}
		}
	}()

	if err = handler(ctx, tx); err != nil {
		return
	}

	switch errCommit := tx.Commit(); errCommit {
	case nil:
		commited = true
	default:
		log.Errorf("transaction commit failed due to %s", errCommit.Error())
		err = errDbInternal
	}

	return
}

func WithTxIsolation(level TxIsolationLevel) txOption {
	return func(opts *sql.TxOptions) { opts.Isolation = level }
}

func WithTxReadOnly() txOption {
	return func(opts *sql.TxOptions) { opts.ReadOnly = true }
}

type (
	Tx = sql.Tx

	TxIsolationLevel = sql.IsolationLevel

	txOption func(opts *sql.TxOptions)
)

var (
	errDbInternal = errors.Wrap(errors.ErrInternalError, "db error")
)

const (
	// TODO: выпилить лишние
	TxLevelReadUncommitted = sql.LevelReadUncommitted
	TxLevelReadCommitted   = sql.LevelReadCommitted
	TxLevelWriteCommitted  = sql.LevelWriteCommitted
	TxLevelRepeatableRead  = sql.LevelRepeatableRead
	TxLevelSnapshot        = sql.LevelSnapshot
	TxLevelSerializable    = sql.LevelSerializable
	TxLevelLinearizable    = sql.LevelLinearizable
)
