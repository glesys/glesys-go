package glesys

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDatabaseCreate(t *testing.T) {
	c := &mockClient{body: `{"response": {"database": {
		"id": "db-1234",
		"name": "myTestDb",
		"engine": "mysql",
		"plan": {"key": "plan-1core-4gib-25gib"}
	}}}`}
	d := DatabaseService{client: c}

	params := CreateDatabaseParams{
		Name:    "myTestDb",
		PlanKey: "plan-1core-4gib-25gib",
		Engine:  "mysql",
	}

	database, _ := d.Create(context.Background(), params)

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/create", c.lastPath, "path used is correct")
	assert.Equal(t, "myTestDb", database.Name, "Database name is correct")
	assert.Equal(t, "db-1234", database.ID, "Database id is correct")
	assert.Equal(t, "mysql", database.Engine, "Engine is correct")
	assert.Equal(t, "plan-1core-4gib-25gib", database.Plan.Key, "Plan key is correct")
}

func TestDatabasesDelete(t *testing.T) {
	c := &mockClient{}
	d := DatabaseService{client: c}

	d.Delete(context.Background(), "db-1234")

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/delete", c.lastPath, "path used is correct")
}

func TestUpdateAllowlist(t *testing.T) {
	c := &mockClient{body: `{"response": {"database": {
		"id": "db-1234",
		"name": "myTestDb",
		"engine": "mysql",
		"allowlist": ["127.0.0.1", "127.0.0.2"]
	}}}`}
	d := DatabaseService{client: c}

	database, _ := d.UpdateAllowlist(context.Background(), UpdateAllowlistParams{
		ID:        "db-1234",
		AllowList: []string{"127.0.0.1", "127.0.0.2"},
	})

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/updateallowlist", c.lastPath, "path used is correct")
	assert.Equal(t, "myTestDb", database.Name, "Database name is correct")
	assert.Equal(t, "db-1234", database.ID, "Database id is correct")
	assert.Equal(t, []string{"127.0.0.1", "127.0.0.2"}, database.Allowlist, "Allowlist is correct")
}

func TestDatabaseList(t *testing.T) {
	c := &mockClient{body: `{"response": {"databases": [{
		"id": "db-1234",
		"name": "myTestDb",
		"engine": "mysql"
	},{
		"id": "db-56789",
		"name": "mySecondDb",
		"engine": "postgres"
	}
	]}}`}
	d := DatabaseService{client: c}

	databases, _ := d.List(context.Background())

	assert.Equal(t, "GET", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/list", c.lastPath, "path used is correct")
	assert.Equal(t, 2, len(*databases), "Size of slice is correct name is correct")
	assert.Equal(t, "db-1234", (*databases)[0].ID, "First database returned")
}

func TestDatabaseDetails(t *testing.T) {
	c := &mockClient{body: `{"response": {"database": {
		"id": "db-1234",
		"name": "myTestDb",
		"engine": "mysql",
		"maintenancewindow": {"durationinminutes": 42}
	}}}`}
	d := DatabaseService{client: c}

	database, _ := d.Details(context.Background(), "db-1234")

	assert.Equal(t, "GET", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/details/id/db-1234", c.lastPath, "path used is correct")
	assert.Equal(t, "myTestDb", database.Name, "Database name is correct")
	assert.Equal(t, "db-1234", database.ID, "Database id is correct")
	assert.Equal(t, 42, database.MaintenanceWindow.DurationInMinutes, "Engine is correct")
}

func TestDatabaseConnectionString(t *testing.T) {
	c := &mockClient{body: `{"response": {"connectiondetails": {
		"connectionstring": "mysql://dbadmin:password@db-12345.database-v1.glesys.com:3306/defaultdb?ssl-mode=required" }}}`}
	d := DatabaseService{client: c}

	database, _ := d.ConnectionString(context.Background(), "db-12345")

	assert.Equal(t, "GET", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/connectiondetails/id/db-12345", c.lastPath, "path used is correct")
	assert.Equal(t, "mysql://dbadmin:password@db-12345.database-v1.glesys.com:3306/defaultdb?ssl-mode=required", database.ConnectionString, "Database name is correct")
}

func TestDatabasePlans(t *testing.T) {
	c := &mockClient{body: `{"response": {"plans": [
      {
        "key": "plan-1core-4gib-25gib",
        "cpucores": 1,
        "memoryingib": 4,
        "storageingib": 25
      },
      {
        "key": "plan-1core-4gib-50gib",
        "cpucores": 1,
        "memoryingib": 4,
        "storageingib": 50
      }]}}`}
	d := DatabaseService{client: c}

	plans, _ := d.ListPlans(context.Background())

	assert.Equal(t, "GET", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/listplans", c.lastPath, "path used is correct")
	assert.Equal(t, 2, len(*plans), "Size of slice is correct name is correct")
	assert.Equal(t, "plan-1core-4gib-25gib", (*plans)[0].Key, "First database returned")
}

func TestDatabaseEngines(t *testing.T) {
	c := &mockClient{body: `{"response": {"engines": [
      {
        "engine": "mysql",
        "versions": ["8.4"]
      },
      {
        "engine": "postgresql",
        "versions": ["18"]
      }]}}`}
	d := DatabaseService{client: c}

	engines, _ := d.ListEngines(context.Background())

	assert.Equal(t, "GET", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/listengines", c.lastPath, "path used is correct")
	assert.Equal(t, []DatabaseEngine{
		{Engine: "mysql", Versions: []string{"8.4"}},
		{Engine: "postgresql", Versions: []string{"18"}},
	}, *engines, "Engines are correct")
}

func TestEstimatedCost(t *testing.T) {
	c := &mockClient{body: `{"response": {"billing": {
      "currency": "SEK",
      "current": {
        "price": 0,
        "discount": 0,
        "total": 0
      },
      "estimated": {
        "price": 355.51,
        "discount": 0,
        "total": 355.51
      },
      "diff": {
        "price": 355.51,
        "discount": 0,
        "total": 355.51
      }}}}`}
	d := DatabaseService{client: c}

	billing, _ := d.EstimatedCost(context.Background(), EstimatedCostParams{
		PlanKey: "plan-1core-4gib-25gib",
	})

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/estimatedcost", c.lastPath, "path used is correct")
	assert.Equal(t, "SEK", billing.Currency, "Database name is correct")
	assert.Equal(t, 355.51, billing.Estimated.Price, "Database id is correct")
	assert.Equal(t, 0, billing.Diff.Discount, "Database id is correct")
}

func TestDatabaseCreateDatabase(t *testing.T) {
	c := &mockClient{body: `{"response": {"database": {
		"id": "db-1234",
		"name": "myTestDb",
		"engine": "mysql",
		"plan": {"key": "plan-1core-4gib-25gib"},
		"databases": [{"name":"defaultdb","databaseid":"01a11fc5-6fbe-7399-9901-d4481d463827"},
		  {"name":"dbtwo","databaseid":"01a11fc5-6fbe-8888-9901-d4481d463827"}],
		"users": [{"userid": "01a11fc5-6fc2-71ce-95b5-62bd3375b936",
     "username": "dbadmin",
     "permissions": [{"databaseid": "01a11fc5-6fbe-7399-9901-d4481d463827",
       "name": "defaultdb",
       "permission": "WRITE"},
      {"databaseid": "01a11fc5-6fbe-8888-9901-d4481d463827",
       "name": "dbtwo",
       "permission": "WRITE"}]}]
	}}}`}
	d := DatabaseService{client: c}

	params := CreateInstanceDatabaseParams{
		Name:       "dbtwo",
		InstanceID: "db-1234",
	}

	database, _ := d.CreateDatabase(context.Background(), params)

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/createdatabase", c.lastPath, "path used is correct")
	assert.Equal(t, "dbtwo", (*database).Databases[1].Name, "Database name is correct")
	assert.Equal(t, "01a11fc5-6fbe-8888-9901-d4481d463827", (*database).Databases[1].DatabaseID, "Logical Database id is correct")
}

func TestDatabaseDeleteDatabase(t *testing.T) {
	c := &mockClient{}
	d := DatabaseService{client: c}

	dbId := "a11fc5-6fbe-8888-9901-d4481d463827"

	d.DeleteDatabase(context.Background(), dbId)

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/deletedatabase", c.lastPath, "path used is correct")
}

func TestDatabaseCreateUser(t *testing.T) {
	c := &mockClient{body: `{"response":
		{
		"user": {"username": "alice", "password": "SuperSecretnewRandomPassword"},
		"database": {
			"id": "db-1234",
			"name": "myTestDb",
			"engine": "mysql",
			"plan": {"key": "plan-1core-4gib-25gib"},
			"databases": [{"name":"defaultdb","databaseid":"01a11fc5-6fbe-7399-9901-d4481d463827"},
				{"name":"dbtwo","databaseid":"01a11fc5-6fbe-8888-9901-d4481d463827"}],
			"users": [
				{"userid": "01a11fc5-6fc2-71ce-95b5-62bd3375b936",
				"username": "dbadmin",
				"permissions": [{"databaseid": "01a11fc5-6fbe-7399-9901-d4481d463827",
					"name": "defaultdb",
					"permission": "WRITE"},
					{"databaseid": "a11fc5-6fbe-8888-9901-d4481d463827",
					"name": "dbtwo",
					"permission": "WRITE"}]
				},
				{"userid": "01a11fc5-6fc2-9999-95b5-62bd3375b936",
				"username": "alice",
				"permissions": []
				}
			]
	}}}`}
	d := DatabaseService{client: c}

	params := CreateDatabaseUserParams{
		Name:       "alice",
		InstanceID: "db-1234",
	}

	dbUser, database, err := d.CreateUser(context.Background(), params)

	assert.NoError(t, err)
	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/createuser", c.lastPath, "path used is correct")
	assert.Equal(t, "alice", (*database).Users[1].Name, "User name is correct")
	assert.Equal(t, "alice", dbUser.Name, "name is correct")
}

func TestDatabaseDeleteUser(t *testing.T) {
	c := &mockClient{}
	d := DatabaseService{client: c}

	userId := "a11fc5-8675-3090-d4481d463827"

	d.DeleteUser(context.Background(), userId)

	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/deleteuser", c.lastPath, "path used is correct")
}

func TestDatabaseSetUserPermissions(t *testing.T) {
	c := &mockClient{body: `{"response": {"database": {
		"id": "db-1234",
		"name": "myTestDb",
		"engine": "mysql",
		"plan": {"key": "plan-1core-4gib-25gib"},
		"databases": [{"name":"defaultdb","databaseid":"01a11fc5-6fbe-7399-9901-d4481d463827"},
		  {"name":"dbtwo","databaseid":"01a11fc5-6fbe-8888-9901-d4481d463827"}],
		"users": [
		  {"userid": "01a11fc5-6fc2-71ce-95b5-62bd3375b936",
       "username": "dbadmin",
       "permissions": [{"databaseid": "01a11fc5-6fbe-7399-9901-d4481d463827",
         "name": "defaultdb",
         "permission": "WRITE"},
        {"databaseid": "a11fc5-6fbe-8888-9901-d4481d463827",
         "name": "dbtwo",
         "permission": "WRITE"}]
		  },
		  {"userid": "01a11fc5-6fc2-9999-95b5-62bd3375b936",
       "username": "alice",
		   "permissions": [{"databaseid":"a11fc5-6fbe-8888-9901-d4481d463827",
		     "name":"dbtwo",
		     "permission":"READ"}]
		  }
		]
	}}}`}
	d := DatabaseService{client: c}

	params := updateDatabaseUserPermissionParams{
		UserID: "01a11fc5-6fc2-9999-95b5-62bd3375b936",
	}

	params.Permissions = append(params.Permissions, DatabaseUserPermission{
		DatabaseID: "a11fc5-6fbe-8888-9901-d4481d463827",
		Permission: "READ",
	})

	database, err := d.SetUserPermissions(context.Background(), params)

	assert.NoError(t, err)
	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/setuserpermissions", c.lastPath, "path used is correct")
	assert.Equal(t, "alice", (*database).Users[1].Name, "Database name is correct")
	assert.Equal(t, "READ", (*database).Users[1].Permissions[0].Permission, "Database name is correct")
	// assert.Equal(t, "READ", (*database).Users[1].Permissions, "Database name is correct")
}

func TestDatabaseResetUserPassword(t *testing.T) {
	c := &mockClient{body: `{"response": {"user":{"username":"alice","password":"SuperSecretnewRandomPassword"}}}`}
	d := DatabaseService{client: c}

	userId := "a11fc5-8675-3090-d4481d463827"

	dbUser, err := d.ResetUserPassword(context.Background(), userId)

	assert.NoError(t, err)
	assert.Equal(t, "POST", c.lastMethod, "method is used correct")
	assert.Equal(t, "database/resetuserpassword", c.lastPath, "path used is correct")
	assert.Equal(t, "alice", dbUser.Name, "name is correct")
}
