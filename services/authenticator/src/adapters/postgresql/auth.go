package postgresql

import (
	"database/sql"

	"authenticator/src/types"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
	"tools/log"
	"tools/observability/tracing"
)

func New(db *pg.DB) *Adapter {
	if db != nil {
		log.Fatal("postgresql connection cannot be nil")
	}

	return &Adapter{db: db}
}

func (a *Adapter) Login(ctx context.Context, login, password string) (token string, err error) {
	err = tracing.SpanWrap(ctx, "postgresql.Login", func(ctx context.Context) error {
		return withTx(ctx, a.db, func(ctx context.Context) error {
			// Поиск пользователя по логину и блокировка на чтение
			user, err := getUserByLogin(ctx, a.db, login, querySuffixForShare)
			if err != nil {
				if errors.Is(err, errors.ErrNotFound) {
					return errors.ErrAccessDenied
				}

				return errors.Wrap(err, "user lookup error")
			}

			if user.password != password {
				return errors.ErrAccessDenied
			}

			// Создание нового токена
			token := newID()
			if err = addToken(ctx, a.db, token, user.id); err != nil {
				return
			}

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:      newID(),
				user_id: newUser.id,
				action:  types.UserActionCreated.ToInt(),
				ts:      timeNow(),
			}
			if err := addNotification(ctx, a.db, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}
		})
	})

	return
}

func (a *Adapter) UserCreate(ctx context.Context, login, password string) (id types.UserID, err error) {
	err = tracing.SpanWrap(ctx, "postgresql.UserCreate", func(ctx context.Context) error {
		return withTx(ctx, a.db, func(ctx context.Context) error {
			// Создание пользователя
			newUser := user{id: types.NewUserID(), login: login, password: password}
			if err := addUser(ctx, a.db, &newUser); err != nil {
				return errors.Wrap(err, "user create")
			}

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:      newID(),
				user_id: newUser.id,
				action:  types.UserActionCreated.ToInt(),
				ts:      timeNow(),
			}
			if err := addNotification(ctx, a.db, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			id = newUser.id
			return nil
		})
	})

	return
}

// TODO addrbook: запилить функционал работы с пользаками и токенами (транзакционно, с двумя таблицами)
// 1) Создать пользака (валидация токена - в логике)
// 2) Удалить пользака вместе с его токеном (если есть)
// 3) Создать токен для существующего пользователя (если указали правильные логин-пароль) (? если токен уже есть - ругаться или создавать новый ?)
// 4) Удалить токен
// 5) Вернуть ID пользака по токену

// TODO addrbook: убрать примеры
/*
package postgresql

// TODO addrbook: выпилить
import (
	"context"
	"database/sql/driver"
	"encoding/json"

	"test_service/src/observability/tracing"
	"test_service/src/types"

	"tools/errors"
)

func (c *Connector) ReadSimpleEvent(ctx context.Context, id uint64) (*types.SimpleEntityDTO, error) {
	var entity simpleEntity

	err := tracing.SpanWrap(ctx, "postgresql.ReadSimpleEvent", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": id,
		}
		tracing.AddTagsToSpan(ctx, tags)

		return c.db.GetContext(ctx, &entity, "SELECT id, payload FROM simple_data WHERE id=$1", id)
	})

	if err != nil {
		return nil, convertPgError(err)
	}

	return toDTO(&entity), nil
}

func (c *Connector) WriteSimpleEvent(ctx context.Context, dto *types.SimpleEntityDTO) error {
	return tracing.SpanWrap(ctx, "postgresql.WriteSimpleEvent", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": dto.ID,
		}
		tracing.AddTagsToSpan(ctx, tags)

		ent := fromDTO(dto)
		wasCreated, err := handleResult(c.db.ExecContext(ctx, "INSERT INTO simple_data (id, payload) VALUES ($1, $2)", ent.ID, ent.Payload))
		if err == nil && !wasCreated {
			return errors.New("was not written")
		}

		return err
	})
}

func (c *Connector) UpdateSimpleEvent(ctx context.Context, dto *types.SimpleEntityDTO) error {
	return tracing.SpanWrap(ctx, "postgresql.UpdateSimpleEvent", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": dto.ID,
		}
		tracing.AddTagsToSpan(ctx, tags)

		ent := fromDTO(dto)
		wasUpdated, err := handleResult(c.db.ExecContext(ctx, "UPDATE simple_data SET payload=$2 WHERE id=$1", ent.ID, ent.Payload))
		if err == nil && !wasUpdated {
			return types.ErrNotFound
		}

		return err
	})
}

func (c *Connector) DeleteSimpleEvent(ctx context.Context, id uint64) error {
	return tracing.SpanWrap(ctx, "postgresql.DeleteSimpleEvent", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": id,
		}
		tracing.AddTagsToSpan(ctx, tags)

		wasDeleted, err := handleResult(c.db.ExecContext(ctx, "DELETE FROM simple_data WHERE id=$1", id))
		if err == nil && !wasDeleted {
			return types.ErrNotFound
		}

		return err
	})
}

func (p simplePayload) Value() (driver.Value, error) {
	return json.Marshal(p)
}

func (p *simplePayload) Scan(src interface{}) error {
	if src == nil {
		*p = nil
		return nil
	}

	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, p)
	case string:
		return json.Unmarshal([]byte(v), p)
	default:
		return errors.Errorf("invalid data type: %T (string or []bytes expected)", src)
	}
}

func fromDTO(dto *types.SimpleEntityDTO) *simpleEntity {
	if dto == nil {
		return nil
	}

	return &simpleEntity{ID: dto.ID, Payload: simplePayload(dto.Payload)}
}

func toDTO(e *simpleEntity) *types.SimpleEntityDTO {
	if e == nil {
		return nil
	}

	return &types.SimpleEntityDTO{ID: e.ID, Payload: json.RawMessage(e.Payload)}
}

type (
	simplePayload json.RawMessage

	simpleEntity struct {
		ID uint64 `db:"id"`

		Payload simplePayload `db:"payload"`
	}
)


//go:build integration
// +build integration

package postgresql

import (
	"context"
	"encoding/json"
	"time"

	"test_service/src/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimplePostgres(t *testing.T) {
	const (
		entityID uint64 = 123456
	)

	var (
		testData = types.SimpleEntityDTO{ID: entityID}
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbConn := connectToDb(ctx, t)

	onAbsence := func(t *testing.T) {
		r := require.New(t)

		dto, err := dbConn.ReadSimpleEvent(ctx, entityID)
		r.Nil(dto)
		r.ErrorIs(err, types.ErrNotFound)

		err = dbConn.UpdateSimpleEvent(ctx, &types.SimpleEntityDTO{ID: entityID})
		r.ErrorIs(err, types.ErrNotFound)

		err = dbConn.DeleteSimpleEvent(ctx, entityID)
		r.ErrorIs(err, types.ErrNotFound)
	}

	t.Run("before creation", onAbsence)

	t.Run("creation and deletion", func(t *testing.T) {
		r := require.New(t)

		testDTO := testData
		err := dbConn.WriteSimpleEvent(ctx, &testDTO)
		r.NoError(err)

		err = dbConn.WriteSimpleEvent(ctx, &testDTO)
		r.ErrorIs(err, types.ErrAlreadyExists)

		dto, err := dbConn.ReadSimpleEvent(ctx, entityID)
		r.NoError(err)
		r.Equal(&testDTO, dto)

		testDTO.Payload = json.RawMessage(`{"pname1": "pvalue1", "pname2": 12345}`)
		err = dbConn.UpdateSimpleEvent(ctx, &testDTO)
		r.NoError(err)

		dto, err = dbConn.ReadSimpleEvent(ctx, entityID)
		r.NoError(err)
		r.Equal(&testDTO, dto)

		err = dbConn.DeleteSimpleEvent(ctx, entityID)
		r.NoError(err)

		err = dbConn.DeleteSimpleEvent(ctx, entityID)
		r.ErrorIs(err, types.ErrNotFound)
	})

	t.Run("after deletion", onAbsence)

	t.Run("db close", func(t *testing.T) {
		require.NoError(t, dbConn.Close(), "postgresql connection close")
	})
}
*/

func (adp Adapter) Close() error {
	return adp.conn.Close()
}

// TODO addrbook: вынести в tools
func withTx(ctx context.Context, db *pg.DB, handler func(context.Context) error) (err error) {
	// TODO addrbook: ? инициализировать TxOptions (принимать на вход опции "уровень изоляции" и readOnly) ?
	// TODO addrbook: ? AddEventToSpan ?
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Errorf("transaction begin failed due to %s", err.Error())
		return errors.Wrap(errors.ErrInternalError, "db error")
	}

	defer func() {
		if err != nil {
			if err := tx.Rollback(); err != nil {
				log.Errorf("transaction rollback error: %s", err.Error())
			}
		}
	}()

	if err = handler(ctx); err == nil {
		err = errors.Wrap(tx.Commit(), "transaction commit")
	}

	return
}

func timeNow() time.Time {
	return time.Now().UTC()
}

const (
	querySuffixForShare = "for share"
)

type (
	Adapter struct {
		db *pg.DB
	}
)
