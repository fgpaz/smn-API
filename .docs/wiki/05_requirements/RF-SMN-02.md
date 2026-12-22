---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-02
kind: requirement
status: active
title: "Condiciones actuales y pronóstico semanal"
links:
  implements: [FL-SMN-01]
  code:
    - path: endpoints.go
      role: behavior
    - path: types.go
      role: behavior
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Condiciones actuales y pronóstico semanal

## Propósito

Obtener las condiciones meteorológicas actuales y el pronóstico semanal de una localidad del SMN con tipos Go que reflejan la respuesta real.

## Comportamiento ordenado

- `Today(ctx, locationID)` llama a `GET forecast/today/{location_id}` con `Authorization: Bearer <JWT>` y devuelve `*Today`:
  - `updated_date`, `updated_date_string`, `humidity`, `pressure`, `feels_like` (`*float64`, puede ser `null`), `temperature`, `visibility`, `weather_description`, `weather_icon_id`, `wind_deg`, `wind_direction`, `wind_speed`, `station_name`, `station_distance`, `location_smn_api_id`, `location_province`, `location_name`, `area_smn_api_id`, `antartida`.
- `Weekly(ctx, locationID)` llama a `GET forecast/weekly/{location_id}` y devuelve `*Weekly`:
  - `updated_date`, `updated_date_string`, `forecasts []DailyForecast`.
  - `DailyForecast`: `forecast_date`, `forecast_date_string`, `temp_min`, `temp_max`, `early_morning`, `morning`, `afternoon`, `night` (cada período `*ForecastPeriod` o `null`).
  - `ForecastPeriod`: `temperature`, `weather_description`, `weather_icon_id`, `rain_probability_range`, `wind_deg`, `wind_direction`, `wind_speed_range`, `wind_gust_range`.
- `Weekly.UnmarshalJSON` acepta tanto el objeto `{updated_date, updated_date_string, forecasts}` como un array plano de días (forma histórica).
- `404` o respuesta vacía devuelve `nil, nil`.

## Superficies

- `api` — un programa Go que importa `smnapi` — consulta el clima actual y el pronóstico semanal de una localidad por id.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `locationID int`.
- Salida: `*Today`, `*Weekly`.

```go
type Weekly struct {
	UpdatedDate       string          `json:"updated_date"`
	UpdatedDateString string          `json:"updated_date_string"`
	Forecasts          []DailyForecast `json:"forecasts"`
}
```

## Errores

### E1 · api_http_error

«smnapi: GET forecast/today/137: HTTP 403»

Sin JWT válido la API responde `403` y el cliente devuelve `*APIError` si la renovación no alcanza.

### E2 · retries_exhausted

«smnapi: GET forecast/weekly/137 failed after 4 attempts: ...»

El servicio del SMN devuelve `502` intermitentes; si se agotan los intentos se devuelve el error envuelto.

## Criterios de aceptación

1. `Today(ctx, id)` consulta `forecast/today/{id}` con `Bearer` y devuelve `*Today` con los campos tipados (incluido `feels_like` nullable).
2. `Weekly(ctx, id)` acepta la respuesta objeto y la forma histórica de array de días.
3. Un id inexistente (`404`) o una respuesta vacía devuelve `(nil, nil)` sin error.
4. `ResolveWithToday` entrega la localidad y su clima actual en un `*ResolvedToday`.
