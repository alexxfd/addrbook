CREATE TABLE events (
	login TEXT,
	ts TIMESTAMP,
	event_id UUID,
	contact_id UUID,
	action_code TINYINT,
	PRIMARY KEY (login, ts, event_id)
);
