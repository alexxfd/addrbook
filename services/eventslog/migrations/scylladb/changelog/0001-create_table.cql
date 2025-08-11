CREATE TABLE events (
	login TEXT,
	ts TIMESTAMP,
	id UUID,
	payload BLOB,
	PRIMARY KEY (login, ts, id)
);
