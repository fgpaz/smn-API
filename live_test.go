package smnapi

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// Live integration tests against https://apimobilecloud.smn.gob.ar/api.
// Run with:  SMN_LIVE=1 go test ./... -v
func liveClient(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("SMN_LIVE") != "1" {
		t.Skip("live tests disabled (set SMN_LIVE=1)")
	}
	return New()
}

func TestLiveCreateUser(t *testing.T) {
	c := liveClient(t)
	u, err := c.CreateUser(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if u == nil || u.Token == "" || u.Username == "" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if u.Role != "USER_ANONYMOUS" {
		t.Fatalf("unexpected role: %q", u.Role)
	}
	if exp := jwtExpiry(u.Token); exp.IsZero() || !exp.After(time.Now()) {
		t.Fatalf("unexpected token expiry: %v", exp)
	}
}

func TestLivePublicSearchAndCoord(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()

	res, err := c.SearchLocations(ctx, "Buenos Aires")
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 {
		t.Fatal("search returned no results")
	}
	ranked := RankLocations(res, "Buenos Aires")
	if ranked[0].LocationSMNAPIID != 4864 || !strings.HasPrefix(ranked[0].LocationName, "Ciudad") {
		t.Fatalf("expected CABA first, got %+v", ranked[0])
	}

	// The alias "Capital Federal" is not resolved by the API itself.
	if raw, err := c.SearchLocations(ctx, "Capital Federal"); err != nil || len(raw) != 0 {
		t.Fatalf("expected empty raw search for Capital Federal (alias is client-side), got %v err=%v", raw, err)
	}
	loc, err := c.ResolveLocation(ctx, "Capital Federal")
	if err != nil || loc == nil || loc.LocationSMNAPIID != 4864 {
		t.Fatalf("alias resolution failed: loc=%+v err=%v", loc, err)
	}

	near, err := c.NearestLocation(ctx, -34.6, -58.4)
	if err != nil || near == nil {
		t.Fatalf("nearest err=%v near=%v", err, near)
	}
	if near.ID != 4864 || near.Ref.AreaID != 762 {
		t.Fatalf("unexpected nearest: %+v", near)
	}
	if near.Ref.Station == nil || near.Ref.Station.Name == "" {
		t.Fatalf("expected station info: %+v", near.Ref)
	}
}

func TestLiveForecast(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()

	rt, err := c.ResolveWithToday(ctx, "Bariloche")
	if err != nil || rt == nil {
		t.Fatalf("resolve with today err=%v res=%v", err, rt)
	}
	if rt.Location.LocationSMNAPIID != 137 {
		t.Fatalf("expected Bariloche id 137, got %+v", rt.Location)
	}
	td := rt.Today
	if td.Temperature == 0 && td.WeatherDescription == "" {
		t.Fatalf("unexpected today: %+v", td)
	}
	if td.LocationSMNAPIID != 137 || td.UpdatedDate == "" || td.WeatherIconID == 0 {
		t.Fatalf("unexpected today fields: %+v", td)
	}

	wk, err := c.Weekly(ctx, 137)
	if err != nil || wk == nil {
		t.Fatalf("weekly err=%v wk=%v", err, wk)
	}
	if wk.UpdatedDate == "" || len(wk.Forecasts) == 0 {
		t.Fatalf("unexpected weekly: %+v", wk)
	}
	for _, d := range wk.Forecasts {
		if d.ForecastDate == "" {
			t.Fatalf("day without date: %+v", d)
		}
	}

	fm, err := c.ForecastMap(ctx)
	if err != nil || fm == nil {
		t.Fatalf("forecast map err=%v fm=%v", err, fm)
	}
	if len(fm.GeoJSON.Features) == 0 {
		t.Fatal("forecast map without temperature points")
	}
	if fm.GeoJSON.Features[0].Geometry.Type != "Point" {
		t.Fatalf("unexpected geometry: %+v", fm.GeoJSON.Features[0].Geometry)
	}

	up, err := c.ForecastUpdates(ctx)
	if err != nil || up == nil {
		t.Fatalf("forecast updates err=%v up=%v", err, up)
	}
	if up.DayPartUpdate == "" || up.LastCurrentForecastUpdate == "" {
		t.Fatalf("unexpected updates: %+v", up)
	}
}

func TestLiveAreasAndAlerts(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()

	areas, err := c.AreaMap(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(areas) < 100 {
		t.Fatalf("expected ~171 areas, got %d", len(areas))
	}
	var found bool
	for _, a := range areas {
		if a.ID == 762 {
			found = true
			if a.Name == "" || a.Geometry.Type != "MultiPolygon" {
				t.Fatalf("unexpected area 762: %+v", a)
			}
		}
	}
	if !found {
		t.Fatal("area 762 (CABA) not found")
	}

	al, err := c.Alerts(ctx, 762)
	if err != nil || al == nil {
		t.Fatalf("alerts err=%v al=%v", err, al)
	}
	if al.UpdatedDate == "" || len(al.Warnings) == 0 {
		t.Fatalf("unexpected alerts: %+v", al)
	}
	all, err := c.AllAlerts(ctx, 762)
	if err != nil || all == nil || all.UpdatedDate != al.UpdatedDate {
		t.Fatalf("alerts/all mismatch: all=%+v err=%v", all, err)
	}
	// A location id is not an area id: the API answers 404 and the client
	// returns (nil, nil).
	if bad, err := c.Alerts(ctx, 4864); err != nil || bad != nil {
		t.Fatalf("expected nil,nil for location id on alerts, got %+v err=%v", bad, err)
	}

	// Short-term alerts are addressed by location id. There may or may not be
	// an active ACP right now.
	acp, err := c.ShortTermAlert(ctx, 2195) // Santa Fe (Capital)
	if err != nil {
		t.Fatal(err)
	}
	if acp != nil {
		if acp.Title == "" || acp.EndDate == "" || acp.Geometry.Type == "" {
			t.Fatalf("unexpected ACP: %+v", acp)
		}
		if _, err := acp.Geometry.Polygon(); err != nil {
			t.Fatalf("ACP polygon decode: %v", err)
		}
	}
}

func TestLiveImages(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()

	radars, err := c.Radars(ctx)
	if err != nil || len(radars) == 0 {
		t.Fatalf("radars err=%v len=%d", err, len(radars))
	}
	var frames int
	for _, r := range radars {
		if r.Identifier == "" || r.Name == "" {
			t.Fatalf("unexpected radar: %+v", r)
		}
		frames += len(r.URLs)
	}
	if frames == 0 {
		t.Fatal("radars without frames")
	} else {
		for _, r := range radars {
			if len(r.URLs) > 0 {
				if latest := LatestFrame(r.URLs); !strings.HasPrefix(latest, "https://") {
					t.Fatalf("unexpected latest radar frame: %q", latest)
				}
				break
			}
		}
	}

	sats, err := c.Satellites(ctx)
	if err != nil || len(sats) == 0 {
		t.Fatalf("satellites err=%v len=%d", err, len(sats))
	}
	if sats[0].Identifier == "" || sats[0].Region == "" {
		t.Fatalf("unexpected satellite: %+v", sats[0])
	}

	wrf, err := c.WRF(ctx)
	if err != nil || len(wrf) == 0 {
		t.Fatalf("wrf err=%v len=%d", err, len(wrf))
	}
	if wrf[0].Title == "" {
		t.Fatalf("unexpected wrf: %+v", wrf[0])
	}
}

func TestLiveFavoritesRoundTrip(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()
	const id = 137 // San Carlos de Bariloche

	// Clean slate for the anonymous user.
	_ = c.RemoveFavorite(ctx, id)

	if err := c.AddFavorite(ctx, id); err != nil {
		t.Fatal(err)
	}
	favs, err := c.Favorites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(favs) != 1 || favs[0].LocationSMNAPIID != id || favs[0].HasPin {
		t.Fatalf("after add: %+v", favs)
	}
	if err := c.PinFavorite(ctx, id); err != nil {
		t.Fatal(err)
	}
	favs, err = c.Favorites(ctx)
	if err != nil || len(favs) != 1 || !favs[0].HasPin {
		t.Fatalf("after pin: favs=%+v err=%v", favs, err)
	}
	if err := c.UnpinFavorite(ctx, id); err != nil {
		t.Fatal(err)
	}
	favs, err = c.Favorites(ctx)
	if err != nil || len(favs) != 1 || favs[0].HasPin {
		t.Fatalf("after unpin: favs=%+v err=%v", favs, err)
	}
	if err := c.RemoveFavorite(ctx, id); err != nil {
		t.Fatal(err)
	}
	favs, err = c.Favorites(ctx)
	if err != nil || len(favs) != 0 {
		t.Fatalf("after remove: favs=%+v err=%v", favs, err)
	}
}

func TestLiveUserPreferencesAndAuthenticate(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()

	if err := c.SaveNotifications(ctx, "smn-api-live-test", false); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveFavoriteLocation(ctx, 137); err != nil {
		t.Fatal(err)
	}
	last, err := c.SaveLastLocation(ctx, -34.6, -58.4)
	if err != nil || last == nil || last.ID != 4864 || last.Ref.AreaID != 762 {
		t.Fatalf("save last location: last=%+v err=%v", last, err)
	}

	u, err := c.CreateUser(ctx)
	if err != nil {
		t.Fatal(err)
	}
	auth, err := c.Authenticate(ctx, u.Username)
	if err != nil {
		t.Fatal(err)
	}
	// The anonymous app reports 204 without body for this call.
	if auth != nil && auth.Token == "" {
		t.Fatalf("authenticate returned an empty token object: %+v", auth)
	}
}
