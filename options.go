package itop

import (
	"errors"
	"strings"

	"github.com/LeRoiBabar/go-itop/internal/auth"
)

const defaultAPIVersion = "1.3"

type clientConfig struct {
	version   string
	userAgent string
	doer      HTTPDoer
	auth      Authenticator
	err       error
}

// ClientOption configures an iTop Client during initialization.
type ClientOption func(*clientConfig)

// WithToken authenticates requests using an iTop personal or application token (auth_token).
func WithToken(token string) ClientOption {
	return func(c *clientConfig) {
		a, err := auth.NewToken(token)
		if err != nil {
			c.err = err
			return
		}
		c.auth = a
	}
}

// WithCredentials authenticates requests using an iTop username and password (auth_user/auth_pwd).
func WithCredentials(user, password string) ClientOption {
	return func(c *clientConfig) {
		a, err := auth.NewCredentials(user, password)
		if err != nil {
			c.err = err
			return
		}
		c.auth = a
	}
}

// WithAuthenticator configures a custom Authenticator implementation.
func WithAuthenticator(auth Authenticator) ClientOption {
	return func(c *clientConfig) {
		if auth == nil {
			c.err = errors.New("itop: authenticator must not be nil")
			return
		}
		c.auth = auth
	}
}

// WithHTTPClient injects a custom HTTPDoer (such as a configured *http.Client or mock).
func WithHTTPClient(doer HTTPDoer) ClientOption {
	return func(c *clientConfig) {
		if doer == nil {
			c.err = errors.New("itop: http client must not be nil")
			return
		}
		c.doer = doer
	}
}

// WithVersion sets the iTop REST API version (defaults to "1.3").
func WithVersion(version string) ClientOption {
	return func(c *clientConfig) {
		if strings.TrimSpace(version) == "" {
			c.err = errors.New("itop: version must not be empty")
			return
		}
		c.version = strings.TrimSpace(version)
	}
}

// WithUserAgent sets a custom User-Agent header on outgoing HTTP requests.
func WithUserAgent(userAgent string) ClientOption {
	return func(c *clientConfig) {
		c.userAgent = userAgent
	}
}

// GetOption configures core/get requests.
type GetOption interface {
	applyGet(*getConfig)
}

// WriteOption configures core/create, core/update, and core/apply_stimulus requests.
type WriteOption interface {
	applyWrite(*writeConfig)
}

// DeleteOption configures core/delete requests.
type DeleteOption interface {
	applyDelete(*deleteConfig)
}

// GetRelatedOption configures core/get_related requests.
type GetRelatedOption interface {
	applyRelated(*relatedConfig)
}

type getConfig struct {
	outputFields    string
	useStructFields bool
	limit           int
	page            int
	err             error
}

type writeConfig struct {
	comment         string
	outputFields    string
	useStructFields bool
}

type deleteConfig struct {
	comment  string
	simulate bool
}

type relatedConfig struct {
	depth           int
	direction       string
	redundancy      *bool
	outputFields    string
	useStructFields bool
	err             error
}

type outputFieldsOpt struct {
	value string
}

func (o outputFieldsOpt) applyGet(c *getConfig) {
	c.outputFields = o.value
	c.useStructFields = false
}

func (o outputFieldsOpt) applyWrite(c *writeConfig) {
	c.outputFields = o.value
	c.useStructFields = false
}

func (o outputFieldsOpt) applyRelated(c *relatedConfig) {
	c.outputFields = o.value
	c.useStructFields = false
}

// WithOutputFields specifies which object fields iTop should return
// (e.g., "ref", "title" or "*" or "*+").
func WithOutputFields(fields ...string) outputFieldsOpt {
	cleaned := make([]string, 0, len(fields))
	for _, f := range fields {
		if trimmed := strings.TrimSpace(f); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return outputFieldsOpt{value: strings.Join(cleaned, ", ")}
}

// WithSelectedFields specifies which object fields iTop should return using
// compile-time checked [EntityField] descriptors instead of raw strings.
func WithSelectedFields[T Entity](fields ...EntityField[T]) outputFieldsOpt {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		if f != nil {
			if trimmed := strings.TrimSpace(f.Name()); trimmed != "" {
				names = append(names, trimmed)
			}
		}
	}
	return outputFieldsOpt{value: strings.Join(names, ", ")}
}

type structFieldsOpt struct{}

func (structFieldsOpt) applyGet(c *getConfig) {
	c.outputFields = ""
	c.useStructFields = true
}

func (structFieldsOpt) applyWrite(c *writeConfig) {
	c.outputFields = ""
	c.useStructFields = true
}

func (structFieldsOpt) applyRelated(c *relatedConfig) {
	c.outputFields = ""
	c.useStructFields = true
}

// WithStructFields derives output_fields automatically from the json tags of the
// target Entity struct, eliminating hardcoded field strings.
func WithStructFields() structFieldsOpt {
	return structFieldsOpt{}
}

type paginationOpt struct {
	page  int
	limit int
}

func (o paginationOpt) applyGet(c *getConfig) {
	if o.page < 1 {
		c.err = errors.New("itop: pagination page must be >= 1")
		return
	}
	if o.limit < 1 {
		c.err = errors.New("itop: pagination limit must be >= 1")
		return
	}
	c.page = o.page
	c.limit = o.limit
}

// WithPagination sets the 1-based page index and page size limit for core/get.
func WithPagination(page, limit int) GetOption {
	return paginationOpt{page: page, limit: limit}
}

type commentOpt struct {
	comment string
}

func (o commentOpt) applyWrite(c *writeConfig)   { c.comment = o.comment }
func (o commentOpt) applyDelete(c *deleteConfig) { c.comment = o.comment }

// WithComment sets the audit trail comment on write and delete operations.
func WithComment(comment string) commentOpt {
	return commentOpt{comment: comment}
}

type simulateOpt struct {
	simulate bool
}

func (o simulateOpt) applyDelete(c *deleteConfig) { c.simulate = o.simulate }

// WithSimulate enables or disables dry-run simulation mode on core/delete.
func WithSimulate(simulate bool) DeleteOption {
	return simulateOpt{simulate: simulate}
}

type depthOpt struct {
	depth int
}

func (o depthOpt) applyRelated(c *relatedConfig) {
	if o.depth < 1 {
		c.err = errors.New("itop: depth must be >= 1")
		return
	}
	c.depth = o.depth
}

// WithDepth sets the traversal depth for core/get_related.
func WithDepth(depth int) GetRelatedOption {
	return depthOpt{depth: depth}
}

type directionOpt struct {
	direction string
}

func (o directionOpt) applyRelated(c *relatedConfig) {
	if o.direction != "up" && o.direction != "down" && o.direction != "both" {
		c.err = errors.New("itop: direction must be \"up\", \"down\", or \"both\"")
		return
	}
	c.direction = o.direction
}

// WithDirection sets the relation traversal direction ("up", "down", or "both") for core/get_related.
func WithDirection(direction string) GetRelatedOption {
	return directionOpt{direction: direction}
}

type redundancyOpt struct {
	redundancy bool
}

func (o redundancyOpt) applyRelated(c *relatedConfig) {
	v := o.redundancy
	c.redundancy = &v
}

// WithRedundancy controls whether redundant paths are included in core/get_related.
func WithRedundancy(redundancy bool) GetRelatedOption {
	return redundancyOpt{redundancy: redundancy}
}
