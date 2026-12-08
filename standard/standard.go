// Package standard provides pre-built iTop data model structs, typed patch
// structs, compile-time checked field descriptors, and ready-to-use
// [itop.Repository] instances for standard Combodo iTop ITSM and CMDB classes.
package standard

import "github.com/LeRoiBabar/go-itop"

// Repositories bundles typed [itop.Repository] instances for standard iTop classes.
type Repositories struct {
	Organizations        *itop.Repository[Organization]
	Persons              *itop.Repository[Person]
	Teams                *itop.Repository[Team]
	Locations            *itop.Repository[Location]
	UserRequests         *itop.Repository[UserRequest]
	Incidents            *itop.Repository[Incident]
	Changes              *itop.Repository[Change]
	FunctionalCIs        *itop.Repository[FunctionalCI]
	Servers              *itop.Repository[Server]
	VirtualMachines      *itop.Repository[VirtualMachine]
	NetworkDevices       *itop.Repository[NetworkDevice]
	ApplicationSolutions *itop.Repository[ApplicationSolution]
	Services             *itop.Repository[Service]
	ServiceSubcategories *itop.Repository[ServiceSubcategory]
}

// New initializes all standard iTop repositories backed by client.
func New(client *itop.Client) *Repositories {
	return &Repositories{
		Organizations:        itop.NewRepository[Organization](client),
		Persons:              itop.NewRepository[Person](client),
		Teams:                itop.NewRepository[Team](client),
		Locations:            itop.NewRepository[Location](client),
		UserRequests:         itop.NewRepository[UserRequest](client),
		Incidents:            itop.NewRepository[Incident](client),
		Changes:              itop.NewRepository[Change](client),
		FunctionalCIs:        itop.NewRepository[FunctionalCI](client),
		Servers:              itop.NewRepository[Server](client),
		VirtualMachines:      itop.NewRepository[VirtualMachine](client),
		NetworkDevices:       itop.NewRepository[NetworkDevice](client),
		ApplicationSolutions: itop.NewRepository[ApplicationSolution](client),
		Services:             itop.NewRepository[Service](client),
		ServiceSubcategories: itop.NewRepository[ServiceSubcategory](client),
	}
}
