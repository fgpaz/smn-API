package smnapi

import (
	"encoding/json"
	"errors"
	"strings"
)

// Geometry is a GeoJSON geometry. Coordinates keeps the raw JSON so callers can
// decode it as Polygon, MultiPolygon, Point, etc. without losing precision.
type Geometry struct {
	Type        string          `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}

// Polygon decodes Coordinates as a GeoJSON Polygon ([][][]float64).
func (g Geometry) Polygon() ([][][]float64, error) {
	if g.Type != "Polygon" {
		return nil, errors.New("smnapi: geometry is not a Polygon")
	}
	var out [][][]float64
	if err := json.Unmarshal(g.Coordinates, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MultiPolygon decodes Coordinates as a GeoJSON MultiPolygon ([][][][]float64).
func (g Geometry) MultiPolygon() ([][][][]float64, error) {
	if g.Type != "MultiPolygon" {
		return nil, errors.New("smnapi: geometry is not a MultiPolygon")
	}
	var out [][][][]float64
	if err := json.Unmarshal(g.Coordinates, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FeatureCollection is a GeoJSON FeatureCollection of T.
type FeatureCollection[T any] struct {
	Type     string `json:"type"`
	Features []T    `json:"features"`
}

// User is the response of POST users/create (and the anonymous identity that
// owns the JWT).
type User struct {
	Token    string `json:"token"`
	Role     string `json:"role"`
	Username string `json:"username"`
}

// Location is a search result or favorite entry.
type Location struct {
	LocationSMNAPIID int    `json:"location_smn_api_id"`
	LocationName     string `json:"location_name"`
	LocationProvince string `json:"location_province"`
	AreaSMNAPIID     int    `json:"area_smn_api_id"`
	HasPin           bool   `json:"has_pin,omitempty"`
}

// Favorite is an entry of GET locations/favorites.
type Favorite struct {
	LocationSMNAPIID int    `json:"location_smn_api_id"`
	LocationName     string `json:"location_name"`
	LocationProvince string `json:"location_province"`
	AreaSMNAPIID     int    `json:"area_smn_api_id"`
	HasPin           bool   `json:"has_pin"`
}

// Coord is a geographic coordinate.
type Coord struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Station is the closest weather station reported by the API.
type Station struct {
	Distance float64 `json:"distance"`
	ID       int     `json:"id"`
	Name     string  `json:"name"`
}

// LocationRef is the ref object returned by GET locations/coord and
// POST users/last_location/save.
type LocationRef struct {
	AreaID     int      `json:"area_id"`
	LocationID int      `json:"location_id"`
	Station    *Station `json:"station"`
}

// LocationDetail is the response of GET locations/coord and
// POST users/last_location/save.
type LocationDetail struct {
	Coord      Coord       `json:"coord"`
	Department string      `json:"department"`
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	Province   string      `json:"province"`
	Ref        LocationRef `json:"ref"`
	Type       string      `json:"type"`
}

// UnmarshalJSON accepts the documented object and also a one-element array,
// which some responses of GET locations/coord used historically.
func (d *LocationDetail) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		var arr []LocationDetail
		if err := json.Unmarshal(data, &arr); err != nil {
			return err
		}
		if len(arr) > 0 {
			*d = arr[0]
		}
		return nil
	}
	type alias LocationDetail
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*d = LocationDetail(a)
	return nil
}

// Today is the response of GET forecast/today/{location_id}.
type Today struct {
	UpdatedDate        string   `json:"updated_date"`
	UpdatedDateString  string   `json:"updated_date_string"`
	Humidity           float64  `json:"humidity"`
	Pressure           float64  `json:"pressure"`
	FeelsLike          *float64 `json:"feels_like"`
	Temperature        float64  `json:"temperature"`
	Visibility         float64  `json:"visibility"`
	WeatherDescription string   `json:"weather_description"`
	WeatherIconID      int      `json:"weather_icon_id"`
	WindDeg            float64  `json:"wind_deg"`
	WindDirection      string   `json:"wind_direction"`
	WindSpeed          float64  `json:"wind_speed"`
	StationName        string   `json:"station_name"`
	StationDistance    float64  `json:"station_distance"`
	LocationSMNAPIID   int      `json:"location_smn_api_id"`
	LocationProvince   string   `json:"location_province"`
	LocationName       string   `json:"location_name"`
	AreaSMNAPIID       int      `json:"area_smn_api_id"`
	Antartida          bool     `json:"antartida"`
}

// ForecastPeriod is one of the four periods of a daily forecast.
type ForecastPeriod struct {
	Temperature        float64 `json:"temperature"`
	WeatherDescription string  `json:"weather_description"`
	WeatherIconID      int     `json:"weather_icon_id"`
	// The API may send whole values as decimals (e.g. 40.00), so the ranges
	// are float64 instead of int.
	RainProbabilityRange []float64 `json:"rain_probability_range"`
	WindDeg              float64   `json:"wind_deg"`
	WindDirection        string    `json:"wind_direction"`
	WindSpeedRange       []float64 `json:"wind_speed_range"`
	WindGustRange        []float64 `json:"wind_gust_range"`
}

// DailyForecast is one day of GET forecast/weekly/{location_id}.
type DailyForecast struct {
	ForecastDate       string          `json:"forecast_date"`
	ForecastDateString string          `json:"forecast_date_string"`
	TempMin            float64         `json:"temp_min"`
	TempMax            float64         `json:"temp_max"`
	EarlyMorning       *ForecastPeriod `json:"early_morning"`
	Morning            *ForecastPeriod `json:"morning"`
	Afternoon          *ForecastPeriod `json:"afternoon"`
	Night              *ForecastPeriod `json:"night"`
}

// Weekly is the response of GET forecast/weekly/{location_id}. The API returns
// an object with updated_date, updated_date_string and forecasts; some
// historical responses were plain arrays, which UnmarshalJSON also accepts.
type Weekly struct {
	UpdatedDate       string          `json:"updated_date"`
	UpdatedDateString string          `json:"updated_date_string"`
	Forecasts         []DailyForecast `json:"forecasts"`
}

// UnmarshalJSON accepts either the documented object or a bare array of days.
func (w *Weekly) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		var days []DailyForecast
		if err := json.Unmarshal(data, &days); err != nil {
			return err
		}
		w.Forecasts = days
		return nil
	}
	type alias Weekly
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*w = Weekly(a)
	return nil
}

// ForecastPointProperties are the properties of a point of forecast/map.
type ForecastPointProperties struct {
	IconID      int     `json:"iconId"`
	Temperature float64 `json:"temperature"`
	Name        string  `json:"name"`
}

// ForecastPoint is a city point in forecast/map.geojson.
type ForecastPoint struct {
	Type       string                  `json:"type"`
	Geometry   Geometry                `json:"geometry"`
	Properties ForecastPointProperties `json:"properties"`
}

// ShortTermAlertFeatureProperties are the properties of an ACP polygon in
// forecast/map.short_term_alerts.
type ShortTermAlertFeatureProperties struct {
	Duration string `json:"duration"`
	Title    string `json:"title"`
	Zones    string `json:"zones"`
}

// ShortTermAlertFeature is a short-term alert polygon.
type ShortTermAlertFeature struct {
	Type       string                          `json:"type"`
	Geometry   Geometry                        `json:"geometry"`
	Properties ShortTermAlertFeatureProperties `json:"properties"`
}

// ForecastMap is the response of GET forecast/map.
type ForecastMap struct {
	GeoJSON         FeatureCollection[ForecastPoint]         `json:"geojson"`
	ShortTermAlerts FeatureCollection[ShortTermAlertFeature] `json:"short_term_alerts"`
}

// ForecastUpdates is the response of GET forecast/updates.
type ForecastUpdates struct {
	LastCurrentForecastUpdate string `json:"last_current_forecast_update"`
	LastAlertsUpdate          string `json:"last_alerts_update"`
	LastAlertsWarningUpdate   string `json:"last_alerts_warning_update"`
	LastExtremeTempUpdate     string `json:"last_extreme_temp_update"`
	LastAlertShortTermUpdate  string `json:"last_alert_short_term_update"`
	DayPartUpdate             string `json:"day_part_update"`
}

// AlertLevel is a level object used by alerts and warnings.
type AlertLevel struct {
	Enum        string `json:"enum"`
	ID          int    `json:"id"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

// EventType is the type of meteorological event of an alert report.
type EventType struct {
	ID       int    `json:"id"`
	Level    string `json:"level"`
	Type     string `json:"type"`
	SMNAPIID int    `json:"smn_api_id"`
	Name     string `json:"name"`
}

// AlertReportLevel is one level entry of an alert report.
type AlertReportLevel struct {
	Description string     `json:"description"`
	Instruction string     `json:"instruction"`
	Level       AlertLevel `json:"level"`
}

// AlertReport is a report of GET alerts/{area_id} and alerts/all/{area_id}.
type AlertReport struct {
	EventType EventType          `json:"event_type"`
	Levels    []AlertReportLevel `json:"levels"`
}

// AlertWarningEvent is one event of a daily warning.
type AlertWarningEvent struct {
	Event             EventType   `json:"event"`
	MaxLevel          AlertLevel  `json:"max_level"`
	LevelEarlyMorning *AlertLevel `json:"level_early_morning"`
	LevelMorning      *AlertLevel `json:"level_morning"`
	LevelAfternoon    *AlertLevel `json:"level_afternoon"`
	LevelNight        *AlertLevel `json:"level_night"`
}

// AlertWarning is the daily warning summary of a report.
type AlertWarning struct {
	AlertDate       string              `json:"alert_date"`
	AlertDateString string              `json:"alert_date_string"`
	MaxLevel        AlertLevel          `json:"max_level"`
	Events          []AlertWarningEvent `json:"events"`
}

// Alerts is the payload of GET alerts/{area_id} and of the alerts object
// returned by GET alerts/all/{area_id}.
type Alerts struct {
	UpdatedDate       string         `json:"updated_date"`
	UpdatedDateString string         `json:"updated_date_string"`
	Reports           []AlertReport  `json:"reports"`
	Warnings          []AlertWarning `json:"warnings"`
}

// ShortTermAlert is the response of GET alerts/short_term/{location_id}.
type ShortTermAlert struct {
	ID           int      `json:"id"`
	Date         string   `json:"date"`
	EndDate      string   `json:"end_date"`
	Severity     string   `json:"severity"`
	Title        string   `json:"title"`
	Instructions string   `json:"instructions"`
	Partial      bool     `json:"partial"`
	Geometry     Geometry `json:"geometry"`
	Zones        string   `json:"zones"`
}

// AreaDepartment is a department inside an alert area.
type AreaDepartment struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// AreaProvince is a province inside an alert area.
type AreaProvince struct {
	ID          int              `json:"id"`
	Name        string           `json:"name"`
	Departments []AreaDepartment `json:"departments"`
}

// Area is one item of GET locations/areas/map.
type Area struct {
	Level          string              `json:"level"`
	ID             int                 `json:"id"`
	Name           string              `json:"name"`
	LevelAlert     string              `json:"level_alert"`
	LevelWarning   string              `json:"level_warning"`
	LevelCold      string              `json:"level_cold"`
	LevelHeat      string              `json:"level_heat"`
	Provinces      []AreaProvince      `json:"provinces"`
	Alerts         []string            `json:"alerts"`
	Warnings       []string            `json:"warnings"`
	AlertsEvents   []map[string]string `json:"alerts_events"`
	WarningsEvents []map[string]string `json:"warnings_events"`
	Geometry       Geometry            `json:"geometry"`
}

// Radar is one item of GET radars/all.
type Radar struct {
	Identifier string   `json:"identifier"`
	Radar      string   `json:"radar"`
	Name       string   `json:"name"`
	URLs       []string `json:"urls"`
	Checksum   string   `json:"checksum"`
}

// Satellite is one item of GET satellites/all.
type Satellite struct {
	Identifier string   `json:"identifier"`
	Region     string   `json:"region"`
	Name       string   `json:"name"`
	URLs       []string `json:"urls"`
	Checksum   string   `json:"checksum"`
}

// NumericalModel is one item of GET wrf/all.
type NumericalModel struct {
	Title string   `json:"title"`
	List  []string `json:"list"`
}
