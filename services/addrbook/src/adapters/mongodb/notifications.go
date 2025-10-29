package mongodb

import (
	"context"
	"time"

	"tools/errors"
	"tools/infrastructure/mongodb"
	"tools/types"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func getEventsAndUpdateTs(
	ctx context.Context,
	collection *mongodb.Collection,
	tsOffset time.Duration,
	limit uint64,
) ([]Event, error) {
	tsNow := time.Now()
	// Обновляем Ts в отфильтрованных документах на текущий
	filter := mongodb.Map{
		// TODO addrbook: ? обернуть синтаксическим сахаром ?
		"events": bson.M{"$size": bson.M{"$ne": 0}},
	}
	action := mongodb.KeyValueSlice{
		mongodb.MakeUpdateSetAction(
			map[string]any{
				"last_notify_ts": mongodb.MakeCompareCondition(mongodb.CompareTypeLte, tsNow.Add(-tsOffset)),
			},
		),
	}

	result, err := collection.UpdateMany(ctx, filter, action)
	if err != nil {
		log.Panic(err)
	}

	if result.MatchedCount != 0 {
		fmt.Println("matched and replaced an existing document")
		return
	}

	cursor, err := collection.Find(ctx, filter, opts)
	/*
		tsNow := time.Now()
			opts := options.Find().SetSort(bson.M{"ts": 1})
			filter := bson.D{{"ts", bson.M{"$lt": tsNow}}}
			cursor, err := collection.Find(ctx, filter, opts)
			r.NoError(err)

			var results []TestExt
			r.NoError(cursor.All(ctx, &results))
			r.Equal([]TestExt{testVal1}, results)
	*/
	// TODO addrbook: не забыть прописать в условии, что Events не пуст
}

func deleteEvents(
	ctx context.Context,
	collection *mongodb.Collection,
	ids ...EventID,
) error {
}
