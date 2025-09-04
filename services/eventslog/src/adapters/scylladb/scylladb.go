package scylladb

import (
	"context"
	"time"

	"eventslog/src/types"

	"tools/errors"
	"tools/infrastructure/scylladb"
	"tools/log"
	"tools/observability/tracing"
	toolsTypes "tools/types"
)

func New(db *scylladb.Session) *Adapter {
	if db == nil {
		log.Fatal("scylladb connection cannot be nil")
	}

	return &Adapter{db: db}
}

func (a Adapter) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return tracing.SpanWrap(ctx, "scylladb.StoreEvent", func(ctx context.Context) error {
		const queryStr = "INSERT INTO events (login, ts, event_id, contact_id, action_code) VALUES(?, ?, ?, ?, ?)"

		if ev == nil {
			tracing.AddEventToSpan(ctx, "nil event to store", nil)
			return nil
		}

		evDB := dtoToDB(ev)
		query := a.db.Query(queryStr, evDB.Login, evDB.Ts, evDB.EventID, evDB.ContactID, ev.Action).WithContext(ctx)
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
		const queryStrPrefix = "SELECT * FROM events WHERE login = ?"

		queryStr := queryStrPrefix
		args := []interface{}{login}
		if firstEventTs != nil {
			queryStr += " AND ts >= ?"
			args = append(args, *firstEventTs)
		}

		if eventsCount > 0 {
			queryStr += " LIMIT ?"
			args = append(args, eventsCount)
		}

		query := a.db.Query(queryStr, args...).WithContext(ctx)
		defer query.Release()

		events, err := scylladb.HandleQueryResultWithScan[dbEvent](query.Iter())
		if err == nil {
			list, err = dbToDTO(ctx, events)
		}

		return err
	})

	return list, err
}

func dbToDTO(ctx context.Context, evs []dbEvent) ([]types.EventDTO, error) {
	res := make([]types.EventDTO, 0, len(evs))

	for _, ev := range evs {
		dto := types.EventDTO{
			UserLogin: ev.Login,
			Ts:        ev.Ts,
			EventID:   toolsTypes.UUID(ev.EventID),
			ContactID: toolsTypes.UUID(ev.ContactID),
		}

		if err := dto.Action.FromUint(ev.Action); err != nil {
			tracing.AddErrorToSpan(ctx, err, map[string]interface{}{"action_code": ev.Action})
			return nil, errors.Wrap(errors.ErrInternalError, "invalid action code")
		}

		res = append(res, dto)
	}

	return res, nil
}

func dtoToDB(ev *types.EventDTO) *dbEvent {
	if ev == nil {
		return nil
	}

	return &dbEvent{
		Login:     ev.UserLogin,
		Ts:        ev.Ts,
		EventID:   scylladb.UUID(ev.EventID),
		ContactID: scylladb.UUID(ev.ContactID),
		Action:    ev.Action.ToUint(),
	}
}

type (
	Adapter struct {
		db *scylladb.Session
	}

	dbEvent struct {
		Login     string        `db:"login"`
		Ts        time.Time     `db:"ts"`
		EventID   scylladb.UUID `db:"event_id"`
		ContactID scylladb.UUID `db:"contact_id"`
		Action    uint8         `db:"action_code"`
	}
)
