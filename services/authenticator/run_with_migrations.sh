#!/usr/bin/env sh

set -ex

# Пример:
# POSTGRES_CONNECTION_STRING="host=dbhost port=5432 user=postgres password=qwerty dbname=db1 sslmode=verify-full sslrootcert=ca.crt sslkey=private_key.pem sslcert=cert.crt"

if [ -n "$POSTGRES_CONNECTION_STRING" ]; then
	echo "migrations running..."
	if [ -z "$MIGRATIONS_DIR" ]; then
		echo "migrations directory must be set in MIGRATIONS_DIR variable"
		exit 1
	fi

	step=0
	while true; do
		if goose postgres "$POSTGRES_CONNECTION_STRING" --dir="$MIGRATIONS_DIR" up; then
			break
		fi

		step=`expr $step + 1`
		if [ $step -gt 10  ]; then
			exit 1
		fi

		sleep 1
	done
else
	echo "postgresql connection string (POSTGRES_CONNECTION_STRING) was not set -  migrations step will be skipped"
fi

# Выполняем переданную команду
$@
