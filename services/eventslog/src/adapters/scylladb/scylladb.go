package scylladb

import (
	"context"
	"time"

	"eventslog/src/types"

	"tools/errors"
	"tools/infrastructure/scylladb"
	"tools/log"
	"tools/observability/tracing"
)

func New(db *scylladb.Session) *Adapter {
	if db == nil {
		log.Fatal("scylladb connection cannot be nil")
	}

	return &Adapter{db: db}
}

func (a Adapter) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return tracing.SpanWrap(ctx, "scylladb.StoreEvent", func(ctx context.Context) error {
		const queryStr = "INSERT INTO events (login, ts, id, payload) VALUES(?, ?, ?, ?)"

		if ev == nil {
			tracing.AddEventToSpan(ctx, "nil event to store", nil)
			return nil
		}

		/*
			EventDTO struct {
				Number    uint64
				EventId   types.UUID
				UserLogin string
				ContactId types.UUID
				Action    action
				Ts        time.Time
			}
		*/

		query := a.db.Query(queryStr, ev.UserLogin, ev.Ts, ev.EventID).WithContext(ctx)
		defer query.Release()

		return scylladb.ConvertError(query.Exec())
	})
}

func (a Adapter) GetEventsLog(
	ctx context.Context,
	login string,
	firstEventTs *time.Time,
	eventsCount uint64,
) ([]types.EventDTO, error) {
	var list []types.EventDTO

	err := tracing.SpanWrap(ctx, "scylladb.StoreEvent", func(ctx context.Context) error {
		const queryStrPrefix = "SELECT * FROM events WHERE"
		// TODO addrbook: запилить
		/*
			scanner := session.Query("SELECT ck, value FROM example.my_lwt_batch_table WHERE pk = ?", "pk1").
				WithContext(ctx).Iter().Scanner()
			for scanner.Next() {
				var ck, value string
				err = scanner.Scan(&ck, &value)
				if err != nil {
					log.Fatal(err)
				}
				fmt.Println(ck, value)
			}
			if err := scanner.Err(); err != nil {
				log.Fatal(err)
			}
		*/

		return errors.ErrNotImplemented
	})

	return list, err
}

type (
	Adapter struct {
		db *scylladb.Session
	}
)
