package mongodb

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func MakeUpdateSetAction(fields map[string]any) bson.E {
	return bson.E{"$set", bson.M(fields)}
}

func MakeUpdateUnsetAction(fields ...string) bson.E {
	fieldsMap := make(map[string]any, len(fields))
	for _, f := range fields {
		fieldsMap[f] = 1
	}
	return bson.E{"$unset", bson.M(fieldsMap)}
}

func MakeExistCondition(isExists bool) bson.E {
	if isExists {
		return bson.E{"$exists", 1}
	}

	return bson.E{"$exists", 0}
}

func MakeCompareCondition(cmp compareType, value any) bson.E {
	return bson.E{string(cmp), value}
}

func FindOpts() *options.FindOptionsBuilder {
	return options.Find()
}

func UpdateManyOpts() *options.UpdateManyOptionsBuilder {
	return options.UpdateMany()
}

func FindOneAndUpdateOpts() *options.FindOneAndUpdateOptionsBuilder {
	return options.FindOneAndUpdate()
}

type (
	KeyValueSlice = bson.D

	Slice = bson.A
	Map   = bson.M

	compareType string
)

const (
	CompareTypeEq  compareType = "$eq"
	CompareTypeNe  compareType = "$ne"
	CompareTypeGt  compareType = "$gt"
	CompareTypeLt  compareType = "$lt"
	CompareTypeGte compareType = "$gte"
	CompareTypeLte compareType = "$lte"
)

const (
	AggregationSize = "$size"
)
