package mongodb

import (
	"context"
	"time"

	"tools/errors"
	"tools/infrastructure/mongodb"
	"tools/types"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func getOneUserEventsAndUpdateTs(
	ctx context.Context,
	collection *mongodb.Collection,
	tsOffset time.Duration,
) ([]Event, error) {
	tsNow := time.Now()

	// Обновляем Ts в отфильтрованных документах на текущий
	updateFilter := mongodb.Map{
		"events": mongodb.Map{mongodb.AggregationSize: mongodb.MakeCompareCondition(mongodb.CompareTypeNe, 0)},
		"last_notify_check_ts": mongodb.MakeCompareCondition(mongodb.CompareTypeLte, tsNow.Add(-tsOffset)),
	}

	updateAction := mongodb.KeyValueSlice{
		mongodb.MakeUpdateSetAction(
			map[string]any{
				"last_notify_check_ts": tsNow,
			},
		),
	}

	updateOptions := mongodb.FindOneAndUpdateOpts().SetProjection(Map{"events": 1})

	updateResult := collection.FindOneAndUpdate(ctx, updateFilter, updateAction, updateOptions)
	if err := updateResult.Err() != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "find and update document")
	}

	var userContacts UserContacts
	if err := updateResult.Decode(&userContacts); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "decode document")
	}

	res := make([]Event, 0, len(userContacts.Events))
	for _, ev := range userContacts.Events {
		res = append(res, ev)
	}

	return res, nil
}

func deleteOneUserEvents(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	ids ...EventID,
) error {
	if len(ids) == 0 {
		return nil
	}

	eventsToRemove := make([]string, 0, len(ids))
	for _, id := range ids {
		eventsToRemove = append(eventsToRemove, "events." + id.String())
	}
	updateAction := mongodb.KeyValueSlice{
		mongodb.MakeUpdateUnsetAction(eventsToRemove...),
		mongodb.MakeUpdateSetAction(
			map[string]any{
				"last_notify_check_ts": time.Now(),
			},
		),
	}

	_, err := collection.UpdateByID(ctx, login, updateAction)
	return mongodb.ConvertError(err)
}
