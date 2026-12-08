// Package itop provides a strongly-typed Go 1.27 client for the Combodo iTop
// REST/JSON API (webservices/rest.php).
//
// Because iTop installations frequently customize their CMDB and ITSM data
// models, this package avoids rigid generated models and instead uses Go 1.27
// generic methods on [Client] and [Repository] constrained by the [Entity]
// interface.
//
// Basic usage:
//
//	type UserRequest struct {
//	    Ref   string `json:"ref,omitempty"`
//	    Title string `json:"title,omitempty"`
//	}
//
//	func (UserRequest) ClassName() string { return "UserRequest" }
//
//	client, err := itop.NewClient("https://itop.example.com", itop.WithToken("my-token"))
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	tickets, err := client.Get[UserRequest](ctx, itop.ByOQL("SELECT UserRequest WHERE status = 'new'"))
package itop
