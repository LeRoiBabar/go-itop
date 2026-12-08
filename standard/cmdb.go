package standard

//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen

// FunctionalCI represents the base iTop FunctionalCI class, useful as a polymorphic
// target when traversing relations with GetRelated.
type FunctionalCI struct {
	Name              string `json:"name,omitempty"`
	OrgID             int    `json:"org_id,omitempty"`
	OrgName           string `json:"org_name,omitempty"`
	BusinessCriticity string `json:"business_criticity,omitempty"`
	Move2Production   string `json:"move2production,omitempty"`
	Description       string `json:"description,omitempty"`
	Status            string `json:"status,omitempty"`
	FriendlyName      string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "FunctionalCI".
func (FunctionalCI) ClassName() string { return "FunctionalCI" }

// Server represents the standard iTop Server CMDB class.
type Server struct {
	Name              string `json:"name,omitempty"`
	OrgID             int    `json:"org_id,omitempty"`
	OrgName           string `json:"org_name,omitempty"`
	LocationID        int    `json:"location_id,omitempty"`
	Status            string `json:"status,omitempty"`
	BusinessCriticity string `json:"business_criticity,omitempty"`
	BrandID           int    `json:"brand_id,omitempty"`
	ModelID           int    `json:"model_id,omitempty"`
	OSFamilyID        int    `json:"osfamily_id,omitempty"`
	OSVersionID       int    `json:"osversion_id,omitempty"`
	CPU               string `json:"cpu,omitempty"`
	RAM               string `json:"ram,omitempty"`
	SerialNumber      string `json:"serialnumber,omitempty"`
	AssetNumber       string `json:"asset_number,omitempty"`
	ManagementIP      string `json:"managementip,omitempty"`
	Description       string `json:"description,omitempty"`
	FriendlyName      string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Server".
func (Server) ClassName() string { return "Server" }

// VirtualMachine represents the standard iTop VirtualMachine CMDB class.
type VirtualMachine struct {
	Name              string `json:"name,omitempty"`
	OrgID             int    `json:"org_id,omitempty"`
	OrgName           string `json:"org_name,omitempty"`
	Status            string `json:"status,omitempty"`
	BusinessCriticity string `json:"business_criticity,omitempty"`
	VirtualHostID     int    `json:"virtualhost_id,omitempty"`
	OSFamilyID        int    `json:"osfamily_id,omitempty"`
	OSVersionID       int    `json:"osversion_id,omitempty"`
	CPU               string `json:"cpu,omitempty"`
	RAM               string `json:"ram,omitempty"`
	ManagementIP      string `json:"managementip,omitempty"`
	Description       string `json:"description,omitempty"`
	FriendlyName      string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "VirtualMachine".
func (VirtualMachine) ClassName() string { return "VirtualMachine" }

// NetworkDevice represents the standard iTop NetworkDevice CMDB class.
type NetworkDevice struct {
	Name                string `json:"name,omitempty"`
	OrgID               int    `json:"org_id,omitempty"`
	OrgName             string `json:"org_name,omitempty"`
	LocationID          int    `json:"location_id,omitempty"`
	Status              string `json:"status,omitempty"`
	BusinessCriticity   string `json:"business_criticity,omitempty"`
	NetworkDeviceTypeID int    `json:"networkdevicetype_id,omitempty"`
	BrandID             int    `json:"brand_id,omitempty"`
	ModelID             int    `json:"model_id,omitempty"`
	ManagementIP        string `json:"managementip,omitempty"`
	SerialNumber        string `json:"serialnumber,omitempty"`
	AssetNumber         string `json:"asset_number,omitempty"`
	Description         string `json:"description,omitempty"`
	FriendlyName        string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "NetworkDevice".
func (NetworkDevice) ClassName() string { return "NetworkDevice" }

// ApplicationSolution represents the standard iTop ApplicationSolution CMDB class.
type ApplicationSolution struct {
	Name              string `json:"name,omitempty"`
	OrgID             int    `json:"org_id,omitempty"`
	OrgName           string `json:"org_name,omitempty"`
	Status            string `json:"status,omitempty"`
	BusinessCriticity string `json:"business_criticity,omitempty"`
	Description       string `json:"description,omitempty"`
	FriendlyName      string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "ApplicationSolution".
func (ApplicationSolution) ClassName() string { return "ApplicationSolution" }

// Service represents the standard iTop Service class.
type Service struct {
	Name            string `json:"name,omitempty"`
	OrgID           int    `json:"org_id,omitempty"`
	OrgName         string `json:"org_name,omitempty"`
	ServiceFamilyID int    `json:"servicefamily_id,omitempty"`
	Description     string `json:"description,omitempty"`
	Status          string `json:"status,omitempty"`
	FriendlyName    string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Service".
func (Service) ClassName() string { return "Service" }

// ServiceSubcategory represents the standard iTop ServiceSubcategory class.
type ServiceSubcategory struct {
	Name         string `json:"name,omitempty"`
	ServiceID    int    `json:"service_id,omitempty"`
	ServiceName  string `json:"service_name,omitempty"`
	RequestType  string `json:"request_type,omitempty"`
	Description  string `json:"description,omitempty"`
	Status       string `json:"status,omitempty"`
	FriendlyName string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "ServiceSubcategory".
func (ServiceSubcategory) ClassName() string { return "ServiceSubcategory" }
