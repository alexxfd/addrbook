-- +goose Up

-- Пользователи
CREATE TABLE users (
	id UUID PRIMARY KEY,
	login VARCHAR(20) NOT NULL UNIQUE,
	password VARCHAR NOT NULL
);

CREATE UNIQUE INDEX udx_users_login ON users(login);

-- Токены доступа пользователей
CREATE TABLE tokens (
	token UUID PRIMARY KEY,
	user_id UUID REFERENCES users (id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX udx_tokens_user ON tokens(user_id);

-- Список сообщений для отправки в очередь (будут удаляться отсюда по мере их отправки)
CREATE TABLE notifications (
	id UUID PRIMARY KEY,
	user_id UUID NOT NULL,
	action SMALLINT NOT NULL,
	ts TIMESTAMP NOT NULL
);

-- +goose Down

DROP TABLE notifications;

DROP INDEX udx_tokens_user;
DROP TABLE tokens;

DROP INDEX udx_users_login;
DROP TABLE users;
