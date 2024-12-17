CREATE TABLE mail_notifications_info (
	user_id TEXT,
	received boolean,
	version_seq BIGINT,
	version_chk BIGINT,
	PRIMARY KEY (user_id, received, version_seq, version_chk)
) WITH default_time_to_live = 604800;
