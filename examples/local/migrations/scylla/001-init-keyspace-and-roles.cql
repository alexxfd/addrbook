CREATE KEYSPACE rebus_history WITH replication = {'class': 'NetworkTopologyStrategy', 'replication_factor' : 1} AND durable_writes = true AND TABLETS = {'enabled': false};;
CREATE ROLE service_role WITH PASSWORD = 'PassQWERTY123!' AND LOGIN = true;
GRANT ALL ON KEYSPACE rebus_history TO service_role;
CREATE ROLE superuser WITH PASSWORD = 'Upyachka123!' AND LOGIN = true AND SUPERUSER = true;
