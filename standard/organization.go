package standard

import "github.com/LeRoiBabar/go-itop"

// Organization represents the standard iTop Organization class.
type Organization struct {
	Name            string `json:"name,omitempty"`
	Code            string `json:"code,omitempty"`
	Status          string `json:"status,omitempty"`
	ParentID        int    `json:"parent_id,omitempty"`
	ParentName      string `json:"parent_name,omitempty"`
	DeliveryModelID int    `json:"deliverymodel_id,omitempty"`
	FriendlyName    string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Organization".
func (Organization) ClassName() string { return "Organization" }

// OrganizationPatch defines optional pointer fields for partial Organization updates.
type OrganizationPatch struct {
	Name            *string `json:"name,omitempty"`
	Code            *string `json:"code,omitempty"`
	Status          *string `json:"status,omitempty"`
	ParentID        *int    `json:"parent_id,omitempty"`
	DeliveryModelID *int    `json:"deliverymodel_id,omitempty"`
}

// OrganizationFields provides compile-time checked field descriptors for Organization.
var OrganizationFields = struct {
	Name            itop.Field[Organization, string]
	Code            itop.Field[Organization, string]
	Status          itop.Field[Organization, string]
	ParentID        itop.Field[Organization, int]
	ParentName      itop.Field[Organization, string]
	DeliveryModelID itop.Field[Organization, int]
	FriendlyName    itop.Field[Organization, string]
}{
	Name:            itop.NewField[Organization, string]("name"),
	Code:            itop.NewField[Organization, string]("code"),
	Status:          itop.NewField[Organization, string]("status"),
	ParentID:        itop.NewField[Organization, int]("parent_id"),
	ParentName:      itop.NewField[Organization, string]("parent_name"),
	DeliveryModelID: itop.NewField[Organization, int]("deliverymodel_id"),
	FriendlyName:    itop.NewField[Organization, string]("friendlyname"),
}

// Person represents the standard iTop Person class.
type Person struct {
	Name           string `json:"name,omitempty"`
	FirstName      string `json:"first_name,omitempty"`
	OrgID          int    `json:"org_id,omitempty"`
	OrgName        string `json:"org_name,omitempty"`
	Email          string `json:"email,omitempty"`
	Phone          string `json:"phone,omitempty"`
	MobilePhone    string `json:"mobile_phone,omitempty"`
	LocationID     int    `json:"location_id,omitempty"`
	Function       string `json:"function,omitempty"`
	ManagerID      int    `json:"manager_id,omitempty"`
	EmployeeNumber string `json:"employee_number,omitempty"`
	Status         string `json:"status,omitempty"`
	FriendlyName   string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Person".
func (Person) ClassName() string { return "Person" }

// PersonPatch defines optional pointer fields for partial Person updates.
type PersonPatch struct {
	Name           *string `json:"name,omitempty"`
	FirstName      *string `json:"first_name,omitempty"`
	OrgID          *int    `json:"org_id,omitempty"`
	Email          *string `json:"email,omitempty"`
	Phone          *string `json:"phone,omitempty"`
	MobilePhone    *string `json:"mobile_phone,omitempty"`
	LocationID     *int    `json:"location_id,omitempty"`
	Function       *string `json:"function,omitempty"`
	ManagerID      *int    `json:"manager_id,omitempty"`
	EmployeeNumber *string `json:"employee_number,omitempty"`
	Status         *string `json:"status,omitempty"`
}

// PersonFields provides compile-time checked field descriptors for Person.
var PersonFields = struct {
	Name           itop.Field[Person, string]
	FirstName      itop.Field[Person, string]
	OrgID          itop.Field[Person, int]
	OrgName        itop.Field[Person, string]
	Email          itop.Field[Person, string]
	Phone          itop.Field[Person, string]
	MobilePhone    itop.Field[Person, string]
	LocationID     itop.Field[Person, int]
	Function       itop.Field[Person, string]
	ManagerID      itop.Field[Person, int]
	EmployeeNumber itop.Field[Person, string]
	Status         itop.Field[Person, string]
	FriendlyName   itop.Field[Person, string]
}{
	Name:           itop.NewField[Person, string]("name"),
	FirstName:      itop.NewField[Person, string]("first_name"),
	OrgID:          itop.NewField[Person, int]("org_id"),
	OrgName:        itop.NewField[Person, string]("org_name"),
	Email:          itop.NewField[Person, string]("email"),
	Phone:          itop.NewField[Person, string]("phone"),
	MobilePhone:    itop.NewField[Person, string]("mobile_phone"),
	LocationID:     itop.NewField[Person, int]("location_id"),
	Function:       itop.NewField[Person, string]("function"),
	ManagerID:      itop.NewField[Person, int]("manager_id"),
	EmployeeNumber: itop.NewField[Person, string]("employee_number"),
	Status:         itop.NewField[Person, string]("status"),
	FriendlyName:   itop.NewField[Person, string]("friendlyname"),
}

// Team represents the standard iTop Team class.
type Team struct {
	Name         string `json:"name,omitempty"`
	OrgID        int    `json:"org_id,omitempty"`
	OrgName      string `json:"org_name,omitempty"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Status       string `json:"status,omitempty"`
	FriendlyName string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Team".
func (Team) ClassName() string { return "Team" }

// TeamPatch defines optional pointer fields for partial Team updates.
type TeamPatch struct {
	Name   *string `json:"name,omitempty"`
	OrgID  *int    `json:"org_id,omitempty"`
	Email  *string `json:"email,omitempty"`
	Phone  *string `json:"phone,omitempty"`
	Status *string `json:"status,omitempty"`
}

// TeamFields provides compile-time checked field descriptors for Team.
var TeamFields = struct {
	Name         itop.Field[Team, string]
	OrgID        itop.Field[Team, int]
	OrgName      itop.Field[Team, string]
	Email        itop.Field[Team, string]
	Phone        itop.Field[Team, string]
	Status       itop.Field[Team, string]
	FriendlyName itop.Field[Team, string]
}{
	Name:         itop.NewField[Team, string]("name"),
	OrgID:        itop.NewField[Team, int]("org_id"),
	OrgName:      itop.NewField[Team, string]("org_name"),
	Email:        itop.NewField[Team, string]("email"),
	Phone:        itop.NewField[Team, string]("phone"),
	Status:       itop.NewField[Team, string]("status"),
	FriendlyName: itop.NewField[Team, string]("friendlyname"),
}

// Location represents the standard iTop Location class.
type Location struct {
	Name         string `json:"name,omitempty"`
	OrgID        int    `json:"org_id,omitempty"`
	OrgName      string `json:"org_name,omitempty"`
	Status       string `json:"status,omitempty"`
	Address      string `json:"address,omitempty"`
	PostalCode   string `json:"postal_code,omitempty"`
	City         string `json:"city,omitempty"`
	Country      string `json:"country,omitempty"`
	FriendlyName string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Location".
func (Location) ClassName() string { return "Location" }

// LocationPatch defines optional pointer fields for partial Location updates.
type LocationPatch struct {
	Name       *string `json:"name,omitempty"`
	OrgID      *int    `json:"org_id,omitempty"`
	Status     *string `json:"status,omitempty"`
	Address    *string `json:"address,omitempty"`
	PostalCode *string `json:"postal_code,omitempty"`
	City       *string `json:"city,omitempty"`
	Country    *string `json:"country,omitempty"`
}

// LocationFields provides compile-time checked field descriptors for Location.
var LocationFields = struct {
	Name         itop.Field[Location, string]
	OrgID        itop.Field[Location, int]
	OrgName      itop.Field[Location, string]
	Status       itop.Field[Location, string]
	Address      itop.Field[Location, string]
	PostalCode   itop.Field[Location, string]
	City         itop.Field[Location, string]
	Country      itop.Field[Location, string]
	FriendlyName itop.Field[Location, string]
}{
	Name:         itop.NewField[Location, string]("name"),
	OrgID:        itop.NewField[Location, int]("org_id"),
	OrgName:      itop.NewField[Location, string]("org_name"),
	Status:       itop.NewField[Location, string]("status"),
	Address:      itop.NewField[Location, string]("address"),
	PostalCode:   itop.NewField[Location, string]("postal_code"),
	City:         itop.NewField[Location, string]("city"),
	Country:      itop.NewField[Location, string]("country"),
	FriendlyName: itop.NewField[Location, string]("friendlyname"),
}
