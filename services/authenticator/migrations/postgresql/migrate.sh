#!/usr/bin/env sh

DBHOST=${POSTGRES_HOST:=postgres}
DBPORT=${POSTGRES_PORT:=5432}
DBUSER=${POSTGRES_USERNAME:-postgres}
DBPASS=${POSTGRES_PASSWORD:-postgres}
DBNAME=${POSTGRES_DATABASE:-postgres}
DBSSL=${POSTGRES_SSL:-off}

MIGRATIONS_DIR=${MIGRATIONS_DIR:-changelog}

DBSTRING="host=$DBHOST port=$DBPORT user=$DBUSER password=$DBPASS dbname=$DBNAME sslmode=$DBSSL"

if [ -z "$GOOSE_ACTION" ]; then
	echo "action must be set"
	exit 1
fi

goose postgres "$DBSTRING" --dir="$MIGRATIONS_DIR" ${GOOSE_ACTION}
