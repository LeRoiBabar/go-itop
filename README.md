# go-itop

A strongly-typed **Go 1.27+** client for the [Combodo iTop REST/JSON API](https://www.itophub.io/wiki/page?id=latest:advancedtopics:rest_json) (`webservices/rest.php`), built around **Repositories** and **Go 1.27 generic methods**.

## Highlights

- **Repository-First Ergonomics (`itop.Repository[T]`)**: Entity-scoped repositories provide clean CRUD (`GetAll`, `Get`, `GetOne`, `Create`, `Update`, `Delete`), typed patches, lifecycle transitions, and relation traversal.
- **Standard iTop Models & Repositories (`standard` package)**: Ready-to-use repositories and models for standard iTop ITSM & CMDB classes (`UserRequest`, `Incident`, `Change`, `Person`, `Organization`, `Team`, `Location`, `Server`, `VirtualMachine`, `NetworkDevice`, `ApplicationSolution`, `FunctionalCI`, `Service`, `ServiceSubcategory`).
- **Compile-Time Field Safety (No String Typos)**:
  - `itop.WithSelectedFields(...)` enforces at compile time that selected attributes exist on entity `T`.
  - `itop.WithStructFields()` automatically derives `output_fields` from your struct's `json` tags.
  - Generated `*Patch` structs (`standard.UserRequestPatch`, etc.) type-check partial updates and filters at compile time.
- **Custom Entities & Optional Codegen (`cmd/itopgen`)**: Define simple `itop.Entity` structs for custom iTop CMDB classes and let `go generate` create `*Patch` and `*Fields` descriptors automatically.
- **PHP-Safe Integer & ID Decoding**: Built-in `itop.Int` and `itop.ID` handle both JSON integers and numeric strings (e.g. `"15"`, `"0"`) returned by iTop's PHP backend.
- **Full Core Operation Coverage**: `core/get`, `core/create`, `core/update`, `core/delete` (including `simulate`), `core/apply_stimulus`, `core/get_related`, `core/check_credentials`, `list_operations`, plus `CallRaw` for custom iTop extensions.
- **Structured Error Handling**: Maps iTop's JSON `code != 0` responses and per-object errors into `*itop.APIError`, `*itop.ObjectError`, and sentinel errors (`errors.Is`).

## Requirements

- **Go 1.27** or later.

## Installation

```bash
go get github.com/LeRoiBabar/go-itop
```

---

## Quickstart (Recommended: Using Repositories)

### 1. Initialize the Client and Standard Repositories

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/LeRoiBabar/go-itop"
	"github.com/LeRoiBabar/go-itop/standard"
)

func main() {
	client, err := itop.NewClient(
		"https://itop.example.com",
		itop.WithToken("your-personal-or-application-token"),
		// Or use username/password:
		// itop.WithCredentials("api-user", "api-password"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Pre-configured repositories for all standard iTop classes
	std := standard.New(client)
	ctx := context.Background()

	// Compile-time checked field selection (typos fail to compile!)
	tickets, err := std.UserRequests.Get(
		ctx,
		itop.ByOQL("SELECT UserRequest WHERE status = 'new'"),
		itop.WithSelectedFields(
			standard.UserRequestFields.Ref,
			standard.UserRequestFields.Title,
			standard.UserRequestFields.Status,
		),
		itop.WithPagination(1, 50),
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, t := range tickets {
		id, _ := t.Key.Int64()
		fmt.Printf("[%d] %s - %s (%s)\n", id, t.Fields.Ref, t.Fields.Title, t.Fields.Status)
	}
}
```

---

## Compile-Time Safe Field Selection & Patches

Avoid fragile hardcoded strings like `WithOutputFields("ref", "title", "statu")` with two compile-time mechanisms:

### Option A: `WithSelectedFields(...)` + `Field[T, V]` Descriptors

Every standard model in `standard` provides a `*Fields` descriptor struct (`standard.UserRequestFields`, `standard.PersonFields`, etc.). You can also declare `itop.NewField[MyCI, string]("my_attr")` on custom structs:

```go
// Compile-time checked:
// - Standard field typos (e.g. UserRequestFields.Statu) fail at compile time
// - Mixing fields from another entity (e.g. PersonFields.Email) fails at compile time
tickets, err := std.UserRequests.Get(
	ctx,
	itop.ByOQL("SELECT UserRequest WHERE status = 'new'"),
	itop.WithSelectedFields(
		standard.UserRequestFields.Ref,
		standard.UserRequestFields.Title,
		standard.UserRequestFields.Status,
	),
)
```

### Option B: `WithStructFields()` (Zero Strings, Auto-Derived from `json` Tags)

When you define a focused projection struct or want iTop to return only the fields declared on your Go struct, pass `itop.WithStructFields()`:

```go
type TicketSummary struct {
	Ref    string `json:"ref,omitempty"`
	Title  string `json:"title,omitempty"`
	Status string `json:"status,omitempty"`
}

func (TicketSummary) ClassName() string { return "UserRequest" }

summaries := itop.NewRepository[TicketSummary](client)
// Automatically sends: "output_fields": "ref, title, status"
results, err := summaries.Get(ctx, itop.ByOQL("SELECT UserRequest"), itop.WithStructFields())
```

> `itop.WithOutputFields("ref", "title")` remains available as an escape hatch for dynamic queries or `"*"` / `"*+"`.

---

## Repository Operations

### Fetching One, Filtered, or All (`GetAll` / `Get` / `GetOne`)

iTop's `key` selector supports five modes (`All`, `ByID`, `ByOQL`, `ByFields`, and `ByFilter`):

```go
// 0. Fetch all objects of a class without filtering (or via Get(ctx, itop.All(), ...))
allPeople, err := std.Persons.GetAll(ctx, itop.WithStructFields(), itop.WithPagination(1, 100))

// 1. Single object lookup by ID (returns itop.ErrNotFound or itop.ErrMultipleObjects otherwise)
one, err := std.UserRequests.GetOne(ctx, itop.ByID(15), itop.WithStructFields())

// 2. Compile-time checked filter using ByFilter + generated *Patch struct
people, err = std.Persons.Get(ctx, itop.ByFilter(standard.PersonPatch{
	OrgName: itop.Ptr("Demo"),
	Status:  itop.Ptr("active"),
}))
```

> ByFields remains available in case you need unknown property
> ```go
> people, err := std.Persons.Get(
> 	ctx,
>	itop.ByFields(itop.NewFields().
>		SetString("org_name", "Demo").
>		SetString("status", "active"),
>   ),
> )
>```

> **iTop Tip (`org_name` vs `org_id` / `ByOQL`):** In iTop, `org_name` is an *external field* resolved through `org_id`. When querying by organization name, filtering by `org_id` with `ByFields`/`ByFilter` or using an explicit OQL `JOIN` via `ByOQL` is faster and works across all iTop versions:
> ```go
> people, err := std.Persons.Get(
> 	ctx,
> 	itop.ByOQL("SELECT Person AS p JOIN Organization AS o ON p.org_id = o.id WHERE o.name = 'Demo'"),
> )
> ```

### Creating Objects (`Create`)

```go
created, err := std.UserRequests.Create(
	ctx,
	standard.UserRequest{
		Title:       "VPN unreachable",
		Description: "Cannot connect since 09:00 UTC",
		OrgID:       3,
		CallerID:    12,
	},
	itop.WithComment("Created by monitoring integration"),
	itop.WithSelectedFields(standard.UserRequestFields.Ref, standard.UserRequestFields.Status),
)
```

### Partial Updates & Handling `null` (`Update`)

Use the generated pointer-based `*Patch` struct (`standard.UserRequestPatch`, etc.) for partial updates—Go 1.27 infers the patch type automatically:

```go
// Nil fields are omitted (left unchanged in iTop); non-nil pointers are sent,
// including explicit empty strings or zeros (e.g., Description: itop.Ptr("")).
updated, err := std.UserRequests.Update(
	ctx,
	itop.ByID(15),
	standard.UserRequestPatch{
		Title:       itop.Ptr("VPN unreachable (P1)"),
		Description: itop.Ptr(""),
	},
	itop.WithComment("Escalated"),
)
```

#### Sending JSON `null` (`itop.Fields`)

Because `*Patch` structs use `json:",omitempty"` on pointer fields, a `nil` pointer means *"omit this field"* rather than JSON `null`. When you explicitly need to send JSON `null` (for example, to clear a nullable attribute or foreign key in iTop), use `itop.NewFields().SetNull(...)` (reusing `<Entity>Fields.<Attr>.Name()` to avoid raw string typos):

```go
fields := itop.NewFields().
	SetString(standard.UserRequestFields.Title.Name(), "VPN unreachable (P1)").
	SetNull(standard.UserRequestFields.AgentID.Name())

updated, err = std.UserRequests.Update(ctx, itop.ByID(15), fields)
```

> `itop.Fields` also provides `SetInt`, `SetFloat`, `SetBool`, and generic `Set[V](name, value)` for dynamic payloads.

### Lifecycle Transitions (`ApplyStimulus`)

```go
// Assign a ticket using standard stimulus constant and generated *Patch struct
assigned, err := std.UserRequests.ApplyStimulus(
	ctx,
	itop.ByID(15),
	standard.StimulusAssign,
	standard.UserRequestPatch{AgentID: itop.Ptr[itop.Int](57)},
	itop.WithComment("Auto-assigned"),
)

// Trigger a transition without updating any fields
closed, err := std.UserRequests.ApplyStimulus(
	ctx,
	itop.ByID(15),
	standard.StimulusClose,
	itop.NoFields(),
)
```

### Deleting & Dry-Run Simulation (`Delete`)

`Delete` returns a per-object report (`[]itop.DeletedObject`), including cascade/integrity codes (`0 = OK`, `2 = AUTO_DELETE`, etc.):

```go
report, err := std.UserRequests.Delete(
	ctx,
	itop.ByID(15),
	itop.WithSimulate(true), // dry-run without modifying iTop
	itop.WithComment("Cleanup dry-run"),
)
for _, item := range report {
	fmt.Printf("%s: code=%d (%s)\n", item.CompositeKey, item.Code, item.Message)
}
```

### Traversing CMDB Relations (`GetRelated`)

Go 1.27 generic methods allow `Repository[Source]` to declare `GetRelated[Target]` with a distinct target entity type:

```go
related, err := std.Servers.GetRelated[standard.FunctionalCI](
	ctx,
	itop.ByID(1),
	"impacts",
	itop.WithDepth(2),
	itop.WithDirection("down"),
	itop.WithRedundancy(false),
	itop.WithStructFields(),
)
// related.Objects   -> []itop.Object[standard.FunctionalCI]
// related.Relations -> map[string][]itop.RelationLink
```

---

## Defining Custom iTop Entities (`cmd/itopgen`)

For custom CMDB classes or extensions specific to your iTop instance, define only the struct implementing `itop.Entity` and add `//go:generate`:

```go
//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen

type CustomRack struct {
	Name   string   `json:"name,omitempty"`
	OrgID  itop.Int `json:"org_id,omitempty"`
	Height itop.Int `json:"nb_u,omitempty"`
}

func (CustomRack) ClassName() string { return "CustomRack" }
```

> **Tip:** Use `itop.Int` instead of `int` for foreign keys and integer attributes in custom models—iTop's PHP backend frequently serializes integer fields as JSON strings (e.g., `"3"`, `"0"`), and `itop.Int` decodes both numbers and numeric strings seamlessly.

Running `go generate ./...` automatically creates `<file>_itop_gen.go` containing:
- `CustomRackPatch` (pointer fields for partial updates and `ByFilter`)
- `CustomRackFields` (compile-time checked `itop.Field` descriptors for `WithSelectedFields`)

### Generating Entities Directly from an iTop Server

You can also bootstrap entity structs directly from a live iTop instance via `core/get` (`output_fields: "*+"`) sampling—generating both the `Entity` structs and their `*_itop_gen.go` descriptors in one pass:

```bash
go run github.com/LeRoiBabar/go-itop/cmd/itopgen \
  -url https://itop.example.com \
  -token "$ITOP_TOKEN" \
  -classes CustomRack,Server \
  -pkg cmdb \
  -dir ./cmdb \
  -out custom_entities.go
```

Available remote flags:
- `-url`: iTop base URL (enables remote introspection mode)
- `-token` / `-user` & `-pwd`: REST credentials (also reads `ITOP_TOKEN`, `ITOP_USER`, `ITOP_PASSWORD` env vars)
- `-classes`: comma-separated list of iTop classes to sample (each class requires at least 1 existing record in iTop)
- `-sample-limit`: max sampled objects per class to infer types (default `5`)
- `-discover`: group sampled objects by concrete subclass (`Object.Class`, useful when querying abstract classes such as `FunctionalCI`)
- `-replace`: replace the existing output file (default `true`; pass `-replace=false` to merge newly imported entities and fields into an existing file)
- `-pkg`, `-dir`, `-out`, `-api-version`, `-timeout`: output package, directory, filename, REST API version (default `"1.4"` for `core/get` pagination, auto-fallback `"1.3"`), and HTTP timeout (default `60s`)

Then wrap it with a repository:

```go
rackRepo := itop.NewRepository[CustomRack](client)
```

---

## Using `*itop.Client` Directly (Ad-Hoc & Utility Operations)

For one-off calls without instantiating a `Repository[T]`, or for utility/extension verbs, `*itop.Client` exposes the same Go 1.27 generic methods directly:

```go
// Ad-hoc generic calls
people, err := client.GetAll[standard.Person](ctx, itop.WithStructFields())
person, err := client.GetOne[standard.Person](ctx, itop.ByID(42), itop.WithStructFields())

// Validate user credentials against iTop
ok, err := client.CheckCredentials(ctx, "john", "secret")

// List operations enabled on the iTop instance
ops, err := client.ListOperations(ctx)

// Call a custom iTop REST extension operation
type CustomReq struct {
	Operation string `json:"operation"`
	Input     string `json:"input"`
}
type CustomResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Result  string `json:"result"`
}
resp, err := client.CallRaw[CustomResp](ctx, "ext/custom_op", CustomReq{
	Operation: "ext/custom_op",
	Input:     "hello",
})
```

---

## Error Handling

iTop normally returns HTTP `200 OK` even on logical failures, reporting errors via JSON `code != 0`. `go-itop` converts these into structured Go errors:

- `*itop.APIError`: operation-level errors (`code != 0` at root).
- `*itop.ObjectError`: per-object errors inside `objects`.
- Sentinel errors usable with `errors.Is`:
  - `itop.ErrUnauthorized` (`code 1`)
  - `itop.ErrMissingParameter` (`code 2`)
  - `itop.ErrInvalidData` (`code 3`)
  - `itop.ErrInternalError` (`code 4`)
  - `itop.ErrUnsupported` (`code 5`)
  - `itop.ErrInvalidOperation` (`code 100`)
  - `itop.ErrNotFound` (`GetOne` / `Create` / `ApplyStimulus` returned 0 objects)
  - `itop.ErrMultipleObjects` (`GetOne` returned >1 objects)

```go
obj, err := std.UserRequests.GetOne(ctx, itop.ByID(404))
if errors.Is(err, itop.ErrNotFound) {
	// handle missing object
}
if errors.Is(err, itop.ErrUnauthorized) {
	// handle bad token or credentials
}

var apiErr *itop.APIError
if errors.As(err, &apiErr) {
	log.Printf("iTop operation %s failed (code %d): %s", apiErr.Operation, apiErr.Code, apiErr.Message)
}
```

---

## Project Layout

```text
go-itop/
├── client.go           # Client, Authenticator & HTTPDoer ports, CallRaw, CheckCredentials, ListOperations
├── operations.go       # Go 1.27 generic core/* operations on *Client (GetAll, Get, GetOne, Create, Update, Delete, ApplyStimulus, GetRelated)
├── repository.go       # Entity-scoped Repository[T] adapter
├── field.go            # Compile-time Field[T,V], EntityField[T], and struct tag extraction
├── entity.go           # Entity, ID, Int, Key (All, ByID, ByOQL, ByFields, ByFilter), Fields builder, Ptr helper
├── envelope.go         # Response envelopes and Object[T] / DeletedObject / RelatedResult[T]
├── errors.go           # APIError, ObjectError, sentinel errors
├── options.go          # ClientOption and operation option types
├── doc.go              # Package-level GoDoc
├── *_test.go           # Unit and httptest integration tests
├── example/            # Runnable GoDoc examples
├── cmd/
│   └── itopgen/        # AST code generator for *Patch structs and *Fields descriptors
├── standard/           # Pre-built standard iTop models, generated descriptors, and Repositories bundle
│   ├── standard.go
│   ├── organization.go
│   ├── organization_itop_gen.go
│   ├── tickets.go
│   ├── tickets_itop_gen.go
│   ├── cmdb.go
│   ├── cmdb_itop_gen.go
│   └── standard_test.go
└── internal/
    ├── auth/           # Built-in Token and Credentials authenticators
    └── transport/      # HTTP form-urlencoded transport and rest.php URL builder
```

## Development & Testing

```bash
go generate ./...
go test -race ./...
go vet ./...
```

## License

Released under the [MIT License](LICENSE).
