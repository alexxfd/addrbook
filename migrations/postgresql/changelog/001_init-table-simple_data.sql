-- +goose Up

CREATE TABLE simple_data (
	id bigint PRIMARY KEY NOT NULL,
	payload jsonb NOT NULL
);

-- +goose Down

DROP TABLE simple_data;
