CREATE TABLE test_table1 (
	part_id BIGINT,
	id BIGINT,
	val_text TEXT,
	PRIMARY KEY (part_id, id)
) WITH default_time_to_live = 60;
