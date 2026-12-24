package runtime

import (
	"context"
	"net/http"
	"net/url"
)

// CreateTenant は、Tenant を作るよう頼む(202。使えるようになると ready)。
func (client *Client) CreateTenant(ctx context.Context, name string, quota Quota) (Tenant, error) {
	var tenant Tenant
	body := map[string]any{"name": name, "quota": quota}
	err := client.do(ctx, http.MethodPost, "/api/v1/tenants", nil, body, &tenant)
	return tenant, err
}

// GetTenant は、Tenant を取得する。
func (client *Client) GetTenant(ctx context.Context, tenantID string) (Tenant, error) {
	var tenant Tenant
	err := client.do(ctx, http.MethodGet, "/api/v1/tenants/"+tenantID, nil, nil, &tenant)
	return tenant, err
}

// ListTenants は、Tenant をすべて返す(作りかけのものを探すために使う)。
func (client *Client) ListTenants(ctx context.Context) ([]Tenant, error) {
	return listAll[Tenant](ctx, client, "/api/v1/tenants", nil)
}

// UpdateTenantQuota は、Tenant の上限を変える。
func (client *Client) UpdateTenantQuota(ctx context.Context, tenantID string, quota Quota) (Tenant, error) {
	var tenant Tenant
	err := client.do(ctx, http.MethodPatch, "/api/v1/tenants/"+tenantID, nil, map[string]any{"quota": quota}, &tenant)
	return tenant, err
}

// DeleteTenant は、Tenant を中身ごと消すよう頼む(202)。
func (client *Client) DeleteTenant(ctx context.Context, tenantID string) error {
	return client.do(ctx, http.MethodDelete, "/api/v1/tenants/"+tenantID, nil, nil, nil)
}

// Healthy は、runtime が動いているかを確かめる(認証は要らない)。
func (client *Client) Healthy(ctx context.Context) error {
	return client.do(ctx, http.MethodGet, "/healthz", url.Values{}, nil, nil)
}
