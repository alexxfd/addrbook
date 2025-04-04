-- +goose Up

-- Пользователи
CREATE TABLE users (
	login VARCHAR(20) PRIMARY KEY,
	password VARCHAR NOT NULL
);

-- Токены доступа пользователей
CREATE TABLE tokens (
	token UUID PRIMARY KEY,
	login VARCHAR(20) REFERENCES users(login) ON DELETE CASCADE
);

CREATE UNIQUE INDEX udx_tokens_login ON tokens(login);

-- Список сообщений для отправки в очередь (будут удаляться отсюда по мере их отправки)
CREATE TABLE notifications (
	num SERIAL PRIMARY KEY,
	id UUID NOT NULL,
	login VARCHAR NOT NULL,
	action SMALLINT NOT NULL,
	ts TIMESTAMP NOT NULL
);

-- +goose Down

DROP TABLE notifications;

DROP INDEX udx_tokens_user;
DROP TABLE tokens;

DROP TABLE users;
