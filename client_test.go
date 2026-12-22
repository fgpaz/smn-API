package smnapi

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// testAPIKey is a fake credential for the unit tests (the real SMN API key is
// never stored in the repository).
const testAPIKey = "test-api-key"

// fakeJWT builds an unsigned JWT with the given exp (unix seconds).
func fakeJWT(exp int64) string {
	enc := base64.RawURLEncoding
	header := enc.EncodeToString([]byte(`{"alg":"HS512"}`))
	payload := enc.EncodeToString([]byte(fmt.Sprintf(`{"sub":"anonymous1@null","exp":%d,"iat":%d}`, exp, exp-1000)))
	return header + "." + payload + ".firma"
}

type recorded struct {
	Method string
	Path   string
	Query  string
	Auth   string
	Body   string
	CT     string
	Accept string
}

func newServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, body string)) (*httptest.Server, *[]recorded, *atomic.Int64) {
	t.Helper()
	var mu = make(chan struct{}, 1)
	var log []recorded
	var creates atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		mu <- struct{}{}
		log = append(log, recorded{
			Method: r.Method,
			Path:   r.URL.EscapedPath(),
			Query:  r.URL.RawQuery,
			Auth:   r.Header.Get("Authorization"),
			Body:   body,
			CT:     r.Header.Get("Content-Type"),
			Accept: r.Header.Get("Accept"),
		})
		<-mu
		if r.URL.Path == "/users/create" {
			creates.Add(1)
		}
		handler(w, r, body)
	}))
	t.Cleanup(srv.Close)
	return srv, &log, &creates
}

func writeJSON(w http.ResponseWriter, s string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, s)
}

func TestSearchEscapesAndRanks(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		if r.URL.Path == "/users/create" {
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"anonymous1@null"}`)
			return
		}
		writeJSON(w, `[
			{"location_smn_api_id":5760,"location_name":"Aldea Buenos Aires Chico (Cushamen)","location_province":"Chubut","area_smn_api_id":797},
			{"location_smn_api_id":4864,"location_name":"Ciudad Autónoma de Buenos Aires (CABA)","location_province":"CABA","area_smn_api_id":762},
			{"location_smn_api_id":10821,"location_name":"Aeroparque Buenos Aires (CABA)","location_province":"CABA","area_smn_api_id":762}
		]`)
	})
	c := New(WithBaseURL(srv.URL + "/api"))
	results, err := c.SearchLocations(context.Background(), "Buenos Aires")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d results", len(results))
	}
	if got := (*recs)[0]; got.Method != http.MethodGet || got.Path != "/api/locations/search/Buenos%20Aires" {
		t.Fatalf("unexpected request: %+v", got)
	}
	if got := (*recs)[0]; got.Accept != "application/json" || got.Auth != "" {
		t.Fatalf("public search must not send Authorization and must accept json: %+v", got)
	}
	ranked := RankLocations(results, "Buenos Aires")
	if ranked[0].LocationSMNAPIID != 4864 {
		t.Fatalf("expected CABA first, got %+v", ranked[0])
	}
	if ranked[0].AreaSMNAPIID != 762 {
		t.Fatalf("area id lost: %+v", ranked[0])
	}
}

func TestNearestLocationQueryAndShape(t *testing.T) {
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		writeJSON(w, `{"coord":{"lat":-34.6217,"lon":-58.4258},"department":"CABA","id":4864,"name":"Ciudad Autónoma de Buenos Aires","province":"CABA","ref":{"area_id":762,"location_id":4864,"station":{"distance":6.38,"id":87585,"name":"BUENOS AIRES OBSERVATORIO"}},"type":"Ciudad"}`)
	})
	c := New(WithBaseURL(srv.URL + "/api/"))
	loc, err := c.NearestLocation(context.Background(), -34.6, -58.4)
	if err != nil || loc == nil {
		t.Fatalf("err=%v loc=%v", err, loc)
	}
	if loc.ID != 4864 || loc.Ref.AreaID != 762 || loc.Ref.Station == nil || loc.Ref.Station.Name != "BUENOS AIRES OBSERVATORIO" {
		t.Fatalf("unexpected detail: %+v", loc)
	}
	got := (*recs)[0]
	if got.Path != "/api/locations/coord" || got.Query != "lat=-34.6&lon=-58.4" {
		t.Fatalf("unexpected request: %+v", got)
	}
	place := NormalizeLocationDetail(*loc)
	if place.ID != 4864 || place.AreaID != 762 || place.Department != "CABA" || place.Station == nil {
		t.Fatalf("unexpected place: %+v", place)
	}
}

func TestTokenCachedAcrossCalls(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, creates := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch {
		case r.URL.Path == "/users/create":
			if !strings.Contains(body, `"device_type":"ANDROID"`) || !strings.Contains(body, `"password":"`+testAPIKey+`"`) {
				t.Errorf("unexpected create body: %s", body)
			}
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"anonymous1@null"}`)
		default:
			writeJSON(w, `{"temperature":13.1}`)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	for i := 0; i < 3; i++ {
		if _, err := c.Today(context.Background(), 137); err != nil {
			t.Fatal(err)
		}
	}
	if creates.Load() != 1 {
		t.Fatalf("expected 1 users/create call, got %d", creates.Load())
	}
	for _, r := range *recs {
		if r.Path == "/forecast/today/137" && r.Auth != "Bearer "+tok {
			t.Fatalf("expected Bearer token, got %q", r.Auth)
		}
	}
	if c.Token() != tok {
		t.Fatalf("Token() should expose the cached token")
	}
	u := c.User()
	if u == nil || u.Username != "anonymous1@null" || u.Role != "USER_ANONYMOUS" {
		t.Fatalf("unexpected cached user: %+v", u)
	}
}

func TestExpiredTokenIsRenewed(t *testing.T) {
	expired := fakeJWT(time.Now().Add(-2 * time.Hour).Unix())
	fresh := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, creates := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		if r.URL.Path == "/users/create" {
			writeJSON(w, `{"token":"`+fresh+`","role":"USER_ANONYMOUS","username":"anonymous2@null"}`)
			return
		}
		writeJSON(w, `[]`)
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey), WithToken(expired))
	if _, err := c.Favorites(context.Background()); err != nil {
		t.Fatal(err)
	}
	if creates.Load() != 1 {
		t.Fatalf("expected token renewal, creates=%d", creates.Load())
	}
	last := (*recs)[len(*recs)-1]
	if last.Auth != "Bearer "+fresh {
		t.Fatalf("expected fresh token, got %q", last.Auth)
	}
}

func TestReauthenticatesOnceOn403(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	var todayCalls atomic.Int64
	var creates atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/create":
			n := creates.Add(1)
			writeJSON(w, fmt.Sprintf(`{"token":"%s","role":"USER_ANONYMOUS","username":"u%d@null"}`, tok, n))
		case "/forecast/today/137":
			if todayCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusForbidden) // like no token
				return
			}
			writeJSON(w, `{"temperature":13.1}`)
		}
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	today, err := c.Today(context.Background(), 137)
	if err != nil || today == nil || today.Temperature != 13.1 {
		t.Fatalf("err=%v today=%v", err, today)
	}
	if creates.Load() != 2 {
		t.Fatalf("expected 2 users/create calls (initial + refresh), got %d", creates.Load())
	}
	if todayCalls.Load() != 2 {
		t.Fatalf("expected 2 today calls, got %d", todayCalls.Load())
	}
}

func TestNotFoundAndEmptyBodyReturnNil(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, _, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/forecast/today/999", "/alerts/4864", "/alerts/all/4864":
			w.WriteHeader(http.StatusNotFound)
		case "/alerts/short_term/137":
			w.WriteHeader(http.StatusOK) // 0 bytes
		case "/locations/favorites":
			w.WriteHeader(http.StatusOK) // 0 bytes
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	ctx := context.Background()
	if td, err := c.Today(ctx, 999); err != nil || td != nil {
		t.Fatalf("404 today: td=%v err=%v", td, err)
	}
	if al, err := c.Alerts(ctx, 4864); err != nil || al != nil {
		t.Fatalf("404 alerts: al=%v err=%v", al, err)
	}
	if al, err := c.AllAlerts(ctx, 4864); err != nil || al != nil {
		t.Fatalf("404 alerts/all: al=%v err=%v", al, err)
	}
	if acp, err := c.ShortTermAlert(ctx, 137); err != nil || acp != nil {
		t.Fatalf("empty short_term: acp=%v err=%v", acp, err)
	}
	if fav, err := c.Favorites(ctx); err != nil || fav != nil {
		t.Fatalf("empty favorites: fav=%v err=%v", fav, err)
	}
}

func TestRetriesOn5xx(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/forecast/updates":
			if calls.Add(1) < 3 {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = io.WriteString(w, "bad gateway")
				return
			}
			writeJSON(w, `{"day_part_update":"AFTERNOON"}`)
		}
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey), WithBackoff(time.Millisecond))
	up, err := c.ForecastUpdates(context.Background())
	if err != nil || up == nil || up.DayPartUpdate != "AFTERNOON" {
		t.Fatalf("up=%v err=%v", up, err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls, got %d", calls.Load())
	}
}

func TestRetryExhaustionReturnsError(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/create" {
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
			return
		}
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey), WithAttempts(3), WithBackoff(time.Millisecond))
	if _, err := c.Radars(context.Background()); err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 attempts, got %d", calls.Load())
	}
}

func TestClientErrorIsAPIErrorAndNotRetried(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/create" {
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
			return
		}
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, "bad request body")
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey), WithBackoff(time.Millisecond))
	_, err := c.Today(context.Background(), 137)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}
	if apiErr.StatusCode != 400 || apiErr.Body != "bad request body" || apiErr.Method != http.MethodGet || apiErr.Path != "forecast/today/137" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
	if calls.Load() != 1 {
		t.Fatalf("4xx must not be retried, calls=%d", calls.Load())
	}
}

func TestWeeklyAcceptsObjectAndArray(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, _, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/forecast/weekly/137":
			writeJSON(w, `{"updated_date":"2026-12-22 10:54:13","updated_date_string":"martes 22 de diciembre de 2026","forecasts":[{"forecast_date":"2026-12-22","temp_min":9.0,"temp_max":15.0,"afternoon":{"temperature":15.0,"weather_description":"Lluvias aisladas","weather_icon_id":72,"rain_probability_range":[40.00,70],"wind_deg":292.5,"wind_direction":"O","wind_speed_range":[23,31],"wind_gust_range":[60,69]},"night":null}]}`)
		case "/forecast/weekly/138":
			writeJSON(w, `[{"forecast_date":"2026-12-23","temp_min":1.0,"temp_max":2.0}]`)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	wk, err := c.Weekly(context.Background(), 137)
	if err != nil || wk == nil {
		t.Fatalf("err=%v wk=%v", err, wk)
	}
	if wk.UpdatedDate != "2026-12-22 10:54:13" || len(wk.Forecasts) != 1 || wk.Forecasts[0].Afternoon == nil || wk.Forecasts[0].Afternoon.WeatherIconID != 72 {
		t.Fatalf("unexpected weekly: %+v", wk)
	}
	if wk.Forecasts[0].Night != nil {
		t.Fatalf("expected nil night")
	}
	if got := wk.Forecasts[0].Afternoon.RainProbabilityRange; len(got) != 2 || got[0] != 40 || got[1] != 70 {
		t.Fatalf("decimal ranges not decoded: %v", got)
	}
	wk2, err := c.Weekly(context.Background(), 138)
	if err != nil || wk2 == nil || len(wk2.Forecasts) != 1 || wk2.Forecasts[0].ForecastDate != "2026-12-23" {
		t.Fatalf("array form: wk2=%+v err=%v", wk2, err)
	}
}

func TestAlertsEndpoints(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	payload := `{"updated_date":"2026-12-22 10:55:51","updated_date_string":"martes 22 de diciembre de 2026","reports":[{"event_type":{"id":41,"level":"TORMENTAS","type":"TORMENTAS","smn_api_id":41,"name":"Tormentas"},"levels":[{"description":"d","instruction":"i","level":{"enum":"ALERTA_RIESGO_POTENCIAL","id":3,"description":"Alerta Riesgo potencial","color":"yellow"}}]}],"warnings":[{"alert_date":"2026-12-22","alert_date_string":"mar. 22","max_level":{"enum":"ALERTA_RIESGO_POTENCIAL","id":3,"description":"Alerta Riesgo potencial","color":"yellow"},"events":[{"event":{"id":41,"level":"TORMENTAS","type":"TORMENTAS","smn_api_id":41,"name":"Tormentas"},"max_level":{"enum":"ALERTA_RIESGO_POTENCIAL","id":3,"description":"Alerta Riesgo potencial","color":"yellow"},"level_early_morning":null,"level_morning":null,"level_afternoon":{"enum":"NO_AVISO","id":1,"description":"No aviso","color":"green"},"level_night":{"enum":"ALERTA_RIESGO_POTENCIAL","id":3,"description":"Alerta Riesgo potencial","color":"yellow"}}]}]}`
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/alerts/762":
			writeJSON(w, payload)
		case "/alerts/all/762":
			writeJSON(w, `{"alerts":`+payload+`}`)
		case "/alerts/short_term/2195":
			writeJSON(w, `{"id":35386,"date":"2026-12-22 16:02:00","end_date":"2026-12-22 18:02:00","severity":"N","title":"TORMENTAS SEVERAS","instructions":"1- Seguí","partial":true,"geometry":{"type":"Polygon","coordinates":[[[-62.21,-31.32],[-62.18,-30.95],[-60.22,-30.84]]]},"zones":"SANTA FE"}`)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	ctx := context.Background()
	al, err := c.Alerts(ctx, 762)
	if err != nil || al == nil {
		t.Fatalf("err=%v al=%v", err, al)
	}
	if len(al.Reports) != 1 || al.Reports[0].EventType.SMNAPIID != 41 || al.Reports[0].Levels[0].Level.Color != "yellow" {
		t.Fatalf("unexpected reports: %+v", al.Reports)
	}
	if len(al.Warnings) != 1 || al.Warnings[0].Events[0].LevelAfternoon == nil || al.Warnings[0].Events[0].LevelAfternoon.Enum != "NO_AVISO" || al.Warnings[0].Events[0].LevelMorning != nil {
		t.Fatalf("unexpected warnings: %+v", al.Warnings)
	}
	all, err := c.AllAlerts(ctx, 762)
	if err != nil || all == nil || all.UpdatedDate != al.UpdatedDate || len(all.Warnings) != len(al.Warnings) {
		t.Fatalf("AllAlerts mismatch: all=%+v err=%v", all, err)
	}
	acp, err := c.ShortTermAlert(ctx, 2195)
	if err != nil || acp == nil {
		t.Fatalf("acp err=%v acp=%v", err, acp)
	}
	if acp.EndDate != "2026-12-22 18:02:00" || !acp.Partial || acp.Zones != "SANTA FE" || acp.Geometry.Type != "Polygon" {
		t.Fatalf("unexpected acp: %+v", acp)
	}
	ring, err := acp.Geometry.Polygon()
	if err != nil || len(ring) != 1 || len(ring[0]) != 3 {
		t.Fatalf("polygon decode: ring=%v err=%v", ring, err)
	}
	if _, err := (Geometry{Type: "Point", Coordinates: []byte(`[-58.4,-34.6]`)}).Polygon(); err == nil {
		t.Fatal("expected error decoding a non-Polygon geometry as Polygon")
	}
	// area id, not location id: endpoints are /alerts/<n> and /alerts/all/<n>
	var paths []string
	for _, r := range *recs {
		paths = append(paths, r.Method+" "+r.Path)
	}
	joined := strings.Join(paths, "\n")
	for _, want := range []string{"GET /alerts/762", "GET /alerts/all/762", "GET /alerts/short_term/2195"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing request %q in:\n%s", want, joined)
		}
	}
}

func TestFavoriteMutationsSendJSONArray(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		if r.URL.Path == "/users/create" {
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
			return
		}
		if r.URL.Path == "/locations/favorites" {
			writeJSON(w, `[{"location_smn_api_id":137,"location_name":"San Carlos de Bariloche (Bariloche)","location_province":"Río Negro","area_smn_api_id":832,"has_pin":true}]`)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	ctx := context.Background()
	for _, fn := range []func(context.Context, int) error{c.AddFavorite, c.PinFavorite, c.UnpinFavorite, c.RemoveFavorite} {
		if err := fn(ctx, 4864); err != nil {
			t.Fatal(err)
		}
	}
	favs, err := c.Favorites(ctx)
	if err != nil || len(favs) != 1 || !favs[0].HasPin || favs[0].LocationSMNAPIID != 137 {
		t.Fatalf("favs=%+v err=%v", favs, err)
	}
	want := []string{
		"POST /locations/favorites/add [4864]",
		"POST /locations/favorites/pin [4864]",
		"POST /locations/favorites/unpin [4864]",
		"POST /locations/favorites/remove [4864]",
	}
	var got []string
	for _, r := range *recs {
		if strings.HasPrefix(r.Path, "/locations/favorites/") {
			if r.CT != "application/json" {
				t.Fatalf("missing content-type: %+v", r)
			}
			got = append(got, r.Method+" "+r.Path+" "+r.Body)
		}
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestUserPreferenceBodies(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/users/last_location/save":
			writeJSON(w, `{"coord":{"lat":-41.1505,"lon":-71.2932},"department":"Bariloche","id":137,"name":"San Carlos de Bariloche","province":"Río Negro","ref":{"area_id":832,"location_id":137,"station":{"distance":10.83,"id":87765,"name":"BARILOCHE AERO"}},"type":"Ciudad"}`)
		default:
			w.WriteHeader(http.StatusOK)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	ctx := context.Background()
	if err := c.SaveNotifications(ctx, "push-1", true); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveFavoriteLocation(ctx, 137); err != nil {
		t.Fatal(err)
	}
	last, err := c.SaveLastLocation(ctx, -41.1335, -71.3103)
	if err != nil || last == nil || last.ID != 137 || last.Ref.AreaID != 832 {
		t.Fatalf("last=%+v err=%v", last, err)
	}
	got := map[string]string{}
	for _, r := range *recs {
		if strings.HasPrefix(r.Path, "/users/") && r.Path != "/users/create" {
			got[r.Method+" "+r.Path] = r.Body
		}
	}
	if got["POST /users/notifications/save"] != `{"push_token":"push-1","receive_push":true}` {
		t.Fatalf("notifications body: %q", got["POST /users/notifications/save"])
	}
	if got["POST /users/favorite_location/save"] != `{"smn_api_id":137}` {
		t.Fatalf("favorite_location body: %q", got["POST /users/favorite_location/save"])
	}
	if got["POST /users/last_location/save"] != `{"lat":-41.1335,"lon":-71.3103}` {
		t.Fatalf("last_location body: %q", got["POST /users/last_location/save"])
	}
}

func TestForecastMapAndAreasDecode(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, _, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/forecast/map":
			writeJSON(w, `{"geojson":{"type":"FeatureCollection","features":[{"type":"Feature","geometry":{"type":"Point","coordinates":[-68.0,-38.93]},"properties":{"iconId":13,"temperature":28.8,"name":"Cipolletti"}}]},"short_term_alerts":{"type":"FeatureCollection","features":[{"type":"Feature","geometry":{"type":"Polygon","coordinates":[[[-62.21,-31.32],[-62.18,-30.95],[-60.22,-30.84]]]},"properties":{"duration":"Publicado a las 16:02 Aviso válido por 2h","title":"TORMENTAS SEVERAS","zones":"SANTA FE: Castellanos."}}]}}`)
		case "/locations/areas/map":
			writeJSON(w, `[{"level":"ALERTA_RIESGO_POTENCIAL","id":3330,"name":"CACHI","level_alert":"ALERTA_RIESGO_POTENCIAL","level_warning":"NO_AVISO","level_cold":"SIN_EFECTO","level_heat":"MODERADO_ALTO","provinces":[{"id":66,"name":"Salta","departments":[{"id":484,"name":"Valles de Cachi"}]}],"alerts":["ALERTA_RIESGO_POTENCIAL","NO_AVISO","NO_AVISO"],"warnings":["NO_AVISO","NO_AVISO","NO_AVISO"],"alerts_events":[{"TORMENTAS":"ALERTA_RIESGO_POTENCIAL"},{}],"warnings_events":[{"TORMENTAS":"ALERTA_RIESGO_POTENCIAL"},{}],"geometry":{"type":"MultiPolygon","coordinates":[[[[-65.76,-24.04],[-65.76,-24.08],[-65.74,-24.08]]]]}}]`)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	fm, err := c.ForecastMap(context.Background())
	if err != nil || fm == nil {
		t.Fatalf("err=%v fm=%v", err, fm)
	}
	if len(fm.GeoJSON.Features) != 1 || fm.GeoJSON.Features[0].Properties.Name != "Cipolletti" || fm.GeoJSON.Features[0].Geometry.Type != "Point" {
		t.Fatalf("unexpected geojson: %+v", fm.GeoJSON)
	}
	if len(fm.ShortTermAlerts.Features) != 1 || fm.ShortTermAlerts.Features[0].Properties.Zones != "SANTA FE: Castellanos." {
		t.Fatalf("unexpected short_term_alerts: %+v", fm.ShortTermAlerts)
	}
	areas, err := c.AreaMap(context.Background())
	if err != nil || len(areas) != 1 {
		t.Fatalf("err=%v areas=%v", err, areas)
	}
	a := areas[0]
	if a.ID != 3330 || a.Name != "CACHI" || len(a.Provinces) != 1 || a.Provinces[0].Departments[0].Name != "Valles de Cachi" {
		t.Fatalf("unexpected area: %+v", a)
	}
	mp, err := a.Geometry.MultiPolygon()
	if err != nil || len(mp) != 1 || len(mp[0]) != 1 || len(mp[0][0]) != 3 {
		t.Fatalf("multipolygon decode: mp=%v err=%v", mp, err)
	}
}

func TestAllEndpointsMethodAndPath(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		path := r.URL.Path
		switch {
		case path == "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case path == "/authenticate":
			w.WriteHeader(http.StatusNoContent)
		case path == "/locations/search/Rosario":
			writeJSON(w, `[]`)
		case path == "/locations/coord", path == "/users/last_location/save":
			writeJSON(w, `{}`)
		case strings.HasPrefix(path, "/forecast/today/"), strings.HasPrefix(path, "/forecast/weekly/"),
			path == "/forecast/map", path == "/forecast/updates",
			strings.HasPrefix(path, "/alerts/"), strings.HasPrefix(path, "/alerts/all/"):
			writeJSON(w, `{}`)
		default:
			writeJSON(w, `[]`)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	ctx := context.Background()
	calls := []struct {
		name string
		call func() error
		want string
	}{
		{"SearchLocations", func() error { _, err := c.SearchLocations(ctx, "Rosario"); return err }, "GET /locations/search/Rosario"},
		{"NearestLocation", func() error { _, err := c.NearestLocation(ctx, -32.95, -60.65); return err }, "GET /locations/coord"},
		{"CreateUser", func() error { _, err := c.CreateUser(ctx); return err }, "POST /users/create"},
		{"Authenticate", func() error { _, err := c.Authenticate(ctx, "anonymous1@null"); return err }, "POST /authenticate"},
		{"Today", func() error { _, err := c.Today(ctx, 2278); return err }, "GET /forecast/today/2278"},
		{"Weekly", func() error { _, err := c.Weekly(ctx, 2278); return err }, "GET /forecast/weekly/2278"},
		{"ForecastMap", func() error { _, err := c.ForecastMap(ctx); return err }, "GET /forecast/map"},
		{"ForecastUpdates", func() error { _, err := c.ForecastUpdates(ctx); return err }, "GET /forecast/updates"},
		{"AreaMap", func() error { _, err := c.AreaMap(ctx); return err }, "GET /locations/areas/map"},
		{"Alerts", func() error { _, err := c.Alerts(ctx, 851); return err }, "GET /alerts/851"},
		{"AllAlerts", func() error { _, err := c.AllAlerts(ctx, 851); return err }, "GET /alerts/all/851"},
		{"ShortTermAlert", func() error { _, err := c.ShortTermAlert(ctx, 2278); return err }, "GET /alerts/short_term/2278"},
		{"Radars", func() error { _, err := c.Radars(ctx); return err }, "GET /radars/all"},
		{"Satellites", func() error { _, err := c.Satellites(ctx); return err }, "GET /satellites/all"},
		{"WRF", func() error { _, err := c.WRF(ctx); return err }, "GET /wrf/all"},
		{"Favorites", func() error { _, err := c.Favorites(ctx); return err }, "GET /locations/favorites"},
		{"AddFavorite", func() error { return c.AddFavorite(ctx, 1) }, "POST /locations/favorites/add"},
		{"RemoveFavorite", func() error { return c.RemoveFavorite(ctx, 1) }, "POST /locations/favorites/remove"},
		{"PinFavorite", func() error { return c.PinFavorite(ctx, 1) }, "POST /locations/favorites/pin"},
		{"UnpinFavorite", func() error { return c.UnpinFavorite(ctx, 1) }, "POST /locations/favorites/unpin"},
		{"SaveFavoriteLocation", func() error { return c.SaveFavoriteLocation(ctx, 1) }, "POST /users/favorite_location/save"},
		{"SaveLastLocation", func() error { _, err := c.SaveLastLocation(ctx, -34.6, -58.4); return err }, "POST /users/last_location/save"},
		{"SaveNotifications", func() error { return c.SaveNotifications(ctx, "tok", false) }, "POST /users/notifications/save"},
	}
	seen := map[string]bool{}
	for _, tc := range calls {
		if err := tc.call(); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		seen[tc.want] = true
	}
	if len(seen) != 23 {
		t.Fatalf("expected 23 distinct endpoints, got %d", len(seen))
	}
	var got []string
	for _, r := range *recs {
		got = append(got, r.Method+" "+r.Path)
	}
	joined := "\n" + strings.Join(got, "\n") + "\n"
	for want := range seen {
		if !strings.Contains(joined, "\n"+want+"\n") {
			t.Errorf("endpoint not called: %s", want)
		}
	}
	// authenticated requests must carry the bearer token
	for _, r := range *recs {
		if r.Path == "/users/create" || r.Path == "/authenticate" || strings.HasPrefix(r.Path, "/locations/search/") || r.Path == "/locations/coord" {
			continue
		}
		if r.Auth != "Bearer "+tok {
			t.Errorf("missing bearer on %s %s: %q", r.Method, r.Path, r.Auth)
		}
	}
}

func TestHelpers(t *testing.T) {
	if got := BaseName("San Carlos de Bariloche (Bariloche)"); got != "San Carlos de Bariloche" {
		t.Fatalf("BaseName=%q", got)
	}
	if got := BaseName("Sin sufijo"); got != "Sin sufijo" {
		t.Fatalf("BaseName=%q", got)
	}
	if !IsStation("Aeroparque Rosario") || !IsStation("Observatorio Córdoba") || IsStation("Rosario") {
		t.Fatalf("IsStation wrong")
	}
	if got := ApplyAlias("Capital Federal"); got != "Ciudad Autónoma de Buenos Aires" {
		t.Fatalf("ApplyAlias=%q", got)
	}
	if got := ApplyAlias("CABA"); got != "Ciudad Autónoma de Buenos Aires" {
		t.Fatalf("ApplyAlias=%q", got)
	}
	if got := ApplyAlias("bariloche"); got != "bariloche" {
		t.Fatalf("ApplyAlias=%q", got)
	}

	results := []Location{
		{LocationSMNAPIID: 1, LocationName: "Rosario de la Frontera", LocationProvince: "Salta", AreaSMNAPIID: 1},
		{LocationSMNAPIID: 2, LocationName: "Rosario", LocationProvince: "Santa Fe", AreaSMNAPIID: 2},
		{LocationSMNAPIID: 3, LocationName: "Aeroparque Rosario", LocationProvince: "Santa Fe", AreaSMNAPIID: 2},
	}
	ranked := RankLocations(results, "Rosario")
	if ranked[0].LocationSMNAPIID != 2 {
		t.Fatalf("expected Rosario first, got %+v", ranked[0])
	}
	if results[0].LocationSMNAPIID != 1 {
		t.Fatalf("RankLocations must not modify input")
	}

	urls := []string{
		"https://x/a_20260928_200000Z.png?X-Amz-Signature=1",
		"https://x/a_20260928_210612Z.png?X-Amz-Signature=2",
		"https://x/a_20260928_190000Z.png?X-Amz-Signature=3",
	}
	frames := SortFrames(urls)
	if !strings.Contains(frames[len(frames)-1], "210612Z.png") {
		t.Fatalf("sort failed: %v", frames)
	}
	if LatestFrame(urls) != frames[len(frames)-1] {
		t.Fatalf("latest mismatch")
	}
	if LatestFrame(nil) != "" {
		t.Fatalf("empty latest should be empty")
	}
}

func TestResolveWithTodaySkipsCandidatesWithoutData(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, _, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		switch r.URL.Path {
		case "/users/create":
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
		case "/locations/search/Rosario":
			writeJSON(w, `[
				{"location_smn_api_id":1,"location_name":"Rosario de la Frontera","location_province":"Salta","area_smn_api_id":1},
				{"location_smn_api_id":2,"location_name":"Rosario","location_province":"Santa Fe","area_smn_api_id":2}
			]`)
		case "/forecast/today/2":
			w.WriteHeader(http.StatusNotFound)
		case "/forecast/today/1":
			writeJSON(w, `{"temperature":30.5}`)
		}
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	res, err := c.ResolveWithToday(context.Background(), "Rosario")
	if err != nil || res == nil {
		t.Fatalf("res=%v err=%v", res, err)
	}
	// "Rosario" (id 2) is ranked first but has no today; the client falls back to id 1.
	if res.Location.LocationSMNAPIID != 1 || res.Today.Temperature != 30.5 {
		t.Fatalf("unexpected resolution: %+v", res)
	}
	if p := res.Location.Place(); p.ID != 1 || p.AreaID != 1 || p.Name != "Rosario de la Frontera" {
		t.Fatalf("unexpected place: %+v", p)
	}
}

func TestLocationDetailAcceptsObjectAndArray(t *testing.T) {
	srv, _, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		if strings.Contains(r.URL.RawQuery, "lat=-1") {
			writeJSON(w, `[{"id":4864,"name":"CABA","province":"CABA","ref":{"area_id":762}}]`)
			return
		}
		writeJSON(w, `{"id":137,"name":"Bariloche","province":"Río Negro","ref":{"area_id":832}}`)
	})
	c := New(WithBaseURL(srv.URL), WithAPIKey(testAPIKey))
	a, err := c.NearestLocation(context.Background(), -1, -1)
	if err != nil || a == nil || a.ID != 4864 || a.Ref.AreaID != 762 {
		t.Fatalf("array form: a=%+v err=%v", a, err)
	}
	b, err := c.NearestLocation(context.Background(), -2, -2)
	if err != nil || b == nil || b.ID != 137 || b.Ref.AreaID != 832 {
		t.Fatalf("object form: b=%+v err=%v", b, err)
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Setenv(EnvAPIKey, "")
	c := New()
	if c.BaseURL() != DefaultBaseURL {
		t.Fatalf("base url = %q", c.BaseURL())
	}
	if c.apiKey != "" {
		t.Fatalf("no API key must be embedded: %q", c.apiKey)
	}
	if APIKey() != "" {
		t.Fatalf("APIKey() must be empty without %s", EnvAPIKey)
	}
	if c.deviceType != DeviceTypeAndroid {
		t.Fatalf("unexpected device type")
	}
	if c.attempts != 4 || c.backoff != 500*time.Millisecond || c.http.Timeout != 40*time.Second {
		t.Fatalf("unexpected transport defaults: attempts=%d backoff=%v timeout=%v", c.attempts, c.backoff, c.http.Timeout)
	}
	if jwtExpiry("not-a-jwt") != (time.Time{}) {
		t.Fatalf("invalid jwt should have zero expiry")
	}
	if AppTimeout != 40*time.Second || RefetchInterval != 15*time.Minute ||
		WeatherForecastRefetchInterval != 5*time.Minute || AlertsRefetchInterval != 5*time.Minute ||
		ShortTermAlertRefetchInterval != 2*time.Minute {
		t.Fatalf("unexpected app timing constants")
	}
	if HTTPCodeOK != 200 || HTTPCodeNoContent != 204 || HTTPCodeUnauthorized != 401 || HTTPCodeNotFound != 404 || HTTPCodeError != 500 {
		t.Fatalf("unexpected HTTP constants")
	}
	if PollIntervals["short_term_alerts"] != 2*time.Minute || PollIntervals["today"] != 5*time.Minute || PollIntervals["weekly"] != 15*time.Minute {
		t.Fatalf("unexpected poll intervals")
	}
}

func TestEnvAndOptions(t *testing.T) {
	tok := fakeJWT(time.Now().Add(24 * time.Hour).Unix())
	srv, recs, _ := newServer(t, func(w http.ResponseWriter, r *http.Request, body string) {
		if r.URL.Path == "/api/users/create" {
			writeJSON(w, `{"token":"`+tok+`","role":"USER_ANONYMOUS","username":"u@null"}`)
			return
		}
		if r.URL.Path == "/api/locations/favorites" {
			writeJSON(w, `[]`)
			return
		}
		writeJSON(w, `{}`)
	})
	t.Setenv(EnvBaseURL, srv.URL+"/api")
	t.Setenv(EnvAPIKey, "api-key-from-env")
	c := New()
	if c.BaseURL() != srv.URL+"/api/" {
		t.Fatalf("SMN_BASE_URL not applied: %q", c.BaseURL())
	}
	if _, err := c.Favorites(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := c.AddFavorite(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	for _, r := range *recs {
		if r.Accept != "application/json" {
			t.Fatalf("missing Accept header: %+v", r)
		}
		if r.Path == "/api/users/create" {
			if !strings.Contains(r.Body, `"password":"api-key-from-env"`) || !strings.Contains(r.Body, `"device_type":"ANDROID"`) {
				t.Fatalf("unexpected create body: %s", r.Body)
			}
		}
		if r.Path == "/api/locations/favorites/add" {
			if r.CT != "application/json" || r.Body != "[7]" {
				t.Fatalf("unexpected add request: %+v", r)
			}
		}
	}

	// Explicit options override the environment and defaults.
	custom := New(WithBaseURL(srv.URL+"/api"), WithAPIKey("key-opt"), WithDeviceType(DeviceTypeIOS), WithAttempts(2), WithBackoff(0))
	if custom.apiKey != "key-opt" || custom.deviceType != DeviceTypeIOS || custom.attempts != 2 || custom.backoff != 0 {
		t.Fatalf("options not applied: %+v", custom)
	}
}

func TestMissingAPIKey(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	t.Setenv(EnvAPIKey, "")
	c := New(WithBaseURL(srv.URL))
	if _, err := c.Today(context.Background(), 137); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
	if _, err := c.Authenticate(context.Background(), "u@null"); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey on authenticate, got %v", err)
	}
	if _, err := c.CreateUser(context.Background()); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey on CreateUser, got %v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("no HTTP request should be made without the API key, got %d", hits.Load())
	}
	// Public endpoints still work without an API key.
	if _, err := c.SearchLocations(context.Background(), "x"); err != nil {
		t.Fatalf("public call failed: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected exactly one public request, got %d", hits.Load())
	}
}
