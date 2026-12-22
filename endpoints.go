// Endpoints of the SMN mobile API (the 23 endpoints found in ar.gob.smn
// v0.1.0; see docs/ENDPOINTS.md).
package smnapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// ---------------------------------------------------------------------------
// Public endpoints
// ---------------------------------------------------------------------------

// SearchLocations calls GET locations/search/{text}. It is public (no JWT).
// Results come in arbitrary order; use RankLocations to sort them by
// relevance.
func (c *Client) SearchLocations(ctx context.Context, text string) ([]Location, error) {
	var out []Location
	_, err := c.request(ctx, http.MethodGet, "locations/search/"+url.PathEscape(text), nil, false, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// NearestLocation calls GET locations/coord?lat=&lon= (public).
func (c *Client) NearestLocation(ctx context.Context, lat, lon float64) (*LocationDetail, error) {
	q := url.Values{}
	q.Set("lat", formatCoord(lat))
	q.Set("lon", formatCoord(lon))
	path := "locations/coord?" + q.Encode()
	var out LocationDetail
	decoded, err := c.request(ctx, http.MethodGet, path, nil, false, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// formatCoord formats a coordinate without scientific notation and without
// trailing zeros.
func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// ---------------------------------------------------------------------------
// Authenticated endpoints: forecast
// ---------------------------------------------------------------------------

// Today calls GET forecast/today/{location_id}: current conditions.
func (c *Client) Today(ctx context.Context, locationID int) (*Today, error) {
	var out Today
	decoded, err := c.request(ctx, http.MethodGet, fmt.Sprintf("forecast/today/%d", locationID), nil, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// Weekly calls GET forecast/weekly/{location_id}: daily forecast.
func (c *Client) Weekly(ctx context.Context, locationID int) (*Weekly, error) {
	var out Weekly
	decoded, err := c.request(ctx, http.MethodGet, fmt.Sprintf("forecast/weekly/%d", locationID), nil, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// ForecastMap calls GET forecast/map: city temperature points and short-term
// (ACP) alert polygons.
func (c *Client) ForecastMap(ctx context.Context) (*ForecastMap, error) {
	var out ForecastMap
	decoded, err := c.request(ctx, http.MethodGet, "forecast/map", nil, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// ForecastUpdates calls GET forecast/updates: timestamps of the last updates.
func (c *Client) ForecastUpdates(ctx context.Context) (*ForecastUpdates, error) {
	var out ForecastUpdates
	decoded, err := c.request(ctx, http.MethodGet, "forecast/updates", nil, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// ---------------------------------------------------------------------------
// Authenticated endpoints: alerts and areas
// ---------------------------------------------------------------------------

// AreaMap calls GET locations/areas/map: all alert areas (~171) with levels,
// provinces/departments and geometry.
func (c *Client) AreaMap(ctx context.Context) ([]Area, error) {
	var out []Area
	_, err := c.request(ctx, http.MethodGet, "locations/areas/map", nil, true, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Alerts calls GET alerts/{area_id}. It takes an AREA id (area_smn_api_id),
// not a location id; a location id returns 404 (nil, nil).
func (c *Client) Alerts(ctx context.Context, areaID int) (*Alerts, error) {
	var out Alerts
	decoded, err := c.request(ctx, http.MethodGet, fmt.Sprintf("alerts/%d", areaID), nil, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// AllAlerts calls GET alerts/all/{area_id} (same payload as Alerts, wrapped in
// {"alerts": {...}} on the wire) and returns the unwrapped object.
func (c *Client) AllAlerts(ctx context.Context, areaID int) (*Alerts, error) {
	var wrap struct {
		Alerts *Alerts `json:"alerts"`
	}
	decoded, err := c.request(ctx, http.MethodGet, fmt.Sprintf("alerts/all/%d", areaID), nil, true, &wrap)
	if err != nil || !decoded {
		return nil, err
	}
	return wrap.Alerts, nil
}

// ShortTermAlert calls GET alerts/short_term/{location_id} (ACP). It takes a
// LOCATION id and returns nil when there is no active ACP for that location.
func (c *Client) ShortTermAlert(ctx context.Context, locationID int) (*ShortTermAlert, error) {
	var out ShortTermAlert
	decoded, err := c.request(ctx, http.MethodGet, fmt.Sprintf("alerts/short_term/%d", locationID), nil, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

// ---------------------------------------------------------------------------
// Authenticated endpoints: images
// ---------------------------------------------------------------------------

// Radars calls GET radars/all. The returned frame URLs are presigned and
// expire (about 60 hours).
func (c *Client) Radars(ctx context.Context) ([]Radar, error) {
	var out []Radar
	_, err := c.request(ctx, http.MethodGet, "radars/all", nil, true, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Satellites calls GET satellites/all.
func (c *Client) Satellites(ctx context.Context) ([]Satellite, error) {
	var out []Satellite
	_, err := c.request(ctx, http.MethodGet, "satellites/all", nil, true, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// WRF calls GET wrf/all: grouped WRF model images.
func (c *Client) WRF(ctx context.Context) ([]NumericalModel, error) {
	var out []NumericalModel
	_, err := c.request(ctx, http.MethodGet, "wrf/all", nil, true, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Authenticated endpoints: favorites
// ---------------------------------------------------------------------------

// Favorites calls GET locations/favorites.
func (c *Client) Favorites(ctx context.Context) ([]Favorite, error) {
	var out []Favorite
	_, err := c.request(ctx, http.MethodGet, "locations/favorites", nil, true, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) favoriteAction(ctx context.Context, action string, locationID int) error {
	_, err := c.request(ctx, http.MethodPost, "locations/favorites/"+action, []int{locationID}, true, nil)
	return err
}

// AddFavorite calls POST locations/favorites/add with body [location_id].
func (c *Client) AddFavorite(ctx context.Context, locationID int) error {
	return c.favoriteAction(ctx, "add", locationID)
}

// RemoveFavorite calls POST locations/favorites/remove with body [location_id].
func (c *Client) RemoveFavorite(ctx context.Context, locationID int) error {
	return c.favoriteAction(ctx, "remove", locationID)
}

// PinFavorite calls POST locations/favorites/pin with body [location_id].
func (c *Client) PinFavorite(ctx context.Context, locationID int) error {
	return c.favoriteAction(ctx, "pin", locationID)
}

// UnpinFavorite calls POST locations/favorites/unpin with body [location_id].
func (c *Client) UnpinFavorite(ctx context.Context, locationID int) error {
	return c.favoriteAction(ctx, "unpin", locationID)
}

// ---------------------------------------------------------------------------
// Authenticated endpoints: user preferences
// ---------------------------------------------------------------------------

type saveFavoriteLocationRequest struct {
	SMNAPIID int `json:"smn_api_id"`
}

// SaveFavoriteLocation calls POST users/favorite_location/save with body
// {"smn_api_id": id}.
func (c *Client) SaveFavoriteLocation(ctx context.Context, smnAPIID int) error {
	_, err := c.request(ctx, http.MethodPost, "users/favorite_location/save", saveFavoriteLocationRequest{SMNAPIID: smnAPIID}, true, nil)
	return err
}

type saveLastLocationRequest struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// SaveLastLocation calls POST users/last_location/save with body
// {"lat": lat, "lon": lon}. The API answers with the nearest location detail
// (same shape as GET locations/coord).
func (c *Client) SaveLastLocation(ctx context.Context, lat, lon float64) (*LocationDetail, error) {
	var out LocationDetail
	decoded, err := c.request(ctx, http.MethodPost, "users/last_location/save", saveLastLocationRequest{Lat: lat, Lon: lon}, true, &out)
	if err != nil || !decoded {
		return nil, err
	}
	return &out, nil
}

type saveNotificationsRequest struct {
	PushToken   string `json:"push_token"`
	ReceivePush bool   `json:"receive_push"`
}

// SaveNotifications calls POST users/notifications/save with body
// {"push_token": ..., "receive_push": ...}.
func (c *Client) SaveNotifications(ctx context.Context, pushToken string, receivePush bool) error {
	_, err := c.request(ctx, http.MethodPost, "users/notifications/save", saveNotificationsRequest{PushToken: pushToken, ReceivePush: receivePush}, true, nil)
	return err
}
