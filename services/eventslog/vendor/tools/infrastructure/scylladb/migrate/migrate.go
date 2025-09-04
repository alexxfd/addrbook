package migrate

import (
	"context"
	"fmt"
	"os"
	"time"

	"tools/errors"
	"tools/log"

	"github.com/gocql/gocql"
	"github.com/scylladb/gocqlx/v3"
	"github.com/scylladb/gocqlx/v3/migrate"
)

type (
	MigrationLockConfig struct {
		// Название таблицы с блокировками
		LocksTableName string `json:"locks_table_name" yaml:"locks_table_name"`

		// Название блокировки (будет добавлена в таблицу LocksTableName)
		LockName string `json:"lock_name" yaml:"lock_name"`

		// Время, спустя которое блокировка отпускается автоматически
		LockTTLSeconds uint64 `json:"lock_ttl_sec" yaml:"lock_ttl_sec"`
	}
)

func MigrateBySession(
	ctx context.Context,
	session *gocql.Session,
	migrationsDirPath string,
	cfgLock *MigrationLockConfig,
) (err error) {
	if cfgLock != nil {
		log.Info("Using additional locks table to prevent data race")
		if cfgLock.LockName == "" {
			return errors.Wrap(errors.ErrInvalidArgument, "lock name must be set")
		}

		if cfgLock.LocksTableName == "" {
			cfgLock.LocksTableName = defaultLocksTableName
			log.Warnf("lock table name is unset - default value (%s) will be using\n", cfgLock.LocksTableName)
		}

		// Создаём таблицу для блокировок
		queryTableCreate := session.Query(
			fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s text PRIMARY KEY)", cfgLock.LocksTableName, tableColumnLockName),
		).WithContext(ctx)
		defer queryTableCreate.Release()

		if err = queryTableCreate.Exec(); err != nil {
			return errors.Wrapf(err, "lock table %s creation", cfgLock.LocksTableName)
		}

		// Добавляем параметр
		insertQuery := fmt.Sprintf("INSERT INTO %s (%s) VALUES(?) IF NOT EXISTS", cfgLock.LocksTableName, tableColumnLockName)
		queryArgs := append(make([]interface{}, 0, 2), cfgLock.LockName)

		if cfgLock.LockTTLSeconds > 0 {
			insertQuery += " USING TTL ?"
			queryArgs = append(queryArgs, cfgLock.LockTTLSeconds)
		}

		queryParamInsert := session.Query(insertQuery, queryArgs...).WithContext(ctx)
		defer queryParamInsert.Release()

		var applied bool
		for !applied {
			if err := queryParamInsert.Scan(&applied, new(string)); err != nil {
				log.Errorf("lock failed: %s", err.Error())
				return errors.Wrap(err, "lock")
			}

			time.Sleep(100 * time.Millisecond)
		}

		defer func() {
			query := session.Query(
				fmt.Sprintf("DELETE FROM %s WHERE %s=?", cfgLock.LocksTableName, tableColumnLockName),
				cfgLock.LockName,
			).WithContext(ctx)
			errExec := query.Exec()
			query.Release()
			if errExec != nil {
				log.Errorf("unlock failed: %s", errExec.Error())

				if err == nil {
					err = errors.Wrap(errExec, "unlock")
				}
			}
		}()
	}

	migrate.DefaultAwaitSchemaAgreement = migrate.AwaitSchemaAgreementBeforeEachStatement
	if err := migrate.FromFS(ctx, gocqlx.NewSession(session), os.DirFS(migrationsDirPath)); err != nil {
		log.Errorf("migrations apply error: %s", err.Error())
		return errors.Wrap(err, "migrations apply")
	}

	return nil
}

const (
	defaultLocksTableName = "gocqlx_migrate_locks"

	tableColumnLockName = "lock_name"
)
