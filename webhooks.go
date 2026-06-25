package einvoice

import (
	"context"
	"net/http"
	"net/url"
)

// WebhookRetryConfig configures retry behavior for a webhook endpoint.
type WebhookRetryConfig struct {
	MaxAttempts       int     `json:"maxAttempts,omitempty"`
	BackoffMultiplier float64 `json:"backoffMultiplier,omitempty"`
	InitialDelayMs    int     `json:"initialDelayMs,omitempty"`
}

// WebhookEndpoint is an organization-scoped webhook endpoint.
type WebhookEndpoint struct {
	ID              string              `json:"id"`
	OrganizationID  string              `json:"organisationId,omitempty"`
	URL             string              `json:"url,omitempty"`
	Events          []string            `json:"events,omitempty"`
	Mode            string              `json:"mode,omitempty"`
	IsActive        bool                `json:"isActive"`
	Secret          string              `json:"secret,omitempty"`
	Headers         map[string]string   `json:"headers,omitempty"`
	RetryConfig     *WebhookRetryConfig `json:"retryConfig,omitempty"`
	Description     string              `json:"description,omitempty"`
	LastTriggeredAt string              `json:"lastTriggeredAt,omitempty"`
	FailureCount    int                 `json:"failureCount,omitempty"`
	Metadata        map[string]any      `json:"metadata,omitempty"`
	CreatedAt       string              `json:"createdAt,omitempty"`
	UpdatedAt       string              `json:"updatedAt,omitempty"`
}

// WebhookDelivery is a delivery attempt for a webhook endpoint.
type WebhookDelivery struct {
	ID             string         `json:"id"`
	OrganizationID string         `json:"organisationId,omitempty"`
	WebhookID      string         `json:"webhookId,omitempty"`
	EventType      string         `json:"eventType,omitempty"`
	Payload        map[string]any `json:"payload,omitempty"`
	Status         string         `json:"status,omitempty"`
	StatusCode     int            `json:"statusCode,omitempty"`
	Response       string         `json:"response,omitempty"`
	Attempts       int            `json:"attempts,omitempty"`
	NextRetryAt    string         `json:"nextRetryAt,omitempty"`
	LastAttemptAt  string         `json:"lastAttemptAt,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	CreatedAt      string         `json:"createdAt,omitempty"`
	UpdatedAt      string         `json:"updatedAt,omitempty"`
}

// CreateWebhookEndpointParams is the payload for WebhookService.Create.
type CreateWebhookEndpointParams struct {
	URL         string              `json:"url"`
	Events      []string            `json:"events"`
	Headers     map[string]string   `json:"headers,omitempty"`
	RetryConfig *WebhookRetryConfig `json:"retryConfig,omitempty"`
	Description string              `json:"description,omitempty"`
	IsActive    *bool               `json:"isActive,omitempty"`
}

// UpdateWebhookEndpointParams is the payload for WebhookService.Update.
type UpdateWebhookEndpointParams struct {
	URL         string              `json:"url,omitempty"`
	Events      []string            `json:"events,omitempty"`
	Headers     map[string]string   `json:"headers,omitempty"`
	RetryConfig *WebhookRetryConfig `json:"retryConfig,omitempty"`
	Description string              `json:"description,omitempty"`
	IsActive    *bool               `json:"isActive,omitempty"`
}

// WebhookListParams controls webhook endpoint pagination.
type WebhookListParams struct {
	Page     int
	PageSize int
}

func (p *WebhookListParams) query() url.Values {
	if p == nil {
		return nil
	}
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "pageSize", p.PageSize)
	return q
}

// ListWebhookDeliveriesParams controls webhook delivery pagination/filtering.
type ListWebhookDeliveriesParams struct {
	Page     int
	PageSize int
	Status   string
}

func (p *ListWebhookDeliveriesParams) query() url.Values {
	if p == nil {
		return nil
	}
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "pageSize", p.PageSize)
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	return q
}

// DeleteWebhookEndpointResult is returned by WebhookService.Delete.
type DeleteWebhookEndpointResult struct {
	Deleted bool `json:"deleted"`
}

// TestWebhookEndpointResult is returned by WebhookService.Test.
type TestWebhookEndpointResult struct {
	EventID string `json:"eventId"`
}

// RetryWebhookDeliveryResult is returned by WebhookService.RetryDelivery.
type RetryWebhookDeliveryResult struct {
	Retried bool `json:"retried"`
}

// WebhookService groups webhook endpoints under
// /a/v1/organizations/:orgId/webhooks. It is org-scoped: it returns a
// *ConfigError if the client has no organization ID configured.
type WebhookService struct {
	http  *httpClient
	orgID func() (string, error)
}

func (s *WebhookService) base() (string, error) {
	orgID, err := s.orgID()
	if err != nil {
		return "", err
	}
	return "/a/v1/organizations/" + url.PathEscape(orgID) + "/webhooks", nil
}

// Create provisions a new webhook endpoint for the configured organization.
func (s *WebhookService) Create(ctx context.Context, params *CreateWebhookEndpointParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPost, path: base, body: params, opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns webhook endpoints for the configured organization.
func (s *WebhookService) List(ctx context.Context, params *WebhookListParams, opts ...RequestOption) ([]WebhookEndpoint, *Pagination, error) {
	base, err := s.base()
	if err != nil {
		return nil, nil, err
	}
	var out []WebhookEndpoint
	meta, err := s.http.do(ctx, internalRequest{method: http.MethodGet, path: base, query: params.query(), opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, nil, err
	}
	return out, meta.Pagination, nil
}

// Get retrieves a webhook endpoint by ID.
func (s *WebhookService) Get(ctx context.Context, id string, opts ...RequestOption) (*WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodGet, path: base + "/" + url.PathEscape(id), opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches a webhook endpoint.
func (s *WebhookService) Update(ctx context.Context, id string, params *UpdateWebhookEndpointParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPatch, path: base + "/" + url.PathEscape(id), body: params, opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a webhook endpoint.
func (s *WebhookService) Delete(ctx context.Context, id string, opts ...RequestOption) (*DeleteWebhookEndpointResult, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out DeleteWebhookEndpointResult
	_, err = s.http.do(ctx, internalRequest{method: http.MethodDelete, path: base + "/" + url.PathEscape(id), opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Test sends a test event to a webhook endpoint.
func (s *WebhookService) Test(ctx context.Context, id string, opts ...RequestOption) (*TestWebhookEndpointResult, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out TestWebhookEndpointResult
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPost, path: base + "/" + url.PathEscape(id) + "/test", opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDeliveries returns delivery attempts for a webhook endpoint.
func (s *WebhookService) ListDeliveries(ctx context.Context, webhookID string, params *ListWebhookDeliveriesParams, opts ...RequestOption) ([]WebhookDelivery, *Pagination, error) {
	base, err := s.base()
	if err != nil {
		return nil, nil, err
	}
	var out []WebhookDelivery
	meta, err := s.http.do(ctx, internalRequest{method: http.MethodGet, path: base + "/" + url.PathEscape(webhookID) + "/deliveries", query: params.query(), opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, nil, err
	}
	return out, meta.Pagination, nil
}

// RetryDelivery retries a failed webhook delivery.
func (s *WebhookService) RetryDelivery(ctx context.Context, deliveryID string, opts ...RequestOption) (*RetryWebhookDeliveryResult, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out RetryWebhookDeliveryResult
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPost, path: base + "/deliveries/" + url.PathEscape(deliveryID) + "/retry", opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
