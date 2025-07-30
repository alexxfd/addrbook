CREATE ROLE tester WITH PASSWORD = 'passqwerty' AND LOGIN = true;

CREATE KEYSPACE tools_test WITH replication = {'class': 'SimpleStrategy', 'replication_factor' : 1} AND durable_writes = true AND TABLETS = {'enabled': false};
GRANT ALL ON KEYSPACE tools_test TO tester;

CREATE KEYSPACE eventslog_test WITH replication = {'class': 'SimpleStrategy', 'replication_factor' : 1} AND durable_writes = true AND TABLETS = {'enabled': false};
GRANT ALL ON KEYSPACE tools_test TO eventslog_test;

CREATE ROLE superuser WITH PASSWORD = 'Upyachka123!' AND LOGIN = true AND SUPERUSER = true;
