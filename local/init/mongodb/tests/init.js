// db.createUser(
//   {
//     user: "admin",
//     pwd: "megastrongpassword",
//     roles: [
//       {
//         role: "userAdminAnyDatabase",
//       },
//       {
//         role: "readWriteAnyDatabase",
//       }
//     ]
//   }
// );

db.createUser(
  {
    user: "tester",
    pwd: "passqwerty",
    roles: [
      {
        role: "readWrite",
        db: "addrbook_test"
      }
    ]
  }
);

// db.createUser(
//   {
//     user: "admin",
//     pwd: "upyachka",
//     roles: [
//       {
//         role: "userAdminAnyDatabase",
//         db: "addrbook_test"
//       }
//     ]
//   }
// );
