package glesys

import (
	"context"
	"fmt"
)

// DatabaseService provides functions to interact with Databases
type DatabaseService struct {
	client clientInterface
} // Database represents a Database
type Database struct {
	DataCenterKey string `json:"datacenterkey"`
	ID            string `json:"id"`
	Name          string `json:"name"`
	Engine        string `json:"engine"`
	EngineVersion string `json:"engineversion"`
}

// DatabaseDetails represents the detailed version of a database
type DatabaseDetails struct {
	DataCenterKey     string             `json:"datacenterkey"`
	ID                string             `json:"id"`
	Name              string             `json:"name"`
	Databases         []InstanceDatabase `json:"databases,omitempty"`
	Users             []DatabaseUser     `json:"users,omitempty"`
	Engine            string             `json:"engine"`
	EngineVersion     string             `json:"engineversion"`
	Fqdn              string             `json:"fqdn"`
	Status            string             `json:"status"`
	Allowlist         []string           `json:"allowlist"`
	Plan              DatabasePlan       `json:"plan"`
	MaintenanceWindow struct {
		WeekDay           string `json:"weekday"`
		StartTime         string `json:"starttime"`
		DurationInMinutes int    `json:"durationinminutes"`
	} `json:"maintenancewindow"`
}

type DatabasePlan struct {
	Key          string `json:"key"`
	CPUCores     int    `json:"cpucores"`
	MemoryInGib  int    `json:"memoryingib"`
	StorageInGib int    `json:"storageingib"`
}

// DatabaseEngine is an engine with the versions that can be used to create a database
type DatabaseEngine struct {
	Engine   string   `json:"engine"`
	Versions []string `json:"versions"`
}

type Billing struct {
	Currency string `json:"currency"`
	Current  struct {
		Price    float64 `json:"price"`
		Discount int     `json:"discount"`
		Total    float64 `json:"total"`
	} `json:"current"`
	Estimated struct {
		Price    float64 `json:"price"`
		Discount int     `json:"discount"`
		Total    float64 `json:"total"`
	} `json:"estimated"`
	Diff struct {
		Price    float64 `json:"price"`
		Discount int     `json:"discount"`
		Total    float64 `json:"total"`
	} `json:"diff"`
}

// CreateDatabaseParams is used when creating a new database.
// Use ListEngines to get the valid values for Engine and EngineVersion.
type CreateDatabaseParams struct {
	PlanKey       string   `json:"plankey"`
	Engine        string   `json:"engine"`
	EngineVersion string   `json:"engineversion"`
	DataCenterKey string   `json:"datacenterkey"`
	Name          string   `json:"name"`
	AllowList     []string `json:"allowlist,omitempty"`
}

// UpdateAllowlistParams is used to update the allowlist for a database instance
type UpdateAllowlistParams struct {
	ID        string   `json:"id"`
	AllowList []string `json:"allowlist"`
}

// ConnectionDetails returns the connection string
type ConnectionDetails struct {
	ConnectionString string `json:"connectionstring"`
}

type EstimatedCostParams struct {
	ID      string `json:"databaseid,omitempty"`
	PlanKey string `json:"plankey"`
}

type InstanceDatabase struct {
	DatabaseID string `json:"databaseid"`
	Name       string `json:"name"`
}

type CreateInstanceDatabaseParams struct {
	Name       string `json:"name"`
	InstanceID string `json:"instanceid"`
}

type DatabaseUser struct {
	Name        string                   `json:"username"`
	Password    string                   `json:"password,omitempty"`
	UserID      string                   `json:"userid,omitempty"`
	Permissions []DatabaseUserPermission `json:"permissions,omitempty"`
}

type CreateDatabaseUserParams struct {
	Name       string `json:"username"`
	InstanceID string `json:"instanceid"`
}

type DatabaseUserPermission struct {
	Name       string `json:"name,omitempty"`
	DatabaseID string `json:"databaseid"`
	Permission string `json:"permission"`
}

// UpdateDatabaseUserPermissionParams is used when setting permissions for a database user
type UpdateDatabaseUserPermissionParams struct {
	UserID      string                   `json:"userid"`
	Permissions []DatabaseUserPermission `json:"permissions"`
}

// Create Creates a database
func (db *DatabaseService) Create(context context.Context, params CreateDatabaseParams) (*DatabaseDetails, error) {
	data := struct {
		Response struct {
			Database DatabaseDetails
		}
	}{}
	err := db.client.post(context, "database/create", &data, params)
	return &data.Response.Database, err
}

// Delete a database
func (db *DatabaseService) Delete(context context.Context, databaseID string) error {
	return db.client.post(context, "database/delete", nil, struct {
		ID string `json:"id"`
	}{databaseID})
}

// UpdateAllowlist Update the allow list for a database instance
func (db *DatabaseService) UpdateAllowlist(context context.Context, params UpdateAllowlistParams) (*DatabaseDetails, error) {
	data := struct {
		Response struct {
			Database DatabaseDetails
		}
	}{}
	err := db.client.post(context, "database/updateallowlist", &data, params)
	return &data.Response.Database, err
}

// List returns a list of databases
func (db *DatabaseService) List(context context.Context) (*[]Database, error) {
	data := struct {
		Response struct {
			Databases []Database
		}
	}{}
	err := db.client.get(context, "database/list", &data)
	return &data.Response.Databases, err
}

// Details returns detailed information about one database
func (db *DatabaseService) Details(context context.Context, databaseID string) (*DatabaseDetails, error) {
	data := struct {
		Response struct {
			Database DatabaseDetails
		}
	}{}
	err := db.client.get(context, fmt.Sprintf("database/details/id/%s", databaseID), &data)
	return &data.Response.Database, err
}

// ConnectionString Get the connection string for a database instance.
func (db *DatabaseService) ConnectionString(context context.Context, databaseID string) (*ConnectionDetails, error) {
	data := struct {
		Response struct {
			ConnectionDetails ConnectionDetails
		}
	}{}
	err := db.client.get(context, fmt.Sprintf("database/connectiondetails/id/%s", databaseID), &data)
	return &data.Response.ConnectionDetails, err
}

// ListPlans Get a list of available databases plans.
func (db *DatabaseService) ListPlans(context context.Context) (*[]DatabasePlan, error) {
	data := struct {
		Response struct {
			Plans []DatabasePlan
		}
	}{}
	err := db.client.get(context, "database/listplans", &data)
	return &data.Response.Plans, err
}

// ListEngines Get a list of database engines and the versions that can be used to create a database.
func (db *DatabaseService) ListEngines(context context.Context) (*[]DatabaseEngine, error) {
	data := struct {
		Response struct {
			Engines []DatabaseEngine
		}
	}{}
	err := db.client.get(context, "database/listengines", &data)
	return &data.Response.Engines, err
}

// EstimatedCost Estimate cost for a database instance, new or existing.
func (db *DatabaseService) EstimatedCost(context context.Context, params EstimatedCostParams) (*Billing, error) {
	data := struct {
		Response struct {
			Billing Billing
		}
	}{}
	err := db.client.post(context, "database/estimatedcost", &data, params)
	return &data.Response.Billing, err
}

// CreateDatabase Create a new database in the DBaaS instance
func (db *DatabaseService) CreateDatabase(context context.Context, params CreateInstanceDatabaseParams) (*DatabaseDetails, error) {
	data := struct {
		Response struct {
			Database DatabaseDetails
		}
	}{}
	err := db.client.post(context, "database/createdatabase", &data, params)
	return &data.Response.Database, err
}

// Delete a DBaaS database with id `databaseID`
func (db *DatabaseService) DeleteDatabase(context context.Context, databaseID string) error {
	return db.client.post(context, "database/deletedatabase", nil, struct {
		DatabaseID string `json:"databaseid"`
	}{databaseID})
}

// SetUserPermissions Update the DBaaS user permission set
func (db *DatabaseService) SetUserPermissions(context context.Context, params UpdateDatabaseUserPermissionParams) (*DatabaseDetails, error) {
	data := struct {
		Response struct {
			Database DatabaseDetails
		}
	}{}
	err := db.client.post(context, "database/setuserpermissions", &data, params)
	return &data.Response.Database, err
}

// CreateDatabaseUser Create a new user for DBaaS instance `instanceID`, return DatabaseUser and DatabaseDetails
func (db *DatabaseService) CreateUser(context context.Context, params CreateDatabaseUserParams) (*DatabaseUser, *DatabaseDetails, error) {
	data := struct {
		Response struct {
			User     DatabaseUser
			Database DatabaseDetails
		}
	}{}
	err := db.client.post(context, "database/createuser", &data, params)
	return &data.Response.User, &data.Response.Database, err
}

// DeleteUser removes user from DBaaS instance
func (db *DatabaseService) DeleteUser(context context.Context, userID string) error {
	return db.client.post(context, "database/deleteuser", nil, struct {
		UserID string `json:"userid"`
	}{userID})
}

// ResetDatabaseUserPassword Return a new database user password
func (db *DatabaseService) ResetUserPassword(context context.Context, userID string) (*DatabaseUser, error) {
	data := struct {
		Response struct {
			User DatabaseUser
		}
	}{}
	err := db.client.post(context, "database/resetuserpassword", &data, struct {
		UserID string `json:"userid"`
	}{userID})
	return &data.Response.User, err
}
