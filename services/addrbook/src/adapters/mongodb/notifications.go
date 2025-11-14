package mongodb

import (
	"context"
	"time"

	"tools/errors"
	"tools/infrastructure/mongodb"
	"tools/types"
)

func createEvent(
	ctx context.Context,
	collection *mongodb.Collection,
	contactID contactID,
	login string,
	actionCode uint8,
) error {
	ev := &event{
		Login:     login,
		EventID:   eventID(types.NewUUID()),
		ContactID: contactID,
		Action:    actionCode,
		Ts:        time.Now(),
	}

	_, err := collection.InsertOne(ctx, ev)
	return mongodb.ConvertError(err)
}

func getEventsAndUpdateTs(
	ctx context.Context,
	collection *mongodb.Collection,
	tsOffset time.Duration,
) ([]event, error) {
	tsNowNanosec := int64(time.Now().Nanosecond())
	tsMin := tsNowNanosec - tsOffset.Nanoseconds()

	// Обновляем last_check_ts у "старых" событий
	updateFilter := mongodb.Map{
		"last_check_ts_nanosec": mongodb.Map{"$lt": tsMin},
	}
	updateActions := mongodb.KeyValueSlice{
		{"$set", mongodb.Map{"last_check_ts_nanosec": tsNowNanosec}},
	}
	_, err := collection.UpdateMany(ctx, updateFilter, updateActions)
	if err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "update events")
	}

	// Считываем события с именно тем значением last_check_ts, которое только что выставили
	// (это костыль, т.к. нельзя в одно действие обновить и считать данные, по аналогии с FindOneAndUpdate)
	findFilter := mongodb.Map{"last_check_ts": tsNowNanosec}
	cursor, err := collection.Find(ctx, findFilter)
	if err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "find events")
	}

	var eventsList []event
	if err = cursor.All(ctx, &eventsList); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "read and parse events")
	}

	return eventsList, nil
}

func deleteEvent(
	ctx context.Context,
	collection *mongodb.Collection,
	id eventID,
) error {
	delRes, err := collection.DeleteOne(ctx, mongodb.FieldID[eventID]{id})
	if err != nil {
		return mongodb.ConvertError(err)
	} else if delRes.DeletedCount == 0 {
		return errors.ErrNotFound
	}

	return nil
}
