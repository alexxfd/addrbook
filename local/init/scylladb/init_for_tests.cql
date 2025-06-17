CREATE KEYSPACE tools_test WITH replication = {'class': 'SimpleStrategy', 'replication_factor' : 1} AND durable_writes = true AND TABLETS = {'enabled': false};
CREATE ROLE tester WITH PASSWORD = 'passqwerty' AND LOGIN = true;
GRANT ALL ON KEYSPACE tools_test TO tester;
CREATE ROLE superuser WITH PASSWORD = 'Upyachka123!' AND LOGIN = true AND SUPERUSER = true;

-- CREATE TABLE tools_test:test_table (id UUID,value_int BIGINT,PRIMARY KEY (id)) WITH default_time_to_live = 60;
