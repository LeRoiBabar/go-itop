package standard

import "github.com/LeRoiBabar/go-itop"

//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen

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
	Ref                  string   `json:"ref,omitempty"`
	OrgID                itop.Int `json:"org_id,omitempty"`
	OrgName              string   `json:"org_name,omitempty"`
	CallerID             itop.Int `json:"caller_id,omitempty"`
	CallerFriendlyName   string   `json:"caller_id_friendlyname,omitempty"`
	TeamID               itop.Int `json:"team_id,omitempty"`
	TeamName             string   `json:"team_name,omitempty"`
	AgentID              itop.Int `json:"agent_id,omitempty"`
	AgentName            string   `json:"agent_name,omitempty"`
	Title                string   `json:"title,omitempty"`
	Description          string   `json:"description,omitempty"`
	Status               string   `json:"status,omitempty"`
	Origin               string   `json:"origin,omitempty"`
	Urgency              string   `json:"urgency,omitempty"`
	Impact               string   `json:"impact,omitempty"`
	Priority             string   `json:"priority,omitempty"`
	ServiceID            itop.Int `json:"service_id,omitempty"`
	ServiceName          string   `json:"service_name,omitempty"`
	ServiceSubcategoryID itop.Int `json:"servicesubcategory_id,omitempty"`
	RequestType          string   `json:"request_type,omitempty"`
	StartDate            string   `json:"start_date,omitempty"`
	LastUpdate           string   `json:"last_update,omitempty"`
	AssignmentDate       string   `json:"assignment_date,omitempty"`
	ResolutionDate       string   `json:"resolution_date,omitempty"`
	CloseDate            string   `json:"close_date,omitempty"`
	Solution             string   `json:"solution,omitempty"`
	ResolutionCode       string   `json:"resolution_code,omitempty"`
	FriendlyName         string   `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "UserRequest".
func (UserRequest) ClassName() string { return "UserRequest" }

// Incident represents the standard iTop Incident class.
type Incident struct {
	Ref                  string   `json:"ref,omitempty"`
	OrgID                itop.Int `json:"org_id,omitempty"`
	OrgName              string   `json:"org_name,omitempty"`
	CallerID             itop.Int `json:"caller_id,omitempty"`
	TeamID               itop.Int `json:"team_id,omitempty"`
	AgentID              itop.Int `json:"agent_id,omitempty"`
	Title                string   `json:"title,omitempty"`
	Description          string   `json:"description,omitempty"`
	Status               string   `json:"status,omitempty"`
	Origin               string   `json:"origin,omitempty"`
	Urgency              string   `json:"urgency,omitempty"`
	Impact               string   `json:"impact,omitempty"`
	Priority             string   `json:"priority,omitempty"`
	ServiceID            itop.Int `json:"service_id,omitempty"`
	ServiceSubcategoryID itop.Int `json:"servicesubcategory_id,omitempty"`
	StartDate            string   `json:"start_date,omitempty"`
	LastUpdate           string   `json:"last_update,omitempty"`
	AssignmentDate       string   `json:"assignment_date,omitempty"`
	ResolutionDate       string   `json:"resolution_date,omitempty"`
	CloseDate            string   `json:"close_date,omitempty"`
	Solution             string   `json:"solution,omitempty"`
	ResolutionCode       string   `json:"resolution_code,omitempty"`
	FriendlyName         string   `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Incident".
func (Incident) ClassName() string { return "Incident" }

// Change represents the standard iTop Change class.
type Change struct {
	Ref          string   `json:"ref,omitempty"`
	OrgID        itop.Int `json:"org_id,omitempty"`
	OrgName      string   `json:"org_name,omitempty"`
	CallerID     itop.Int `json:"caller_id,omitempty"`
	TeamID       itop.Int `json:"team_id,omitempty"`
	AgentID      itop.Int `json:"agent_id,omitempty"`
	Title        string   `json:"title,omitempty"`
	Description  string   `json:"description,omitempty"`
	Status       string   `json:"status,omitempty"`
	Category     string   `json:"category,omitempty"`
	Impact       string   `json:"impact,omitempty"`
	Outage       string   `json:"outage,omitempty"`
	Fallback     string   `json:"fallback,omitempty"`
	CreationDate string   `json:"creation_date,omitempty"`
	LastUpdate   string   `json:"last_update,omitempty"`
	StartDate    string   `json:"start_date,omitempty"`
	EndDate      string   `json:"end_date,omitempty"`
	CloseDate    string   `json:"close_date,omitempty"`
	FriendlyName string   `json:"friendlyname,omitempty"`
}

// ClassName returns the iTop class name "Change".
func (Change) ClassName() string { return "Change" }
