package postgresql

import (
	"context"
	"time"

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

func (a *Adapter) CreateToken(ctx context.Context, login, password string) (token string, err error) {
	err = tracing.SpanWrap(ctx, "postgresql.CreateToken", func(ctx context.Context) error {
		return pg.WithTx(ctx, a.db, func(ctx context.Context, tx *pg.Tx) error {
			// Поиск пользователя по логину с блокировкой на чтение (чтобы никто не удалил запись) с проверкой пароля
			userPass, err := getUserPassword(ctx, tx, login, "for share")
			if err == nil && userPass != password {
				// Указан неверный пароль
				return errors.ErrAccessDenied
			}

			if err != nil {
				return errors.Wrap(err, "user lookup")
			}

			// Создание нового токена
			token := newID()
			if err := addToken(ctx, tx, token, login); err != nil {
				return err
			}

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:     newID(),
				login:  login,
				action: types.UserActionLogin.ToUint(),
				ts:     timeNow(),
			}

			if err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})

	return
}

func (a *Adapter) DeleteToken(ctx context.Context, token string) error {
	return tracing.SpanWrap(ctx, "postgresql.DeleteToken", func(ctx context.Context) error {
		tokenUUID, err := parseStrID(token)
		if err != nil {
			tracing.AddErrorToSpan(ctx, err, map[string]interface{}{"token": token})
			return errors.Wrap(errors.ErrInvalidArgument, "invalid token")
		}

		return pg.WithTx(ctx, a.db, func(ctx context.Context, tx *pg.Tx) error {
			// Удаление токена из БД
			login, err := deleteTokenAndGetLogin(ctx, tx, tokenUUID)
			if err != nil {
				return errors.Wrap(err, "token delete")
			}

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:     newID(),
				login:  login,
				action: types.UserActionLogout.ToUint(),
				ts:     timeNow(),
			}

			if err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})
}

func (a *Adapter) CreateUser(ctx context.Context, login, password string) error {
	return tracing.SpanWrap(ctx, "postgresql.UserCreate", func(ctx context.Context) error {
		return pg.WithTx(ctx, a.db, func(ctx context.Context, tx *pg.Tx) error {
			// Создание пользователя
			newUser := user{login: login, password: password}
			if err := addUser(ctx, tx, &newUser); err != nil {
				return errors.Wrap(err, "user create")
			}

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:     newID(),
				login:  login,
				action: types.UserActionCreated.ToUint(),
				ts:     timeNow(),
			}
			if err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})
}

func (a *Adapter) UsersLoginList(ctx context.Context) ([]string, error) {
	var logins []string

	err := tracing.SpanWrap(ctx, "postgresql.UsersLoginList", func(ctx context.Context) error {
		var err error
		logins, err = getUserLogins(ctx, a.db)
		return err
	})

	return logins, err
}

func (a *Adapter) DeleteUser(ctx context.Context, login string) error {
	return tracing.SpanWrap(ctx, "postgresql.DeleteUser", func(ctx context.Context) error {
		return pg.WithTx(ctx, a.db, func(ctx context.Context, tx *pg.Tx) error {
			// Удаление пользователя
			return errors.ErrNotImplemented

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:     newID(),
				login:  login,
				action: types.UserActionDeleted.ToUint(),
				ts:     timeNow(),
			}
			if err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})
}

func (a *Adapter) GetLoginByToken(ctx context.Context, token types.UUID) (login string, err error) {
	err = tracing.SpanWrap(ctx, "postgresql.LoginByToken", func(ctx context.Context) error {
		var err error
		login, err = getLoginByToken(ctx, a.db, token)
		return err
	})
	return
}

// TODO addrbook: ? заиспользовать SendMessages + BeginTxn/CommitTxn()/AbortTxn() и тогда передавать в handler сразу всю пачку event-ов ?
func (a *Adapter) HandleEvents(
	ctx context.Context,
	handler func(context.Context, *types.EventDTO) error,
	limit uint64,
) error {
	return tracing.SpanWrap(ctx, "postgresql.HandleEvents", func(ctx context.Context) error {
		var errHandle error

		errTx := pg.WithTx(ctx, a.db, func(ctx context.Context, tx *pg.Tx) error {
			// Считывание событий с монопольной блокировкой
			notifications, err := getNotifications(ctx, tx, limit, "for update skip locked")
			if err != nil {
				return errors.Wrap(err, "get events from DB")
			}

			var maxEventNumber uint64

			// Обработка событий
			for _, n := range notifications {
				dto, err := notificationToDTO(&n)
				if err != nil {
					log.Errorf("invalid action code (%d), parse error: %s", err.Error())
					tracing.AddErrorToSpan(ctx, err, map[string]interface{}{"action": n.action})
					errHandle = errors.Wrap(errors.ErrInternalError, "invalid action code")
					break
				}

				if errHandle = errors.Wrap(handler(ctx, dto), "handler"); errHandle != nil {
					break
				}

				if maxEventNumber < n.num {
					maxEventNumber = n.num
				}
			}

			// Удаляем обработанные события из БД
			err = deleteNotificationByNumber(ctx, tx, maxEventNumber)
			return errors.Wrap(err, "handled notifications remove")
		})

		if errTx == nil {
			return errHandle
		}

		return errTx
	})
}

func notificationToDTO(n *notification) (*types.EventDTO, error) {
	if n == nil {
		return nil, nil
	}

	dto := &types.EventDTO{Number: n.num, Id: n.id, Login: n.login, Ts: n.ts}

	if err := dto.Action.FromUint(n.action); err != nil {
		return nil, err
	}

	return dto, nil
}

func timeNow() time.Time {
	return time.Now().UTC()
}

type (
	Adapter struct {
		db *pg.DB
	}
)
