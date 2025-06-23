-- TODO addrbook: ? заменить payload на конкретные поля или мапку ?
CREATE TABLE events (
	login TEXT,
	ts TIMESTAMP,
	id UUID,
	payload BLOB,
	PRIMARY KEY (login, ts, id)
);

-- TODO addrbook: ? создать materialized view с сортировкой по timestamp ?
