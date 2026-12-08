package standard

import "github.com/LeRoiBabar/go-itop"

// Common iTop Ticket lifecycle stimuli.
const (
	StimulusAssign  = "ev_assign"
	StimulusPending = "ev_pending"
	StimulusResolve = "ev_resolve"
	StimulusClose   = "ev_close"
	StimulusReopen  = "ev_reopen"
)

// UserRequest represents the standard iTop UserRequest class.
type UserRequest struct {
	Ref                  string `json:"ref,omitempty"`
	OrgID                int    `json:"org_id,omitempty"`
	OrgName              string `json:"org_name,omitempty"`
	CallerID             int    `json:"caller_id,omitempty"`
	CallerFriendlyName   string `json:"caller_id_friendlyname,omitempty"`
	TeamID               int    `json:"team_id,omitempty"`
	TeamName             string `json:"team_name,omitempty"`
	AgentID              int    `json:"agent_id,omitempty"`
	AgentName            string `json:"agent_name,omitempty"`
	Title                string `json:"title,omitempty"`
	Description          string `json:"description,omitempty"`
	Status               string `json:"status,omitempty"`
	Origin               string `json:"origin,omitempty"`
	Urgency              string `json:"urgency,omitempty"`
	Impact               string `json:"impact,omitempty"`
	Priority             string `json:"priority,omitempty"`
	ServiceID            int    `json:"service_id,omitempty"`
	ServiceName          string `json:"service_name,omitempty"`
	ServiceSubcategoryID int    `json:"servicesubcategory_id,omitempty"`
	RequestType          string `json:"request_type,omitempty"`
	StartDate            string `json:"start_date,omitempty"`
	LastUpdate           string `json:"last_update,omitempty"`
	AssignmentDate       string `json:"assignment_date,omitempty"`
	ResolutionDate       string `json:"resolution_date,omitempty"`
	CloseDate            string `json:"close_date,omitempty"`
	Solution             string `json:"solution,omitempty"`
	ResolutionCode       string `json:"resolution_code,omitempty"`
	FriendlyName         string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "UserRequest".
func (UserRequest) ClassName() string { return "UserRequest" }

// UserRequestPatch defines optional pointer fields for partial UserRequest updates.
type UserRequestPatch struct {
	OrgID                *int    `json:"org_id,omitempty"`
	CallerID             *int    `json:"caller_id,omitempty"`
	TeamID               *int    `json:"team_id,omitempty"`
	AgentID              *int    `json:"agent_id,omitempty"`
	Title                *string `json:"title,omitempty"`
	Description          *string `json:"description,omitempty"`
	Origin               *string `json:"origin,omitempty"`
	Urgency              *string `json:"urgency,omitempty"`
	Impact               *string `json:"impact,omitempty"`
	ServiceID            *int    `json:"service_id,omitempty"`
	ServiceSubcategoryID *int    `json:"servicesubcategory_id,omitempty"`
	RequestType          *string `json:"request_type,omitempty"`
	Solution             *string `json:"solution,omitempty"`
	ResolutionCode       *string `json:"resolution_code,omitempty"`
}

// UserRequestFields provides compile-time checked field descriptors for UserRequest.
var UserRequestFields = struct {
	Ref                  itop.Field[UserRequest, string]
	OrgID                itop.Field[UserRequest, int]
	OrgName              itop.Field[UserRequest, string]
	CallerID             itop.Field[UserRequest, int]
	CallerFriendlyName   itop.Field[UserRequest, string]
	TeamID               itop.Field[UserRequest, int]
	TeamName             itop.Field[UserRequest, string]
	AgentID              itop.Field[UserRequest, int]
	AgentName            itop.Field[UserRequest, string]
	Title                itop.Field[UserRequest, string]
	Description          itop.Field[UserRequest, string]
	Status               itop.Field[UserRequest, string]
	Origin               itop.Field[UserRequest, string]
	Urgency              itop.Field[UserRequest, string]
	Impact               itop.Field[UserRequest, string]
	Priority             itop.Field[UserRequest, string]
	ServiceID            itop.Field[UserRequest, int]
	ServiceName          itop.Field[UserRequest, string]
	ServiceSubcategoryID itop.Field[UserRequest, int]
	RequestType          itop.Field[UserRequest, string]
	StartDate            itop.Field[UserRequest, string]
	LastUpdate           itop.Field[UserRequest, string]
	AssignmentDate       itop.Field[UserRequest, string]
	ResolutionDate       itop.Field[UserRequest, string]
	CloseDate            itop.Field[UserRequest, string]
	Solution             itop.Field[UserRequest, string]
	ResolutionCode       itop.Field[UserRequest, string]
	FriendlyName         itop.Field[UserRequest, string]
}{
	Ref:                  itop.NewField[UserRequest, string]("ref"),
	OrgID:                itop.NewField[UserRequest, int]("org_id"),
	OrgName:              itop.NewField[UserRequest, string]("org_name"),
	CallerID:             itop.NewField[UserRequest, int]("caller_id"),
	CallerFriendlyName:   itop.NewField[UserRequest, string]("caller_id_friendlyname"),
	TeamID:               itop.NewField[UserRequest, int]("team_id"),
	TeamName:             itop.NewField[UserRequest, string]("team_name"),
	AgentID:              itop.NewField[UserRequest, int]("agent_id"),
	AgentName:            itop.NewField[UserRequest, string]("agent_name"),
	Title:                itop.NewField[UserRequest, string]("title"),
	Description:          itop.NewField[UserRequest, string]("description"),
	Status:               itop.NewField[UserRequest, string]("status"),
	Origin:               itop.NewField[UserRequest, string]("origin"),
	Urgency:              itop.NewField[UserRequest, string]("urgency"),
	Impact:               itop.NewField[UserRequest, string]("impact"),
	Priority:             itop.NewField[UserRequest, string]("priority"),
	ServiceID:            itop.NewField[UserRequest, int]("service_id"),
	ServiceName:          itop.NewField[UserRequest, string]("service_name"),
	ServiceSubcategoryID: itop.NewField[UserRequest, int]("servicesubcategory_id"),
	RequestType:          itop.NewField[UserRequest, string]("request_type"),
	StartDate:            itop.NewField[UserRequest, string]("start_date"),
	LastUpdate:           itop.NewField[UserRequest, string]("last_update"),
	AssignmentDate:       itop.NewField[UserRequest, string]("assignment_date"),
	ResolutionDate:       itop.NewField[UserRequest, string]("resolution_date"),
	CloseDate:            itop.NewField[UserRequest, string]("close_date"),
	Solution:             itop.NewField[UserRequest, string]("solution"),
	ResolutionCode:       itop.NewField[UserRequest, string]("resolution_code"),
	FriendlyName:         itop.NewField[UserRequest, string]("friendlyname"),
}

// Incident represents the standard iTop Incident class.
type Incident struct {
	Ref                  string `json:"ref,omitempty"`
	OrgID                int    `json:"org_id,omitempty"`
	OrgName              string `json:"org_name,omitempty"`
	CallerID             int    `json:"caller_id,omitempty"`
	TeamID               int    `json:"team_id,omitempty"`
	AgentID              int    `json:"agent_id,omitempty"`
	Title                string `json:"title,omitempty"`
	Description          string `json:"description,omitempty"`
	Status               string `json:"status,omitempty"`
	Origin               string `json:"origin,omitempty"`
	Urgency              string `json:"urgency,omitempty"`
	Impact               string `json:"impact,omitempty"`
	Priority             string `json:"priority,omitempty"`
	ServiceID            int    `json:"service_id,omitempty"`
	ServiceSubcategoryID int    `json:"servicesubcategory_id,omitempty"`
	StartDate            string `json:"start_date,omitempty"`
	LastUpdate           string `json:"last_update,omitempty"`
	AssignmentDate       string `json:"assignment_date,omitempty"`
	ResolutionDate       string `json:"resolution_date,omitempty"`
	CloseDate            string `json:"close_date,omitempty"`
	Solution             string `json:"solution,omitempty"`
	ResolutionCode       string `json:"resolution_code,omitempty"`
	FriendlyName         string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Incident".
func (Incident) ClassName() string { return "Incident" }

// IncidentPatch defines optional pointer fields for partial Incident updates.
type IncidentPatch struct {
	OrgID                *int    `json:"org_id,omitempty"`
	CallerID             *int    `json:"caller_id,omitempty"`
	TeamID               *int    `json:"team_id,omitempty"`
	AgentID              *int    `json:"agent_id,omitempty"`
	Title                *string `json:"title,omitempty"`
	Description          *string `json:"description,omitempty"`
	Origin               *string `json:"origin,omitempty"`
	Urgency              *string `json:"urgency,omitempty"`
	Impact               *string `json:"impact,omitempty"`
	ServiceID            *int    `json:"service_id,omitempty"`
	ServiceSubcategoryID *int    `json:"servicesubcategory_id,omitempty"`
	Solution             *string `json:"solution,omitempty"`
	ResolutionCode       *string `json:"resolution_code,omitempty"`
}

// IncidentFields provides compile-time checked field descriptors for Incident.
var IncidentFields = struct {
	Ref                  itop.Field[Incident, string]
	OrgID                itop.Field[Incident, int]
	OrgName              itop.Field[Incident, string]
	CallerID             itop.Field[Incident, int]
	TeamID               itop.Field[Incident, int]
	AgentID              itop.Field[Incident, int]
	Title                itop.Field[Incident, string]
	Description          itop.Field[Incident, string]
	Status               itop.Field[Incident, string]
	Origin               itop.Field[Incident, string]
	Urgency              itop.Field[Incident, string]
	Impact               itop.Field[Incident, string]
	Priority             itop.Field[Incident, string]
	ServiceID            itop.Field[Incident, int]
	ServiceSubcategoryID itop.Field[Incident, int]
	StartDate            itop.Field[Incident, string]
	LastUpdate           itop.Field[Incident, string]
	AssignmentDate       itop.Field[Incident, string]
	ResolutionDate       itop.Field[Incident, string]
	CloseDate            itop.Field[Incident, string]
	Solution             itop.Field[Incident, string]
	ResolutionCode       itop.Field[Incident, string]
	FriendlyName         itop.Field[Incident, string]
}{
	Ref:                  itop.NewField[Incident, string]("ref"),
	OrgID:                itop.NewField[Incident, int]("org_id"),
	OrgName:              itop.NewField[Incident, string]("org_name"),
	CallerID:             itop.NewField[Incident, int]("caller_id"),
	TeamID:               itop.NewField[Incident, int]("team_id"),
	AgentID:              itop.NewField[Incident, int]("agent_id"),
	Title:                itop.NewField[Incident, string]("title"),
	Description:          itop.NewField[Incident, string]("description"),
	Status:               itop.NewField[Incident, string]("status"),
	Origin:               itop.NewField[Incident, string]("origin"),
	Urgency:              itop.NewField[Incident, string]("urgency"),
	Impact:               itop.NewField[Incident, string]("impact"),
	Priority:             itop.NewField[Incident, string]("priority"),
	ServiceID:            itop.NewField[Incident, int]("service_id"),
	ServiceSubcategoryID: itop.NewField[Incident, int]("servicesubcategory_id"),
	StartDate:            itop.NewField[Incident, string]("start_date"),
	LastUpdate:           itop.NewField[Incident, string]("last_update"),
	AssignmentDate:       itop.NewField[Incident, string]("assignment_date"),
	ResolutionDate:       itop.NewField[Incident, string]("resolution_date"),
	CloseDate:            itop.NewField[Incident, string]("close_date"),
	Solution:             itop.NewField[Incident, string]("solution"),
	ResolutionCode:       itop.NewField[Incident, string]("resolution_code"),
	FriendlyName:         itop.NewField[Incident, string]("friendlyname"),
}

// Change represents the standard iTop Change class.
type Change struct {
	Ref          string `json:"ref,omitempty"`
	OrgID        int    `json:"org_id,omitempty"`
	OrgName      string `json:"org_name,omitempty"`
	CallerID     int    `json:"caller_id,omitempty"`
	TeamID       int    `json:"team_id,omitempty"`
	AgentID      int    `json:"agent_id,omitempty"`
	Title        string `json:"title,omitempty"`
	Description  string `json:"description,omitempty"`
	Status       string `json:"status,omitempty"`
	Category     string `json:"category,omitempty"`
	Impact       string `json:"impact,omitempty"`
	Outage       string `json:"outage,omitempty"`
	Fallback     string `json:"fallback,omitempty"`
	CreationDate string `json:"creation_date,omitempty"`
	LastUpdate   string `json:"last_update,omitempty"`
	StartDate    string `json:"start_date,omitempty"`
	EndDate      string `json:"end_date,omitempty"`
	CloseDate    string `json:"close_date,omitempty"`
	FriendlyName string `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Change".
func (Change) ClassName() string { return "Change" }

// ChangePatch defines optional pointer fields for partial Change updates.
type ChangePatch struct {
	OrgID       *int    `json:"org_id,omitempty"`
	CallerID    *int    `json:"caller_id,omitempty"`
	TeamID      *int    `json:"team_id,omitempty"`
	AgentID     *int    `json:"agent_id,omitempty"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Category    *string `json:"category,omitempty"`
	Impact      *string `json:"impact,omitempty"`
	Outage      *string `json:"outage,omitempty"`
	Fallback    *string `json:"fallback,omitempty"`
}

// ChangeFields provides compile-time checked field descriptors for Change.
var ChangeFields = struct {
	Ref          itop.Field[Change, string]
	OrgID        itop.Field[Change, int]
	OrgName      itop.Field[Change, string]
	CallerID     itop.Field[Change, int]
	TeamID       itop.Field[Change, int]
	AgentID      itop.Field[Change, int]
	Title        itop.Field[Change, string]
	Description  itop.Field[Change, string]
	Status       itop.Field[Change, string]
	Category     itop.Field[Change, string]
	Impact       itop.Field[Change, string]
	Outage       itop.Field[Change, string]
	Fallback     itop.Field[Change, string]
	CreationDate itop.Field[Change, string]
	LastUpdate   itop.Field[Change, string]
	StartDate    itop.Field[Change, string]
	EndDate      itop.Field[Change, string]
	CloseDate    itop.Field[Change, string]
	FriendlyName itop.Field[Change, string]
}{
	Ref:          itop.NewField[Change, string]("ref"),
	OrgID:        itop.NewField[Change, int]("org_id"),
	OrgName:      itop.NewField[Change, string]("org_name"),
	CallerID:     itop.NewField[Change, int]("caller_id"),
	TeamID:       itop.NewField[Change, int]("team_id"),
	AgentID:      itop.NewField[Change, int]("agent_id"),
	Title:        itop.NewField[Change, string]("title"),
	Description:  itop.NewField[Change, string]("description"),
	Status:       itop.NewField[Change, string]("status"),
	Category:     itop.NewField[Change, string]("category"),
	Impact:       itop.NewField[Change, string]("impact"),
	Outage:       itop.NewField[Change, string]("outage"),
	Fallback:     itop.NewField[Change, string]("fallback"),
	CreationDate: itop.NewField[Change, string]("creation_date"),
	LastUpdate:   itop.NewField[Change, string]("last_update"),
	StartDate:    itop.NewField[Change, string]("start_date"),
	EndDate:      itop.NewField[Change, string]("end_date"),
	CloseDate:    itop.NewField[Change, string]("close_date"),
	FriendlyName: itop.NewField[Change, string]("friendlyname"),
}
