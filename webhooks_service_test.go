package einvoice

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhooksRequireOrg(t *testing.T) {
	c, _ := New(Config{APIKey: "sk_test_x"}) // no organization ID
	_, _, err := c.Webhooks.List(context.Background(), nil)
	var cfgErr *ConfigError
	if !errors.As(err, &cfgErr) {
		t.Fatalf("expected *ConfigError, got %T (%v)", err, err)
	}
}

func TestWebhooksScopedListPath(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"meta":{"success":true,"pagination":{"total":1,"page":2,"pageSize":10}},"data":[{"id":"wh_1"}]}`))
	}))
	defer srv.Close()

	c, err := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, OrganizationID: "org_9", MaxRetries: -1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	webhooks, page, err := c.Webhooks.List(context.Background(), &WebhookListParams{Page: 2, PageSize: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_9/webhooks" {
		t.Errorf("path = %q", gotPath)
	}
	if gotQuery != "page=2&pageSize=10" {
		t.Errorf("query = %q", gotQuery)
	}
	if len(webhooks) != 1 || webhooks[0].ID != "wh_1" {
		t.Errorf("webhooks = %+v", webhooks)
	}
	if page == nil || page.Total != 1 || page.Page != 2 {
		t.Errorf("pagination = %+v", page)
	}
}

func TestForOrganizationEnablesWebhooks(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"wh_1"}}`))
	}))
	defer srv.Close()

	c, _ := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, MaxRetries: -1})
	scoped := c.ForOrganization("org_42")
	if _, err := scoped.Webhooks.Get(context.Background(), "wh_1"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_42/webhooks/wh_1" {
		t.Errorf("path = %q, want org_42 scope", gotPath)
	}
}

func TestWebhookActionPaths(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		query    string
		response string
		call     func(*Client) error
	}{
		{
			name:     "create",
			method:   http.MethodPost,
			path:     "/a/v1/organizations/org_9/webhooks",
			response: `{"meta":{"success":true},"data":{"id":"wh_1"}}`,
			call: func(c *Client) error {
				_, err := c.Webhooks.Create(context.Background(), &CreateWebhookEndpointParams{
					URL:    "https://example.com/webhook",
					Events: []string{"invoice.created"},
				})
				return err
			},
		},
		{
			name:     "update",
			method:   http.MethodPatch,
			path:     "/a/v1/organizations/org_9/webhooks/wh_1",
			response: `{"meta":{"success":true},"data":{"id":"wh_1","description":"updated"}}`,
			call: func(c *Client) error {
				_, err := c.Webhooks.Update(context.Background(), "wh_1", &UpdateWebhookEndpointParams{Description: "updated"})
				return err
			},
		},
		{
			name:     "delete",
			method:   http.MethodDelete,
			path:     "/a/v1/organizations/org_9/webhooks/wh_1",
			response: `{"meta":{"success":true},"data":{"deleted":true}}`,
			call: func(c *Client) error {
				res, err := c.Webhooks.Delete(context.Background(), "wh_1")
				if err != nil {
					return err
				}
				if !res.Deleted {
					t.Fatalf("Deleted = false")
				}
				return nil
			},
		},
		{
			name:     "test",
			method:   http.MethodPost,
			path:     "/a/v1/organizations/org_9/webhooks/wh_1/test",
			response: `{"meta":{"success":true},"data":{"eventId":"evt_1"}}`,
			call: func(c *Client) error {
				res, err := c.Webhooks.Test(context.Background(), "wh_1")
				if err != nil {
					return err
				}
				if res.EventID != "evt_1" {
					t.Fatalf("EventID = %q", res.EventID)
				}
				return nil
			},
		},
		{
			name:     "list deliveries",
			method:   http.MethodGet,
			path:     "/a/v1/organizations/org_9/webhooks/wh_1/deliveries",
			query:    "page=1&pageSize=2&status=failed",
			response: `{"meta":{"success":true,"pagination":{"total":1,"page":1,"pageSize":2}},"data":[{"id":"del_1"}]}`,
			call: func(c *Client) error {
				deliveries, page, err := c.Webhooks.ListDeliveries(context.Background(), "wh_1", &ListWebhookDeliveriesParams{Page: 1, PageSize: 2, Status: "failed"})
				if err != nil {
					return err
				}
				if len(deliveries) != 1 || deliveries[0].ID != "del_1" {
					t.Fatalf("deliveries = %+v", deliveries)
				}
				if page == nil || page.Total != 1 {
					t.Fatalf("pagination = %+v", page)
				}
				return nil
			},
		},
		{
			name:     "retry delivery",
			method:   http.MethodPost,
			path:     "/a/v1/organizations/org_9/webhooks/deliveries/del_1/retry",
			response: `{"meta":{"success":true},"data":{"retried":true}}`,
			call: func(c *Client) error {
				res, err := c.Webhooks.RetryDelivery(context.Background(), "del_1")
				if err != nil {
					return err
				}
				if !res.Retried {
					t.Fatalf("Retried = false")
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotQuery string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotQuery = r.URL.RawQuery
				_, _ = w.Write([]byte(tt.response))
			}))
			defer srv.Close()

			c, err := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, OrganizationID: "org_9", MaxRetries: -1})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			if err := tt.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}
			if gotMethod != tt.method {
				t.Errorf("method = %q, want %q", gotMethod, tt.method)
			}
			if gotPath != tt.path {
				t.Errorf("path = %q, want %q", gotPath, tt.path)
			}
			if gotQuery != tt.query {
				t.Errorf("query = %q, want %q", gotQuery, tt.query)
			}
		})
	}
}
