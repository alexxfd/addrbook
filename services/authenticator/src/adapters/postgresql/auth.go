package postgresql

import (
	"context"
	"sync"
	"time"

	"authenticator/src/types"

	"tools/errors"
	"tools/infrastructure/postgresql"
	"tools/log"
	"tools/observability/tracing"
	toolsTypes "tools/types"
)

func New(db *postgresql.DB) *Adapter {
	if db == nil {
		log.Fatal("postgresql connection cannot be nil")
	}

	return &Adapter{db: db}
}

func (a *Adapter) CreateToken(ctx context.Context, login, password string) (token toolsTypes.UUID, err error) {
	err = tracing.SpanWrap(ctx, "postgresql.CreateToken", func(ctx context.Context) error {
		return postgresql.WithTx(ctx, a.db, func(ctx context.Context, tx *postgresql.Tx) error {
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
			token = newID()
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

			if _, err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})

	return
}

func (a *Adapter) DeleteToken(ctx context.Context, token toolsTypes.UUID) error {
	return tracing.SpanWrap(ctx, "postgresql.DeleteToken", func(ctx context.Context) error {
		return postgresql.WithTx(ctx, a.db, func(ctx context.Context, tx *postgresql.Tx) error {
			// Удаление токена из БД
			login, err := deleteTokenAndGetLogin(ctx, tx, token)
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

			if _, err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})
}

func (a *Adapter) CreateUser(ctx context.Context, login, password string) error {
	return tracing.SpanWrap(ctx, "postgresql.UserCreate", func(ctx context.Context) error {
		return postgresql.WithTx(ctx, a.db, func(ctx context.Context, tx *postgresql.Tx) error {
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
			if _, err := addNotification(ctx, tx, &newNotification); err != nil {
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
		return postgresql.WithTx(ctx, a.db, func(ctx context.Context, tx *postgresql.Tx) error {
			// Удаление пользователя
			if err := deleteUser(ctx, tx, login); err != nil {
				return errors.Wrap(err, "user remove")
			}

			// Добавление уведомления в очередь на отправку
			newNotification := notification{
				id:     newID(),
				login:  login,
				action: types.UserActionDeleted.ToUint(),
				ts:     timeNow(),
			}
			if _, err := addNotification(ctx, tx, &newNotification); err != nil {
				return errors.Wrap(err, "notification create")
			}

			return nil
		})
	})
}

func (a *Adapter) GetLoginByToken(ctx context.Context, token toolsTypes.UUID) (login string, err error) {
	err = tracing.SpanWrap(ctx, "postgresql.LoginByToken", func(ctx context.Context) error {
		var err error
		login, err = getLoginByToken(ctx, a.db, token)
		return err
	})
	return
}

func (a *Adapter) HandleEvents(
	ctx context.Context,
	handler func(context.Context, *types.EventDTO) (handled bool),
	limit uint64,
) error {
	return tracing.SpanWrap(ctx, "postgresql.HandleEvents", func(ctx context.Context) error {
		return postgresql.WithTx(ctx, a.db, func(ctx context.Context, tx *postgresql.Tx) error {
			// Считывание событий с монопольной блокировкой
			notifications, err := getNotifications(ctx, tx, limit, "for update skip locked")
			if err != nil {
				return errors.Wrap(err, "get events from DB")
			}

			// Обработка событий
			var (
				wg sync.WaitGroup
				m  sync.Mutex
			)
			handledEventsNumber := make([]uint64, 0, len(notifications))

			for i := range notifications {
				wg.Add(1)
				go func(pos int) {
					defer wg.Done()

					curNotification := &notifications[pos]
					dto, err := notificationToDTO(curNotification)
					if err != nil {
						attrs := map[string]any{
							"event.action": curNotification.action,
							"event.id":     curNotification.id,
							"event.number": curNotification.num,
						}
						tracing.AddErrorToSpan(err, "convert notification to DTO", attrs)
						return
					}

					if handler(ctx, dto) {
						m.Lock()
						defer m.Unlock()
						handledEventsNumber = append(handledEventsNumber, curNotification.num)
					}
				}(i)
			}

			wg.Wait()

			// Удаляем обработанные события из БД
			err = deleteNotificationsByNumber(ctx, tx, handledEventsNumber)
			return errors.Wrap(err, "handled notifications remove")
		})
	})
}

func notificationToDTO(n *notification) (*types.EventDTO, error) {
	if n == nil {
		return nil, nil
	}

	dto := &types.EventDTO{Number: n.num, Id: n.id, Login: n.login, Ts: n.ts}

	if err := dto.Action.FromUint(n.action); err != nil {
		return nil, errors.Wrap(err, "convert action")
	}

	return dto, nil
}

func timeNow() time.Time {
	return time.Now().UTC()
}

type (
	Adapter struct {
		db *postgresql.DB
	}
)
