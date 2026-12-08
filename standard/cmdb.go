package standard

import "github.com/LeRoiBabar/go-itop"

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

// FunctionalCIPatch defines optional pointer fields for partial FunctionalCI updates.
type FunctionalCIPatch struct {
	Name              *string `json:"name,omitempty"`
	OrgID             *int    `json:"org_id,omitempty"`
	BusinessCriticity *string `json:"business_criticity,omitempty"`
	Description       *string `json:"description,omitempty"`
	Status            *string `json:"status,omitempty"`
}

// FunctionalCIFields provides compile-time checked field descriptors for FunctionalCI.
var FunctionalCIFields = struct {
	Name              itop.Field[FunctionalCI, string]
	OrgID             itop.Field[FunctionalCI, int]
	OrgName           itop.Field[FunctionalCI, string]
	BusinessCriticity itop.Field[FunctionalCI, string]
	Move2Production   itop.Field[FunctionalCI, string]
	Description       itop.Field[FunctionalCI, string]
	Status            itop.Field[FunctionalCI, string]
	FriendlyName      itop.Field[FunctionalCI, string]
}{
	Name:              itop.NewField[FunctionalCI, string]("name"),
	OrgID:             itop.NewField[FunctionalCI, int]("org_id"),
	OrgName:           itop.NewField[FunctionalCI, string]("org_name"),
	BusinessCriticity: itop.NewField[FunctionalCI, string]("business_criticity"),
	Move2Production:   itop.NewField[FunctionalCI, string]("move2production"),
	Description:       itop.NewField[FunctionalCI, string]("description"),
	Status:            itop.NewField[FunctionalCI, string]("status"),
	FriendlyName:      itop.NewField[FunctionalCI, string]("friendlyname"),
}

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

// ServerPatch defines optional pointer fields for partial Server updates.
type ServerPatch struct {
	Name              *string `json:"name,omitempty"`
	OrgID             *int    `json:"org_id,omitempty"`
	LocationID        *int    `json:"location_id,omitempty"`
	Status            *string `json:"status,omitempty"`
	BusinessCriticity *string `json:"business_criticity,omitempty"`
	OSFamilyID        *int    `json:"osfamily_id,omitempty"`
	OSVersionID       *int    `json:"osversion_id,omitempty"`
	CPU               *string `json:"cpu,omitempty"`
	RAM               *string `json:"ram,omitempty"`
	ManagementIP      *string `json:"managementip,omitempty"`
	Description       *string `json:"description,omitempty"`
}

// ServerFields provides compile-time checked field descriptors for Server.
var ServerFields = struct {
	Name              itop.Field[Server, string]
	OrgID             itop.Field[Server, int]
	OrgName           itop.Field[Server, string]
	LocationID        itop.Field[Server, int]
	Status            itop.Field[Server, string]
	BusinessCriticity itop.Field[Server, string]
	BrandID           itop.Field[Server, int]
	ModelID           itop.Field[Server, int]
	OSFamilyID        itop.Field[Server, int]
	OSVersionID       itop.Field[Server, int]
	CPU               itop.Field[Server, string]
	RAM               itop.Field[Server, string]
	SerialNumber      itop.Field[Server, string]
	AssetNumber       itop.Field[Server, string]
	ManagementIP      itop.Field[Server, string]
	Description       itop.Field[Server, string]
	FriendlyName      itop.Field[Server, string]
}{
	Name:              itop.NewField[Server, string]("name"),
	OrgID:             itop.NewField[Server, int]("org_id"),
	OrgName:           itop.NewField[Server, string]("org_name"),
	LocationID:        itop.NewField[Server, int]("location_id"),
	Status:            itop.NewField[Server, string]("status"),
	BusinessCriticity: itop.NewField[Server, string]("business_criticity"),
	BrandID:           itop.NewField[Server, int]("brand_id"),
	ModelID:           itop.NewField[Server, int]("model_id"),
	OSFamilyID:        itop.NewField[Server, int]("osfamily_id"),
	OSVersionID:       itop.NewField[Server, int]("osversion_id"),
	CPU:               itop.NewField[Server, string]("cpu"),
	RAM:               itop.NewField[Server, string]("ram"),
	SerialNumber:      itop.NewField[Server, string]("serialnumber"),
	AssetNumber:       itop.NewField[Server, string]("asset_number"),
	ManagementIP:      itop.NewField[Server, string]("managementip"),
	Description:       itop.NewField[Server, string]("description"),
	FriendlyName:      itop.NewField[Server, string]("friendlyname"),
}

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

// VirtualMachinePatch defines optional pointer fields for partial VirtualMachine updates.
type VirtualMachinePatch struct {
	Name              *string `json:"name,omitempty"`
	OrgID             *int    `json:"org_id,omitempty"`
	Status            *string `json:"status,omitempty"`
	BusinessCriticity *string `json:"business_criticity,omitempty"`
	VirtualHostID     *int    `json:"virtualhost_id,omitempty"`
	OSFamilyID        *int    `json:"osfamily_id,omitempty"`
	OSVersionID       *int    `json:"osversion_id,omitempty"`
	CPU               *string `json:"cpu,omitempty"`
	RAM               *string `json:"ram,omitempty"`
	ManagementIP      *string `json:"managementip,omitempty"`
	Description       *string `json:"description,omitempty"`
}

// VirtualMachineFields provides compile-time checked field descriptors for VirtualMachine.
var VirtualMachineFields = struct {
	Name              itop.Field[VirtualMachine, string]
	OrgID             itop.Field[VirtualMachine, int]
	OrgName           itop.Field[VirtualMachine, string]
	Status            itop.Field[VirtualMachine, string]
	BusinessCriticity itop.Field[VirtualMachine, string]
	VirtualHostID     itop.Field[VirtualMachine, int]
	OSFamilyID        itop.Field[VirtualMachine, int]
	OSVersionID       itop.Field[VirtualMachine, int]
	CPU               itop.Field[VirtualMachine, string]
	RAM               itop.Field[VirtualMachine, string]
	ManagementIP      itop.Field[VirtualMachine, string]
	Description       itop.Field[VirtualMachine, string]
	FriendlyName      itop.Field[VirtualMachine, string]
}{
	Name:              itop.NewField[VirtualMachine, string]("name"),
	OrgID:             itop.NewField[VirtualMachine, int]("org_id"),
	OrgName:           itop.NewField[VirtualMachine, string]("org_name"),
	Status:            itop.NewField[VirtualMachine, string]("status"),
	BusinessCriticity: itop.NewField[VirtualMachine, string]("business_criticity"),
	VirtualHostID:     itop.NewField[VirtualMachine, int]("virtualhost_id"),
	OSFamilyID:        itop.NewField[VirtualMachine, int]("osfamily_id"),
	OSVersionID:       itop.NewField[VirtualMachine, int]("osversion_id"),
	CPU:               itop.NewField[VirtualMachine, string]("cpu"),
	RAM:               itop.NewField[VirtualMachine, string]("ram"),
	ManagementIP:      itop.NewField[VirtualMachine, string]("managementip"),
	Description:       itop.NewField[VirtualMachine, string]("description"),
	FriendlyName:      itop.NewField[VirtualMachine, string]("friendlyname"),
}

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

// NetworkDevicePatch defines optional pointer fields for partial NetworkDevice updates.
type NetworkDevicePatch struct {
	Name                *string `json:"name,omitempty"`
	OrgID               *int    `json:"org_id,omitempty"`
	LocationID          *int    `json:"location_id,omitempty"`
	Status              *string `json:"status,omitempty"`
	BusinessCriticity   *string `json:"business_criticity,omitempty"`
	NetworkDeviceTypeID *int    `json:"networkdevicetype_id,omitempty"`
	ManagementIP        *string `json:"managementip,omitempty"`
	Description         *string `json:"description,omitempty"`
}

// NetworkDeviceFields provides compile-time checked field descriptors for NetworkDevice.
var NetworkDeviceFields = struct {
	Name                itop.Field[NetworkDevice, string]
	OrgID               itop.Field[NetworkDevice, int]
	OrgName             itop.Field[NetworkDevice, string]
	LocationID          itop.Field[NetworkDevice, int]
	Status              itop.Field[NetworkDevice, string]
	BusinessCriticity   itop.Field[NetworkDevice, string]
	NetworkDeviceTypeID itop.Field[NetworkDevice, int]
	BrandID             itop.Field[NetworkDevice, int]
	ModelID             itop.Field[NetworkDevice, int]
	ManagementIP        itop.Field[NetworkDevice, string]
	SerialNumber        itop.Field[NetworkDevice, string]
	AssetNumber         itop.Field[NetworkDevice, string]
	Description         itop.Field[NetworkDevice, string]
	FriendlyName        itop.Field[NetworkDevice, string]
}{
	Name:                itop.NewField[NetworkDevice, string]("name"),
	OrgID:               itop.NewField[NetworkDevice, int]("org_id"),
	OrgName:             itop.NewField[NetworkDevice, string]("org_name"),
	LocationID:          itop.NewField[NetworkDevice, int]("location_id"),
	Status:              itop.NewField[NetworkDevice, string]("status"),
	BusinessCriticity:   itop.NewField[NetworkDevice, string]("business_criticity"),
	NetworkDeviceTypeID: itop.NewField[NetworkDevice, int]("networkdevicetype_id"),
	BrandID:             itop.NewField[NetworkDevice, int]("brand_id"),
	ModelID:             itop.NewField[NetworkDevice, int]("model_id"),
	ManagementIP:        itop.NewField[NetworkDevice, string]("managementip"),
	SerialNumber:        itop.NewField[NetworkDevice, string]("serialnumber"),
	AssetNumber:         itop.NewField[NetworkDevice, string]("asset_number"),
	Description:         itop.NewField[NetworkDevice, string]("description"),
	FriendlyName:        itop.NewField[NetworkDevice, string]("friendlyname"),
}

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

// ApplicationSolutionPatch defines optional pointer fields for partial ApplicationSolution updates.
type ApplicationSolutionPatch struct {
	Name              *string `json:"name,omitempty"`
	OrgID             *int    `json:"org_id,omitempty"`
	Status            *string `json:"status,omitempty"`
	BusinessCriticity *string `json:"business_criticity,omitempty"`
	Description       *string `json:"description,omitempty"`
}

// ApplicationSolutionFields provides compile-time checked field descriptors for ApplicationSolution.
var ApplicationSolutionFields = struct {
	Name              itop.Field[ApplicationSolution, string]
	OrgID             itop.Field[ApplicationSolution, int]
	OrgName           itop.Field[ApplicationSolution, string]
	Status            itop.Field[ApplicationSolution, string]
	BusinessCriticity itop.Field[ApplicationSolution, string]
	Description       itop.Field[ApplicationSolution, string]
	FriendlyName      itop.Field[ApplicationSolution, string]
}{
	Name:              itop.NewField[ApplicationSolution, string]("name"),
	OrgID:             itop.NewField[ApplicationSolution, int]("org_id"),
	OrgName:           itop.NewField[ApplicationSolution, string]("org_name"),
	Status:            itop.NewField[ApplicationSolution, string]("status"),
	BusinessCriticity: itop.NewField[ApplicationSolution, string]("business_criticity"),
	Description:       itop.NewField[ApplicationSolution, string]("description"),
	FriendlyName:      itop.NewField[ApplicationSolution, string]("friendlyname"),
}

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

// ServicePatch defines optional pointer fields for partial Service updates.
type ServicePatch struct {
	Name            *string `json:"name,omitempty"`
	OrgID           *int    `json:"org_id,omitempty"`
	ServiceFamilyID *int    `json:"servicefamily_id,omitempty"`
	Description     *string `json:"description,omitempty"`
	Status          *string `json:"status,omitempty"`
}

// ServiceFields provides compile-time checked field descriptors for Service.
var ServiceFields = struct {
	Name            itop.Field[Service, string]
	OrgID           itop.Field[Service, int]
	OrgName         itop.Field[Service, string]
	ServiceFamilyID itop.Field[Service, int]
	Description     itop.Field[Service, string]
	Status          itop.Field[Service, string]
	FriendlyName    itop.Field[Service, string]
}{
	Name:            itop.NewField[Service, string]("name"),
	OrgID:           itop.NewField[Service, int]("org_id"),
	OrgName:         itop.NewField[Service, string]("org_name"),
	ServiceFamilyID: itop.NewField[Service, int]("servicefamily_id"),
	Description:     itop.NewField[Service, string]("description"),
	Status:          itop.NewField[Service, string]("status"),
	FriendlyName:    itop.NewField[Service, string]("friendlyname"),
}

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

// ServiceSubcategoryPatch defines optional pointer fields for partial ServiceSubcategory updates.
type ServiceSubcategoryPatch struct {
	Name        *string `json:"name,omitempty"`
	ServiceID   *int    `json:"service_id,omitempty"`
	RequestType *string `json:"request_type,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// ServiceSubcategoryFields provides compile-time checked field descriptors for ServiceSubcategory.
var ServiceSubcategoryFields = struct {
	Name         itop.Field[ServiceSubcategory, string]
	ServiceID    itop.Field[ServiceSubcategory, int]
	ServiceName  itop.Field[ServiceSubcategory, string]
	RequestType  itop.Field[ServiceSubcategory, string]
	Description  itop.Field[ServiceSubcategory, string]
	Status       itop.Field[ServiceSubcategory, string]
	FriendlyName itop.Field[ServiceSubcategory, string]
}{
	Name:         itop.NewField[ServiceSubcategory, string]("name"),
	ServiceID:    itop.NewField[ServiceSubcategory, int]("service_id"),
	ServiceName:  itop.NewField[ServiceSubcategory, string]("service_name"),
	RequestType:  itop.NewField[ServiceSubcategory, string]("request_type"),
	Description:  itop.NewField[ServiceSubcategory, string]("description"),
	Status:       itop.NewField[ServiceSubcategory, string]("status"),
	FriendlyName: itop.NewField[ServiceSubcategory, string]("friendlyname"),
}
