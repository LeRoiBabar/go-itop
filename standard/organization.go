package standard

//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen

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
