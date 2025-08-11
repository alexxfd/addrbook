CREATE ROLE user WITH PASSWORD = 'secret' AND LOGIN = true;

CREATE KEYSPACE events_log WITH replication = {'class': 'SimpleStrategy', 'replication_factor' : 1} AND durable_writes = true AND TABLETS = {'enabled': false};
GRANT ALL ON KEYSPACE events_log TO events_log;

CREATE ROLE superuser WITH PASSWORD = 'MegastrongPassword#539' AND LOGIN = true AND SUPERUSER = true;
