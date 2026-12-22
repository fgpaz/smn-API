---
wiki_contract: WIKI-CONTRACT-v1
id: TECH-SMN-02
kind: technical
status: active
title: "Implementación Go: biblioteca smnapi, tipos y CLI smn"
links:
  supports: [RF-SMN-01, RF-SMN-02, RF-SMN-03, RF-SMN-04, RF-SMN-05, RF-SMN-06, RF-SMN-07, RF-SMN-08, RF-SMN-09, RF-SMN-10]
  code:
    - path: types.go
      role: behavior
    - path: helpers.go
      role: behavior
    - path: endpoints.go
      role: behavior
    - path: client.go
      role: behavior
    - path: session.go
      role: behavior
    - path: config.go
      role: behavior
    - path: cmd/smn/main.go
      role: behavior
    - path: examples/quickstart/main.go
      role: example
    - path: README.md
      role: documentation
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Implementación Go: biblioteca smnapi, tipos y CLI smn

## Resumen

- **Módulo:** `github.com/fgpaz/smn-API`, `go 1.22`, sin dependencias (`go.mod`).
- **Package raíz:** `smnapi` (`package smnapi`).
- **Versionado:** el módulo no usa tags; el consumidor fija un commit de `main` o `go get github.com/fgpaz/smn-API@<commit>`. La versión verificada en el cierre AE inicial es `smn-API@da7d848`.
- **Archivos:**
  - `config.go`: constantes extraídas de la app oficial y configuración: `DefaultBaseURL`, `EnvAPIKey` (`SMN_APP_TOKEN`), `EnvBaseURL` (`SMN_BASE_URL`), `DeviceTypeAndroid`, `DeviceTypeIOS`, `AppTimeout` (40 s), `RefetchInterval` (15 min), `WeatherForecastRefetchInterval` (5 min), `AlertsRefetchInterval` (5 min), `ShortTermAlertRefetchInterval` (2 min), `HTTPCodeOK` (200), `HTTPCodeNoContent` (204), `HTTPCodeUnauthorized` (401), `HTTPCodeNotFound` (404), `HTTPCodeError` (500), `LocationAliases`, `StationMarkers`, `PollIntervals`, `APIKey()`.
  - `client.go`: `Client`, `Option` (`WithBaseURL`, `WithHTTPClient`, `WithAPIKey`, `WithDeviceType`, `WithAttempts`, `WithBackoff`, `WithToken`), `New`, `BaseURL`, `APIError`, `send` (transporte con reintentos) y `sleepBackoff`; `ErrMissingAPIKey` está en `session.go`.
  - `session.go`: `request`, `Token`, `User`, `ensureToken`, `invalidateToken`, `CreateUser`, `createUser`, `Authenticate`, `jwtExpiry`.
  - `endpoints.go`: los 23 métodos de endpoint.
  - `types.go`: todos los tipos de respuesta (`Location`, `LocationDetail`, `Today`, `Weekly`, `DailyForecast`, `ForecastPeriod`, `ForecastMap`, `ForecastPoint`, `ShortTermAlertFeature`, `ForecastUpdates`, `Alerts`, `AlertReport`, `AlertLevel`, `EventType`, `AlertWarning`, `AlertWarningEvent`, `ShortTermAlert`, `Area`, `AreaProvince`, `AreaDepartment`, `Radar`, `Satellite`, `NumericalModel`, `Favorite`, `User`), `Geometry` (`Polygon()`, `MultiPolygon()`), `FeatureCollection[T]`, `UnmarshalJSON` de `Weekly` y `LocationDetail`.
  - `helpers.go`: `Place`, `Location.Place`, `LocationDetail.Place`, `NormalizeLocation`, `NormalizeLocationDetail`, `BaseName`, `IsStation`, `RankLocations`, `SortFrames`, `LatestFrame`, `ApplyAlias`, `ResolveLocation`, `ResolveWithToday`, `ResolvedToday`.
  - `cmd/smn/main.go`: CLI `smn` (ver [RF-SMN-10](../05_requirements/RF-SMN-10.md)).
  - `examples/quickstart/main.go`: ejemplo ejecutable (`go run ./examples/quickstart [lugar]`).
  - `client_test.go`: 21 tests unitarios con `httptest` (offline).
  - `live_test.go`: 7 tests de integración contra la API real, omitidos salvo `SMN_LIVE=1`.
- **Variables de entorno:** `SMN_APP_TOKEN` (API key propia del SMN, entregada por el SMN; obligatoria para rutas protegidas; no hay valor embebido en el repositorio), `SMN_BASE_URL` (URL base; si no, `https://apimobilecloud.smn.gob.ar/api/`), `SMN_LIVE=1` (habilita tests en vivo).
- **Comandos:**
  - Unitarios: `go test ./...`
  - En vivo: `SMN_LIVE=1 go test ./... -run TestLive -v`
  - CLI: `go run ./cmd/smn <comando>`
- **Salida del CLI:** JSON indentado (2 espacios) por defecto; `--compact` imprime una línea; `SetEscapeHTML(false)` conserva acentos y `<>&`.

## Mapa de componentes

| Componente | Archivos | Responsabilidad |
| --- | --- | --- |
| `CMP-SMN-HTTP` | `client.go`, `config.go` | Transporte HTTP, opciones, constantes, reintentos, `APIError`. |
| `CMP-SMN-SESSION` | `session.go` | Usuario anónimo, JWT, renovación, orquestación de status. |
| `CMP-SMN-ENDPOINTS` | `endpoints.go`, `types.go`, `helpers.go` | Los 23 endpoints, tipos Go y helpers. |
| `CMP-SMN-CLI` | `cmd/smn/main.go`, `examples/quickstart/main.go` | Superficie de terminal y ejemplo. |
