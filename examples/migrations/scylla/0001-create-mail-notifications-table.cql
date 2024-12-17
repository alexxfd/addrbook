CREATE TABLE mail_notifications (
	user_id TEXT,
	version_seq BIGINT,
	version_chk BIGINT,
	email TEXT,
	folder_id BIGINT,
	ts TIMESTAMP,
	meta map<BIGINT, BLOB>,
	payload BLOB,
	PRIMARY KEY (user_id, folder_id, version_seq, version_chk)
) WITH default_time_to_live = 604800;
