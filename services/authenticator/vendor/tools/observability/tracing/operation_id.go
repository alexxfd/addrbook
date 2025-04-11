package tracing

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/google/uuid"
)

func NewOperationID() OperationID {
	return OperationID(uuid.New())
}

func ContextWithOperationID(ctx context.Context, id OperationID) context.Context {
	return context.WithValue(ctx, operationIdKey, id)
}

func OperationIDFromContext(ctx context.Context) (id OperationID, ok bool) {
	id, ok = ctx.Value(operationIdKey).(OperationID)
	return
}

func (id OperationID) asAttribute() attribute.KeyValue {
	return attribute.Key("operation.id").String(id.String())
}

func (id OperationID) String() string {
	return uuid.UUID(id).String()
}

func (id OperationID) Bytes() []byte {
	return id[:]
}

func (id *OperationID) FromString(s string) error {
	val, err := uuid.Parse(s)
	if err != nil {
		return err
	}

	*id = OperationID(val)
	return nil
}

func (id *OperationID) FromBytes(b []byte) error {
	val, err := uuid.ParseBytes(b)
	if err != nil {
		return err
	}

	*id = OperationID(val)
	return nil
}

var (
	operationIdKey struct{}
)

type (
	OperationID uuid.UUID
)
