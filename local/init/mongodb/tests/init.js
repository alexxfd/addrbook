db.createUser(
  {
    user: "tester",
    pwd: "passqwerty",
    roles: [
      {
        role: "readWrite",
        db: "tools_test"
      },
      {
        role: "readWrite",
        db: "addrbook_test"
      }
    ]
  }
)

// use addrbook_test
// db.notifications.createIndex({"last_check_ts" : 1})
