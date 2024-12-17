package postgresql

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	errs "errors"

	"test_service/src/types"

	"github.com/go-faster/errors"
)

func (c *Connector) ReadSimpleEvent(ctx context.Context, id uint64) (*types.SimpleEntityDTO, error) {
	var entity simpleEntity
	if err := c.db.GetContext(ctx, &entity, "SELECT id, payload FROM simple_data WHERE id=$1", id); err != nil {
		return nil, convertPgError(err)
	}

	return toDTO(&entity), nil
}

func (c *Connector) WriteSimpleEvent(ctx context.Context, dto *types.SimpleEntityDTO) error {
	ent := fromDTO(dto)
	wasCreated, err := handleResult(c.db.ExecContext(ctx, "INSERT INTO simple_data (id, payload) VALUES ($1, $2)", ent.ID, ent.Payload))
	if err == nil && !wasCreated {
		return errs.New("was not written")
	}

	return err
}

func (c *Connector) UpdateSimpleEvent(ctx context.Context, dto *types.SimpleEntityDTO) error {
	ent := fromDTO(dto)
	wasUpdated, err := handleResult(c.db.ExecContext(ctx, "UPDATE simple_data SET payload=$2 WHERE id=$1", ent.ID, ent.Payload))
	if err == nil && !wasUpdated {
		return types.ErrNotFound
	}

	return err
}

func (c *Connector) DeleteSimpleEvent(ctx context.Context, id uint64) error {
	wasDeleted, err := handleResult(c.db.ExecContext(ctx, "DELETE FROM simple_data WHERE id=$1", id))
	if err == nil && !wasDeleted {
		return types.ErrNotFound
	}

	return err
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
