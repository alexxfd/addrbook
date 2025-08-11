#!/usr/bin/env bash

SCRIPT_PATH=${1:-/etc/scylladb/init.cql}
echo "init script path: $SCRIPT_PATH"

(cqlsh -e "use tools_test" && cqlsh -e "use eventslog_test") || (cqlsh -u cassandra -p cassandra -f $SCRIPT_PATH && cqlsh -e 'DROP ROLE cassandra')
