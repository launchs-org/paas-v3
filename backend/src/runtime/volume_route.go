package runtime

import (
	"context"
	"net/http"
)

// CreateVolume は、Volume を作る(202)。
func (client *Client) CreateVolume(ctx context.Context, tenantID string, request CreateVolumeRequest) (Volume, error) {
	var volume Volume
	err := client.do(ctx, http.MethodPost, "/api/v1/tenants/"+tenantID+"/volumes", nil, request, &volume)
	return volume, err
}

// ListVolumes は、Tenant の Volume をすべて返す。
func (client *Client) ListVolumes(ctx context.Context, tenantID string) ([]Volume, error) {
	return listAll[Volume](ctx, client, "/api/v1/tenants/"+tenantID+"/volumes", nil)
}

// GetVolume は、Volume を取得する。
func (client *Client) GetVolume(ctx context.Context, volumeID string) (Volume, error) {
	var volume Volume
	err := client.do(ctx, http.MethodGet, "/api/v1/volumes/"+volumeID, nil, nil, &volume)
	return volume, err
}

// ResizeVolume は、容量を増やす(減らせない)。
func (client *Client) ResizeVolume(ctx context.Context, volumeID string, sizeGiB int) (Volume, error) {
	var volume Volume
	err := client.do(ctx, http.MethodPatch, "/api/v1/volumes/"+volumeID, nil, map[string]int{"size_gib": sizeGiB}, &volume)
	return volume, err
}

// DeleteVolume は、Volume を消すよう頼む(データは消える)。
func (client *Client) DeleteVolume(ctx context.Context, volumeID string) error {
	return client.do(ctx, http.MethodDelete, "/api/v1/volumes/"+volumeID, nil, nil, nil)
}

// CreateRoute は、Route を作る(202)。
func (client *Client) CreateRoute(ctx context.Context, tenantID string, request CreateRouteRequest) (Route, error) {
	var route Route
	err := client.do(ctx, http.MethodPost, "/api/v1/tenants/"+tenantID+"/routes", nil, request, &route)
	return route, err
}

// ListRoutes は、Tenant の Route をすべて返す。
func (client *Client) ListRoutes(ctx context.Context, tenantID string) ([]Route, error) {
	return listAll[Route](ctx, client, "/api/v1/tenants/"+tenantID+"/routes", nil)
}

// GetRoute は、Route を取得する。
func (client *Client) GetRoute(ctx context.Context, routeID string) (Route, error) {
	var route Route
	err := client.do(ctx, http.MethodGet, "/api/v1/routes/"+routeID, nil, nil, &route)
	return route, err
}

// UpdateRoute は、Route の届け先を付け替える。
func (client *Client) UpdateRoute(ctx context.Context, routeID string, request UpdateRouteRequest) (Route, error) {
	var route Route
	err := client.do(ctx, http.MethodPatch, "/api/v1/routes/"+routeID, nil, request, &route)
	return route, err
}

// DeleteRoute は、Route を消すよう頼む。
func (client *Client) DeleteRoute(ctx context.Context, routeID string) error {
	return client.do(ctx, http.MethodDelete, "/api/v1/routes/"+routeID, nil, nil, nil)
}
