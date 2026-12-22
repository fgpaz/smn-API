package smnapi

import (
	"os"
	"time"
)

// Base URL and constants of the SMN mobile API, taken from the official SMN
// Android app (ar.gob.smn v0.1.0).
const (
	// DefaultBaseURL is the HTTP base of the SMN mobile API.
	DefaultBaseURL = "https://apimobilecloud.smn.gob.ar/api/"

	// EnvAPIKey is the environment variable that carries our own SMN API key.
	// The key was delivered directly by the SMN and is never stored in this
	// repository.
	EnvAPIKey = "SMN_APP_TOKEN"

	// EnvBaseURL overrides the API base URL.
	EnvBaseURL = "SMN_BASE_URL"

	// DeviceTypeAndroid and DeviceTypeIOS are the accepted values for the
	// device_type field of POST users/create (enum DeviceTypeEnum in the app).
	DeviceTypeAndroid = "ANDROID"
	DeviceTypeIOS     = "IOS"
)

// Timing and retry defaults. The first group mirrors the timing constants of
// the app (TIME_OUT, REFETCH_INTERVAL, WEATHER_FORECAST_REFETCH_INTERVAL,
// ALERTS_REFETCH_INTERVAL, SHORT_TERM_ALERT_REFETCH_INTERVAL).
var (
	// AppTimeout is the HTTP timeout used by the official app (TIME_OUT).
	AppTimeout = 40 * time.Second

	// RefetchInterval is the app's general refetch interval.
	RefetchInterval = 15 * time.Minute

	// WeatherForecastRefetchInterval is the app's forecast refetch interval.
	WeatherForecastRefetchInterval = 5 * time.Minute

	// AlertsRefetchInterval is the app's alerts refetch interval.
	AlertsRefetchInterval = 5 * time.Minute

	// ShortTermAlertRefetchInterval is the app's short-term alert (ACP)
	// refetch interval.
	ShortTermAlertRefetchInterval = 2 * time.Minute
)

// HTTP status codes the official app recognises (HTTP_CODE constant).
const (
	HTTPCodeOK           = 200
	HTTPCodeNoContent    = 204
	HTTPCodeUnauthorized = 401
	HTTPCodeNotFound     = 404
	HTTPCodeError        = 500
)

// LocationAliases maps common names that the API does not resolve by itself to
// a searchable name.
var LocationAliases = map[string]string{
	"capital federal": "Ciudad Autónoma de Buenos Aires",
	"caba":            "Ciudad Autónoma de Buenos Aires",
	"capital":         "Ciudad Autónoma de Buenos Aires",
}

// StationMarkers identifies search results that are weather stations or
// landmarks instead of a locality.
var StationMarkers = []string{
	"observatorio",
	"aeroparque",
	"aeropuerto",
	"estación",
	"estacion",
	"base",
	"faro",
}

// PollIntervals are the recommended minimum polling intervals per resource
// (derived from the app's refetch intervals and the cadence of each product).
var PollIntervals = map[string]time.Duration{
	"short_term_alerts": ShortTermAlertRefetchInterval,
	"area_alerts":       AlertsRefetchInterval,
	"today":             WeatherForecastRefetchInterval,
	"weekly":            RefetchInterval,
}

// APIKey returns our SMN API key from the SMN_APP_TOKEN environment variable.
// The key is our own credential, delivered directly by the SMN; it is not part
// of this repository.
func APIKey() string {
	return os.Getenv(EnvAPIKey)
}
