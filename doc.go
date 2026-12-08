// Package itop provides a strongly-typed Go 1.27 client for the Combodo iTop
// REST/JSON API (webservices/rest.php).
//
// The recommended entry point is [Repository] (created via [NewRepository] or
// pre-bundled in the github.com/LeRoiBabar/go-itop/standard package), which
// exposes entity-scoped CRUD, typed [Patch] updates, lifecycle transitions,
// and relation traversal without hardcoded field name typos.
//
// Basic usage with standard repositories:
//
//	client, err := itop.NewClient("https://itop.example.com", itop.WithToken("my-token"))
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	std := standard.New(client)
//	tickets, err := std.UserRequests.Get(
//	    ctx,
//	    itop.ByOQL("SELECT UserRequest WHERE status = 'new'"),
//	    itop.WithSelectedFields(
//	        standard.UserRequestFields.Ref,
//	        standard.UserRequestFields.Title,
//	        standard.UserRequestFields.Status,
//	    ),
//	)
package itop
