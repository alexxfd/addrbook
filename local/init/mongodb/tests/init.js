db.createUser(
  {
    user: "tester",
    pwd: "passqwerty",
    roles: [
      {
        role: "readWrite",
        db: "tools_test"
      }
    ]
  }
);
