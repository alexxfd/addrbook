#!/usr/bin/env sh

set -ex

if [ -n "$SCYLLADB_MIGRATIONS_ENABLED" ]; then
	echo "migrations running..."
	if [ -z "$MIGRATIONS_DIR" ]; then
		echo "migrations directory must be set in MIGRATIONS_DIR variable"
		exit 1
	fi

	MIGRATOR_CFG="-enable_concurrent_mode -lock_name="eventslog_migration_lock" -lock_table_name="eventslog_migrations" -lock_ttl_sec=60"

	if [ -n $SCYLLADB_MIGRATION_USERNAME ]; then
		MIGRATOR_CFG="$MIGRATOR_CFG -user_force -username=$SCYLLADB_MIGRATION_USERNAME"
		if [ -n $SCYLLADB_MIGRATION_PASSWORD ]; then
			MIGRATOR_CFG="$MIGRATOR_CFG -password=$SCYLLADB_MIGRATION_PASSWORD"
		fi
	fi

	step=0
	while true; do
		if scylladb_migrator -migrations_dir_path="$MIGRATIONS_DIR" -config_file="$CONFIG_FILE_PATH" -log_level="$LOG_LEVEL" $MIGRATOR_CFG; then
			break
		fi

		step=`expr $step + 1`
		if [ $step -gt 10  ]; then
			exit 1
		fi

		sleep 10
	done
else
	echo "scylladb midrations step will be skipped"
fi

# Запускаем сервис
/bin/eventslog -config_file=$CONFIG_FILE_PATH -log_level="$LOG_LEVEL"
