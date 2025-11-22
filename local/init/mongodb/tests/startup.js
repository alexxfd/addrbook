try {
	if (rs.status().ok == 1) {
		exit(0);
	}
} catch (err) {}

rs.initiate();

// db.getSiblingDB('addrbook_test').notifications.createIndex({"last_check_ts" : 1});
// use addrbook_test;
// db.notifications.createIndex({"last_check_ts" : 1});

exit(0)